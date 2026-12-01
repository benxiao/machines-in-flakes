package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeCadrun stands in for ~/cad/bin/cadrun: --describe prints a parameter list, anything else
// "builds" v2 of the part the way cadkit does (sidecar + STEP + STL) and prints the result line.
// It also records its arguments, so tests can check what the server passed.
const fakeCadrun = `#!/bin/sh
script="$1"; shift
echo "$@" > "$(dirname "$script")/../args.txt"
part=$(basename "$script" .py)
out="$(dirname "$script")/../stl"
case "$1" in
--describe) echo 'noise from the script'; echo '{"part":"'$part'","params":[{"name":"wall","type":"float","value":2.8}]}' ;;
--values)
  case "$2" in *fail*) echo "error: wall: bad" >&2; exit 2 ;; esac
  echo '{"status":"ok","params":{"wall":3.2}}' > "$out/${part}_v2.params.json"
  printf 'ISO-10303-21;' > "$out/${part}_v2.step"
  printf 'solid x\nendsolid x\n' > "$out/${part}_v2.stl"
  echo '{"version":2,"stl":"'$out/${part}_v2.stl'","step":"'$out/${part}_v2.step'"}' ;;
esac
`

func cadFixture(t *testing.T) (*App, string) {
	t.Helper()
	home := t.TempDir()
	proj := filepath.Join(home, "bracket-proj")
	for _, d := range []string{"stl", "cad"} {
		if err := os.MkdirAll(filepath.Join(proj, d), 0755); err != nil {
			t.Fatal(err)
		}
	}
	write := func(rel, body string) {
		if err := os.WriteFile(filepath.Join(proj, rel), []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("stl/bracket_v1.stl", asciiSTL)
	write("stl/bracket_v1.step", "ISO-10303-21;")
	write("stl/bracket_v1.params.json", `{"status":"ok","params":{"wall":2.8},"note":"first"}`)
	write("stl/building_v1.stl", asciiSTL)
	write("stl/building_v1.params.json", `{"status":"building"}`) // a build still running
	write("stl/mesh_v1.stl", asciiSTL)                            // no script: not parametric
	write("cad/bracket.py", "")
	write("cad/building.py", "")
	write("cad/_helpers.py", "")
	run := filepath.Join(home, "cadrun")
	if err := os.WriteFile(run, []byte(fakeCadrun), 0755); err != nil {
		t.Fatal(err)
	}
	return &App{home: home, cad: newCadState(run)}, proj
}

func partNamed(p Project, name string) *Part {
	for i := range p.Parts {
		if p.Parts[i].Name == name {
			return &p.Parts[i]
		}
	}
	return nil
}

func TestScanCadParts(t *testing.T) {
	a, _ := cadFixture(t)
	p, ok := a.findProject("bracket-proj")
	if !ok {
		t.Fatal("project not found")
	}
	br := partNamed(p, "bracket")
	if br.Source != "cad/bracket.py" {
		t.Errorf("bracket source = %q", br.Source)
	}
	f := br.Files[0]
	if f.Step != "stl/bracket_v1.step" {
		t.Errorf("step = %q", f.Step)
	}
	var b struct {
		Note   string             `json:"note"`
		Params map[string]float64 `json:"params"`
	}
	if err := json.Unmarshal(f.Build, &b); err != nil || b.Note != "first" || b.Params["wall"] != 2.8 {
		t.Errorf("build = %s (%v)", f.Build, err)
	}
	if got := partNamed(p, "building").Files[0].Build; got != nil {
		t.Errorf("a sidecar still being written must not be shown, got %s", got)
	}
	if partNamed(p, "mesh").Source != "" {
		t.Error("a part without a script must not be parametric")
	}
	if partNamed(p, "_helpers") != nil {
		t.Error("a helper module is not a part")
	}

	// without a runner, nothing is marked parametric (the page then hides the panel)
	a.cad.run = ""
	if s := partNamed(scanProjectCad(p.Dir, a.cad), "bracket").Source; s != "" {
		t.Errorf("source without a runner = %q", s)
	}
}

func TestHandleMeshServesStep(t *testing.T) {
	a, _ := cadFixture(t)
	mux := http.NewServeMux()
	a.registerRoutes(mux)
	for path, want := range map[string]int{
		"/mesh/bracket-proj/stl/bracket_v1.step":        200,
		"/mesh/bracket-proj/stl/bracket_v1.params.json": 404, // only listed files are servable
		"/mesh/bracket-proj/cad/bracket.py":             404,
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != want {
			t.Errorf("GET %s = %d, want %d", path, rec.Code, want)
		}
		if want == 200 && rec.Header().Get("Content-Type") != "model/step" {
			t.Errorf("GET %s content type %q", path, rec.Header().Get("Content-Type"))
		}
	}
}

func TestHandleParamsAndBuild(t *testing.T) {
	a, proj := cadFixture(t)
	mux := http.NewServeMux()
	a.registerRoutes(mux)
	do := func(method, target, body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(method, target, strings.NewReader(body)))
		return rec
	}

	rec := do("GET", "/api/params?project=bracket-proj&part=bracket", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"name":"wall"`) {
		t.Fatalf("params = %d %s", rec.Code, rec.Body)
	}
	if rec := do("GET", "/api/params?project=bracket-proj&part=mesh", ""); rec.Code != 404 {
		t.Errorf("params for a part without a script = %d", rec.Code)
	}

	rec = do("POST", "/api/build", `{"project":"bracket-proj","part":"bracket","values":{"wall":3.2},"note":"note 7"}`)
	if rec.Code != 200 {
		t.Fatalf("build = %d %s", rec.Code, rec.Body)
	}
	var res struct {
		Path    string `json:"path"`
		Version int    `json:"version"`
	}
	json.Unmarshal(rec.Body.Bytes(), &res)
	if res.Path != "stl/bracket_v2.stl" || res.Version != 2 {
		t.Errorf("build result = %+v", res)
	}
	args, _ := os.ReadFile(filepath.Join(proj, "args.txt"))
	if got := strings.TrimSpace(string(args)); got != `--values {"wall":3.2} --save --note note 7` {
		t.Errorf("runner args = %q", got)
	}

	rec = do("POST", "/api/build", `{"project":"bracket-proj","part":"bracket","values":{"wall":"fail"}}`)
	if rec.Code != 422 || !strings.Contains(rec.Body.String(), "wall: bad") {
		t.Errorf("failed build = %d %s; want 422 with the script's error", rec.Code, rec.Body)
	}
	for _, body := range []string{
		`{"project":"bracket-proj","part":"mesh","values":{}}`, // no script
		`{"project":"nope","part":"bracket","values":{}}`,
	} {
		if rec := do("POST", "/api/build", body); rec.Code != 404 {
			t.Errorf("build %s = %d, want 404", body, rec.Code)
		}
	}
	if rec := do("POST", "/api/build", `{"project":"bracket-proj","part":"bracket"}`); rec.Code != 400 {
		t.Errorf("build without values = %d, want 400", rec.Code)
	}

	a.cad.building["bracket-proj"] = true
	if rec := do("POST", "/api/build", `{"project":"bracket-proj","part":"bracket","values":{}}`); rec.Code != 409 {
		t.Errorf("second concurrent build = %d, want 409", rec.Code)
	}
}
