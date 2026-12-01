package main

import "testing"

func TestFolderKeyFor(t *testing.T) {
	roots := []string{"/media/Music", "/media/Music/Classical"}

	// The more specific (longest) matching root wins, so a file under the
	// nested Classical root groups by composer, not by "Classical" itself.
	if got := folderKeyFor("/media/Music/Classical/Mozart/k550.mp3", roots); got != "Mozart" {
		t.Errorf("folderKeyFor = %q, want %q", got, "Mozart")
	}

	// Directly under the (non-nested) root uses the root's own name.
	if got := folderKeyFor("/media/Music/loose-track.mp3", roots); got != "Music" {
		t.Errorf("folderKeyFor = %q, want %q", got, "Music")
	}

	if got := folderKeyFor("/other/place/file.mp3", roots); got != "" {
		t.Errorf("folderKeyFor for unmatched path = %q, want empty", got)
	}
}

func TestParseAudioResumeMinSec(t *testing.T) {
	cases := map[string]float64{"": defaultAudioResumeMinSec, "600": 600, "0": 0, "-5": defaultAudioResumeMinSec, "abc": defaultAudioResumeMinSec}
	for in, want := range cases {
		if got := parseAudioResumeMinSec(in); got != want {
			t.Errorf("parseAudioResumeMinSec(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestSkipAudioResume(t *testing.T) {
	cases := []struct {
		path     string
		dur, min float64
		want     bool
	}{
		{"/m/song.mp3", 240, 900, true},   // short song: no resume
		{"/m/book.m4a", 3600, 900, false}, // audiobook: resume
		{"/m/song.mp3", 0, 900, false},    // duration unknown: keep
		{"/m/song.mp3", 240, 0, false},    // threshold disabled
		{"/m/clip.mp4", 240, 900, false},  // video unaffected
		{"/m/edge.flac", 900, 900, false}, // exactly at threshold resumes
	}
	for _, c := range cases {
		if got := skipAudioResume(c.path, c.dur, c.min); got != c.want {
			t.Errorf("skipAudioResume(%q, %v, %v) = %v, want %v", c.path, c.dur, c.min, got, c.want)
		}
	}
}

func TestFmtMinutes(t *testing.T) {
	for sec, want := range map[float64]string{900: "15", 90: "1.5", 0: "0"} {
		if got := fmtMinutes(sec); got != want {
			t.Errorf("fmtMinutes(%v) = %q, want %q", sec, got, want)
		}
	}
}

func TestNormTrackSpeed(t *testing.T) {
	cases := []struct {
		in      float64
		wantNil bool
		wantOK  bool
	}{
		{1.2, false, true},
		{0.8, false, true},
		{1, true, true},     // normal speed: forget it
		{1.003, true, true}, // float noise around 1x: forget it
		{0, true, false},    // missing/zero: rejected
		{10, true, false},   // out of range
	}
	for _, c := range cases {
		got, ok := normTrackSpeed(c.in)
		if ok != c.wantOK || (got == nil) != c.wantNil {
			t.Errorf("normTrackSpeed(%v) = %v, %v; want nil=%v ok=%v", c.in, got, ok, c.wantNil, c.wantOK)
		}
		if got != nil && *got != c.in {
			t.Errorf("normTrackSpeed(%v) stored %v", c.in, *got)
		}
	}
}
