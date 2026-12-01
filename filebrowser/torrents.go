package main

import (
	"bufio"
	"bytes"
	"context"
	"embed"
	"encoding/base32"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
)

// ---- Torrent search ----
//
// Runs qBittorrent search plugins (the nova3 plugin format) and merges their
// results on the /torrents page. Plugins are third-party Python, stored in
// the torrent_plugins table and managed from that page (add by URL or file,
// enable/disable, delete). Every plugin run happens inside a bubblewrap
// sandbox that has the network but sees only /nix/store and the plugin
// runtime directory — never the media roots or the home directory.
//
// The runtime directory ($STATE_DIRECTORY/torrentsearch) holds runner.py and
// nova3/ (extracted from the binary at startup) plus engines/, which holds
// exactly the enabled plugins. Disabling a plugin removes its file, so a
// disabled plugin can't run.

//go:embed torrentsearch/runner.py torrentsearch/nova3/*.py torrentsearch/bundled/*.py
var torrentFS embed.FS

// Where the bundled plugins came from, recorded as their source_url.
var bundledPluginURLs = map[string]string{
	"bitsearch":        "https://raw.githubusercontent.com/BurningMop/qBittorrent-Search-Plugins/refs/heads/main/bitsearch.py",
	"kickasstorrents":  "https://raw.githubusercontent.com/LightDestory/qBittorrent-Search-Plugins/master/src/engines/kickasstorrents.py",
	"limetorrents":     "https://raw.githubusercontent.com/qbittorrent/search-plugins/master/nova3/engines/limetorrents.py",
	"piratebay":        "https://raw.githubusercontent.com/qbittorrent/search-plugins/master/nova3/engines/piratebay.py",
	"snowfl":           "https://github.com/ChocoTonic/snowfl/releases/latest/download/snowfl.py",
	"torrentdownloads": "https://raw.githubusercontent.com/BurningMop/qBittorrent-Search-Plugins/refs/heads/main/torrentdownloads.py",
	"torrentscsv":      "https://raw.githubusercontent.com/qbittorrent/search-plugins/master/nova3/engines/torrentscsv.py",
	"yts":              "https://codeberg.org/lazulyra/qbit-plugins/raw/branch/main/yts/yts.py",
}

var torrentCategories = []string{"all", "movies", "tv", "music", "games", "anime", "software", "books", "pictures"}

const (
	pluginSearchTimeout   = 30 * time.Second
	pluginDownloadTimeout = 30 * time.Second
	pluginProbeTimeout    = 15 * time.Second
	maxPluginSource       = 1 << 20
	maxResultsPerEngine   = 5000
)

var pluginNameRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,63}$`)

// names the runner itself imports; a plugin can't take them
var reservedPluginNames = map[string]bool{"helpers": true, "novaprinter": true, "socks": true, "runner": true}

type torrentSearch struct {
	dir    string // runtime dir: runner.py, nova3/, engines/
	python string // absolute, inside /nix/store
	bwrap  string
	qbt    *qbtClient
	fileMu sync.Mutex // serialises writes to engines/
	stats  sync.Map   // plugin name → engineStat (last search outcome)
}

type engineStat struct {
	Status string    `json:"status"`
	Count  int       `json:"count"`
	MS     int64     `json:"ms"`
	Error  string    `json:"error,omitempty"`
	At     time.Time `json:"at"`
}

type pluginInfo struct {
	Name       string   `json:"name"`
	URL        string   `json:"url"`
	Categories []string `json:"categories"`
}

type TorrentResult struct {
	Engine   string `json:"engine"`
	Link     string `json:"link"`
	Name     string `json:"name"`
	Size     int64  `json:"size"`  // bytes, -1 unknown
	Seeds    int64  `json:"seeds"` // -1 unknown
	Leech    int64  `json:"leech"` // -1 unknown
	Site     string `json:"site"`
	DescLink string `json:"desc"`
	PubDate  int64  `json:"pub"` // unix seconds, 0 unknown
	Hash     string `json:"hash"`
}

func (a *App) initTorrentSearch(ctx context.Context) error {
	base := os.Getenv("STATE_DIRECTORY")
	if base == "" {
		base = filepath.Join(os.TempDir(), fmt.Sprintf("filebrowser-%d", os.Getuid()))
	}
	ts := &torrentSearch{
		dir: filepath.Join(base, "torrentsearch"),
		qbt: newQbtClient(os.Getenv("FB_QBT_URL"), os.Getenv("FB_QBT_USER"), os.Getenv("FB_QBT_PASS")),
	}
	ts.python = os.Getenv("FB_PYTHON")
	if ts.python == "" {
		ts.python, _ = exec.LookPath("python3")
	}
	if p, err := filepath.EvalSymlinks(ts.python); err == nil {
		ts.python = p
	}
	ts.bwrap = os.Getenv("FB_BWRAP")
	if ts.bwrap == "" {
		ts.bwrap, _ = exec.LookPath("bwrap")
	}
	a.torrents = ts
	if err := ts.extractRuntime(); err != nil {
		return fmt.Errorf("extract runtime: %w", err)
	}

	var fresh bool
	if err := a.db.QueryRow(ctx, `SELECT to_regclass('torrent_plugins') IS NULL`).Scan(&fresh); err != nil {
		return err
	}
	if _, err := a.db.Exec(ctx, `
