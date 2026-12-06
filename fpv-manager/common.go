package main

import (
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func parseID(r *http.Request) (int, bool) {
	s := r.PathValue("id")
	id, err := strconv.Atoi(s)
	return id, err == nil && id > 0
}

func nullIntPtr(s string) *int {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return nil
	}
	return &v
}

// nullID parses a foreign-key form value; blank, invalid or <=0 ("— none —"
// options use 0) become NULL.
func nullID(s string) *int {
	if p := nullIntPtr(s); p != nil && *p > 0 {
		return p
	}
	return nil
}

func nullFloat64(s string) *float64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return nil
	}
	return &v
}

func nullDate(s string) *time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return nil
	}
	return &t
}

func httpErr(w http.ResponseWriter, err error) {
	log.Printf("error: %v", err)
	http.Error(w, "Internal server error", http.StatusInternalServerError)
}

func derefInt(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

// ---- helpers ----

func (a *App) queryOptions(r *http.Request, sql string) ([]OptionItem, error) {
	rows, err := a.db.Query(r.Context(), sql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var opts []OptionItem
	for rows.Next() {
		var o OptionItem
		if err := rows.Scan(&o.ID, &o.Label); err != nil {
			return nil, err
		}
		opts = append(opts, o)
	}
	return opts, rows.Err()
}

func (a *App) frameOptions(r *http.Request) ([]FrameOption, error) {
	ctx := r.Context()
	rows, err := a.db.Query(ctx, `SELECT f.id, COALESCE(b.name||' ','')||f.name, COALESCE(f.size_id,0)
         FROM frames f LEFT JOIN brands b ON b.id=f.brand_id ORDER BY b.name, f.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []FrameOption
	for rows.Next() {
		var fo FrameOption
		if err := rows.Scan(&fo.ID, &fo.Label, &fo.SizeID); err != nil {
			return nil, err
		}
		out = append(out, fo)
	}
	return out, nil
}

func (a *App) fcOptions(r *http.Request) ([]OptionItem, error) {
	return a.queryOptions(r, `SELECT fc.id, COALESCE(b.name||' ','')|| fc.name
         FROM flight_controllers fc LEFT JOIN brands b ON b.id=fc.brand_id ORDER BY b.name, fc.name`)
}

func (a *App) escOptions(r *http.Request) ([]OptionItem, error) {
	return a.queryOptions(r, `SELECT e.id, COALESCE(b.name||' ','')|| e.name
         FROM escs e LEFT JOIN brands b ON b.id=e.brand_id ORDER BY b.name, e.name`)
}

func (a *App) vtxOptions(r *http.Request) ([]OptionItem, error) {
	return a.queryOptions(r, `SELECT v.id, COALESCE(b.name||' ','')|| v.name
         FROM vtx_units v LEFT JOIN brands b ON b.id=v.brand_id ORDER BY b.name, v.name`)
}

func parseIntList(ss []string) []int {
	var out []int
	for _, s := range ss {
		v, err := strconv.Atoi(s)
		if err == nil && v > 0 {
			out = append(out, v)
		}
	}
	return out
}

func (a *App) motorOptions(r *http.Request) ([]OptionItem, error) {
	return a.queryOptions(r, `SELECT m.id, COALESCE(b.name||' ','')|| m.name FROM motors m LEFT JOIN brands b ON b.id=m.brand_id ORDER BY b.name,m.name`)
}

func (a *App) placeOptions(r *http.Request) ([]OptionItem, error) {
	return a.queryOptions(r, `SELECT id, name FROM places ORDER BY name`)
}

func (a *App) brandOptions(r *http.Request) ([]OptionItem, error) {
	return a.queryOptions(r, `SELECT id, name FROM brands ORDER BY name`)
}

func (a *App) gpsOptions(r *http.Request) ([]OptionItem, error) {
	return a.queryOptions(r, `SELECT g.id, COALESCE(b.name||' ','')|| g.name FROM gps_modules g LEFT JOIN brands b ON b.id=g.brand_id ORDER BY b.name, g.name`)
}

func (a *App) radioProtocolOptions(r *http.Request) ([]OptionItem, error) {
	return a.queryOptions(r, `SELECT id, name FROM radio_protocols ORDER BY name`)
}

func (a *App) mcuOptions(r *http.Request) ([]OptionItem, error) {
	return a.queryOptions(r, `SELECT id, name FROM mcus ORDER BY name`)
}

func (a *App) rxOptions(r *http.Request) ([]OptionItem, error) {
	return a.queryOptions(r, `SELECT rx.id, COALESCE(b.name||' ','')|| rx.name FROM radio_receivers rx LEFT JOIN brands b ON b.id=rx.brand_id ORDER BY b.name, rx.name`)
}

// timeNowDate is today's local date as YYYY-MM-DD.
func timeNowDate() string { return time.Now().Format("2006-01-02") }
