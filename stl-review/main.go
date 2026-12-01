package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ── Constants ─────────────────────────────────────────────────────────────────

const defaultListen = ":10095"
const defaultDSN = "host=/run/postgresql dbname=stl_review user=stl_review sslmode=disable"

// set via -ldflags from flake.nix
var appVersion = "dev"

// Subdirectories of a project that hold viewable meshes. A project is any directory
// under STLR_HOME that has an stl/ subdirectory; scan/ and ref/ hold reference meshes
// (e.g. a 3D scan of the mating part) that are useful to compare against.
var meshSubdirs = []string{"stl", "scan", "ref"}

// foo_bar_v12.stl → part "foo_bar", version 12
var versionRe = regexp.MustCompile(`^(.+?)_v(\d+)$`)

// Largest accepted upload. The biggest mesh in any project so far is about 40 MB.
const maxUploadBytes = 256 << 20

// A project name becomes a directory directly under STLR_HOME: one path component, not hidden.
var projectNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

const schema = `
CREATE TABLE IF NOT EXISTS annotations (
    id          SERIAL PRIMARY KEY,
    project     TEXT NOT NULL,
    part        TEXT NOT NULL,
    file        TEXT NOT NULL,
    version     INTEGER,
    kind        TEXT NOT NULL DEFAULT 'pin',
    x           DOUBLE PRECISION NOT NULL,
    y           DOUBLE PRECISION NOT NULL,
    z           DOUBLE PRECISION NOT NULL,
    nx          DOUBLE PRECISION NOT NULL DEFAULT 0,
    ny          DOUBLE PRECISION NOT NULL DEFAULT 0,
    nz          DOUBLE PRECISION NOT NULL DEFAULT 0,
    x2          DOUBLE PRECISION,
    y2          DOUBLE PRECISION,
    z2          DOUBLE PRECISION,
    body        TEXT NOT NULL DEFAULT '',
    camera      JSONB,
    has_shot    BOOLEAN NOT NULL DEFAULT FALSE,
    status      TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'resolved', 'wontfix')),
    reply       TEXT NOT NULL DEFAULT '',
    resolved_in TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_annotations_part ON annotations(project, part);

-- Migrations
-- region: area notes. circle/rect: the drawn shape (in the saved camera's NDC); paint: the
-- brush dabs. Both carry the surface points sampled inside, in model coordinates.
ALTER TABLE annotations ADD COLUMN IF NOT EXISTS region JSONB;
ALTER TABLE annotations DROP CONSTRAINT IF EXISTS annotations_kind_check;
ALTER TABLE annotations ADD CONSTRAINT annotations_kind_check CHECK (kind IN ('pin', 'measure', 'circle', 'rect', 'paint', 'sketch'));
-- Images attached to a note (photos of a paper sketch, reference pictures). The file is
-- <shot dir>/img-<id>.<ext>.
CREATE TABLE IF NOT EXISTS annotation_images (
    id            SERIAL PRIMARY KEY,
    annotation_id INTEGER NOT NULL REFERENCES annotations(id) ON DELETE CASCADE,
    mime          TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_annotation_images_annotation ON annotation_images(annotation_id);
`

//go:embed static
var staticFS embed.FS

// ── Data types ────────────────────────────────────────────────────────────────

type MeshFile struct {
	Path    string    `json:"path"` // relative to the project dir, e.g. "stl/foo_v3.stl"
	Name    string    `json:"name"`
	Part    string    `json:"part"`
	Version *int      `json:"version"`
	Ref     bool      `json:"ref"` // lives in scan/ or ref/
	Size    int64     `json:"size"`
	ModTime time.Time `json:"mtime"`
	// Built by a cad/ script (cadkit): the STEP beside it and the build's sidecar
	// (params, note, volume, ...), both project-relative / as written.
	Step  string          `json:"step,omitempty"`
	Build json.RawMessage `json:"build,omitempty"`
}

type Part struct {
	Name   string     `json:"name"`
	Ref    bool       `json:"ref"`
	Files  []MeshFile `json:"files"` // newest version last
	Latest time.Time  `json:"latest"`
	Source string     `json:"source,omitempty"` // "cad/<part>.py" when a script builds this part
}