CREATE TABLE IF NOT EXISTS torrent_plugins (
	name         TEXT PRIMARY KEY,
	display_name TEXT NOT NULL,
	site_url     TEXT NOT NULL DEFAULT '',
	categories   TEXT[],
	source       TEXT NOT NULL,
	source_url   TEXT NOT NULL DEFAULT '',
	enabled      BOOLEAN NOT NULL DEFAULT TRUE,
	added_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
	updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
)`); err != nil {
		return err
	}
	// Seed the bundled set only when the table is new, so plugins the user
	// deleted don't come back on the next restart.
	if fresh {
		a.seedBundledPlugins(ctx)
	}
	return a.syncEngineFiles(ctx)
}

func (ts *torrentSearch) extractRuntime() error {
	if err := os.MkdirAll(filepath.Join(ts.dir, "nova3"), 0755); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(ts.dir, "engines"), 0755); err != nil {
		return err
	}
	files := []string{"runner.py"}
	nova, _ := fs.Glob(torrentFS, "torrentsearch/nova3/*.py")
	for _, n := range nova {
		files = append(files, strings.TrimPrefix(n, "torrentsearch/"))
	}
	for _, f := range files {
		b, err := torrentFS.ReadFile("torrentsearch/" + f)
		if err != nil {
			return err
		}
		if err := writeFileAtomic(filepath.Join(ts.dir, f), b); err != nil {
			return err
		}
	}
	return nil
}

func (a *App) seedBundledPlugins(ctx context.Context) {
	names, _ := fs.Glob(torrentFS, "torrentsearch/bundled/*.py")
	for _, n := range names {
		src, _ := torrentFS.ReadFile(n)
		name := strings.TrimSuffix(path.Base(n), ".py")
		info, err := a.torrents.probe(ctx, name, src)
		if err != nil {
			log.Printf("torrents: bundled plugin %s: %v", name, err)
			info = pluginInfo{Name: name}
		}
		if _, err := a.db.Exec(ctx, `
