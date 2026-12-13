package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestUsagePageKey(t *testing.T) {
	cases := map[string]string{
		"/browse":                        "/browse",
		"/playlists/12":                  "/playlists/:id",
		"/users/3":                       "/users/:id",
		"/folder/play?file=x":            "/folder/play",
		"":                               "/",
		"/a/" + strings.Repeat("x", 200): "/a/" + strings.Repeat("x", 77),
	}
	for in, want := range cases {
		if got := usagePageKey(in); got != want {
			t.Errorf("%q: got %q want %q", in, got, want)
		}
	}
}

func TestCleanUsageControl(t *testing.T) {
	ok := map[string]string{
		"  Play\n  next ":        "Play next",
		"Delete 3 files":         "Delete # files",
		strings.Repeat("a", 100): strings.Repeat("a", 60),
		"Toggle light/dark theme": "Toggle light/dark theme",
	}
	for in, want := range ok {
		got, good := cleanUsageControl(in)
		if !good || got != want {
			t.Errorf("%q: got %q,%v want %q", in, got, good, want)
		}
	}
	// Link names keep their path, normalised like a page key.
	for in, want := range map[string]string{"link:/browse": "link:/browse", "link:/playlists/7": "link:/playlists/:id",
		"link:/folder/play": "link:/folder/play", "link:/": "link:/", "link:external": "link:external"} {
		if got, good := cleanUsageControl(in); !good || got != want {
			t.Errorf("%q: got %q,%v want %q", in, got, good, want)
		}
	}
	for _, bad := range []string{"", "   ", "/home/rxiao/x.mp4", "a\x1b[31m/b/c.mp4", "link:", "music/song.mp3", "a/b/c", "~/x", "Clip.mkv",
		"link:/torrent/5678/Some-Movie-2024-1080p/", "link:/Some-Movie-2024-1080p", "link:/browse/x.mkv"} {
		if _, good := cleanUsageControl(bad); good {
			t.Errorf("%q should be rejected", bad)
		}
	}
}

func TestParseUsageBatch(t *testing.T) {
	b, err := parseUsageBatch([]byte(`{"page":"/playlists/4","device":"phone","counts":{"Play":3,"x":-2,"big":5000,"/etc/p":1}}`))
	if err != nil {
		t.Fatal(err)
	}
	if b.Page != "/playlists/:id" || b.Device != "phone" {
		t.Errorf("page/device: %q %q", b.Page, b.Device)
	}
	want := map[string]int{"Play": 3, "x": 0, "big": 1000}
	if fmt.Sprint(b.Counts) != fmt.Sprint(want) {
		t.Errorf("counts: got %v want %v", b.Counts, want)
	}

	if _, err := parseUsageBatch([]byte(`{"device":"tablet","counts":{}}`)); err == nil {
		t.Error("bad device should fail")
	}
	if _, err := parseUsageBatch([]byte(`not json`)); err == nil {
		t.Error("bad json should fail")
	}

	// Names that clean to the same key are merged.
	b, _ = parseUsageBatch([]byte(`{"page":"/browse","device":"desktop","counts":{"Delete 1":2,"Delete 22":3}}`))
	if b.Counts["Delete #"] != 5 || len(b.Counts) != 1 {
		t.Errorf("merge: %v", b.Counts)
	}

	// At most 200 keys, the first 200 by name.
	var sb strings.Builder
	sb.WriteString(`{"page":"/browse","device":"desktop","counts":{`)
	for i := 0; i < 500; i++ {
		if i > 0 {
			sb.WriteString(",")
		}
		fmt.Fprintf(&sb, `"k%c%c":1`, 'a'+i/26%26, 'a'+i%26)
	}
	sb.WriteString(`}}`)
	b, err = parseUsageBatch([]byte(sb.String()))
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Counts) != 200 {
		t.Errorf("cap: got %d keys", len(b.Counts))
	}
	if _, ok := b.Counts["kaa"]; !ok {
		t.Error("cap should keep the first keys by name")
	}
}

func TestGroupUsageRows(t *testing.T) {
	rows := []UsageRow{
		{Page: "/browse", Control: "Play", D30: 5},
		{Page: "/browse", Control: "Rename", D30: 0},
		{Page: "/stats", Control: "hmShow()", D30: 9},
	}
	g := groupUsageRows(rows)
	if len(g) != 2 || g[0].Page != "/stats" || g[1].Page != "/browse" {
		t.Fatalf("groups: %+v", g)
	}
	if g[1].Total30 != 5 || len(g[1].Rows) != 2 || g[1].Rows[0].Control != "Play" || g[1].Rows[1].Control != "Rename" {
		t.Errorf("browse group: %+v", g[1])
	}
}

// Controls whose label changes with state, and the many identical row
// checkboxes, need a fixed data-track name, or /usage splits one control
// into several rows (or lumps them all into "input").
func TestUsageStableNames(t *testing.T) {
	for _, c := range []struct{ src, marker, want string }{
		{browseTmpl, `class="row-check"`, `data-track="row-select"`},
		{browseTmpl, `class="grid-chk row-check"`, `data-track="row-select"`},
		{plTransportHTML, `id="pl-repeat-btn"`, `data-track="repeat"`},
		{plTransportHTML, `id="pl-sleep-btn"`, `data-track="sleep-timer"`},
		{torrentsTmpl, `data-send=`, `data-track="torrent-send"`},
	} {
		lines := 0
		for _, line := range strings.Split(c.src, "\n") {
			if strings.Contains(line, c.marker) {
				lines++
				if !strings.Contains(line, c.want) {
					t.Errorf("%s without %s: %s", c.marker, c.want, strings.TrimSpace(line))
				}
			}
		}
		if lines == 0 {
			t.Errorf("marker %s not found", c.marker)
		}
	}
}
