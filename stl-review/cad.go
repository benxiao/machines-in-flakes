package main

// Parametric parts: a part with a build123d script at <project>/cad/<part>.py (see ~/cad, the
// cadkit library) gets a parameter panel. The page asks the script for its parameters
// (--describe) and builds a new version with edited values, which cadkit writes next to the STL as
// <part>_v<N>.step and <part>_v<N>.params.json.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	cadDir          = "cad"
	sidecarSuffix   = ".params.json"
	describeTimeout = 90 * time.Second
	buildTimeout    = 10 * time.Minute
	maxValuesBytes  = 64 << 10
)

// cadState holds what the parameter feature needs beyond App's fields.
type cadState struct {
	run string // path to ~/cad/bin/cadrun; empty disables the feature

	mu       sync.Mutex
	building map[string]bool          // project → a build is running
	describe map[string]describeEntry // script path → cached --describe output
	sidecars map[string]sidecarEntry  // sidecar path → cached contents
}

type describeEntry struct {
	key string // script + overrides mtimes; any change re-runs --describe
	out json.RawMessage
}

type sidecarEntry struct {
	mtime time.Time
	size  int64
	raw   json.RawMessage
}

func newCadState(run string) *cadState {
	return &cadState{run: run, building: map[string]bool{}, describe: map[string]describeEntry{}, sidecars: map[string]sidecarEntry{}}
}

// readSidecar returns a finished build's sidecar, cached by mtime and size: the scanner runs on
// every 3 s poll of every open page.
func (c *cadState) readSidecar(path string) json.RawMessage {
	st, err := os.Stat(path)
	if err != nil {
		return nil
	}
	c.mu.Lock()
	e, ok := c.sidecars[path]
	c.mu.Unlock()
	if ok && e.mtime.Equal(st.ModTime()) && e.size == st.Size() {
		return e.raw
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var probe struct {
		Status string `json:"status"`
	}
	if json.Unmarshal(b, &probe) != nil || probe.Status != "ok" {
		return nil // still building, or not ours
	}
	raw := json.RawMessage(b)
	c.mu.Lock()
	c.sidecars[path] = sidecarEntry{st.ModTime(), st.Size(), raw}
	c.mu.Unlock()
	return raw
}

// cadScript is the script that builds part, if the project has one.
func cadScript(p Project, part string) (string, bool) {
	for _, pt := range p.Parts {
		if pt.Name == part && pt.Source != "" {
			return filepath.Join(p.Dir, pt.Source), true
		}
	}
	return "", false
}

func (a *App) runCad(ctx context.Context, dir string, args ...string) (stdout []byte, err error) {
	cmd := exec.CommandContext(ctx, a.cad.run, args...)
	cmd.Dir = dir
	// SIGINT first: Python turns it into KeyboardInterrupt, and cadkit then removes the
	// half-written version instead of leaving it behind
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGINT) }
	cmd.WaitDelay = 15 * time.Second
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(errb.String())
		if len(msg) > 4000 {
			msg = "…" + msg[len(msg)-4000:]
		}
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, fmt.Errorf("timed out\n%s", msg)
		}
		if msg == "" {
			msg = err.Error()
		}
		return nil, errors.New(msg)
	}
	return out.Bytes(), nil
}

// lastLine is cadkit's JSON result: scripts may print their own output before it.
func lastLine(b []byte) []byte {
	lines := bytes.Split(bytes.TrimSpace(b), []byte("\n"))
	return lines[len(lines)-1]
}

func mtimeKey(paths ...string) string {
	var sb strings.Builder
	for _, p := range paths {
		if st, err := os.Stat(p); err == nil {
			fmt.Fprintf(&sb, "%d:%d;", st.ModTime().UnixNano(), st.Size())
		} else {
			sb.WriteString("-;")
		}
	}
	return sb.String()
}

