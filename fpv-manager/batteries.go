package main

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

// ---- Batteries ----

func (a *App) handleBatteries(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	rows, err := a.db.Query(ctx, `
        SELECT b.id, COALESCE(br.name,''), b.name, COALESCE(c.label,''), b.capacity_mah, b.weight_g,
               b.count,
               COALESCE(string_agg(d.name, ', ' ORDER BY d.name), ''),
               COALESCE(bp.id,0),
               u.cycles, COALESCE(TO_CHAR(u.last_used,'YYYY-MM-DD'),''),
               COALESCE((CURRENT_DATE - u.last_used)::int, -1)
        FROM batteries b
        LEFT JOIN brands br ON br.id=b.brand_id
        LEFT JOIN cells c ON c.id=b.cell_id
        LEFT JOIN drone_batteries db ON db.battery_id=b.id
        LEFT JOIN drones d ON d.id=db.drone_id
        LEFT JOIN LATERAL (SELECT id FROM photos WHERE owner_type='battery' AND owner_id=b.id ORDER BY created_at LIMIT 1) bp ON true
        LEFT JOIN LATERAL (
            SELECT COALESCE(SUM(sdb.count),0)::int AS cycles, MAX(s.session_date) AS last_used
            FROM session_drone_batteries sdb
            JOIN sessions s ON s.id=sdb.session_id
            WHERE sdb.battery_id=b.id
        ) u ON true
        GROUP BY b.id, br.name, b.name, c.label, b.capacity_mah, b.weight_g, b.count, bp.id, u.cycles, u.last_used
        ORDER BY br.name, b.name, c.label, b.capacity_mah`)
	if err != nil {
		httpErr(w, err)
		return
	}
	defer rows.Close()
	var bats []BatteryRow
	for rows.Next() {
		var b BatteryRow
		if err := rows.Scan(&b.ID, &b.Brand, &b.Name, &b.CellLabel, &b.CapacityMAh, &b.WeightG,
			&b.Total, &b.AssignedTo, &b.FirstPhotoID, &b.Cycles, &b.LastUsed, &b.DaysSince); err != nil {
			httpErr(w, err)
			return
		}
		b.Stale = b.DaysSince > 30
		bats = append(bats, b)
	}
	if err := rows.Err(); err != nil {
		httpErr(w, err)
		return
	}
	page := BatteryListPage{ActiveTab: "batteries", Batteries: bats}
	packs, err := a.packsByBattery(ctx)
	if err != nil {
		httpErr(w, err)
		return
	}
	for i := range page.Batteries {
		b := &page.Batteries[i]
		b.Packs = packs[b.ID]
		for _, p := range b.Packs {
			if p.PackNeedsAttention() {
				page.Attention = append(page.Attention, fmt.Sprintf("%s %s (%s %dd)", strings.TrimSpace(b.Brand+" "+b.Name), p.Label, p.State, p.IdleDays))
			}
		}
	}
	render(w, "battery-list", page)
}

func (a *App) handleBatteryNew(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			httpErr(w, err)
			return
		}
		name := strings.TrimSpace(r.FormValue("name"))
		cap, _ := strconv.Atoi(r.FormValue("capacity_mah"))
		if name == "" || cap == 0 {
			page := BatteryFormPage{ActiveTab: "batteries", Error: "Name and capacity are required"}
			page.Brands, _ = a.brandOptions(r)
			page.Cells, _ = a.cellOptions(r)
			render(w, "battery-form", page)
			return
		}
		qty, _ := strconv.Atoi(r.FormValue("quantity"))
		if qty == 0 {
			qty = 1
		}
		_, err := a.db.Exec(ctx,
			`INSERT INTO batteries (brand_id,name,cell_id,capacity_mah,weight_g,count,notes)
             VALUES ($1,$2,$3,$4,$5,$6,$7)`,
			nullID(r.FormValue("brand_id")), name,
			nullID(r.FormValue("cell_id")), cap,
			nullIntPtr(r.FormValue("weight_g")), qty, r.FormValue("notes"))
		if err != nil {
			httpErr(w, err)
			return
		}
		http.Redirect(w, r, "/batteries", http.StatusSeeOther)
		return
	}
	page := BatteryFormPage{ActiveTab: "batteries"}
	page.Brands, _ = a.brandOptions(r)
	page.Cells, _ = a.cellOptions(r)
	render(w, "battery-form", page)
}

func (a *App) handleBatteryEdit(w http.ResponseWriter, r *http.Request) {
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
		cap, _ := strconv.Atoi(r.FormValue("capacity_mah"))
		if name == "" || cap == 0 {
			page := BatteryFormPage{ActiveTab: "batteries", Error: "Name and capacity are required", ID: id}
			page.Brands, _ = a.brandOptions(r)
			page.Cells, _ = a.cellOptions(r)
			render(w, "battery-form", page)
			return
		}
		qty, _ := strconv.Atoi(r.FormValue("quantity"))
		if qty == 0 {
			qty = 1
		}
		_, err := a.db.Exec(ctx,
			`UPDATE batteries SET brand_id=$1,name=$2,cell_id=$3,capacity_mah=$4,weight_g=$5,count=$6,notes=$7 WHERE id=$8`,
			nullID(r.FormValue("brand_id")), name,
			nullID(r.FormValue("cell_id")), cap,
			nullIntPtr(r.FormValue("weight_g")), qty, r.FormValue("notes"), id)
		if err != nil {
			httpErr(w, err)
			return
		}
		http.Redirect(w, r, "/batteries", http.StatusSeeOther)
		return
	}
	var page BatteryFormPage
	var capMAh, qty int
	var brandID, cellID, weightG *int
	err := a.db.QueryRow(ctx,
		`SELECT id,brand_id,name,cell_id,capacity_mah,weight_g,count,notes FROM batteries WHERE id=$1`, id).
		Scan(&page.ID, &brandID, &page.Name, &cellID, &capMAh, &weightG, &qty, &page.Notes)
	if err == pgx.ErrNoRows {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		httpErr(w, err)
		return
	}
	page.BrandID = derefInt(brandID)
	page.CellID = derefInt(cellID)
	page.CapacityMAh = strconv.Itoa(capMAh)
	if weightG != nil {
		page.WeightG = strconv.Itoa(*weightG)
	}
	page.Quantity = strconv.Itoa(qty)
	page.ActiveTab = "batteries"
	page.Brands, _ = a.brandOptions(r)
	page.Cells, _ = a.cellOptions(r)
	page.Photos = a.fetchPhotos(ctx, "battery", id)
	if packs, err := a.packsByBattery(ctx); err == nil {
		page.Packs = packs[id]
	}
	render(w, "battery-form", page)
}

func (a *App) handleBatteryDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	a.db.Exec(r.Context(), `DELETE FROM batteries WHERE id=$1`, id)
	http.Redirect(w, r, "/batteries", http.StatusSeeOther)
}

func (a *App) handleBatteryAdjust(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	n, ok := adjustCount(r)
	if !ok {
		http.Redirect(w, r, "/batteries", http.StatusSeeOther)
		return
	}
	a.db.Exec(ctx, `UPDATE batteries SET count=GREATEST(0,count+$1) WHERE id=$2`, n, id)
	http.Redirect(w, r, "/batteries", http.StatusSeeOther)
}
