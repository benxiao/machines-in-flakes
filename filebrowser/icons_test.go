package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestIconSpriteHasAllNames(t *testing.T) {
	for _, n := range iconNames {
		if !strings.Contains(iconSprite, `<symbol id="i-`+n+`"`) {
			t.Errorf("icon %q missing from sprite", n)
		}
	}
	if got := string(iconHTML("play")); got != `<svg class="i" aria-hidden="true"><use href="#i-play"/></svg>` {
		t.Errorf("iconHTML: %s", got)
	}
}

// Every icon a template or script asks for must exist in the sprite.
func TestIconUsesExist(t *testing.T) {
	known := map[string]bool{}
	for _, n := range iconNames {
		known[n] = true
	}
	files, _ := filepath.Glob("templates_*.go")
	use := regexp.MustCompile(`\{\{icon "([a-z0-9-]+)"\}\}|\bic\('([a-z0-9-]+)'\)`)
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range use.FindAllStringSubmatch(string(b), -1) {
			n := m[1] + m[2]
			if !known[n] {
				t.Errorf("%s uses unknown icon %q", f, n)
			}
		}
	}
}
