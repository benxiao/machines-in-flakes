package main

import (
	"context"
	"log"
	"net/http"
	"sort"
	"strings"
	"time"
)

// ---- Usage tracking ----
//
// Every successful request is counted per day, route pattern, method and
// device class in page_usage, so future design can be based on what actually
// gets used. Media/asset requests (photos, video streams) are not counted.

// routeMux records the patterns registered on it, so the Stats page can list
// pages that are never visited.
type routeMux struct {
	*http.ServeMux
	patterns []string
}

func (m *routeMux) HandleFunc(pattern string, h func(http.ResponseWriter, *http.Request)) {
	m.patterns = append(m.patterns, pattern)
	m.ServeMux.HandleFunc(pattern, h)
}

// usagePattern normalises a mux pattern into (method, path): "/x" (any
// method) is recorded under the request's method.
func usagePattern(reqMethod, pattern string) (string, string) {
	if m, p, ok := strings.Cut(pattern, " "); ok {
		return m, p
	}
	return reqMethod, pattern
}

// trackable reports whether a request to this route counts as page use.
func trackable(method, path string) bool {
	if method != http.MethodGet && method != http.MethodPost {
		return false
	}
	if path == "" || path == "/" || strings.HasPrefix(path, "/api/") {
		return false // 404, the redirect, or a device rather than a person
	}
	if method == http.MethodGet && (strings.HasPrefix(path, "/photos/") || strings.HasPrefix(path, "/videos/") || strings.HasPrefix(path, "/static/")) {
		return false // images, video streams/posters and fonts, not pages
	}
	return true
}

// deviceClass buckets a User-Agent as mobile or desktop.
func deviceClass(ua string) string {
	if strings.Contains(ua, "Mobi") || strings.Contains(ua, "Android") || strings.Contains(ua, "iPhone") {
		return "mobile"
	}
	return "desktop"
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

// Flush keeps streaming responses (HLS segments) working through the wrapper.
func (s *statusRecorder) Flush() {
	if f, ok := s.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// withUsage wraps the mux, counting successful requests after they're served.
func (a *App) withUsage(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, pattern := mux.Handler(r)
		method, path := usagePattern(r.Method, pattern)
		if !trackable(method, path) {
			mux.ServeHTTP(w, r)
			return
		}
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		mux.ServeHTTP(rec, r)
		if rec.status >= 400 {
			return
		}
		device := deviceClass(r.UserAgent())
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if _, err := a.db.Exec(ctx, `
                INSERT INTO page_usage (method, pattern, device, count) VALUES ($1,$2,$3,1)
                ON CONFLICT (day, method, pattern, device) DO UPDATE SET count = page_usage.count + 1`,
				method, path, device); err != nil {
				log.Printf("usage: %v", err)
			}
		}()
	})
}

// ---- Usage report (Stats page) ----

type UsageRow struct {
	Method   string
	Pattern  string
	Mobile   int
	Desktop  int
	Total    int
	LastSeen string
	BarPct   int
}

type UsageReport struct {
	Since     string // first day with data
	Days      int    // days of data
	Pages     []UsageRow
	Actions   []UsageRow
	Unvisited []string // GET pages with no views in the window
}

const usageWindowDays = 90

func (a *App) usageReport(ctx context.Context, registered []string) (UsageReport, error) {
	var rep UsageReport
	var since *time.Time
	if err := a.db.QueryRow(ctx, `SELECT MIN(day) FROM page_usage`).Scan(&since); err != nil {
		return rep, err
	}
	if since == nil {
		return rep, nil
	}
	rep.Since = since.Format("2 Jan 2006")
	rep.Days = int(time.Since(*since).Hours()/24) + 1
	rows, err := a.db.Query(ctx, `
        SELECT method, pattern,
               COALESCE(SUM(count) FILTER (WHERE device='mobile'),0)::int,
               COALESCE(SUM(count) FILTER (WHERE device='desktop'),0)::int,
               SUM(count)::int, TO_CHAR(MAX(day),'YYYY-MM-DD')
        FROM page_usage WHERE day > CURRENT_DATE - $1::int
        GROUP BY method, pattern ORDER BY SUM(count) DESC, pattern`, usageWindowDays)
	if err != nil {
		return rep, err
	}
	defer rows.Close()
	seen := map[string]bool{}
	for rows.Next() {
		var u UsageRow
		if err := rows.Scan(&u.Method, &u.Pattern, &u.Mobile, &u.Desktop, &u.Total, &u.LastSeen); err != nil {
			return rep, err
		}
		seen[u.Method+" "+u.Pattern] = true
		if u.Method == http.MethodGet {
			rep.Pages = append(rep.Pages, u)
		} else {
			rep.Actions = append(rep.Actions, u)
		}
	}
	scale := func(rs []UsageRow) {
		if len(rs) > 0 {
			for i := range rs {
				rs[i].BarPct = barPct(rs[i].Total, rs[0].Total)
			}
		}
	}
	scale(rep.Pages)
	scale(rep.Actions)
	rep.Unvisited = unvisitedPages(registered, seen)
	return rep, rows.Err()
}

// unvisitedPages lists registered GET-able page patterns with no recorded views.
func unvisitedPages(registered []string, seen map[string]bool) []string {
	var out []string
	for _, p := range registered {
		method, path := usagePattern(http.MethodGet, p)
		if method != http.MethodGet || !trackable(method, path) || seen["GET "+path] {
			continue
		}
		out = append(out, path)
	}
	sort.Strings(out)
	return out
}
