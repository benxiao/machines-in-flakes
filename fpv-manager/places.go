package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

// ---- Places ----

func geocodeAddress(address string) (lat, lng *float64) {
	req, err := http.NewRequest("GET",
		"https://nominatim.openstreetmap.org/search?format=json&limit=1&q="+url.QueryEscape(address),
		nil)
	if err != nil {
		return
	}
	req.Header.Set("User-Agent", "FPV-Manager/1.0")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	var results []struct {
		Lat string `json:"lat"`
		Lon string `json:"lon"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil || len(results) == 0 {
		return
	}
	la, err := strconv.ParseFloat(results[0].Lat, 64)
	if err != nil {
		return
	}
	lo, err := strconv.ParseFloat(results[0].Lon, 64)
	if err != nil {
		return
	}
	return &la, &lo
}

func (a *App) handlePlaces(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	rows, err := a.db.Query(ctx,
		`SELECT id, name, short_name, address, lat, lng, place_type, notes FROM places ORDER BY name`)
	if err != nil {
		httpErr(w, err)
		return
	}
	defer rows.Close()
	var places []PlaceRow
	for rows.Next() {
		var p PlaceRow
		if err := rows.Scan(&p.ID, &p.Name, &p.ShortName, &p.Address, &p.Lat, &p.Lng, &p.PlaceType, &p.Notes); err != nil {
			httpErr(w, err)
			return
		}
		if p.Lat != nil && p.Lng != nil {
			p.HasCoords = true
			p.LatStr = strconv.FormatFloat(*p.Lat, 'f', 7, 64)
			p.LngStr = strconv.FormatFloat(*p.Lng, 'f', 7, 64)
		}
		places = append(places, p)
	}
	if err := rows.Err(); err != nil {
		httpErr(w, err)
		return
	}
	render(w, "place-list", PlaceListPage{ActiveTab: "places", Places: places})
}

func (a *App) handlePlaceNew(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			httpErr(w, err)
			return
		}
		name := strings.TrimSpace(r.FormValue("name"))
		address := strings.TrimSpace(r.FormValue("address"))
		if name == "" || address == "" {
			render(w, "place-form", PlaceFormPage{
				ActiveTab: "places",
				Error:     "Name and address are required",
				Name:      name, Address: address, ShortName: r.FormValue("short_name"),
				PlaceType: r.FormValue("place_type"),
				Notes:     r.FormValue("notes"),
			})
			return
		}
		lat, lng := geocodeAddress(address)
		var id int
		err := a.db.QueryRow(ctx,
			`INSERT INTO places (name,address,lat,lng,place_type,notes,short_name)
             VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id`,
			name, address, lat, lng, r.FormValue("place_type"), r.FormValue("notes"), strings.TrimSpace(r.FormValue("short_name"))).Scan(&id)
		if err != nil {
			httpErr(w, err)
			return
		}
		http.Redirect(w, r, fmt.Sprintf("/places/%d", id), http.StatusSeeOther)
		return
	}
	render(w, "place-form", PlaceFormPage{ActiveTab: "places", PlaceType: "field"})
}

func (a *App) handlePlaceDetail(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	var p PlaceRow
	err := a.db.QueryRow(r.Context(),
		`SELECT id, name, address, lat, lng, place_type, notes FROM places WHERE id=$1`, id).
		Scan(&p.ID, &p.Name, &p.Address, &p.Lat, &p.Lng, &p.PlaceType, &p.Notes)
	if err == pgx.ErrNoRows {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		httpErr(w, err)
		return
	}
	if p.Lat != nil && p.Lng != nil {
		p.HasCoords = true
		p.LatStr = strconv.FormatFloat(*p.Lat, 'f', 7, 64)
		p.LngStr = strconv.FormatFloat(*p.Lng, 'f', 7, 64)
	}
	render(w, "place-detail", PlaceDetailPage{ActiveTab: "places", PlaceRow: p})
}

func (a *App) handlePlaceEdit(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			httpErr(w, err)
			return
		}
		name := strings.TrimSpace(r.FormValue("name"))
		address := strings.TrimSpace(r.FormValue("address"))
		if name == "" || address == "" {
			render(w, "place-form", PlaceFormPage{
				ActiveTab: "places",
				Error:     "Name and address are required",
				ID:        id, Name: name, Address: address, ShortName: r.FormValue("short_name"),
				PlaceType: r.FormValue("place_type"),
				Notes:     r.FormValue("notes"),
			})
			return
		}
		lat, lng := geocodeAddress(address)
		_, err := a.db.Exec(ctx,
			`UPDATE places SET name=$1,address=$2,lat=$3,lng=$4,place_type=$5,notes=$6,short_name=$8 WHERE id=$7`,
			name, address, lat, lng, r.FormValue("place_type"), r.FormValue("notes"), id, strings.TrimSpace(r.FormValue("short_name")))
		if err != nil {
			httpErr(w, err)
			return
		}
		http.Redirect(w, r, fmt.Sprintf("/places/%d", id), http.StatusSeeOther)
		return
	}
	var p PlaceFormPage
	err := a.db.QueryRow(ctx,
		`SELECT id, name, short_name, address, place_type, notes FROM places WHERE id=$1`, id).
		Scan(&p.ID, &p.Name, &p.ShortName, &p.Address, &p.PlaceType, &p.Notes)
	if err == pgx.ErrNoRows {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		httpErr(w, err)
		return
	}
	p.ActiveTab = "places"
	render(w, "place-form", p)
}

func (a *App) handlePlaceDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	a.db.Exec(r.Context(), `DELETE FROM places WHERE id=$1`, id)
	http.Redirect(w, r, "/places", http.StatusSeeOther)
}
