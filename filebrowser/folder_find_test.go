package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func renderBrowseFixture(t *testing.T, dirs, names []string) string {
	t.Helper()
	initTemplates()
	var subdirs []SubdirRow
	for _, d := range dirs {
		subdirs = append(subdirs, SubdirRow{AbsPath: "/m/" + d, Name: d})
	}
	var files []FileRow
	for _, n := range names {
		ext := filepath.Ext(n)
		files = append(files, FileRow{AbsPath: "/m/" + n, Filename: n, Extension: ext, FileType: classifyExt(ext)})
	}
	tracks, audio := buildTracks(files)
	rec := httptest.NewRecorder()
	render(rec, "browse", BrowsePage{
		ActiveTab: "browse", IsAdmin: true, Dir: "/m", DirName: "m",
		Breadcrumbs: []Breadcrumb{{Name: "m", Path: "/m", Current: true}},
		Subdirs:     subdirs, Files: files, Entries: mergeEntries(subdirs, files, "name"),
		Tracks: tracks, AudioFolder: audio, FolderIndex: isFolderIndex(subdirs, files),
		PlaylistsJSON: "[]", SortBy: "name",
	})
	return rec.Body.String()
}

// The find box shows whenever there is something to search. With
// FB_RENDER_OUT set, the pages are also written there for
// verify/folder-find.mjs, which tests the behaviour in a browser.
func TestBrowseFolderFind(t *testing.T) {
	const box = `<input id="folder-find"`
	mixed := renderBrowseFixture(t,
		[]string{"Set 102", "Other"},
		[]string{"ABC-102.mp4", "ABC-103.mp4", "abc-102 part.stl", "102.txt", "Caf\u0065\u0301.jpg", "zip102.zip"})
	audio := renderBrowseFixture(t, []string{"Disc 2"},
		[]string{"01 - Money.mp3", "02 - Time.mp3", "03 - Us and Them.mp3", "04 - Brain Damage.mp3"})
	for name, body := range map[string]string{"mixed": mixed, "audio": audio} {
		if !strings.Contains(body, box) {
			t.Errorf("%s: no find box", name)
		}
		if out := os.Getenv("FB_RENDER_OUT"); out != "" {
			if err := os.WriteFile(filepath.Join(out, name+".html"), []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	if !strings.Contains(audio, `id="view-tracks"`) {
		t.Error("audio fixture has no track view")
	}
	if strings.Contains(renderBrowseFixture(t, nil, nil), box) {
		t.Error("empty folder shows the find box")
	}
}