type Project struct {
	Name   string    `json:"name"`
	Dir    string    `json:"dir"`
	Parts  []Part    `json:"parts"` // most recently touched first
	Latest time.Time `json:"latest"`
}

type Annotation struct {
	ID         int              `json:"id"`
	Project    string           `json:"project"`
	Part       string           `json:"part"`
	File       string           `json:"file"`
	Version    *int             `json:"version"`
	Kind       string           `json:"kind"`
	Point      [3]float64       `json:"point"`
	Normal     [3]float64       `json:"normal"`
	Point2     *[3]float64      `json:"point2,omitempty"`
	Body       string           `json:"body"`
	Camera     *json.RawMessage `json:"camera,omitempty"`
	Region     *json.RawMessage `json:"region,omitempty"`
	Screenshot string           `json:"screenshot,omitempty"` // URL path, empty if none
	ShotFile   string           `json:"shot_file,omitempty"`  // absolute path on disk
	Images     []Image          `json:"images"`
	Status     string           `json:"status"`
	Reply      string           `json:"reply"`
	ResolvedIn string           `json:"resolved_in"`
	CreatedAt  time.Time        `json:"created_at"`
	UpdatedAt  time.Time        `json:"updated_at"`
}

type Image struct {
	ID   int    `json:"id"`
	URL  string `json:"url"`
	File string `json:"file"` // absolute path on disk
}

// ── App ───────────────────────────────────────────────────────────────────────

type App struct {
	db      *pgxpool.Pool
	home    string
	shotDir string
	cad     *cadState
}

func (a *App) initSchema(ctx context.Context) error {
	_, err := a.db.Exec(ctx, schema)
	return err
}

// ── Mesh discovery ────────────────────────────────────────────────────────────

func (a *App) projectDirs() []string {
	var dirs []string
	entries, err := os.ReadDir(a.home)
	if err == nil {
		for _, e := range entries {
			if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			d := filepath.Join(a.home, e.Name())
			if st, err := os.Stat(filepath.Join(d, "stl")); err == nil && st.IsDir() {
				dirs = append(dirs, d)
			}
		}
	}
	return dirs
}

func scanProject(dir string) Project { return scanProjectCad(dir, nil) }

// scanProjectCad also attaches cadkit builds (STEP + sidecar) and cad/ scripts when cad is set.
func scanProjectCad(dir string, cad *cadState) Project {
	p := Project{Name: filepath.Base(dir), Dir: dir}
	parts := map[string]*Part{}
	add := func(rel string, info fs.FileInfo, ref bool) {
		stem := strings.TrimSuffix(info.Name(), filepath.Ext(info.Name()))
		f := MeshFile{Path: rel, Name: info.Name(), Part: stem, Ref: ref, Size: info.Size(), ModTime: info.ModTime()}
		if m := versionRe.FindStringSubmatch(stem); m != nil {
			v, _ := strconv.Atoi(m[2])
			f.Part, f.Version = m[1], &v
		}
		pt := parts[f.Part]
		if pt == nil {
			pt = &Part{Name: f.Part, Ref: ref}
			parts[f.Part] = pt
		}
		if cad != nil && !ref {
			base := filepath.Join(dir, filepath.Dir(rel), stem)
			if st, err := os.Stat(base + ".step"); err == nil && !st.IsDir() {
				f.Step = filepath.Join(filepath.Dir(rel), stem+".step")
			}
			f.Build = cad.readSidecar(base + sidecarSuffix)
		}
		pt.Files = append(pt.Files, f)
		if f.ModTime.After(pt.Latest) {
			pt.Latest = f.ModTime
		}
	}
	readDir := func(sub string, ref bool) {
		entries, err := os.ReadDir(filepath.Join(dir, sub))
		if err != nil {
			return
		}
		for _, e := range entries {
			if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".stl") {
				continue
			}
			if info, err := e.Info(); err == nil {
				add(filepath.Join(sub, e.Name()), info, ref)
			}
		}
	}
	for _, sub := range meshSubdirs {
		readDir(sub, sub != "stl")
	}
	p.Parts = []Part{} // an empty project lists [] rather than null
	if len(parts) == 0 {
		// Nothing to date it by but stl/ itself, so a project created a moment ago sorts first.
		if st, err := os.Stat(filepath.Join(dir, "stl")); err == nil {
			p.Latest = st.ModTime()
		}
	}
	if cad != nil && cad.run != "" {
		for name, pt := range parts {
			if pt.Ref || strings.HasPrefix(name, "_") {
				continue
			}
			rel := filepath.Join(cadDir, name+".py")
			if st, err := os.Stat(filepath.Join(dir, rel)); err == nil && st.Mode().IsRegular() {
				pt.Source = rel
			}
		}
	}
	for _, pt := range parts {
		sort.Slice(pt.Files, func(i, j int) bool {
			vi, vj := pt.Files[i].Version, pt.Files[j].Version
			if vi != nil && vj != nil && *vi != *vj {
				return *vi < *vj
			}
			return pt.Files[i].Name < pt.Files[j].Name
		})
		p.Parts = append(p.Parts, *pt)
		if pt.Latest.After(p.Latest) {
			p.Latest = pt.Latest
		}
	}
	sort.Slice(p.Parts, func(i, j int) bool {
		if p.Parts[i].Ref != p.Parts[j].Ref {
			return !p.Parts[i].Ref
		}
		return p.Parts[i].Latest.After(p.Parts[j].Latest)
	})
	return p
}

