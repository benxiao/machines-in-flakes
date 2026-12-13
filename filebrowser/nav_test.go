package main

import (
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func renderStatsPage(t *testing.T, admin bool) string {
	t.Helper()
	initTemplates()
	rec := httptest.NewRecorder()
	render(rec, "stats", StatsPage{ActiveTab: "stats", IsAdmin: admin})
	return rec.Body.String()
}

// The top bar shows five main tabs; everything else lives in the More menu,
// with admin pages only for admins. Phones get the same five tabs in a
// bottom tab bar.
func TestNavMenuForRole(t *testing.T) {
	admin := renderStatsPage(t, true)
	user := renderStatsPage(t, false)

	menu := func(body string) string {
		i := strings.Index(body, `id="more-menu"`)
		if i < 0 {
			t.Fatal("no more-menu")
		}
		j := strings.Index(body[i:], "</div>")
		return body[i : i+j]
	}
	adminOnly := []string{`href="/users"`, `href="/trash"`, `href="/duplicates"`, `href="/torrents"`, `href="/usage"`}
	for _, h := range append(adminOnly, `href="/settings"`, `action="/logout"`) {
		if !strings.Contains(menu(admin), h) {
			t.Errorf("admin More menu lacks %s", h)
		}
	}
	for _, h := range adminOnly {
		if strings.Contains(user, h) {
			t.Errorf("non-admin page contains %s", h)
		}
	}
	for _, h := range []string{`href="/settings"`, `action="/logout"`} {
		if !strings.Contains(menu(user), h) {
			t.Errorf("non-admin More menu lacks %s", h)
		}
	}

	tb := regexp.MustCompile(`(?s)id="tabbar".*?</nav>`).FindString(admin)
	if n := strings.Count(tb, "<a href="); n != 5 {
		t.Errorf("tabbar has %d links, want 5", n)
	}
	if strings.Contains(admin, `id="play-stats"`) {
		t.Error("header play stats should be gone")
	}
}
