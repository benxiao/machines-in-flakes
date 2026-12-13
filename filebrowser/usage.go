package main

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5"
)

// ---- UI usage tracking ----
//
// The client script (usageJS) counts presses of every control and beacons
// batches here; counts are kept per day, page, control and device type in
// ui_usage. No user ids, timestamps or file names are stored.

const (
	usageMaxPage    = 80
	usageMaxControl = 60
	usageMaxKeys    = 200
	usageMaxCount   = 1000
	usageMaxBody    = 32 << 10
)

type usageBatch struct {
	Page   string         `json:"page"`
	Device string         `json:"device"`
	Counts map[string]int `json:"counts"`
}

// usagePageKey normalises a page path: query dropped, numeric segments
// become ":id" so /playlists/12 and /playlists/13 count as one page.
func usagePageKey(path string) string {
	if i := strings.IndexByte(path, '?'); i >= 0 {
		path = path[:i]
	}
	segs := strings.Split(path, "/")
	for i, s := range segs {
		if s != "" && strings.Trim(s, "0123456789") == "" {
			segs[i] = ":id"
		}
	}
	path = strings.Join(segs, "/")
	if path == "" {
		path = "/"
	}
	return truncRunes(path, usageMaxPage)
}

// cleanUsageControl sanitises a control name: control characters removed,
// whitespace collapsed, digit runs replaced by "#" (so "Delete 3 files" and
// "Delete 4 files" are one control). Names that look like a file path or
// file name are rejected (see looksLikePath).
func cleanUsageControl(s string) (string, bool) {
	// Links are named "link:<path>" by the client (path only, no query) or
	// "link:external" for other sites. Only paths under this app's own
	// routes are kept: an external or unknown path can carry a release or
	// file name (e.g. a tracker's /torrent/123/Some-Movie-2024/).
	if rest, ok := strings.CutPrefix(s, "link:"); ok {
		if rest == "external" {
			return s, true
		}
		if !strings.HasPrefix(rest, "/") || strings.IndexFunc(rest, unicode.IsControl) >= 0 {
			return "", false
		}
		key := usagePageKey(rest)
		segs := strings.Split(strings.Trim(key, "/"), "/")
		if key != "/" && (!usageLinkRoutes[segs[0]] || len(segs) > 3 || fileExtRe.MatchString(key)) {
			return "", false
		}
		return truncRunes("link:"+key, usageMaxControl), true
	}
	if looksLikePath(s) {
		return "", false
	}
	var b strings.Builder
	inDigits := false
	for _, r := range s {
		switch {
		case unicode.IsControl(r):
			r = ' '
		case unicode.IsDigit(r):
			if !inDigits {
				b.WriteRune('#')
			}
			inDigits = true
			continue
		}
		inDigits = false
		b.WriteRune(r)
	}
	out := strings.Join(strings.Fields(b.String()), " ")
	out = truncRunes(out, usageMaxControl)
	return out, out != ""
}

// usageLinkRoutes are the first path segments of this app's GET routes
// (see routes.go); links elsewhere are not recorded by path.
var usageLinkRoutes = map[string]bool{
	"browse": true, "recent": true, "file": true, "stats": true, "folder": true,
	"favorites": true, "playlists": true, "users": true, "trash": true,
	"duplicates": true, "torrents": true, "settings": true, "usage": true,
	"search": true, "play": true, "video": true, "thumbnail": true, "hls": true,
	"transcode": true, "api": true, "login": true,
}

var fileExtRe = regexp.MustCompile(`\.[A-Za-z0-9]{2,5}$`)

// looksLikePath reports whether a control name could be a file path or a
// file name rather than a label like "Toggle light/dark theme".
func looksLikePath(s string) bool {
	s = strings.TrimSpace(s)
	return strings.HasPrefix(s, "/") || strings.HasPrefix(s, "~") ||
		strings.Count(s, "/") >= 2 || fileExtRe.MatchString(s)
}

func truncRunes(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s
}