func (a *App) scan() []Project {
	out := []Project{}
	for _, d := range a.projectDirs() {
		out = append(out, scanProjectCad(d, a.cad))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Latest.After(out[j].Latest) })
	return out
}

func (a *App) findProject(name string) (Project, bool) {
	for _, d := range a.projectDirs() {
		if filepath.Base(d) == name {
			return scanProjectCad(d, a.cad), true
		}
	}
	return Project{}, false
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Println("encode:", err)
	}
}

func httpError(w http.ResponseWriter, code int, err error) {
	if code >= 500 {
		log.Println(err)
	}
	http.Error(w, err.Error(), code)
}

func (a *App) shotPath(id int) string {
	return filepath.Join(a.shotDir, fmt.Sprintf("%d.png", id))
}

// Image types a note accepts, by what the bytes are rather than what the client says.
var imageExts = map[string]string{"image/jpeg": "jpg", "image/png": "png", "image/webp": "webp"}

var imageNameRe = regexp.MustCompile(`^img-(\d+)\.(jpg|png|webp)$`)

const maxImageBytes = 20 << 20

func imageName(id int, mime string) string { return fmt.Sprintf("img-%d.%s", id, imageExts[mime]) }

func (a *App) image(id int, mime string) Image {
	name := imageName(id, mime)
	return Image{ID: id, URL: "/images/" + name, File: filepath.Join(a.shotDir, name)}
}

// withImages fills in each note's images, in the order they were added.
func (a *App) withImages(ctx context.Context, notes []Annotation) error {
	ids := make([]int, len(notes))
	at := map[int]int{}
	for i := range notes {
		ids[i] = notes[i].ID
		at[notes[i].ID] = i
		notes[i].Images = []Image{}
	}
	rows, err := a.db.Query(ctx, `SELECT id, annotation_id, mime FROM annotation_images WHERE annotation_id = ANY($1) ORDER BY id`, ids)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id, note int
		var mime string
		if err := rows.Scan(&id, &note, &mime); err != nil {
			return err
		}
		notes[at[note]].Images = append(notes[at[note]].Images, a.image(id, mime))
	}
	return rows.Err()
}

const annotationCols = `id, project, part, file, version, kind, x, y, z, nx, ny, nz, x2, y2, z2,
	body, camera, region, has_shot, status, reply, resolved_in, created_at, updated_at`

func (a *App) scanAnnotation(row pgx.Row) (Annotation, error) {
	var n Annotation
	var x2, y2, z2 *float64
	var cam, region []byte
	var hasShot bool
	err := row.Scan(&n.ID, &n.Project, &n.Part, &n.File, &n.Version, &n.Kind,
		&n.Point[0], &n.Point[1], &n.Point[2], &n.Normal[0], &n.Normal[1], &n.Normal[2],
		&x2, &y2, &z2, &n.Body, &cam, &region, &hasShot, &n.Status, &n.Reply, &n.ResolvedIn,
		&n.CreatedAt, &n.UpdatedAt)
	if err != nil {
		return n, err
	}
	if x2 != nil && y2 != nil && z2 != nil {
		n.Point2 = &[3]float64{*x2, *y2, *z2}
	}
	if cam != nil {
		raw := json.RawMessage(cam)
		n.Camera = &raw
	}
	if region != nil {
		raw := json.RawMessage(region)
		n.Region = &raw
	}
	if hasShot {
		n.Screenshot = fmt.Sprintf("/shots/%d.png", n.ID)
		n.ShotFile = a.shotPath(n.ID)
	}
	return n, nil
}

