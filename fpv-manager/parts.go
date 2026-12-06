package main

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

// ---- Inventory ----

func (a *App) handleInventory(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	page := InventoryPage{ActiveTab: "inventory"}

	// Each component table has one row per unique model.
	// item_counts.count = total owned.
	// installed = count(drones) referencing this model (or sum(motor_count) for motors).
	// available = total - installed.

	rows, err := a.db.Query(ctx, `
        SELECT f.id, COALESCE(br.name,''), f.name, COALESCE(sz.label,''), f.weight_g,
               COALESCE(ic.count,0),
               COUNT(d.id)::int,
               COALESCE(ic.count,0) - COUNT(d.id)::int,
               COALESCE(string_agg(d.name,', ' ORDER BY d.name),''),
               COALESCE(fp.id,0)
        FROM frames f
        LEFT JOIN brands br ON br.id=f.brand_id
        LEFT JOIN sizes sz ON sz.id=f.size_id
        LEFT JOIN item_counts ic ON ic.item_type='frame' AND ic.item_id=f.id
        LEFT JOIN drones d ON d.frame_id=f.id
        LEFT JOIN LATERAL (SELECT id FROM frame_photos WHERE frame_id=f.id ORDER BY created_at LIMIT 1) fp ON true
        GROUP BY f.id, br.name, f.name, sz.label, f.weight_g, ic.count, fp.id
        ORDER BY br.name, f.name`)
	if err != nil {
		httpErr(w, err)
		return
	}
	for rows.Next() {
		var fr FrameRow
		var weightG *int
		if err := rows.Scan(&fr.ID, &fr.Brand, &fr.Name, &fr.SizeInch, &weightG,
			&fr.Total, &fr.Installed, &fr.Available, &fr.InstalledOn, &fr.FirstPhotoID); err != nil {
			rows.Close()
			httpErr(w, err)
			return
		}
		if weightG != nil {
			fr.WeightG = strconv.Itoa(*weightG)
		}
		page.Frames = append(page.Frames, fr)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		httpErr(w, err)
		return
	}

	rows, err = a.db.Query(ctx, `
        SELECT fc.id, COALESCE(br.name,''), fc.name, COALESCE(m.name,''), fc.firmware,
               COALESCE(ic.count,0),
               COUNT(d.id)::int,
               COALESCE(ic.count,0) - COUNT(d.id)::int,
               COALESCE(string_agg(d.name,', ' ORDER BY d.name),''),
               COALESCE(fcp.id,0)
        FROM flight_controllers fc
        LEFT JOIN brands br ON br.id=fc.brand_id
        LEFT JOIN mcus m ON m.id=fc.mcu_id
        LEFT JOIN item_counts ic ON ic.item_type='fc' AND ic.item_id=fc.id
        LEFT JOIN drones d ON d.fc_id=fc.id
        LEFT JOIN LATERAL (SELECT id FROM fc_photos WHERE fc_id=fc.id ORDER BY created_at LIMIT 1) fcp ON true
        GROUP BY fc.id, br.name, fc.name, m.name, fc.firmware, ic.count, fcp.id
        ORDER BY br.name, fc.name`)
	if err != nil {
		httpErr(w, err)
		return
	}
	for rows.Next() {
		var fc FCRow
		if err := rows.Scan(&fc.ID, &fc.Brand, &fc.Name, &fc.MCU, &fc.Firmware,
			&fc.Total, &fc.Installed, &fc.Available, &fc.InstalledOn, &fc.FirstPhotoID); err != nil {
			rows.Close()
			httpErr(w, err)
			return
		}
		page.FCs = append(page.FCs, fc)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		httpErr(w, err)
		return
	}

	rows, err = a.db.Query(ctx, `
        SELECT e.id, COALESCE(br.name,''), e.name, e.current_rating, COALESCE(c.label,''),
               COALESCE(ic.count,0),
               COUNT(d.id)::int,
               COALESCE(ic.count,0) - COUNT(d.id)::int,
               COALESCE(string_agg(d.name,', ' ORDER BY d.name),''),
               COALESCE(ep.id,0)
        FROM escs e
        LEFT JOIN brands br ON br.id=e.brand_id
        LEFT JOIN cells c ON c.id=e.cell_max_id
        LEFT JOIN item_counts ic ON ic.item_type='esc' AND ic.item_id=e.id
        LEFT JOIN drones d ON d.esc_id=e.id
        LEFT JOIN LATERAL (SELECT id FROM esc_photos WHERE esc_id=e.id ORDER BY created_at LIMIT 1) ep ON true
        GROUP BY e.id, br.name, e.name, e.current_rating, c.label, ic.count, ep.id
        ORDER BY br.name, e.name`)
	if err != nil {
		httpErr(w, err)
		return
	}
	for rows.Next() {
		var e ESCRow
		var cr *int
		if err := rows.Scan(&e.ID, &e.Brand, &e.Name, &cr, &e.CellMax,
			&e.Total, &e.Installed, &e.Available, &e.InstalledOn, &e.FirstPhotoID); err != nil {
			rows.Close()
			httpErr(w, err)
			return
		}
		if cr != nil {
			e.CurrentRating = strconv.Itoa(*cr)
		}
		page.ESCs = append(page.ESCs, e)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		httpErr(w, err)
		return
	}

	rows, err = a.db.Query(ctx, `
        SELECT m.id, COALESCE(br.name,''), m.name, m.stator_size, m.kv,
               COALESCE(ic.count,0),
               COALESCE(SUM(d.motor_count),0)::int,
               COALESCE(ic.count,0) - COALESCE(SUM(d.motor_count),0)::int,
               COALESCE(string_agg(d.name||' (×'||d.motor_count||')',', ' ORDER BY d.name),''),
               COALESCE(mp.id,0)
        FROM motors m
        LEFT JOIN brands br ON br.id=m.brand_id
        LEFT JOIN item_counts ic ON ic.item_type='motor' AND ic.item_id=m.id
        LEFT JOIN drones d ON d.motor_id=m.id
        LEFT JOIN LATERAL (SELECT id FROM motor_photos WHERE motor_id=m.id ORDER BY created_at LIMIT 1) mp ON true
        GROUP BY m.id, br.name, m.name, m.stator_size, m.kv, ic.count, mp.id
        ORDER BY br.name, m.name`)
	if err != nil {
		httpErr(w, err)
		return
	}
	for rows.Next() {
		var m MotorRow
		var kv *int
		if err := rows.Scan(&m.ID, &m.Brand, &m.Name, &m.StatorSize, &kv,
			&m.Total, &m.Installed, &m.Available, &m.InstalledOn, &m.FirstPhotoID); err != nil {
			rows.Close()
			httpErr(w, err)
			return
		}
		if kv != nil {
			m.KV = strconv.Itoa(*kv)
		}
		page.Motors = append(page.Motors, m)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		httpErr(w, err)
		return
	}

	rows, err = a.db.Query(ctx, `
        SELECT v.id, COALESCE(br.name,''), v.name,
               COALESCE(ic.count,0),
               COUNT(d.id)::int,
               COALESCE(ic.count,0) - COUNT(d.id)::int,
               COALESCE(string_agg(d.name,', ' ORDER BY d.name),''),
               COALESCE(vp.id,0)
        FROM vtx_units v
        LEFT JOIN brands br ON br.id=v.brand_id
        LEFT JOIN item_counts ic ON ic.item_type='vtx' AND ic.item_id=v.id
        LEFT JOIN drones d ON d.vtx_id=v.id
        LEFT JOIN LATERAL (SELECT id FROM vtx_photos WHERE vtx_id=v.id ORDER BY created_at LIMIT 1) vp ON true
        GROUP BY v.id, br.name, v.name, ic.count, vp.id
        ORDER BY br.name, v.name`)
	if err != nil {
		httpErr(w, err)
		return
	}
	for rows.Next() {
		var v VTXRow
		if err := rows.Scan(&v.ID, &v.Brand, &v.Name,
			&v.Total, &v.Installed, &v.Available, &v.InstalledOn, &v.FirstPhotoID); err != nil {
			rows.Close()
			httpErr(w, err)
			return
		}
		page.VTXs = append(page.VTXs, v)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		httpErr(w, err)
		return
	}

	rows, err = a.db.Query(ctx, `
        SELECT g.id, COALESCE(br.name,''), g.name,
               COALESCE(ic.count,0),
               COUNT(d.id)::int,
               COALESCE(ic.count,0) - COUNT(d.id)::int,
               COALESCE(string_agg(d.name,', ' ORDER BY d.name),''),
               COALESCE(gp.id,0)
        FROM gps_modules g
        LEFT JOIN brands br ON br.id=g.brand_id
        LEFT JOIN item_counts ic ON ic.item_type='gps' AND ic.item_id=g.id
        LEFT JOIN drones d ON d.gps_id=g.id
        LEFT JOIN LATERAL (SELECT id FROM gps_photos WHERE gps_id=g.id ORDER BY created_at LIMIT 1) gp ON true
        GROUP BY g.id, br.name, g.name, ic.count, gp.id
        ORDER BY br.name, g.name`)
	if err != nil {
		httpErr(w, err)
		return
	}
	for rows.Next() {
		var g GPSRow
		if err := rows.Scan(&g.ID, &g.Brand, &g.Name,
			&g.Total, &g.Installed, &g.Available, &g.InstalledOn, &g.FirstPhotoID); err != nil {
			rows.Close()
			httpErr(w, err)
			return
		}
		page.GPSs = append(page.GPSs, g)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		httpErr(w, err)
		return
	}

	rows, err = a.db.Query(ctx, `
        SELECT rx.id, COALESCE(br.name,''), rx.name, COALESCE(rp.name,''),
               COALESCE(ic.count,0),
               COUNT(d.id)::int,
               COALESCE(ic.count,0) - COUNT(d.id)::int,
               COALESCE(string_agg(d.name,', ' ORDER BY d.name),''),
               COALESCE(rxp.id,0)
        FROM radio_receivers rx
        LEFT JOIN brands br ON br.id=rx.brand_id
        LEFT JOIN radio_protocols rp ON rp.id=rx.protocol_id
        LEFT JOIN item_counts ic ON ic.item_type='rx' AND ic.item_id=rx.id
        LEFT JOIN drones d ON d.rx_id=rx.id
        LEFT JOIN LATERAL (SELECT id FROM rx_photos WHERE rx_id=rx.id ORDER BY created_at LIMIT 1) rxp ON true
        GROUP BY rx.id, br.name, rx.name, rp.name, ic.count, rxp.id
        ORDER BY br.name, rx.name`)
	if err != nil {
		httpErr(w, err)
		return
	}
	for rows.Next() {
		var rx RXRow
		if err := rows.Scan(&rx.ID, &rx.Brand, &rx.Name, &rx.Protocol,
			&rx.Total, &rx.Installed, &rx.Available, &rx.InstalledOn, &rx.FirstPhotoID); err != nil {
			rows.Close()
			httpErr(w, err)
			return
		}
		page.RXs = append(page.RXs, rx)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		httpErr(w, err)
		return
	}

	render(w, "inventory", page)
}