INSERT INTO torrent_plugins (name, display_name, site_url, categories, source, source_url)
VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT (name) DO NOTHING`,
			name, info.Name, info.URL, nilIfEmpty(info.Categories), string(src), bundledPluginURLs[name]); err != nil {
			log.Printf("torrents: seed %s: %v", name, err)
		}
	}
	log.Printf("torrents: seeded %d bundled plugins", len(names))
}

func nilIfEmpty(s []string) []string {
	if len(s) == 0 {
		return nil
	}
	return s
}

// syncEngineFiles makes engines/ hold exactly the enabled plugins.
func (a *App) syncEngineFiles(ctx context.Context) error {
	rows, err := a.db.Query(ctx, `SELECT name, source FROM torrent_plugins WHERE enabled`)
	if err != nil {
		return err
	}
	want := map[string]string{}
	for rows.Next() {
		var n, s string
		if rows.Scan(&n, &s) == nil {
			want[n] = s
		}
	}
	rows.Close()
	ts := a.torrents
	ts.fileMu.Lock()
	defer ts.fileMu.Unlock()
	dir := filepath.Join(ts.dir, "engines")
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if _, ok := want[strings.TrimSuffix(e.Name(), ".py")]; !ok || !strings.HasSuffix(e.Name(), ".py") {
			os.RemoveAll(filepath.Join(dir, e.Name()))
		}
	}
	for n, s := range want {
		if err := writeFileAtomic(filepath.Join(dir, n+".py"), []byte(s)); err != nil {
			return err
		}
	}
	return nil
}

func (ts *torrentSearch) writeEngine(name, src string) error {
	ts.fileMu.Lock()
	defer ts.fileMu.Unlock()
	return writeFileAtomic(filepath.Join(ts.dir, "engines", name+".py"), []byte(src))
}

func (ts *torrentSearch) removeEngine(name string) {
	ts.fileMu.Lock()
	defer ts.fileMu.Unlock()
	os.Remove(filepath.Join(ts.dir, "engines", name+".py"))
}

func writeFileAtomic(p string, b []byte) error {
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, b, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

// sandboxCmd builds a bubblewrap command that runs runner.py with the given
// engines directory mounted read-only at /ts/engines.
func (ts *torrentSearch) sandboxCmd(ctx context.Context, enginesDir string, args ...string) (*exec.Cmd, error) {
	if ts.bwrap == "" {
		return nil, errors.New("bubblewrap (bwrap) not found; set FB_BWRAP")
	}
	if ts.python == "" || !strings.HasPrefix(ts.python, "/nix/store/") {
		return nil, fmt.Errorf("python %q must be under /nix/store; set FB_PYTHON", ts.python)
	}
	bw := []string{
		"--ro-bind", "/nix/store", "/nix/store",
		"--ro-bind-try", "/etc/resolv.conf", "/etc/resolv.conf",
		"--ro-bind-try", "/etc/hosts", "/etc/hosts",
		"--ro-bind-try", "/etc/ssl", "/etc/ssl",
		"--ro-bind-try", "/etc/static/ssl", "/etc/static/ssl",
		"--ro-bind", filepath.Join(ts.dir, "runner.py"), "/ts/runner.py",
		"--ro-bind", filepath.Join(ts.dir, "nova3"), "/ts/nova3",
		"--ro-bind", enginesDir, "/ts/engines",
		"--tmpfs", "/tmp",
		"--proc", "/proc",
		"--dev", "/dev",
		"--unshare-all", "--share-net",
		"--die-with-parent", "--new-session",
		"--clearenv",
		"--setenv", "HOME", "/tmp",
		"--setenv", "LANG", "C.UTF-8",
		"--setenv", "SSL_CERT_FILE", "/etc/ssl/certs/ca-certificates.crt",
		"--chdir", "/tmp",
		ts.python, "-I", "-B", "/ts/runner.py",
	}
	cmd := exec.CommandContext(ctx, ts.bwrap, append(bw, args...)...)
	cmd.WaitDelay = 2 * time.Second
	return cmd, nil
}

// probe loads a plugin in a throwaway engines dir and returns its metadata.
// It proves the file defines a class with the same name as the file.
func (ts *torrentSearch) probe(ctx context.Context, name string, src []byte) (pluginInfo, error) {
	var info pluginInfo
	tmp, err := os.MkdirTemp(filepath.Dir(ts.dir), "probe-")
	if err != nil {
		return info, err
	}
	defer os.RemoveAll(tmp)
	if err := os.WriteFile(filepath.Join(tmp, name+".py"), src, 0644); err != nil {
		return info, err
	}
	ctx, cancel := context.WithTimeout(ctx, pluginProbeTimeout)
	defer cancel()
	cmd, err := ts.sandboxCmd(ctx, tmp, "info", name)
	if err != nil {
		return info, err
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return info, fmt.Errorf("plugin failed to load: %s", lastLine(stderr.String(), err))
	}
	if err := json.Unmarshal(out, &info); err != nil {
		return info, fmt.Errorf("bad info output: %v", err)
	}
	if info.Name == "" {
		info.Name = name
	}
	return info, nil
}

func lastLine(s string, fallback error) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if l := strings.TrimSpace(lines[i]); l != "" {
			if len(l) > 300 {
				l = l[:300]
			}
			return l
		}
	}
	if fallback != nil {
		return fallback.Error()
	}
	return ""
}

// ---- result parsing ----

// parseNovaLine parses one novaprinter line:
// link|name(percent-encoded)|size|seeds|leech|engine_url|desc_link|pub_date
// Plugins may also print junk (debug prints); those lines return false.
func parseNovaLine(line string) (TorrentResult, bool) {
	var r TorrentResult
	f := strings.Split(strings.TrimRight(line, "\r\n"), "|")
	if len(f) != 7 && len(f) != 8 {
		return r, false
	}
	r.Link = strings.TrimSpace(f[0])
	if r.Link == "" || r.Link == "-1" {
		return r, false
	}
	if n, err := url.PathUnescape(f[1]); err == nil {
		r.Name = n
	} else {
		r.Name = f[1]
	}
	r.Name = strings.TrimSpace(r.Name)
	if r.Name == "" {
		return r, false
	}
	r.Size = parseIntOr(f[2], -1)
	r.Seeds = parseIntOr(f[3], -1)
	r.Leech = parseIntOr(f[4], -1)
	r.Site = f[5]
	if f[6] != "-1" {
		r.DescLink = f[6]
	}
	if len(f) == 8 {
		if p := parseIntOr(f[7], -1); p > 0 {
			r.PubDate = p
		}
	}
	r.Hash = infohash(r.Link)
	return r, true
}

func parseIntOr(s string, def int64) int64 {
	s = strings.TrimSpace(strings.ReplaceAll(s, ",", ""))
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		return n
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return int64(f)
	}
	return def
}

// infohash returns the lowercase hex BitTorrent v1 infohash from a magnet
// link (hex or base32 form), or "" for anything else.
func infohash(link string) string {
	if !strings.HasPrefix(link, "magnet:") {
		return ""
	}
	u, err := url.Parse(link)
	if err != nil {
		return ""
	}
	for _, xt := range u.Query()["xt"] {
		h, ok := strings.CutPrefix(strings.ToLower(xt), "urn:btih:")
		if !ok {
			continue
		}
		switch len(h) {
		case 40:
			if _, err := hex.DecodeString(h); err == nil {
				return h
			}
		case 32:
			if b, err := base32.StdEncoding.DecodeString(strings.ToUpper(h)); err == nil {
				return hex.EncodeToString(b)
			}
		}
	}
	return ""
}

// ---- search ----

type enabledPlugin struct {
	Name       string
	Display    string
	Categories []string
}

func (a *App) enabledPlugins(ctx context.Context) ([]enabledPlugin, error) {
	rows, err := a.db.Query(ctx, `SELECT name, display_name, categories FROM torrent_plugins WHERE enabled ORDER BY display_name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []enabledPlugin
	for rows.Next() {
		var p enabledPlugin
		if rows.Scan(&p.Name, &p.Display, &p.Categories) == nil {
			out = append(out, p)
		}
	}
	return out, rows.Err()
}