// ── Handlers ──────────────────────────────────────────────────────────────────

func (a *App) handleIndex(w http.ResponseWriter, r *http.Request) {
	b, err := staticFS.ReadFile("static/index.html")
	if err != nil {
		httpError(w, 500, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Write([]byte(strings.ReplaceAll(string(b), "{{VERSION}}", appVersion)))
}

func (a *App) handleProjects(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, a.scan())
}

// handleState is polled by the page: a cheap fingerprint of every mesh file and of the
// annotations table, so the page can reload when a new version lands or a pin changes.
func (a *App) handleState(w http.ResponseWriter, r *http.Request) {
	h := fnv.New64a()
	for _, p := range a.scan() {
		fmt.Fprintf(h, "%s;", p.Name) // so a new, still empty project reaches other open pages
		for _, pt := range p.Parts {
			for _, f := range pt.Files {
				fmt.Fprintf(h, "%s/%s:%d:%d;", p.Name, f.Path, f.Size, f.ModTime.UnixNano())
			}
		}
	}
	var count int
	var latest *time.Time
	if err := a.db.QueryRow(r.Context(), `SELECT COUNT(*), MAX(updated_at) FROM annotations`).Scan(&count, &latest); err != nil {
		httpError(w, 500, err)
		return
	}
	ann := fmt.Sprint(count)
	if latest != nil {
		ann += ":" + strconv.FormatInt(latest.UnixNano(), 10)
	}
	writeJSON(w, map[string]string{"meshes": strconv.FormatUint(h.Sum64(), 16), "annotations": ann})
}

func (a *App) handleMesh(w http.ResponseWriter, r *http.Request) {
	p, ok := a.findProject(r.PathValue("project"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	rel := r.PathValue("path")
	// only files the scanner lists are servable — no path is ever joined from user input unchecked
	for _, pt := range p.Parts {
		for _, f := range pt.Files {
			if f.Path == rel {
				w.Header().Set("Cache-Control", "no-cache")
				w.Header().Set("Content-Type", "model/stl")
				http.ServeFile(w, r, filepath.Join(p.Dir, f.Path))
				return
			}
			if f.Step != "" && f.Step == rel {
				w.Header().Set("Cache-Control", "no-cache")
				w.Header().Set("Content-Type", "model/step")
				http.ServeFile(w, r, filepath.Join(p.Dir, f.Step))
				return
			}
		}
	}
	http.NotFound(w, r)
}

func (a *App) handleListAnnotations(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	where := []string{"TRUE"}
	var args []any
	for _, k := range []string{"project", "part", "file", "status"} {
		if v := q.Get(k); v != "" {
			args = append(args, v)
			where = append(where, fmt.Sprintf("%s = $%d", k, len(args)))
		}
	}
	rows, err := a.db.Query(r.Context(),
		`SELECT `+annotationCols+` FROM annotations WHERE `+strings.Join(where, " AND ")+` ORDER BY id`, args...)
	if err != nil {
		httpError(w, 500, err)
		return
	}
	defer rows.Close()
	out := []Annotation{}
	for rows.Next() {
		n, err := a.scanAnnotation(rows)
		if err != nil {
			httpError(w, 500, err)
			return
		}
		out = append(out, n)
	}
	rows.Close()
	if err := a.withImages(r.Context(), out); err != nil {
		httpError(w, 500, err)
		return
	}
	writeJSON(w, out)
}

type createReq struct {
	Project    string           `json:"project"`
	File       string           `json:"file"` // project-relative path
	Kind       string           `json:"kind"`
	Point      [3]float64       `json:"point"`
	Normal     [3]float64       `json:"normal"`
	Point2     *[3]float64      `json:"point2"`
	Body       string           `json:"body"`
	Camera     *json.RawMessage `json:"camera"`
	Region     *json.RawMessage `json:"region"`
	Screenshot string           `json:"screenshot"` // data:image/png;base64,...
}

func (a *App) handleCreateAnnotation(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 20<<20)
	var req createReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpError(w, 400, err)
		return
	}
	p, ok := a.findProject(req.Project)
	if !ok {
		httpError(w, 400, errors.New("unknown project"))
		return
	}
	var file *MeshFile
	for _, pt := range p.Parts {
		for i := range pt.Files {
			if pt.Files[i].Path == req.File {
				file = &pt.Files[i]
			}
		}
	}
	if file == nil {
		httpError(w, 400, errors.New("unknown file"))
		return
	}
	if req.Kind == "" {
		req.Kind = "pin"
	}
	var png []byte
	if req.Screenshot != "" {
		const prefix = "data:image/png;base64,"
		if !strings.HasPrefix(req.Screenshot, prefix) {
			httpError(w, 400, errors.New("screenshot must be a PNG data URL"))
			return
		}
		var err error
		if png, err = base64.StdEncoding.DecodeString(req.Screenshot[len(prefix):]); err != nil {
			httpError(w, 400, err)
			return
		}
	}
	var x2, y2, z2 *float64
	if req.Point2 != nil {
		x2, y2, z2 = &req.Point2[0], &req.Point2[1], &req.Point2[2]
	}
	var cam, region []byte
	if req.Camera != nil {
		cam = *req.Camera
	}
	if req.Region != nil {
		region = *req.Region
	}
	var id int
	err := a.db.QueryRow(r.Context(), `
		INSERT INTO annotations (project, part, file, version, kind, x, y, z, nx, ny, nz, x2, y2, z2, body, camera, region, has_shot)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18) RETURNING id`,
		p.Name, file.Part, file.Path, file.Version, req.Kind,
		req.Point[0], req.Point[1], req.Point[2], req.Normal[0], req.Normal[1], req.Normal[2],
		x2, y2, z2, req.Body, cam, region, png != nil).Scan(&id)
	if err != nil {
		httpError(w, 500, err)
		return
	}
	if png != nil {
		if err := os.WriteFile(a.shotPath(id), png, 0644); err != nil {
			log.Println("screenshot:", err)
			a.db.Exec(r.Context(), `UPDATE annotations SET has_shot = FALSE WHERE id = $1`, id)
		}
	}
	n, err := a.scanAnnotation(a.db.QueryRow(r.Context(), `SELECT `+annotationCols+` FROM annotations WHERE id = $1`, id))
	if err != nil {
		httpError(w, 500, err)
		return
	}
	n.Images = []Image{}
	writeJSON(w, n)
}

// handleAddImage attaches the request body to a note: POST /api/annotations/<id>/images, raw
// JPEG, PNG or WebP. It touches the note's updated_at so open pages pick the image up.
func (a *App) handleAddImage(w http.ResponseWriter, r *http.Request) {
	note, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxImageBytes))
	if err != nil {
		httpError(w, 413, fmt.Errorf("images can be at most %d MiB", maxImageBytes>>20))
		return
	}
	mime := http.DetectContentType(data)
	if imageExts[mime] == "" {
		httpError(w, 400, fmt.Errorf("not a JPEG, PNG or WebP image (%s)", mime))
		return
	}
	var id int
	err = a.db.QueryRow(r.Context(), `
		WITH n AS (UPDATE annotations SET updated_at = NOW() WHERE id = $1 RETURNING id)
		INSERT INTO annotation_images (annotation_id, mime) SELECT id, $2 FROM n RETURNING id`, note, mime).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		httpError(w, 404, errors.New("no such note"))
		return
	} else if err != nil {
		httpError(w, 500, err)
		return
	}
	img := a.image(id, mime)
	tmp := img.File + ".tmp"
	// assign, don't declare: a shadowed err here would let a failed write pass as a success
	if err = os.WriteFile(tmp, data, 0644); err == nil {
		err = os.Rename(tmp, img.File)
	}
	if err != nil {
		os.Remove(tmp)
		a.db.Exec(r.Context(), `DELETE FROM annotation_images WHERE id = $1`, id)
		httpError(w, 500, err)
		return
	}
	writeJSON(w, img)
}