// ---- Frames ----

func (a *App) handleFrameNew(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			httpErr(w, err)
			return
		}
		name := strings.TrimSpace(r.FormValue("name"))
		if name == "" {
			page := FrameFormPage{ActiveTab: "inventory", Error: "Name is required"}
			page.Brands, _ = a.brandOptions(r)
			render(w, "frame-form", page)
			return
		}
		qty, _ := strconv.Atoi(r.FormValue("quantity"))
		var id int
		err := a.db.QueryRow(ctx,
			`INSERT INTO frames (brand_id,name,size_id,weight_g,notes) VALUES ($1,$2,$3,$4,$5) RETURNING id`,
			nullIntPtr(r.FormValue("brand_id")), name,
			nullIntPtr(r.FormValue("size_id")), nullIntPtr(r.FormValue("weight_g")),
			r.FormValue("notes")).Scan(&id)
		if err != nil {
			httpErr(w, err)
			return
		}
		a.db.Exec(ctx, `INSERT INTO item_counts (item_type,item_id,count) VALUES ('frame',$1,$2)`, id, qty)
		http.Redirect(w, r, "/inventory", http.StatusSeeOther)
		return
	}
	page := FrameFormPage{ActiveTab: "inventory"}
	page.Brands, _ = a.brandOptions(r)
	page.Sizes, _ = a.sizeOptions(r)
	render(w, "frame-form", page)
}