// GET /api/params?project=&part= → the script's --describe output.
func (a *App) handleParams(w http.ResponseWriter, r *http.Request) {
	if a.cad == nil || a.cad.run == "" {
		httpError(w, 404, errors.New("parametric builds are not configured (STLR_CAD_RUN)"))
		return
	}
	p, ok := a.findProject(r.URL.Query().Get("project"))
	if !ok {
		httpError(w, 404, errors.New("no such project"))
		return
	}
	script, ok := cadScript(p, r.URL.Query().Get("part"))
	if !ok {
		httpError(w, 404, errors.New("this part has no cad/ script"))
		return
	}
	// helper modules in cad/ can define parameters too, so any change in the directory counts
	watch := []string{strings.TrimSuffix(script, ".py") + sidecarSuffix, filepath.Dir(script)}
	if entries, err := os.ReadDir(filepath.Dir(script)); err == nil {
		for _, e := range entries {
			if strings.HasSuffix(e.Name(), ".py") {
				watch = append(watch, filepath.Join(filepath.Dir(script), e.Name()))
			}
		}
	}
	key := mtimeKey(watch...)
	a.cad.mu.Lock()
	e, hit := a.cad.describe[script]
	a.cad.mu.Unlock()
	if !hit || e.key != key {
		ctx, cancel := context.WithTimeout(context.Background(), describeTimeout)
		defer cancel()
		out, err := a.runCad(ctx, p.Dir, script, "--describe")
		if err != nil {
			httpError(w, 422, fmt.Errorf("%s --describe failed:\n%w", filepath.Base(script), err))
			return
		}
		line := lastLine(out)
		if !json.Valid(line) {
			httpError(w, 502, fmt.Errorf("%s --describe printed no JSON", filepath.Base(script)))
			return
		}
		e = describeEntry{key, json.RawMessage(line)}
		a.cad.mu.Lock()
		a.cad.describe[script] = e
		a.cad.mu.Unlock()
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(e.out)
}

type buildReq struct {
	Project string         `json:"project"`
	Part    string         `json:"part"`
	Values  map[string]any `json:"values"`
	Note    string         `json:"note"`
}

// POST /api/build → runs the script with the given values (stored as the part's new current
// values) and returns the new version's paths. One build per project at a time.
func (a *App) handleBuild(w http.ResponseWriter, r *http.Request) {
	if a.cad == nil || a.cad.run == "" {
		httpError(w, 404, errors.New("parametric builds are not configured (STLR_CAD_RUN)"))
		return
	}
	var req buildReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxValuesBytes)).Decode(&req); err != nil {
		httpError(w, 400, err)
		return
	}
	p, ok := a.findProject(req.Project)
	if !ok {
		httpError(w, 404, errors.New("no such project"))
		return
	}
	script, ok := cadScript(p, req.Part)
	if !ok {
		httpError(w, 404, errors.New("this part has no cad/ script"))
		return
	}
	values, err := json.Marshal(req.Values)
	if err != nil || req.Values == nil {
		httpError(w, 400, errors.New("values must be an object"))
		return
	}

	a.cad.mu.Lock()
	if a.cad.building[p.Name] {
		a.cad.mu.Unlock()
		httpError(w, 409, errors.New("a build for this project is already running"))
		return
	}
	a.cad.building[p.Name] = true
	a.cad.mu.Unlock()
	defer func() {
		a.cad.mu.Lock()
		delete(a.cad.building, p.Name)
		a.cad.mu.Unlock()
	}()

	// Not the request's context: closing the tab mid-build should still publish the version.
	ctx, cancel := context.WithTimeout(context.Background(), buildTimeout)
	defer cancel()
	args := []string{script, "--values", string(values), "--save"}
	if note := strings.TrimSpace(req.Note); note != "" {
		args = append(args, "--note", note)
	}
	out, err := a.runCad(ctx, p.Dir, args...)
	if err != nil {
		httpError(w, 422, err)
		return
	}
	var res struct {
		Version int    `json:"version"`
		STL     string `json:"stl"`
		Step    string `json:"step"`
	}
	line := lastLine(out)
	if err := json.Unmarshal(line, &res); err != nil || res.STL == "" {
		httpError(w, 502, fmt.Errorf("the build printed no result: %s", line))
		return
	}
	rel, err := filepath.Rel(p.Dir, res.STL)
	if err != nil || strings.HasPrefix(rel, "..") {
		httpError(w, 502, fmt.Errorf("the build wrote outside the project: %s", res.STL))
		return
	}
	writeJSON(w, map[string]any{"project": p.Name, "path": rel, "version": res.Version, "result": json.RawMessage(line)})
}