func (a *App) handleDeleteImage(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var mime string
	err = a.db.QueryRow(r.Context(), `
		WITH i AS (DELETE FROM annotation_images WHERE id = $1 RETURNING annotation_id, mime),
		     n AS (UPDATE annotations SET updated_at = NOW() WHERE id = (SELECT annotation_id FROM i))
		SELECT mime FROM i`, id).Scan(&mime)
	if errors.Is(err, pgx.ErrNoRows) {
		http.NotFound(w, r)
		return
	} else if err != nil {
		httpError(w, 500, err)
		return
	}
	os.Remove(a.image(id, mime).File)
	w.WriteHeader(http.StatusNoContent)
}

func (a *App) handleImage(w http.ResponseWriter, r *http.Request) {
	if !imageNameRe.MatchString(r.PathValue("name")) {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "max-age=31536000, immutable") // an id is never reused
	http.ServeFile(w, r, filepath.Join(a.shotDir, r.PathValue("name")))
}

// handleUpdateAnnotation takes any subset of body/status/reply/resolved_in. The page edits
// body and status; Claude sets reply, status and resolved_in after addressing a pin.
func (a *App) handleUpdateAnnotation(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var req map[string]string
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpError(w, 400, err)
		return
	}
	sets := []string{"updated_at = NOW()"}
	args := []any{id}
	for _, k := range []string{"body", "status", "reply", "resolved_in"} {
		if v, ok := req[k]; ok {
			args = append(args, v)
			sets = append(sets, fmt.Sprintf("%s = $%d", k, len(args)))
		}
	}
	n, err := a.scanAnnotation(a.db.QueryRow(r.Context(),
		`UPDATE annotations SET `+strings.Join(sets, ", ")+` WHERE id = $1 RETURNING `+annotationCols, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		http.NotFound(w, r)
		return
	} else if err != nil {
		httpError(w, 400, err)
		return
	}
	notes := []Annotation{n}
	if err := a.withImages(r.Context(), notes); err != nil {
		httpError(w, 500, err)
		return
	}
	writeJSON(w, notes[0])
}