func (a *App) handleFrameEdit(w http.ResponseWriter, r *http.Request) {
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
			page := FrameFormPage{ActiveTab: "inventory", Error: "Name is required", ID: id}
			page.Brands, _ = a.brandOptions(r)
			render(w, "frame-form", page)
			return
		}
		qty, _ := strconv.Atoi(r.FormValue("quantity"))
		_, err := a.db.Exec(ctx,
			`UPDATE frames SET brand_id=$1,name=$2,size_id=$3,weight_g=$4,notes=$5 WHERE id=$6`,
			nullIntPtr(r.FormValue("brand_id")), name,
			nullIntPtr(r.FormValue("size_id")), nullIntPtr(r.FormValue("weight_g")),
			r.FormValue("notes"), id)
		if err != nil {
			httpErr(w, err)
			return
		}
		a.db.Exec(ctx,
			`INSERT INTO item_counts (item_type,item_id,count) VALUES ('frame',$1,$2)
             ON CONFLICT (item_type,item_id) DO UPDATE SET count=$2`, id, qty)
		http.Redirect(w, r, "/inventory", http.StatusSeeOther)
		return
	}
	var page FrameFormPage
	var brandID, sizeID *int
	var weightG *int
	var qty int
	err := a.db.QueryRow(ctx,
		`SELECT f.id,f.brand_id,f.name,f.size_id,f.weight_g,f.notes,COALESCE(ic.count,0)
         FROM frames f LEFT JOIN item_counts ic ON ic.item_type='frame' AND ic.item_id=f.id
         WHERE f.id=$1`, id).
		Scan(&page.ID, &brandID, &page.Name, &sizeID, &weightG, &page.Notes, &qty)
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
	if weightG != nil {
		page.WeightG = strconv.Itoa(*weightG)
	}
	page.Quantity = strconv.Itoa(qty)
	page.ActiveTab = "inventory"
	page.Brands, _ = a.brandOptions(r)
	page.Sizes, _ = a.sizeOptions(r)
	page.Photos = a.fetchItemPhotos(ctx, "frame_photos", "frame_id", id)
	render(w, "frame-form", page)
}