func supportsCategory(cats []string, cat string) bool {
	if len(cats) == 0 { // unknown: let the runner decide
		return true
	}
	for _, c := range cats {
		if c == cat {
			return true
		}
	}
	return false
}

type searchEvent struct {
	Type    string          `json:"type"` // start | results | engine | done
	Engine  string          `json:"engine,omitempty"`
	Engines []engineStatus  `json:"engines,omitempty"`
	Results []TorrentResult `json:"results,omitempty"`
	*engineStat
}

type engineStatus struct {
	Engine string `json:"engine"`
	Name   string `json:"name"`
	Status string `json:"status"` // running | skipped
}

// handleTorrentSearch streams NDJSON: a start event listing the engines,
// results batches as each engine prints them, a final per-engine status,
// then done.
func (a *App) handleTorrentSearch(w http.ResponseWriter, r *http.Request) {
	if !isAdmin(r) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	cat := r.URL.Query().Get("cat")
	if cat == "" {
		cat = "all"
	}
	if q == "" || len(q) > 200 {
		http.Error(w, "query must be 1-200 characters", http.StatusBadRequest)
		return
	}
	validCat := false
	for _, c := range torrentCategories {
		validCat = validCat || c == cat
	}
	if !validCat {
		http.Error(w, "unknown category", http.StatusBadRequest)
		return
	}
	plugins, err := a.enabledPlugins(r.Context())
	if err != nil {
		httpErr(w, err, 500)
		return
	}
	flusher, _ := w.(http.Flusher)
	w.Header().Set("Content-Type", "application/x-ndjson")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	enc := json.NewEncoder(w)

	events := make(chan searchEvent, 64)
	var wg sync.WaitGroup
	start := searchEvent{Type: "start"}
	for _, p := range plugins {
		st := engineStatus{Engine: p.Name, Name: p.Display, Status: "running"}
		if !supportsCategory(p.Categories, cat) {
			st.Status = "skipped"
		} else {
			wg.Add(1)
			go func(name string) {
				defer wg.Done()
				a.torrents.runSearch(r.Context(), name, q, cat, events)
			}(p.Name)
		}
		start.Engines = append(start.Engines, st)
	}
	enc.Encode(start)
	if flusher != nil {
		flusher.Flush()
	}
	go func() { wg.Wait(); close(events) }()
	for ev := range events {
		if enc.Encode(ev) != nil {
			continue // client gone; keep draining so goroutines finish
		}
		if flusher != nil {
			flusher.Flush()
		}
	}
	enc.Encode(searchEvent{Type: "done"})
}

