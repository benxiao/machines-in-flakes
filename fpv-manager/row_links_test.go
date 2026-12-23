package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Anything you open is a real link, so it works from the keyboard and in a new
// tab (DESIGN.md).
func TestRowsAreLinks(t *testing.T) {
	files, _ := filepath.Glob("templates_*.go")
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(src), "\n") {
			if strings.Contains(line, `onclick="window.location`) {
				t.Errorf("%s:%d: use <a class=\"row-link\">", f, i+1)
			}
		}
	}
}