func (a *App) handleFrameDelete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	a.db.Exec(ctx, `DELETE FROM item_counts WHERE item_type='frame' AND item_id=$1`, id)
	a.db.Exec(ctx, `DELETE FROM frames WHERE id=$1`, id)
	http.Redirect(w, r, "/inventory", http.StatusSeeOther)
}

// ---- Flight Controllers ----

func (a *App) handleFCNew(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			httpErr(w, err)
			return
		}
		name := strings.TrimSpace(r.FormValue("name"))
		if name == "" {
			page := FCFormPage{ActiveTab: "inventory", Error: "Name is required"}
			page.Brands, _ = a.brandOptions(r)
			render(w, "fc-form", page)
			return
		}
		qty, _ := strconv.Atoi(r.FormValue("quantity"))
		var id int
		err := a.db.QueryRow(ctx,
			`INSERT INTO flight_controllers (brand_id,name,mcu_id,firmware,notes) VALUES ($1,$2,$3,$4,$5) RETURNING id`,
			nullIntPtr(r.FormValue("brand_id")), name, nullIntPtr(r.FormValue("mcu_id")), r.FormValue("firmware"),
			r.FormValue("notes")).Scan(&id)
		if err != nil {
			httpErr(w, err)
			return
		}
		a.db.Exec(ctx, `INSERT INTO item_counts (item_type,item_id,count) VALUES ('fc',$1,$2)`, id, qty)
		http.Redirect(w, r, "/inventory", http.StatusSeeOther)
		return
	}
	page := FCFormPage{ActiveTab: "inventory"}
	page.Brands, _ = a.brandOptions(r)
	page.MCUs, _ = a.mcuOptions(r)
	render(w, "fc-form", page)
}

func (a *App) handleFCEdit(w http.ResponseWriter, r *http.Request) {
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
			page := FCFormPage{ActiveTab: "inventory", Error: "Name is required", ID: id}
			page.Brands, _ = a.brandOptions(r)
			render(w, "fc-form", page)
			return
		}
		qty, _ := strconv.Atoi(r.FormValue("quantity"))
		_, err := a.db.Exec(ctx,
			`UPDATE flight_controllers SET brand_id=$1,name=$2,mcu_id=$3,firmware=$4,notes=$5 WHERE id=$6`,
			nullIntPtr(r.FormValue("brand_id")), name, nullIntPtr(r.FormValue("mcu_id")), r.FormValue("firmware"),
			r.FormValue("notes"), id)
		if err != nil {
			httpErr(w, err)
			return
		}
		a.db.Exec(ctx,
			`INSERT INTO item_counts (item_type,item_id,count) VALUES ('fc',$1,$2)
             ON CONFLICT (item_type,item_id) DO UPDATE SET count=$2`, id, qty)
		http.Redirect(w, r, "/inventory", http.StatusSeeOther)
		return
	}
	var page FCFormPage
	var brandID, mcuID *int
	var qty int
	err := a.db.QueryRow(ctx,
		`SELECT fc.id,fc.brand_id,fc.name,fc.mcu_id,fc.firmware,fc.notes,COALESCE(ic.count,0)
         FROM flight_controllers fc LEFT JOIN item_counts ic ON ic.item_type='fc' AND ic.item_id=fc.id
         WHERE fc.id=$1`, id).
		Scan(&page.ID, &brandID, &page.Name, &mcuID, &page.Firmware, &page.Notes, &qty)
	if err == pgx.ErrNoRows {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		httpErr(w, err)
		return
	}
	page.BrandID = derefInt(brandID)
	page.MCUID = derefInt(mcuID)
	page.Quantity = strconv.Itoa(qty)
	page.ActiveTab = "inventory"
	page.Brands, _ = a.brandOptions(r)
	page.MCUs, _ = a.mcuOptions(r)
	page.Photos = a.fetchItemPhotos(ctx, "fc_photos", "fc_id", id)
	render(w, "fc-form", page)
}

func (a *App) handleFCDelete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	a.db.Exec(ctx, `DELETE FROM item_counts WHERE item_type='fc' AND item_id=$1`, id)
	a.db.Exec(ctx, `DELETE FROM flight_controllers WHERE id=$1`, id)
	http.Redirect(w, r, "/inventory", http.StatusSeeOther)
}

// ---- ESCs ----

func (a *App) handleESCNew(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			httpErr(w, err)
			return
		}
		name := strings.TrimSpace(r.FormValue("name"))
		if name == "" {
			page := ESCFormPage{ActiveTab: "inventory", Error: "Name is required"}
			page.Brands, _ = a.brandOptions(r)
			render(w, "esc-form", page)
			return
		}
		qty, _ := strconv.Atoi(r.FormValue("quantity"))
		var id int
		err := a.db.QueryRow(ctx,
			`INSERT INTO escs (brand_id,name,current_rating,cell_max_id,notes) VALUES ($1,$2,$3,$4,$5) RETURNING id`,
			nullIntPtr(r.FormValue("brand_id")), name,
			nullIntPtr(r.FormValue("current_rating")), nullIntPtr(r.FormValue("cell_max_id")),
			r.FormValue("notes")).Scan(&id)
		if err != nil {
			httpErr(w, err)
			return
		}
		a.db.Exec(ctx, `INSERT INTO item_counts (item_type,item_id,count) VALUES ('esc',$1,$2)`, id, qty)
		http.Redirect(w, r, "/inventory", http.StatusSeeOther)
		return
	}
	page := ESCFormPage{ActiveTab: "inventory"}
	page.Brands, _ = a.brandOptions(r)
	page.Cells, _ = a.cellOptions(r)
	render(w, "esc-form", page)
}