func (a *App) handleDeleteAnnotation(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	// The images' rows go with the note (ON DELETE CASCADE); read them first for their files.
	var images []Image
	rows, err := a.db.Query(r.Context(), `SELECT id, mime FROM annotation_images WHERE annotation_id = $1`, id)
	if err != nil {
		httpError(w, 500, err)
		return
	}
	for rows.Next() {
		var img int
		var mime string
		if rows.Scan(&img, &mime) == nil {
			images = append(images, a.image(img, mime))
		}
	}
	rows.Close()
	if _, err := a.db.Exec(r.Context(), `DELETE FROM annotations WHERE id = $1`, id); err != nil {
		httpError(w, 500, err)
		return
	}
	os.Remove(a.shotPath(id))
	for _, img := range images {
		os.Remove(img.File)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *App) handleShot(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(strings.TrimSuffix(r.PathValue("name"), ".png"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, a.shotPath(id))
}

// ── Upload ────────────────────────────────────────────────────────────────────

// cleanUploadName reduces a client-supplied filename to a safe "<stem>.stl".
func cleanUploadName(name string) (string, error) {
	name = name[strings.LastIndexAny(name, `/\\`)+1:]
	if !strings.EqualFold(filepath.Ext(name), ".stl") {
		return "", errors.New("only .stl files can be uploaded")
	}
	stem := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, name[:len(name)-len(".stl")])
	stem = strings.TrimSpace(strings.TrimLeft(stem, ". "))
	if stem == "" || len(stem) > 200 {
		return "", errors.New("unusable file name")
	}
	return stem + ".stl", nil
}

// uploadFileName picks the name an upload is saved under. An existing part gets its next version,
// unless the name asks for a version number that is still free. Existing files are never reused:
// notes refer to files by name, so a file's contents must not change underneath them.
func uploadFileName(name string, p Project) string {
	stem := strings.TrimSuffix(name, ".stl")
	part, explicit := stem, false
	if m := versionRe.FindStringSubmatch(stem); m != nil {
		part, explicit = m[1], true
	}
	var files []MeshFile
	for _, pt := range p.Parts {
		if pt.Name == part {
			files = pt.Files
		}
	}
	if len(files) == 0 {
		return name
	}
	taken := false
	top := 1 // an unversioned file counts as v1
	for _, f := range files {
		taken = taken || f.Name == name
		if f.Version != nil && *f.Version > top {
			top = *f.Version
		}
	}
	if explicit && !taken {
		return name
	}
	return fmt.Sprintf("%s_v%d.stl", part, top+1)
}

// checkSTL accepts what the viewer's STLLoader can parse, so that a bad upload is refused here
// rather than breaking the page for everyone it auto-jumps to the new file. head is the start of
// the file (at least 84 bytes unless the file is shorter) and size its full length.
func checkSTL(head []byte, size int64) error {
	var faces int64
	if size >= 84 {
		faces = int64(binary.LittleEndian.Uint32(head[80:84]))
	}
	if faces > 0 && size == 84+50*faces {
		return nil // binary, exact size; may still start with "solid"
	}
	if bytes.Contains(head[:min(len(head), 10)], []byte("solid")) {
		if bytes.Contains(head, []byte("facet")) {
			return nil // ASCII
		}
		return errors.New("not a valid STL file: ASCII STL with no facets")
	}
	if faces > 0 && size > 84+50*faces {
		return nil // binary with trailing bytes, which the loader ignores
	}
	return errors.New("not a valid STL file")
}

var (
	errProjectName   = errors.New("project names may use letters, digits, '.', '_' and '-', starting with a letter or digit")
	errProjectExists = errors.New("project already exists")
)

// createProject makes ~/<name>/stl/ for a project that does not exist yet, and returns the HTTP
// status that fits its error.
func (a *App) createProject(name string) (int, error) {
	if !projectNameRe.MatchString(name) {
		return 400, errProjectName
	}
	dir := filepath.Join(a.home, name)
	// Mkdir, not MkdirAll: a directory that isn't a project must not gain an stl/ folder.
	if err := os.Mkdir(dir, 0755); errors.Is(err, fs.ErrExist) {
		if _, ok := a.findProject(name); ok {
			return 409, fmt.Errorf("%w: %s", errProjectExists, name)
		}
		return 409, fmt.Errorf("~/%s already exists but is not a project", name)
	} else if err != nil {
		return 500, err
	}
	if err := os.Mkdir(filepath.Join(dir, "stl"), 0755); err != nil {
		os.Remove(dir)
		return 500, err
	}
	return 200, nil
}

// handleCreateProject makes a new, empty project: POST /api/projects {"name": "<name>"}.
func (a *App) handleCreateProject(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		httpError(w, 400, err)
		return
	}
	if code, err := a.createProject(req.Name); err != nil {
		httpError(w, code, err)
		return
	}
	writeJSON(w, scanProject(filepath.Join(a.home, req.Name)))
}

