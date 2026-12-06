package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

// ---- Photos ----
//
// Every photo lives in one table, photos(owner_type, owner_id, …). Files are
// stored in videoDir. Upload is POST /<owner prefix>/{id}/photos; serving,
// deleting and notes are /photos/{id}[/delete|/note].

type photoOwner struct {
	Type   string // photos.owner_type
	Prefix string // upload route prefix: /<Prefix>/{id}/photos
	Page   string // owner page, fmt with id; used when there's no usable Referer
}

var photoOwners = []photoOwner{
	{"drone", "drones", "/drones/%d"},
	{"frame", "frames", "/frames/%d/edit"},
	{"fc", "fcs", "/fcs/%d/edit"},
	{"esc", "escs", "/escs/%d/edit"},
	{"motor", "motors", "/motors/%d/edit"},
	{"vtx", "vtx", "/vtx/%d/edit"},
	{"gps", "gps", "/gps/%d/edit"},
	{"rx", "rx", "/rx/%d/edit"},
	{"battery", "batteries", "/batteries/%d/edit"},
	{"prop", "props", "/props/%d/edit"},
	{"session", "log", "/log/%d"},
}

func photoOwnerByType(t string) (photoOwner, bool) {
	for _, o := range photoOwners {
		if o.Type == t {
			return o, true
		}
	}
	return photoOwner{}, false
}

// backTo redirects to the page the request came from (same host only),
// falling back to the given path.
func backTo(w http.ResponseWriter, r *http.Request, fallback string) {
	if ref, err := url.Parse(r.Referer()); err == nil && ref.Host == r.Host && ref.Path != "" {
		fallback = ref.RequestURI()
	}
	http.Redirect(w, r, fallback, http.StatusSeeOther)
}

func (a *App) photoUpload(o photoOwner) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := parseID(r)
		if !ok {
			http.NotFound(w, r)
			return
		}
		page := fmt.Sprintf(o.Page, id)
		if err := r.ParseMultipartForm(256 << 20); err != nil {
			httpErr(w, err)
			return
		}
		file, header, err := r.FormFile("photo")
		if err != nil {
			backTo(w, r, page)
			return
		}
		defer file.Close()
		filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), filepath.Ext(header.Filename))
		dst := filepath.Join(a.videoDir, filename)
		out, err := os.Create(dst)
		if err != nil {
			httpErr(w, err)
			return
		}
		if _, err := io.Copy(out, file); err != nil {
			out.Close()
			os.Remove(dst)
			httpErr(w, err)
			return
		}
		out.Close()
		if _, err := a.db.Exec(r.Context(),
			`INSERT INTO photos (owner_type,owner_id,filename,original_name) VALUES ($1,$2,$3,$4)`,
			o.Type, id, filename, header.Filename); err != nil {
			os.Remove(dst)
			httpErr(w, err)
			return
		}
		backTo(w, r, page)
	}
}

func (a *App) handlePhotoServe(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	var filename string
	if err := a.db.QueryRow(r.Context(), `SELECT filename FROM photos WHERE id=$1`, id).Scan(&filename); err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=86400")
	http.ServeFile(w, r, filepath.Join(a.videoDir, filename))
}

// photoOwnerPage returns the owner page of a photo, for redirects.
func (a *App) photoOwnerPage(ctx context.Context, id int) (string, string, bool) {
	var typ, filename string
	var ownerID int
	if err := a.db.QueryRow(ctx, `SELECT owner_type, owner_id, filename FROM photos WHERE id=$1`, id).
		Scan(&typ, &ownerID, &filename); err != nil {
		return "", "", false
	}
	o, _ := photoOwnerByType(typ)
	return fmt.Sprintf(o.Page, ownerID), filename, true
}

func (a *App) handlePhotoDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	page, filename, ok := a.photoOwnerPage(r.Context(), id)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if _, err := a.db.Exec(r.Context(), `DELETE FROM photos WHERE id=$1`, id); err != nil {
		httpErr(w, err)
		return
	}
	os.Remove(filepath.Join(a.videoDir, filename))
	backTo(w, r, page)
}

func (a *App) handlePhotoNote(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	page, _, ok := a.photoOwnerPage(r.Context(), id)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if _, err := a.db.Exec(r.Context(), `UPDATE photos SET notes=$1 WHERE id=$2`, r.FormValue("notes"), id); err != nil {
		httpErr(w, err)
		return
	}
	backTo(w, r, page)
}

func (a *App) fetchPhotos(ctx context.Context, ownerType string, id int) []DronePhotoRow {
	rows, err := a.db.Query(ctx,
		`SELECT id, original_name, notes FROM photos WHERE owner_type=$1 AND owner_id=$2 ORDER BY created_at`, ownerType, id)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var photos []DronePhotoRow
	for rows.Next() {
		var p DronePhotoRow
		if rows.Scan(&p.ID, &p.OriginalName, &p.Notes) == nil {
			photos = append(photos, p)
		}
	}
	return photos
}