func (a *App) handleESCEdit(w http.ResponseWriter, r *http.Request) {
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
			page := ESCFormPage{ActiveTab: "inventory", Error: "Name is required", ID: id}
			page.Brands, _ = a.brandOptions(r)
			render(w, "esc-form", page)
			return
		}
		qty, _ := strconv.Atoi(r.FormValue("quantity"))
		_, err := a.db.Exec(ctx,
			`UPDATE escs SET brand_id=$1,name=$2,current_rating=$3,cell_max_id=$4,notes=$5 WHERE id=$6`,
			nullIntPtr(r.FormValue("brand_id")), name,
			nullIntPtr(r.FormValue("current_rating")), nullIntPtr(r.FormValue("cell_max_id")),
			r.FormValue("notes"), id)
		if err != nil {
			httpErr(w, err)
			return
		}
		a.db.Exec(ctx,
			`INSERT INTO item_counts (item_type,item_id,count) VALUES ('esc',$1,$2)
             ON CONFLICT (item_type,item_id) DO UPDATE SET count=$2`, id, qty)
		http.Redirect(w, r, "/inventory", http.StatusSeeOther)
		return
	}
	var page ESCFormPage
	var brandID, cellMaxID *int
	var cr *int
	var qty int
	err := a.db.QueryRow(ctx,
		`SELECT e.id,e.brand_id,e.name,e.current_rating,e.cell_max_id,e.notes,COALESCE(ic.count,0)
         FROM escs e LEFT JOIN item_counts ic ON ic.item_type='esc' AND ic.item_id=e.id
         WHERE e.id=$1`, id).
		Scan(&page.ID, &brandID, &page.Name, &cr, &cellMaxID, &page.Notes, &qty)
	if err == pgx.ErrNoRows {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		httpErr(w, err)
		return
	}
	page.BrandID = derefInt(brandID)
	page.CellMaxID = derefInt(cellMaxID)
	if cr != nil {
		page.CurrentRating = strconv.Itoa(*cr)
	}
	page.Quantity = strconv.Itoa(qty)
	page.ActiveTab = "inventory"
	page.Brands, _ = a.brandOptions(r)
	page.Cells, _ = a.cellOptions(r)
	page.Photos = a.fetchItemPhotos(ctx, "esc_photos", "esc_id", id)
	render(w, "esc-form", page)
}

func (a *App) handleESCDelete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	a.db.Exec(ctx, `DELETE FROM item_counts WHERE item_type='esc' AND item_id=$1`, id)
	a.db.Exec(ctx, `DELETE FROM escs WHERE id=$1`, id)
	http.Redirect(w, r, "/inventory", http.StatusSeeOther)
}

// ---- Motors ----

func (a *App) handleMotorNew(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			httpErr(w, err)
			return
		}
		name := strings.TrimSpace(r.FormValue("name"))
		if name == "" {
			page := MotorFormPage{ActiveTab: "inventory", Error: "Name is required"}
			page.Brands, _ = a.brandOptions(r)
			render(w, "motor-form", page)
			return
		}
		qty, _ := strconv.Atoi(r.FormValue("quantity"))
		var id int
		err := a.db.QueryRow(ctx,
			`INSERT INTO motors (brand_id,name,stator_size,kv,notes) VALUES ($1,$2,$3,$4,$5) RETURNING id`,
			nullIntPtr(r.FormValue("brand_id")), name, r.FormValue("stator_size"),
			nullIntPtr(r.FormValue("kv")), r.FormValue("notes")).Scan(&id)
		if err != nil {
			httpErr(w, err)
			return
		}
		a.db.Exec(ctx, `INSERT INTO item_counts (item_type,item_id,count) VALUES ('motor',$1,$2)`, id, qty)
		http.Redirect(w, r, "/inventory", http.StatusSeeOther)
		return
	}
	page := MotorFormPage{ActiveTab: "inventory"}
	page.Brands, _ = a.brandOptions(r)
	render(w, "motor-form", page)
}

