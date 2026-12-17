package main

import "testing"

func TestBuildTracks(t *testing.T) {
	files := []FileRow{
		{Filename: "10 - Ten.flac", FileType: "audio"},
		{Filename: "02 - Two.flac", FileType: "audio"},
		{Filename: "cover.jpg", FileType: "photo"},
		{Filename: "24 Preludes.mp3", FileType: "audio"},
		{Filename: "notes.txt", FileType: "text"},
	}
	tracks, ok := buildTracks(files)
	if !ok {
		t.Fatal("3 audio files and 1 photo should be a music folder")
	}
	want := []string{"Two", "Ten", "24 Preludes"}
	if len(tracks) != len(want) {
		t.Fatalf("got %d tracks, want %d", len(tracks), len(want))
	}
	for i, w := range want {
		if tracks[i].Title != w || tracks[i].N != i+1 {
			t.Errorf("track %d = %d %q, want %d %q", i, tracks[i].N, tracks[i].Title, i+1, w)
		}
	}
	if _, ok := buildTracks([]FileRow{{FileType: "audio"}, {FileType: "video"}, {FileType: "photo"}}); ok {
		t.Error("1 audio of 3 media files is not a music folder")
	}
	if _, ok := buildTracks([]FileRow{{FileType: "text"}}); ok {
		t.Error("no audio is not a music folder")
	}
}

func TestNaturalLess(t *testing.T) {
	for _, c := range [][2]string{{"2 x", "10 x"}, {"Op. 9 No. 2", "Op. 27 No. 1"}, {"a", "B"}, {"track", "track 1"}} {
		if !naturalLess(c[0], c[1]) || naturalLess(c[1], c[0]) {
			t.Errorf("want %q before %q", c[0], c[1])
		}
	}
}

func TestIsFolderIndex(t *testing.T) {
	plain := []SubdirRow{{Name: "a"}, {Name: "b"}, {Name: "c", AlbumArt: "/x.jpg"}}
	if !isFolderIndex(plain, []FileRow{{FileType: "text"}}) {
		t.Error("folders without covers and no media should be a folder list")
	}
	if isFolderIndex(plain, []FileRow{{FileType: "video"}}) {
		t.Error("a folder with a video is not a folder list")
	}
	if isFolderIndex([]SubdirRow{{AlbumArt: "/a.jpg"}, {AlbumArt: "/b.jpg"}}, nil) {
		t.Error("folders with covers keep the grid")
	}
	if isFolderIndex(nil, nil) {
		t.Error("an empty folder is not a folder list")
	}
}

func TestStem(t *testing.T) {
	for in, want := range map[string]string{
		"Nocturne in A-flat major, Op. 32 No. 2.flac": "Nocturne in A-flat major, Op. 32 No. 2",
		"Op. 32 No. 2":  "Op. 32 No. 2",
		"track.mp3":     "track",
		".hidden":       ".hidden",
		"archive.7z":    "archive",
		"v1.2 final":    "v1.2 final",
		"song.longext1": "song.longext1",
	} {
		if got := stem(in); got != want {
			t.Errorf("stem(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestResumeProgress(t *testing.T) {
	if p := progressPct(300, 600); p != 50 {
		t.Errorf("progressPct(300, 600) = %d, want 50", p)
	}
	if p := progressPct(5, 0); p != 0 {
		t.Errorf("unknown length: got %d, want 0", p)
	}
	if p := progressPct(599.9, 600); p != 99 {
		t.Errorf("near the end: got %d, want 99", p)
	}
	for _, c := range []struct {
		pos, dur float64
		want     string
	}{{300, 1080, "13 min left"}, {720, 0, "12 min in"}, {10, 0, "1 min in"}, {0, 4500, "1 h 15 min left"}, {100, 3700, "1 h left"}} {
		if got := resumeLabel(c.pos, c.dur); got != c.want {
			t.Errorf("resumeLabel(%v, %v) = %q, want %q", c.pos, c.dur, got, c.want)
		}
	}
}

func TestIsVideoFolder(t *testing.T) {
	if !isVideoFolder([]FileRow{{FileType: "video"}, {FileType: "video"}, {FileType: "photo"}, {FileType: "text"}}) {
		t.Error("2 videos of 3 media files is a video folder")
	}
	if isVideoFolder([]FileRow{{FileType: "video"}, {FileType: "photo"}}) {
		t.Error("half video is not a video folder")
	}
}
