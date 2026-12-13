package main

import (
	"fmt"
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

// Emoji and symbol glyphs were replaced by sprite icons; keep them out.
// Banned: pictographs (U+1F000-U+1FAFF), misc symbols and dingbats
// (U+2600-U+27BF), the same as numeric entities, and a few glyphs the old
// UI used as icons. × (close, and the speed suffix) stays allowed.
func TestTemplatesNoEmoji(t *testing.T) {
	bannedRange := func(r int) bool {
		return (r >= 0x1F000 && r <= 0x1FAFF) || (r >= 0x2600 && r <= 0x27BF) || (r >= 0x23E9 && r <= 0x23FA) || (r >= 0x2B00 && r <= 0x2BFF)
	}
	bannedEntity := map[int]bool{9654: true, 9664: true, 9646: true, 9776: true, 8859: true, 8679: true, 177: true,
		8734: true, 9835: true, 9790: true, 8249: true, 8250: true, 9662: true, 9733: true, 9734: true, 10227: true, 9656: true, 9432: true}
	ent := regexp.MustCompile(`&#(\d+);|&#[xX]([0-9a-fA-F]+);`)
	files, _ := filepath.Glob("templates_*.go")
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(b), "\n") {
			bad := ""
			for _, r := range line {
				if bannedRange(int(r)) || bannedEntity[int(r)] {
					bad += string(r)
				}
			}
			for _, m := range ent.FindAllStringSubmatch(line, -1) {
				var n int
				if m[1] != "" {
					fmt.Sscan(m[1], &n)
				} else {
					fmt.Sscanf(m[2], "%x", &n)
				}
				if bannedRange(n) || bannedEntity[n] {
					bad += m[0]
				}
			}
			if bad != "" && !(f == "templates_vr.go" && strings.Contains(line, "fillText-status")) {
				t.Errorf("%s:%d: %s", f, i+1, bad)
			}
		}
	}
}

// Buttons that hold an icon must save/restore innerHTML, not textContent,
// or the icon disappears after a busy state.
func TestIconButtonsRestoreMarkup(t *testing.T) {
	b, err := os.ReadFile("templates_browse.go")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "btn.textContent = origText") {
		t.Error("deleteAllCopies restores its label with textContent (drops the icon)")
	}
}