func (a *App) handleMotorEdit(w http.ResponseWriter, r *http.Request) {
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
			page := MotorFormPage{ActiveTab: "inventory", Error: "Name is required", ID: id}
			page.Brands, _ = a.brandOptions(r)
			render(w, "motor-form", page)
			return
		}
		qty, _ := strconv.Atoi(r.FormValue("quantity"))
		_, err := a.db.Exec(ctx,
			`UPDATE motors SET brand_id=$1,name=$2,stator_size=$3,kv=$4,notes=$5 WHERE id=$6`,
			nullIntPtr(r.FormValue("brand_id")), name, r.FormValue("stator_size"),
			nullIntPtr(r.FormValue("kv")), r.FormValue("notes"), id)
		if err != nil {
			httpErr(w, err)
			return
		}
		a.db.Exec(ctx,
			`INSERT INTO item_counts (item_type,item_id,count) VALUES ('motor',$1,$2)
             ON CONFLICT (item_type,item_id) DO UPDATE SET count=$2`, id, qty)
		http.Redirect(w, r, "/inventory", http.StatusSeeOther)
		return
	}
	var page MotorFormPage
	var brandID *int
	var kv *int
	var qty int
	err := a.db.QueryRow(ctx,
		`SELECT m.id,m.brand_id,m.name,m.stator_size,m.kv,m.notes,COALESCE(ic.count,0)
         FROM motors m LEFT JOIN item_counts ic ON ic.item_type='motor' AND ic.item_id=m.id
         WHERE m.id=$1`, id).
		Scan(&page.ID, &brandID, &page.Name, &page.StatorSize, &kv, &page.Notes, &qty)
	if err == pgx.ErrNoRows {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		httpErr(w, err)
		return
	}
	page.BrandID = derefInt(brandID)
	if kv != nil {
		page.KV = strconv.Itoa(*kv)
	}
	page.Quantity = strconv.Itoa(qty)
	page.ActiveTab = "inventory"
	page.Brands, _ = a.brandOptions(r)
	page.Photos = a.fetchItemPhotos(ctx, "motor_photos", "motor_id", id)
	render(w, "motor-form", page)
}

func (a *App) handleMotorDelete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	a.db.Exec(ctx, `DELETE FROM item_counts WHERE item_type='motor' AND item_id=$1`, id)
	a.db.Exec(ctx, `DELETE FROM motors WHERE id=$1`, id)
	http.Redirect(w, r, "/inventory", http.StatusSeeOther)
}

// ---- VTX ----

func (a *App) handleVTXNew(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			httpErr(w, err)
			return
		}
		name := strings.TrimSpace(r.FormValue("name"))
		if name == "" {
			page := VTXFormPage{ActiveTab: "inventory", Error: "Name is required"}
			page.Brands, _ = a.brandOptions(r)
			render(w, "vtx-form", page)
			return
		}
		qty, _ := strconv.Atoi(r.FormValue("quantity"))
		var id int
		err := a.db.QueryRow(ctx,
			`INSERT INTO vtx_units (brand_id,name,weight_g,notes) VALUES ($1,$2,$3,$4) RETURNING id`,
			nullIntPtr(r.FormValue("brand_id")), name,
			nullIntPtr(r.FormValue("weight_g")), r.FormValue("notes")).Scan(&id)
		if err != nil {
			httpErr(w, err)
			return
		}
		a.db.Exec(ctx, `INSERT INTO item_counts (item_type,item_id,count) VALUES ('vtx',$1,$2)`, id, qty)
		http.Redirect(w, r, "/inventory", http.StatusSeeOther)
		return
	}
	page := VTXFormPage{ActiveTab: "inventory"}
	page.Brands, _ = a.brandOptions(r)
	render(w, "vtx-form", page)
}

func (a *App) handleVTXEdit(w http.ResponseWriter, r *http.Request) {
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
			page := VTXFormPage{ActiveTab: "inventory", Error: "Name is required", ID: id}
			page.Brands, _ = a.brandOptions(r)
			render(w, "vtx-form", page)
			return
		}
		qty, _ := strconv.Atoi(r.FormValue("quantity"))
		_, err := a.db.Exec(ctx,
			`UPDATE vtx_units SET brand_id=$1,name=$2,weight_g=$3,notes=$4 WHERE id=$5`,
			nullIntPtr(r.FormValue("brand_id")), name,
			nullIntPtr(r.FormValue("weight_g")), r.FormValue("notes"), id)
		if err != nil {
			httpErr(w, err)
			return
		}
		a.db.Exec(ctx,
			`INSERT INTO item_counts (item_type,item_id,count) VALUES ('vtx',$1,$2)
             ON CONFLICT (item_type,item_id) DO UPDATE SET count=$2`, id, qty)
		http.Redirect(w, r, "/inventory", http.StatusSeeOther)
		return
	}
	var page VTXFormPage
	var brandID, wg *int
	var qty int
	err := a.db.QueryRow(ctx,
		`SELECT v.id,v.brand_id,v.name,v.weight_g,v.notes,COALESCE(ic.count,0)
         FROM vtx_units v LEFT JOIN item_counts ic ON ic.item_type='vtx' AND ic.item_id=v.id
         WHERE v.id=$1`, id).
		Scan(&page.ID, &brandID, &page.Name, &wg, &page.Notes, &qty)
	if err == pgx.ErrNoRows {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		httpErr(w, err)
		return
	}
	page.BrandID = derefInt(brandID)
	if wg != nil {
		page.WeightG = strconv.Itoa(*wg)
	}
	page.Quantity = strconv.Itoa(qty)
	page.ActiveTab = "inventory"
	page.Brands, _ = a.brandOptions(r)
	page.Photos = a.fetchItemPhotos(ctx, "vtx_photos", "vtx_id", id)
	render(w, "vtx-form", page)
}