// parseUsageBatch decodes and sanitises one beacon body.
func parseUsageBatch(body []byte) (usageBatch, error) {
	var in usageBatch
	if err := json.Unmarshal(body, &in); err != nil {
		return usageBatch{}, err
	}
	if in.Device != "phone" && in.Device != "desktop" {
		return usageBatch{}, errors.New("bad device")
	}
	names := make([]string, 0, len(in.Counts))
	for k := range in.Counts {
		names = append(names, k)
	}
	sort.Strings(names)
	out := usageBatch{Page: usagePageKey(in.Page), Device: in.Device, Counts: map[string]int{}}
	for _, k := range names {
		name, ok := cleanUsageControl(k)
		if !ok {
			continue
		}
		if _, seen := out.Counts[name]; !seen && len(out.Counts) >= usageMaxKeys {
			continue
		}
		n := min(max(in.Counts[k], 0), usageMaxCount)
		out.Counts[name] = min(out.Counts[name]+n, usageMaxCount)
	}
	return out, nil
}

func (a *App) handleUsagePost(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(io.LimitReader(r.Body, usageMaxBody))
	b, err := parseUsageBatch(body)
	if err != nil {
		http.Error(w, "bad usage batch", http.StatusBadRequest)
		return
	}
	if len(b.Counts) > 0 {
		batch := &pgx.Batch{}
		for name, n := range b.Counts {
			batch.Queue(`
				INSERT INTO ui_usage (day, page, control, device, count)
				VALUES (CURRENT_DATE, $1, $2, $3, $4)
				ON CONFLICT (day, page, control, device)
				DO UPDATE SET count = ui_usage.count + EXCLUDED.count`,
				b.Page, name, b.Device, n)
		}
		if err := a.db.SendBatch(r.Context(), batch).Close(); err != nil {
			log.Printf("usage: %v", err)
			http.Error(w, "db error", http.StatusInternalServerError)
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

// groupUsageRows groups rows by page (rows keep their order within a page),
// busiest page first by 30-day total.
func groupUsageRows(rows []UsageRow) []UsageGroup {
	var groups []UsageGroup
	idx := map[string]int{}
	for _, r := range rows {
		i, ok := idx[r.Page]
		if !ok {
			i = len(groups)
			idx[r.Page] = i
			groups = append(groups, UsageGroup{Page: r.Page})
		}
		groups[i].Rows = append(groups[i].Rows, r)
		groups[i].Total30 += r.D30
	}
	sort.SliceStable(groups, func(a, b int) bool { return groups[a].Total30 > groups[b].Total30 })
	return groups
}

func (a *App) handleUsagePage(w http.ResponseWriter, r *http.Request) {
	if !isAdmin(r) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	rows, err := a.db.Query(r.Context(), `
		SELECT page, control,
			COALESCE(SUM(count) FILTER (WHERE day > CURRENT_DATE - 7), 0),
			COALESCE(SUM(count) FILTER (WHERE day > CURRENT_DATE - 30), 0),
			COALESCE(SUM(count) FILTER (WHERE day > CURRENT_DATE - 90), 0),
			COALESCE(SUM(count) FILTER (WHERE device = 'phone' AND day > CURRENT_DATE - 30), 0),
			COALESCE(SUM(count) FILTER (WHERE device = 'desktop' AND day > CURRENT_DATE - 30), 0),
			COALESCE(to_char(MAX(day) FILTER (WHERE count > 0), 'YYYY-MM-DD'), '')
		FROM ui_usage
		GROUP BY page, control
		ORDER BY page, 4 DESC, 5 DESC, control`)
	if err != nil {
		httpErr(w, err, 500)
		return
	}
	defer rows.Close()
	var list []UsageRow
	for rows.Next() {
		var u UsageRow
		if err := rows.Scan(&u.Page, &u.Control, &u.D7, &u.D30, &u.D90, &u.Phone30, &u.Desktop30, &u.LastUsed); err != nil {
			httpErr(w, err, 500)
			return
		}
		list = append(list, u)
	}
	if err := rows.Err(); err != nil {
		httpErr(w, err, 500)
		return
	}
	render(w, "usage", UsagePage{ActiveTab: "usage", IsAdmin: true, Groups: groupUsageRows(list)})
}
