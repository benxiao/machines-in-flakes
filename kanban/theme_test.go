package main

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func luminance(t *testing.T, hex string) float64 {
	t.Helper()
	var r, g, b int
	if _, err := fmt.Sscanf(hex, "#%02x%02x%02x", &r, &g, &b); err != nil {
		t.Fatalf("bad colour %q: %v", hex, err)
	}
	lin := func(v int) float64 {
		c := float64(v) / 255
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(r) + 0.7152*lin(g) + 0.0722*lin(b)
}

func contrast(t *testing.T, a, b string) float64 {
	la, lb := luminance(t, a), luminance(t, b)
	return (math.Max(la, lb) + 0.05) / (math.Min(la, lb) + 0.05)
}

func TestPaletteContrast(t *testing.T) {
	const min = 4.5 // WCAG AA for body text
	for _, dark := range []bool{false, true} {
		check := func(fg, bg string) {
			if c := contrast(t, paletteHex(fg, dark), paletteHex(bg, dark)); c < min {
				t.Errorf("dark=%v: %s on %s is %.2f:1, want %.1f:1", dark, fg, bg, c, min)
			}
		}
		for _, bg := range []string{"bg", "surface", "surface-2"} {
			for _, fg := range []string{"ink", "body", "muted", "accent", "ok", "warn", "bad", "info"} {
				check(fg, bg)
			}
		}
		check("on-primary", "primary")
		check("on-primary", "primary-hover")
	}
}

// Colours outside the palette would look wrong in one of the two themes.
func TestTemplatesUseOnlyPaletteColours(t *testing.T) {
	files, err := filepath.Glob("templates*.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("no templates found: %v", err)
	}
	colour := regexp.MustCompile(`(?:^|[^&\w])(#[0-9a-fA-F]{3,8})\b|(rgba?\([^)]*\))`)
	known := map[string]bool{}
	for _, c := range palette {
		known[c.Name] = true
	}
	use := regexp.MustCompile(`var\(--([a-z0-9-]+)`)
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(src), "\n") {
			for _, m := range use.FindAllStringSubmatch(line, -1) {
				if !known[m[1]] && m[1] != "serif" && m[1] != "sans" && m[1] != "cols" {
					t.Errorf("%s:%d: unknown role --%s", f, i+1, m[1])
				}
			}
			for _, m := range colour.FindAllStringSubmatch(line, -1) {
				t.Errorf("%s:%d: hardcoded colour %s%s, use a palette role", f, i+1, m[1], m[2])
			}
		}
	}
}

func TestFontsServed(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /static/fonts/{name}", handleFont)
	for path, want := range map[string]int{"inter.woff2": 200, "eb-garamond.woff2": 200, "nope.woff2": 404} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("GET", "/static/fonts/"+path, nil))
		if rec.Code != want {
			t.Errorf("%s: got %d, want %d", path, rec.Code, want)
		}
	}
}

// Every page renders without a template error.
func TestPagesRender(t *testing.T) {
	a := newTestApp(t)
	w := newWorld(t, a)
	initTemplates()
	mux := http.NewServeMux()
	a.registerRoutes(mux)
	c, err := a.createCard(context.Background(), NewCard{ColumnID: w.backlog, LaneID: ip(w.laneA), Title: "a card",
		Kind: "bug", AssigneeID: ip(w.claude)})
	if err != nil {
		t.Fatal(err)
	}
	a.createCard(context.Background(), NewCard{ColumnID: w.doing, Title: "loose"})
	label := mustInt(t, a, `INSERT INTO labels(name,color) VALUES ('Drone','#58a6ff') RETURNING id`)
	a.updateCardField(context.Background(), c, "label_id", fmt.Sprint(label))
	for _, path := range []string{"/", fmt.Sprintf("/boards/%d", w.board), fmt.Sprintf("/cards/%d", c),
		fmt.Sprintf("/boards/%d/cards/new", w.board), fmt.Sprintf("/cards/%d/edit", c), "/labels", "/users"} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		body := rec.Body.String()
		if rec.Code != 200 || strings.Contains(body, "ZgotmplZ") {
			t.Errorf("%s: code %d, ZgotmplZ=%v", path, rec.Code, strings.Contains(body, "ZgotmplZ"))
		}
		if path == fmt.Sprintf("/boards/%d", w.board) {
			for _, want := range []string{"No lane", "a card", "loose", `data-lane-id="` + fmt.Sprint(w.laneA) + `"`, "kind-bug"} {
				if !strings.Contains(body, want) {
					t.Errorf("board page lacks %q", want)
				}
			}
		}
	}
}