func (a *App) handleVTXDelete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	a.db.Exec(ctx, `DELETE FROM item_counts WHERE item_type='vtx' AND item_id=$1`, id)
	a.db.Exec(ctx, `DELETE FROM vtx_units WHERE id=$1`, id)
	http.Redirect(w, r, "/inventory", http.StatusSeeOther)
}

// ---- GPS Modules ----

func (a *App) handleGPSNew(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			httpErr(w, err)
			return
		}
		name := strings.TrimSpace(r.FormValue("name"))
		if name == "" {
			page := GPSFormPage{ActiveTab: "inventory", Error: "Name is required"}
			page.Brands, _ = a.brandOptions(r)
			render(w, "gps-form", page)
			return
		}
		qty, _ := strconv.Atoi(r.FormValue("quantity"))
		var id int
		err := a.db.QueryRow(ctx,
			`INSERT INTO gps_modules (brand_id,name,notes) VALUES ($1,$2,$3) RETURNING id`,
			nullIntPtr(r.FormValue("brand_id")), name, r.FormValue("notes")).Scan(&id)
		if err != nil {
			httpErr(w, err)
			return
		}
		a.db.Exec(ctx, `INSERT INTO item_counts (item_type,item_id,count) VALUES ('gps',$1,$2)`, id, qty)
		http.Redirect(w, r, "/inventory", http.StatusSeeOther)
		return
	}
	page := GPSFormPage{ActiveTab: "inventory"}
	page.Brands, _ = a.brandOptions(r)
	render(w, "gps-form", page)
}

func (a *App) handleGPSEdit(w http.ResponseWriter, r *http.Request) {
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
			page := GPSFormPage{ActiveTab: "inventory", Error: "Name is required", ID: id}
			page.Brands, _ = a.brandOptions(r)
			render(w, "gps-form", page)
			return
		}
		qty, _ := strconv.Atoi(r.FormValue("quantity"))
		_, err := a.db.Exec(ctx,
			`UPDATE gps_modules SET brand_id=$1,name=$2,notes=$3 WHERE id=$4`,
			nullIntPtr(r.FormValue("brand_id")), name, r.FormValue("notes"), id)
		if err != nil {
			httpErr(w, err)
			return
		}
		a.db.Exec(ctx,
			`INSERT INTO item_counts (item_type,item_id,count) VALUES ('gps',$1,$2)
             ON CONFLICT (item_type,item_id) DO UPDATE SET count=$2`, id, qty)
		http.Redirect(w, r, "/inventory", http.StatusSeeOther)
		return
	}
	var page GPSFormPage
	var brandID *int
	var qty int
	err := a.db.QueryRow(ctx,
		`SELECT g.id,g.brand_id,g.name,g.notes,COALESCE(ic.count,0)
         FROM gps_modules g LEFT JOIN item_counts ic ON ic.item_type='gps' AND ic.item_id=g.id
         WHERE g.id=$1`, id).
		Scan(&page.ID, &brandID, &page.Name, &page.Notes, &qty)
	if err == pgx.ErrNoRows {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		httpErr(w, err)
		return
	}
	page.BrandID = derefInt(brandID)
	page.Quantity = strconv.Itoa(qty)
	page.ActiveTab = "inventory"
	page.Brands, _ = a.brandOptions(r)
	page.Photos = a.fetchItemPhotos(ctx, "gps_photos", "gps_id", id)
	render(w, "gps-form", page)
}

func (a *App) handleGPSDelete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	a.db.Exec(ctx, `DELETE FROM item_counts WHERE item_type='gps' AND item_id=$1`, id)
	a.db.Exec(ctx, `DELETE FROM gps_modules WHERE id=$1`, id)
	http.Redirect(w, r, "/inventory", http.StatusSeeOther)
}

// ---- Radio Receivers ----

func (a *App) handleRXNew(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			httpErr(w, err)
			return
		}
		name := strings.TrimSpace(r.FormValue("name"))
		if name == "" {
			page := RXFormPage{ActiveTab: "inventory", Error: "Name is required"}
			page.Brands, _ = a.brandOptions(r)
			render(w, "rx-form", page)
			return
		}
		qty, _ := strconv.Atoi(r.FormValue("quantity"))
		var id int
		err := a.db.QueryRow(ctx,
			`INSERT INTO radio_receivers (brand_id,name,protocol_id,notes) VALUES ($1,$2,$3,$4) RETURNING id`,
			nullIntPtr(r.FormValue("brand_id")), name, nullIntPtr(r.FormValue("protocol_id")), r.FormValue("notes")).Scan(&id)
		if err != nil {
			httpErr(w, err)
			return
		}
		a.db.Exec(ctx, `INSERT INTO item_counts (item_type,item_id,count) VALUES ('rx',$1,$2)`, id, qty)
		http.Redirect(w, r, "/inventory", http.StatusSeeOther)
		return
	}
	page := RXFormPage{ActiveTab: "inventory"}
	page.Brands, _ = a.brandOptions(r)
	page.Protocols, _ = a.radioProtocolOptions(r)
	render(w, "rx-form", page)
}