// handleUpload saves the request body as a new mesh in ~/<project>/stl/, creating the project if
// it does not exist: POST /api/upload?project=<name>&name=<file>.stl. Nothing appears to the
// scanner until the whole file has arrived and passed checkSTL.
func (a *App) handleUpload(w http.ResponseWriter, r *http.Request) {
	project := r.URL.Query().Get("project")
	if !projectNameRe.MatchString(project) {
		httpError(w, 400, errProjectName)
		return
	}
	name, err := cleanUploadName(r.URL.Query().Get("name"))
	if err != nil {
		httpError(w, 400, err)
		return
	}
	dir := filepath.Join(a.home, project)
	stlDir := filepath.Join(dir, "stl")
	if _, exists := a.findProject(project); !exists {
		code, err := a.createProject(project)
		switch {
		case errors.Is(err, errProjectExists): // another request made it a moment ago
		case err != nil:
			httpError(w, code, err)
			return
		default:
			// A project made for this upload goes again if the upload fails. These only succeed
			// on empty directories, so they leave a successful upload alone.
			defer func() {
				os.Remove(stlDir)
				os.Remove(dir)
			}()
		}
	}

	// The temp file's name has no .stl extension, so the scanner never sees it.
	tmp, err := os.CreateTemp(stlDir, ".upload-*")
	if err != nil {
		httpError(w, 500, err)
		return
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	size, err := io.Copy(tmp, http.MaxBytesReader(w, r.Body, maxUploadBytes))
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			httpError(w, 413, fmt.Errorf("file is larger than the %d MiB limit", maxUploadBytes>>20))
			return
		}
		httpError(w, 400, fmt.Errorf("upload interrupted: %w", err))
		return
	}
	head := make([]byte, 4096)
	n, err := tmp.ReadAt(head, 0)
	if err != nil && !errors.Is(err, io.EOF) {
		httpError(w, 500, err)
		return
	}
	if err := checkSTL(head[:n], size); err != nil {
		httpError(w, 400, err)
		return
	}
	if err := tmp.Chmod(0644); err != nil {
		httpError(w, 500, err)
		return
	}

	// Link, unlike rename, fails if the target exists. If something else (another upload, a
	// release script) takes the name first, work out the next one and try again.
	for range 5 {
		target := uploadFileName(name, scanProject(dir))
		err := os.Link(tmp.Name(), filepath.Join(stlDir, target))
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			httpError(w, 500, err)
			return
		}
		writeJSON(w, map[string]string{"project": project, "path": filepath.Join("stl", target)})
		return
	}
	httpError(w, 409, errors.New("could not find a free file name, try again"))
}

