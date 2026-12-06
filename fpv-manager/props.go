package main

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

// ---- Propellers ----

func (a *App) handleProps(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	rows, err := a.db.Query(ctx, `
        SELECT p.id, COALESCE(br.name,''), p.name,
               COALESCE(sz.label,''), CAST(p.pitch AS FLOAT8),
               p.blade_count, p.quantity, p.reorder_threshold,
               COALESCE(string_agg(d.name, ', ' ORDER BY d.name),''), COALESCE(pp.id,0)
        FROM propellers p
        LEFT JOIN brands br ON br.id=p.brand_id
        LEFT JOIN sizes sz ON sz.id=p.size_id
        LEFT JOIN drone_props dp ON dp.prop_id=p.id
        LEFT JOIN drones d ON d.id=dp.drone_id
        LEFT JOIN LATERAL (SELECT id FROM prop_photos WHERE prop_id=p.id ORDER BY created_at LIMIT 1) pp ON true
        GROUP BY p.id, br.name, p.name, sz.label, p.pitch, p.blade_count, p.quantity, p.reorder_threshold, pp.id
        ORDER BY br.name, p.name`)
	if err != nil {
		httpErr(w, err)
		return
	}
	defer rows.Close()
	var props []PropRow
	for rows.Next() {
		var p PropRow
		var pitch *float64
		if err := rows.Scan(&p.ID, &p.Brand, &p.Name, &p.SizeInch, &pitch,
			&p.BladeCount, &p.Quantity, &p.ReorderThreshold, &p.DroneNames, &p.FirstPhotoID); err != nil {
			httpErr(w, err)
			return
		}
		if pitch != nil {
			p.Pitch = fmt.Sprintf("%.1f", *pitch)
		}
		p.LowStock = p.ReorderThreshold > 0 && p.Quantity <= p.ReorderThreshold
		props = append(props, p)
	}
	if err := rows.Err(); err != nil {
		httpErr(w, err)
		return
	}
	render(w, "prop-list", PropListPage{ActiveTab: "props", Propellers: props})
}

func (a *App) handlePropNew(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			httpErr(w, err)
			return
		}
		name := strings.TrimSpace(r.FormValue("name"))
		if name == "" {
			page := PropFormPage{ActiveTab: "props", Error: "Name is required", BladeCount: "3"}
			page.Brands, _ = a.brandOptions(r)
			page.Sizes, _ = a.sizeOptions(r)
			render(w, "prop-form", page)
			return
		}
		bc, _ := strconv.Atoi(r.FormValue("blade_count"))
		if bc == 0 {
			bc = 3
		}
		qty, _ := strconv.Atoi(r.FormValue("quantity"))
		rt, _ := strconv.Atoi(r.FormValue("reorder_threshold"))
		_, err := a.db.Exec(ctx,
			`INSERT INTO propellers (brand_id,name,size_id,pitch,blade_count,quantity,reorder_threshold,notes)
             VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
			nullIntPtr(r.FormValue("brand_id")), name,
			nullIntPtr(r.FormValue("size_id")), nullFloat64(r.FormValue("pitch")),
			bc, qty, rt, r.FormValue("notes"))
		if err != nil {
			httpErr(w, err)
			return
		}
		http.Redirect(w, r, "/props", http.StatusSeeOther)
		return
	}
	page := PropFormPage{ActiveTab: "props", BladeCount: "3"}
	page.Brands, _ = a.brandOptions(r)
	page.Sizes, _ = a.sizeOptions(r)
	render(w, "prop-form", page)
}

func (a *App) handlePropEdit(w http.ResponseWriter, r *http.Request) {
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
		if name == "" {
			page := PropFormPage{ActiveTab: "props", Error: "Name is required", ID: id}
			page.Brands, _ = a.brandOptions(r)
			render(w, "prop-form", page)
			return
		}
		bc, _ := strconv.Atoi(r.FormValue("blade_count"))
		if bc == 0 {
			bc = 3
		}
		qty, _ := strconv.Atoi(r.FormValue("quantity"))
		rt, _ := strconv.Atoi(r.FormValue("reorder_threshold"))
		_, err := a.db.Exec(ctx,
			`UPDATE propellers SET brand_id=$1,name=$2,size_id=$3,pitch=$4,blade_count=$5,
             quantity=$6,reorder_threshold=$7,notes=$8 WHERE id=$9`,
			nullIntPtr(r.FormValue("brand_id")), name,
			nullIntPtr(r.FormValue("size_id")), nullFloat64(r.FormValue("pitch")),
			bc, qty, rt, r.FormValue("notes"), id)
		if err != nil {
			httpErr(w, err)
			return
		}
		http.Redirect(w, r, "/props", http.StatusSeeOther)
		return
	}
	var page PropFormPage
	var brandID, sizeID *int
	var pitch *float64
	var bladeCount, qty, rt int
	err := a.db.QueryRow(ctx,
		`SELECT id,brand_id,name,size_id,CAST(pitch AS FLOAT8),blade_count,
         quantity,reorder_threshold,notes FROM propellers WHERE id=$1`, id).
		Scan(&page.ID, &brandID, &page.Name, &sizeID, &pitch,
			&bladeCount, &qty, &rt, &page.Notes)
	page.BladeCount = strconv.Itoa(bladeCount)
	page.Quantity = strconv.Itoa(qty)
	page.ReorderThreshold = strconv.Itoa(rt)
	if err == pgx.ErrNoRows {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		httpErr(w, err)
		return
	}
	page.BrandID = derefInt(brandID)
	page.SizeID = derefInt(sizeID)
	if pitch != nil {
		page.Pitch = fmt.Sprintf("%.1f", *pitch)
	}
	page.ActiveTab = "props"
	page.Brands, _ = a.brandOptions(r)
	page.Sizes, _ = a.sizeOptions(r)
	page.Photos = a.fetchItemPhotos(ctx, "prop_photos", "prop_id", id)
	render(w, "prop-form", page)
}

func (a *App) handlePropDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	a.db.Exec(r.Context(), `DELETE FROM propellers WHERE id=$1`, id)
	http.Redirect(w, r, "/props", http.StatusSeeOther)
}