func (a *App) handleRXEdit(w http.ResponseWriter, r *http.Request) {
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
			page := RXFormPage{ActiveTab: "inventory", Error: "Name is required", ID: id}
			page.Brands, _ = a.brandOptions(r)
			render(w, "rx-form", page)
			return
		}
		qty, _ := strconv.Atoi(r.FormValue("quantity"))
		_, err := a.db.Exec(ctx,
			`UPDATE radio_receivers SET brand_id=$1,name=$2,protocol_id=$3,notes=$4 WHERE id=$5`,
			nullIntPtr(r.FormValue("brand_id")), name, nullIntPtr(r.FormValue("protocol_id")), r.FormValue("notes"), id)
		if err != nil {
			httpErr(w, err)
			return
		}
		a.db.Exec(ctx,
			`INSERT INTO item_counts (item_type,item_id,count) VALUES ('rx',$1,$2)
             ON CONFLICT (item_type,item_id) DO UPDATE SET count=$2`, id, qty)
		http.Redirect(w, r, "/inventory", http.StatusSeeOther)
		return
	}
	var page RXFormPage
	var brandID, protocolID *int
	var qty int
	err := a.db.QueryRow(ctx,
		`SELECT rx.id,rx.brand_id,rx.name,rx.protocol_id,rx.notes,COALESCE(ic.count,0)
         FROM radio_receivers rx LEFT JOIN item_counts ic ON ic.item_type='rx' AND ic.item_id=rx.id
         WHERE rx.id=$1`, id).
		Scan(&page.ID, &brandID, &page.Name, &protocolID, &page.Notes, &qty)
	if err == pgx.ErrNoRows {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		httpErr(w, err)
		return
	}
	page.BrandID = derefInt(brandID)
	page.ProtocolID = derefInt(protocolID)
	page.Quantity = strconv.Itoa(qty)
	page.ActiveTab = "inventory"
	page.Brands, _ = a.brandOptions(r)
	page.Protocols, _ = a.radioProtocolOptions(r)
	page.Photos = a.fetchItemPhotos(ctx, "rx_photos", "rx_id", id)
	render(w, "rx-form", page)
}

func (a *App) handleRXDelete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	a.db.Exec(ctx, `DELETE FROM item_counts WHERE item_type='rx' AND item_id=$1`, id)
	a.db.Exec(ctx, `DELETE FROM radio_receivers WHERE id=$1`, id)
	http.Redirect(w, r, "/inventory", http.StatusSeeOther)
}

// ---- Adjust handlers — update item_counts.count by delta ----

func adjustCount(r *http.Request) (int, bool) {
	if err := r.ParseForm(); err != nil {
		return 0, false
	}
	n, err := strconv.Atoi(r.FormValue("count"))
	return n, err == nil && n != 0
}

func (a *App) adjustItemCount(w http.ResponseWriter, r *http.Request, itemType string) {
	ctx := r.Context()
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	n, ok := adjustCount(r)
	if !ok {
		http.Redirect(w, r, "/inventory", http.StatusSeeOther)
		return
	}
	_, err := a.db.Exec(ctx, `
        INSERT INTO item_counts (item_type,item_id,count) VALUES ($1,$2,GREATEST(0,$3))
        ON CONFLICT (item_type,item_id) DO UPDATE
        SET count = GREATEST(0, item_counts.count + $3)`, itemType, id, n)
	if err != nil {
		httpErr(w, err)
		return
	}
	http.Redirect(w, r, "/inventory", http.StatusSeeOther)
}

func (a *App) handleFrameAdjust(w http.ResponseWriter, r *http.Request) {
	a.adjustItemCount(w, r, "frame")
}
func (a *App) handleFCAdjust(w http.ResponseWriter, r *http.Request) {
	a.adjustItemCount(w, r, "fc")
}
func (a *App) handleESCAdjust(w http.ResponseWriter, r *http.Request) {
	a.adjustItemCount(w, r, "esc")
}
func (a *App) handleMotorAdjust(w http.ResponseWriter, r *http.Request) {
	a.adjustItemCount(w, r, "motor")
}
func (a *App) handleVTXAdjust(w http.ResponseWriter, r *http.Request) {
	a.adjustItemCount(w, r, "vtx")
}
func (a *App) handleGPSAdjust(w http.ResponseWriter, r *http.Request) {
	a.adjustItemCount(w, r, "gps")
}
func (a *App) handleRXAdjust(w http.ResponseWriter, r *http.Request) {
	a.adjustItemCount(w, r, "rx")
}