// runSearch runs one engine, sending results in batches (every 300 ms or
// 50 results) and a final engine event. Results printed before a timeout or
// crash are kept.
func (ts *torrentSearch) runSearch(parent context.Context, name, q, cat string, events chan<- searchEvent) {
	t0 := time.Now()
	ctx, cancel := context.WithTimeout(parent, pluginSearchTimeout)
	defer cancel()
	stat := &engineStat{At: t0}
	finish := func() {
		stat.MS = time.Since(t0).Milliseconds()
		ts.stats.Store(name, *stat)
		events <- searchEvent{Type: "engine", Engine: name, engineStat: stat}
	}
	cmd, err := ts.sandboxCmd(ctx, filepath.Join(ts.dir, "engines"), "search", name, q, cat)
	if err != nil {
		stat.Status, stat.Error = "error", err.Error()
		finish()
		return
	}
	stdout, _ := cmd.StdoutPipe()
	var stderr bytes.Buffer
	cmd.Stderr = &limitedWriter{w: &stderr, n: 16 << 10}
	if err := cmd.Start(); err != nil {
		stat.Status, stat.Error = "error", err.Error()
		finish()
		return
	}

	lines := make(chan string, 256)
	go func() {
		sc := bufio.NewScanner(stdout)
		sc.Buffer(make([]byte, 64<<10), 1<<20)
		for sc.Scan() {
			lines <- sc.Text()
		}
		close(lines)
	}()
	var batch []TorrentResult
	flush := func() {
		if len(batch) > 0 {
			events <- searchEvent{Type: "results", Engine: name, Results: batch}
			batch = nil
		}
	}
	tick := time.NewTicker(300 * time.Millisecond)
	defer tick.Stop()
loop:
	for {
		select {
		case l, ok := <-lines:
			if !ok {
				break loop
			}
			if stat.Count >= maxResultsPerEngine {
				continue
			}
			if res, ok := parseNovaLine(l); ok {
				res.Engine = name
				batch = append(batch, res)
				stat.Count++
				if len(batch) >= 50 {
					flush()
				}
			}
		case <-tick.C:
			flush()
		}
	}
	flush()
	err = cmd.Wait()
	var exitErr *exec.ExitError
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		stat.Status = "timeout"
	case parent.Err() != nil:
		stat.Status = "cancelled"
	case errors.As(err, &exitErr) && exitErr.ExitCode() == 3:
		stat.Status = "skipped"
	case err != nil:
		stat.Status, stat.Error = "error", lastLine(stderr.String(), err)
	default:
		stat.Status = "ok"
	}
	finish()
}