func (a *App) registerRoutes(mux *http.ServeMux) {
	static, _ := fs.Sub(staticFS, "static")
	mux.HandleFunc("GET /{$}", a.handleIndex)
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(static)))
	mux.HandleFunc("GET /api/projects", a.handleProjects)
	mux.HandleFunc("GET /api/state", a.handleState)
	mux.HandleFunc("GET /mesh/{project}/{path...}", a.handleMesh)
	// the app has no login, so at least stop other websites writing into ~ through the browser
	csrf := http.NewCrossOriginProtection()
	mux.Handle("POST /api/projects", csrf.Handler(http.HandlerFunc(a.handleCreateProject)))
	mux.Handle("POST /api/upload", csrf.Handler(http.HandlerFunc(a.handleUpload)))
	mux.HandleFunc("GET /api/annotations", a.handleListAnnotations)
	mux.HandleFunc("POST /api/annotations", a.handleCreateAnnotation)
	mux.HandleFunc("PATCH /api/annotations/{id}", a.handleUpdateAnnotation)
	mux.HandleFunc("DELETE /api/annotations/{id}", a.handleDeleteAnnotation)
	mux.Handle("POST /api/annotations/{id}/images", csrf.Handler(http.HandlerFunc(a.handleAddImage)))
	mux.HandleFunc("DELETE /api/images/{id}", a.handleDeleteImage)
	mux.HandleFunc("GET /shots/{name}", a.handleShot)
	mux.HandleFunc("GET /images/{name}", a.handleImage)
	mux.HandleFunc("GET /api/params", a.handleParams)
	mux.Handle("POST /api/build", csrf.Handler(http.HandlerFunc(a.handleBuild)))
}

// ── Main ──────────────────────────────────────────────────────────────────────

func main() {
	listen := os.Getenv("STLR_LISTEN")
	if listen == "" {
		listen = defaultListen
	}
	dsn := os.Getenv("STLR_DB_DSN")
	if dsn == "" {
		dsn = defaultDSN
	}
	home := os.Getenv("STLR_HOME")
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	shotDir := os.Getenv("STLR_SHOT_DIR")
	if shotDir == "" {
		shotDir = "/var/lib/stl-review/shots"
	}
	if err := os.MkdirAll(shotDir, 0755); err != nil {
		log.Fatal("shot dir:", err)
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatal("db connect:", err)
	}
	// ~/cad/bin/cadrun: runs a part's cad/ script (see cad.go); unset disables the parameter panel
	app := &App{db: pool, home: home, shotDir: shotDir, cad: newCadState(os.Getenv("STLR_CAD_RUN"))}
	if err := app.initSchema(ctx); err != nil {
		log.Fatal("schema:", err)
	}

	mux := http.NewServeMux()
	app.registerRoutes(mux)

	log.Printf("STL Review %s on http://0.0.0.0%s (projects under %s)", appVersion, listen, home)
	if err := http.ListenAndServe(listen, mux); err != nil {
		log.Fatal(err)
	}
}
