package main

import (
	"slices"
	"testing"
)

func TestUsagePatternAndTrackable(t *testing.T) {
	cases := []struct {
		reqMethod, pattern, wantMethod, wantPath string
		track                                    bool
	}{
		{"GET", "/drones/{id}", "GET", "/drones/{id}", true},
		{"POST", "/log/new", "POST", "/log/new", true}, // any-method pattern takes the request method
		{"POST", "POST /packs/{id}", "POST", "/packs/{id}", true},
		{"GET", "GET /photos/{id}", "GET", "/photos/{id}", false},
		{"GET", "GET /videos/{id}/mobile/{name}", "GET", "/videos/{id}/mobile/{name}", false},
		{"GET", "GET /static/fonts/{name}", "GET", "/static/fonts/{name}", false},
		{"GET", "/", "GET", "/", false},
		{"POST", "POST /api/v1/telemetry/flights", "POST", "/api/v1/telemetry/flights", false},
		{"GET", "", "GET", "", false}, // 404
		{"HEAD", "/drones", "HEAD", "/drones", false},
	}
	for _, c := range cases {
		m, p := usagePattern(c.reqMethod, c.pattern)
		if m != c.wantMethod || p != c.wantPath || trackable(m, p) != c.track {
			t.Errorf("%s %q → %s %s track=%v", c.reqMethod, c.pattern, m, p, trackable(m, p))
		}
	}
}

func TestDeviceClass(t *testing.T) {
	if deviceClass("Mozilla/5.0 (Linux; Android 15; Pixel 9) ... Mobile Safari/537.36") != "mobile" ||
		deviceClass("Mozilla/5.0 (X11; Linux x86_64) Chrome/140") != "desktop" {
		t.Error("device classification")
	}
}

func TestUnvisitedPages(t *testing.T) {
	reg := []string{"/drones", "/drones/{id}", "POST /drones/{id}/save", "GET /photos/{id}", "/stats"}
	got := unvisitedPages(reg, map[string]bool{"GET /drones": true})
	if !slices.Equal(got, []string{"/drones/{id}", "/stats"}) {
		t.Errorf("got %v", got)
	}
}