type limitedWriter struct {
	w io.Writer
	n int
}

func (l *limitedWriter) Write(p []byte) (int, error) {
	if l.n > 0 {
		k := min(len(p), l.n)
		l.w.Write(p[:k])
		l.n -= k
	}
	return len(p), nil
}

// ---- add to qBittorrent ----

func (a *App) handleTorrentAdd(w http.ResponseWriter, r *http.Request) {
	if !isAdmin(r) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	var req struct {
		Engine string `json:"engine"`
		Link   string `json:"link"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&req); err != nil || req.Link == "" {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	ts := a.torrents
	var err error
	if strings.HasPrefix(req.Link, "magnet:") {
		err = ts.qbt.addURL(r.Context(), req.Link)
	} else {
		// A result page or .torrent URL: let the plugin resolve it, since
		// some sites need the plugin's own logic to find the magnet.
		if !pluginNameRe.MatchString(req.Engine) {
			http.Error(w, "bad engine", http.StatusBadRequest)
			return
		}
		var magnet string
		var torrent []byte
		magnet, torrent, err = ts.resolveLink(r.Context(), req.Engine, req.Link)
		if err == nil {
			if magnet != "" {
				err = ts.qbt.addURL(r.Context(), magnet)
			} else {
				err = ts.qbt.addFile(r.Context(), torrent)
			}
		}
	}
	if err != nil {
		log.Printf("torrents: add: %v", err)
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (ts *torrentSearch) resolveLink(ctx context.Context, engine, link string) (string, []byte, error) {
	if _, err := os.Stat(filepath.Join(ts.dir, "engines", engine+".py")); err != nil {
		return "", nil, fmt.Errorf("plugin %s is not enabled", engine)
	}
	ctx, cancel := context.WithTimeout(ctx, pluginDownloadTimeout)
	defer cancel()
	cmd, err := ts.sandboxCmd(ctx, filepath.Join(ts.dir, "engines"), "download", engine, link)
	if err != nil {
		return "", nil, err
	}
	var stderr bytes.Buffer
	cmd.Stderr = &limitedWriter{w: &stderr, n: 16 << 10}
	out, err := cmd.Output()
	if err != nil {
		return "", nil, fmt.Errorf("plugin could not resolve the link: %s", lastLine(stderr.String(), err))
	}
	var res struct {
		Magnet  string `json:"magnet"`
		Torrent []byte `json:"torrent_b64"` // encoding/json decodes base64 into []byte
	}
	if err := json.Unmarshal(out, &res); err != nil {
		return "", nil, fmt.Errorf("bad download output: %v", err)
	}
	if res.Magnet == "" && len(res.Torrent) == 0 {
		return "", nil, errors.New("plugin returned no magnet or torrent")
	}
	return res.Magnet, res.Torrent, nil
}

// ---- plugin management ----

type PluginRow struct {
	Name        string      `json:"name"`
	DisplayName string      `json:"display_name"`
	SiteURL     string      `json:"site_url"`
	Categories  []string    `json:"categories"`
	SourceURL   string      `json:"source_url"`
	Enabled     bool        `json:"enabled"`
	AddedAt     time.Time   `json:"added_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
	Version     string      `json:"version"`
	Last        *engineStat `json:"last,omitempty"`
}

var pluginVersionRe = regexp.MustCompile(`(?m)^#\s*VERSION:\s*(\S+)`)

func (a *App) handleTorrentPluginList(w http.ResponseWriter, r *http.Request) {
	if !isAdmin(r) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	rows, err := a.db.Query(r.Context(), `
SELECT name, display_name, site_url, categories, source_url, enabled, added_at, updated_at, source
FROM torrent_plugins ORDER BY display_name`)
	if err != nil {
		httpErr(w, err, 500)
		return
	}
	defer rows.Close()
	out := []PluginRow{}
	for rows.Next() {
		var p PluginRow
		var src string
		if err := rows.Scan(&p.Name, &p.DisplayName, &p.SiteURL, &p.Categories, &p.SourceURL, &p.Enabled, &p.AddedAt, &p.UpdatedAt, &src); err != nil {
			continue
		}
		if m := pluginVersionRe.FindStringSubmatch(src); m != nil {
			p.Version = m[1]
		}
		if v, ok := a.torrents.stats.Load(p.Name); ok {
			s := v.(engineStat)
			p.Last = &s
		}
		out = append(out, p)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

// Patterns worth a second look in a search plugin. The sandbox contains them
// either way; the warnings are so the admin knows what they're adding.
var pluginRiskPatterns = []struct {
	re   *regexp.Regexp
	note string
}{
	{regexp.MustCompile(`\bsubprocess\b|\bos\.(system|popen|exec\w*|spawn\w*)\b`), "runs other programs"},
	{regexp.MustCompile(`(^|[^.\w])(eval|exec|compile)\s*\(`), "evaluates code at runtime"}, // not re.compile(
	{regexp.MustCompile(`\b(base64|marshal|pickle|zlib)\b`), "decodes or unpacks data (can hide code)"},
	{regexp.MustCompile(`\b__import__\b|\bimportlib\b`), "imports modules dynamically"},
	{regexp.MustCompile(`\bctypes\b`), "calls native code"},
	{regexp.MustCompile(`\bshutil\b|\bos\.(remove|unlink|rmdir|rename)\b`), "touches files"},
	{regexp.MustCompile(`\bsocket\.socket\b`), "opens raw sockets"},
	{regexp.MustCompile(`\bos\.environ\b`), "reads environment variables"},
}

func pluginWarnings(src string) []string {
	var out []string
	for _, p := range pluginRiskPatterns {
		if p.re.MatchString(src) {
			out = append(out, p.note)
		}
	}
	return out
}

// pluginNameFromURL takes the plugin name from the file name, which
// qBittorrent requires to match the class name.
func pluginNameFromURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return strings.TrimSuffix(path.Base(u.Path), ".py")
}

func validPluginName(n string) error {
	if !pluginNameRe.MatchString(n) {
		return fmt.Errorf("plugin file name %q must be a Python identifier ending in .py", n)
	}
	if reservedPluginNames[n] {
		return fmt.Errorf("%q is reserved", n)
	}
	return nil
}

func fetchPluginSource(ctx context.Context, raw string) ([]byte, error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return nil, errors.New("URL must be http(s)")
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch: HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxPluginSource+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxPluginSource {
		return nil, errors.New("plugin larger than 1 MB")
	}
	return b, nil
}

type pluginPreview struct {
	Name       string   `json:"name"`
	Display    string   `json:"display_name"`
	Site       string   `json:"site_url"`
	Categories []string `json:"categories"`
	Source     string   `json:"source"`
	SourceURL  string   `json:"source_url"`
	Warnings   []string `json:"warnings"`
	Exists     bool     `json:"exists"`
}

// handleTorrentPluginPreview fetches (or takes an uploaded) plugin, loads it
// in the sandbox and returns its metadata and source for review. Nothing is
// saved until handleTorrentPluginSave.
func (a *App) handleTorrentPluginPreview(w http.ResponseWriter, r *http.Request) {
	if !isAdmin(r) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	var req struct {
		URL      string `json:"url"`
		Filename string `json:"filename"`
		Source   string `json:"source"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, maxPluginSource*2)).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	var p pluginPreview
	var src []byte
	switch {
	case req.Source != "":
		p.Name = strings.TrimSuffix(path.Base(req.Filename), ".py")
		src = []byte(req.Source)
		if len(src) > maxPluginSource {
			http.Error(w, "plugin larger than 1 MB", http.StatusBadRequest)
			return
		}
	case req.URL != "":
		p.Name, p.SourceURL = pluginNameFromURL(req.URL), req.URL
		var err error
		if src, err = fetchPluginSource(r.Context(), req.URL); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	default:
		http.Error(w, "give a URL or a file", http.StatusBadRequest)
		return
	}
	if err := validPluginName(p.Name); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	info, err := a.torrents.probe(r.Context(), p.Name, src)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	p.Display, p.Site, p.Categories = info.Name, info.URL, info.Categories
	p.Source = string(src)
	p.Warnings = pluginWarnings(p.Source)
	a.db.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM torrent_plugins WHERE name = $1)`, p.Name).Scan(&p.Exists)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

// handleTorrentPluginSave stores the reviewed source (re-probed, so what's
// saved is exactly what loaded) and enables it. Replaces a plugin of the same
// name.
func (a *App) handleTorrentPluginSave(w http.ResponseWriter, r *http.Request) {
	if !isAdmin(r) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	var req struct {
		Name      string `json:"name"`
		Source    string `json:"source"`
		SourceURL string `json:"source_url"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, maxPluginSource*2)).Decode(&req); err != nil || len(req.Source) > maxPluginSource {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if err := validPluginName(req.Name); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	info, err := a.torrents.probe(r.Context(), req.Name, []byte(req.Source))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if _, err := a.db.Exec(r.Context(), `
INSERT INTO torrent_plugins (name, display_name, site_url, categories, source, source_url)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (name) DO UPDATE SET display_name = EXCLUDED.display_name, site_url = EXCLUDED.site_url,
	categories = EXCLUDED.categories, source = EXCLUDED.source, source_url = EXCLUDED.source_url,
	enabled = TRUE, updated_at = now()`,
		req.Name, info.Name, info.URL, nilIfEmpty(info.Categories), req.Source, req.SourceURL); err != nil {
		httpErr(w, err, 500)
		return
	}
	a.torrents.stats.Delete(req.Name)
	if err := a.torrents.writeEngine(req.Name, req.Source); err != nil {
		httpErr(w, err, 500)
		return
	}
	log.Printf("torrents: plugin %s saved (%s)", req.Name, req.SourceURL)
	w.WriteHeader(http.StatusNoContent)
}

func (a *App) handleTorrentPluginToggle(w http.ResponseWriter, r *http.Request) {
	if !isAdmin(r) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	name := r.PathValue("name")
	var enabled bool
	var src string
	err := a.db.QueryRow(r.Context(),
		`UPDATE torrent_plugins SET enabled = NOT enabled, updated_at = now() WHERE name = $1 RETURNING enabled, source`,
		name).Scan(&enabled, &src)
	if errors.Is(err, pgx.ErrNoRows) {
		http.NotFound(w, r)
		return
	} else if err != nil {
		httpErr(w, err, 500)
		return
	}
	if enabled {
		err = a.torrents.writeEngine(name, src)
	} else {
		a.torrents.removeEngine(name)
	}
	if err != nil {
		httpErr(w, err, 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"enabled": enabled})
}

func (a *App) handleTorrentPluginDelete(w http.ResponseWriter, r *http.Request) {
	if !isAdmin(r) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	name := r.PathValue("name")
	ct, err := a.db.Exec(r.Context(), `DELETE FROM torrent_plugins WHERE name = $1`, name)
	if err != nil {
		httpErr(w, err, 500)
		return
	}
	if ct.RowsAffected() == 0 {
		http.NotFound(w, r)
		return
	}
	a.torrents.removeEngine(name)
	a.torrents.stats.Delete(name)
	log.Printf("torrents: plugin %s deleted", name)
	w.WriteHeader(http.StatusNoContent)
}

func (a *App) handleTorrentsPage(w http.ResponseWriter, r *http.Request) {
	if !isAdmin(r) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	render(w, "torrents", TorrentsPage{
		ActiveTab:     "torrents",
		IsAdmin:       true,
		Categories:    torrentCategories,
		QbtConfigured: a.torrents.qbt.configured(),
	})
}

type TorrentsPage struct {
	ActiveTab     string
	IsAdmin       bool
	Categories    []string
	QbtConfigured bool
}
