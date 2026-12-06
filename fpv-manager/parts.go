package main

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

// ---- Inventory components (frames, FCs, ESCs, motors, VTX, GPS, RX) ----
//
// All seven component types share one set of handlers and templates, driven by
// the partTypes table below. Each type keeps its own DB table; owned counts live
// in item_counts(item_type=Key), and "installed" is derived from drones.<DroneCol>.

// partField is one type-specific column, shown in the form and optionally in
// the inventory list.
type partField struct {
	Col         string // column in the part table; also the form field name
	Label       string // form label
	Kind        string // "text", "int" or "select"
	Options     func(a *App, r *http.Request) ([]OptionItem, error)
	OptSuffix   string // appended to select option labels (e.g. `"` for sizes)
	Placeholder string
	ListHeader  string // inventory column header; "" = not listed
	ListExpr    string // SQL (alias x) producing the list cell text; "" = empty → "—"
}

type partType struct {
	Key      string // item_counts.item_type
	Table    string
	URL      string // route prefix, e.g. "frames" → /frames/{id}/edit
	Title    string // singular, e.g. "Frame"
	Section  string // inventory section heading
	AddLabel string // "+ Add …" button text
	DroneCol string // drones column referencing this table
	Motor    bool   // installed = SUM(motor_count) instead of COUNT
	NameHint string
	Fields   []partField
}

var partTypes = []*partType{
	{Key: "frame", Table: "frames", URL: "frames", Title: "Frame", Section: "Frames", AddLabel: "Frame",
		DroneCol: "frame_id", NameHint: "e.g. Nazgul5 V3",
		Fields: []partField{
			{Col: "size_id", Label: "Size (in)", Kind: "select", Options: (*App).sizeOptions, OptSuffix: `"`,
				ListHeader: "Size", ListExpr: `COALESCE((SELECT label FROM sizes WHERE id=x.size_id)||'"','')`},
			{Col: "weight_g", Label: "Weight (g)", Kind: "int", Placeholder: "e.g. 78"},
		}},
	{Key: "fc", Table: "flight_controllers", URL: "fcs", Title: "Flight Controller", Section: "Flight Controllers", AddLabel: "FC",
		DroneCol: "fc_id", NameHint: "e.g. F7 V3",
		Fields: []partField{
			{Col: "mcu_id", Label: "MCU", Kind: "select", Options: (*App).mcuOptions,
				ListHeader: "MCU", ListExpr: `COALESCE((SELECT name FROM mcus WHERE id=x.mcu_id),'')`},
			{Col: "firmware", Label: "Firmware", Kind: "text", Placeholder: "e.g. Betaflight 4.5.1",
				ListHeader: "Firmware", ListExpr: `x.firmware`},
		}},
	{Key: "esc", Table: "escs", URL: "escs", Title: "ESC", Section: "ESCs", AddLabel: "ESC",
		DroneCol: "esc_id", NameHint: "e.g. F50 Pro 4-in-1",
		Fields: []partField{
			{Col: "current_rating", Label: "Current Rating (A)", Kind: "int", Placeholder: "e.g. 45",
				ListHeader: "Current", ListExpr: `COALESCE(x.current_rating::text||'A','')`},
			{Col: "cell_max_id", Label: "Max Cell", Kind: "select", Options: (*App).cellOptions,
				ListHeader: "Max Cell", ListExpr: `COALESCE((SELECT label FROM cells WHERE id=x.cell_max_id),'')`},
		}},
	{Key: "motor", Table: "motors", URL: "motors", Title: "Motor", Section: "Motors", AddLabel: "Motor",
		DroneCol: "motor_id", Motor: true, NameHint: "e.g. F1507 3800KV",
		Fields: []partField{
			{Col: "stator_size", Label: "Stator Size", Kind: "text", Placeholder: "e.g. 1507",
				ListHeader: "Stator", ListExpr: `x.stator_size`},
			{Col: "kv", Label: "KV", Kind: "int", Placeholder: "e.g. 3800",
				ListHeader: "KV", ListExpr: `COALESCE(x.kv::text||'kv','')`},
		}},
	{Key: "vtx", Table: "vtx_units", URL: "vtx", Title: "VTX", Section: "VTX / Air Units", AddLabel: "VTX",
		DroneCol: "vtx_id", NameHint: "e.g. O3 Air Unit",
		Fields: []partField{
			{Col: "weight_g", Label: "Weight (g)", Kind: "int", Placeholder: "e.g. 28"},
		}},
	{Key: "gps", Table: "gps_modules", URL: "gps", Title: "GPS", Section: "GPS Modules", AddLabel: "GPS",
		DroneCol: "gps_id", NameHint: "e.g. BN-880"},
	{Key: "rx", Table: "radio_receivers", URL: "rx", Title: "Radio Receiver", Section: "Radio Receivers", AddLabel: "RX",
		DroneCol: "rx_id", NameHint: "e.g. EP1 Nano",
		Fields: []partField{
			{Col: "protocol_id", Label: "Protocol", Kind: "select", Options: (*App).radioProtocolOptions,
				ListHeader: "Protocol", ListExpr: `COALESCE((SELECT name FROM radio_protocols WHERE id=x.protocol_id),'')`},
		}},
}

// ListFields returns the fields shown as inventory columns.
func (pt *partType) ListFields() []partField {
	var out []partField
	for _, f := range pt.Fields {
		if f.ListHeader != "" {
			out = append(out, f)
		}
	}
	return out
}

type PartRow struct {
	ID           int
	Brand        string
	Name         string
	Extra        []string // values for ListFields, in order
	Total        int
	Installed    int
	Available    int
	InstalledOn  string
	FirstPhotoID int
}

type PartSection struct {
	PT   *partType
	Rows []PartRow
}

type InventoryPage struct {
	ActiveTab     string
	Sections      []PartSection
	OverInstalled []string // "Speedybee F405 AIO (7 on drones, 1 owned)"
	Bin           PartsBin
}

// ---- Parts bin: spares on hand and how many complete quads they make ----

type BinItem struct {
	Name  string
	Spare int
}

type BinCategory struct {
	Title    string
	Items    []BinItem
	Total    int  // spare units
	Sets     int  // complete sets for a build (motors come in 4s)
	Required bool // needed for a flyable quad
}

type PartsBin struct {
	Categories []BinCategory
	Buildable  int    // complete quads the spares make (ignores size matching)
	Limit      string // categories that cap Buildable
}

// buildPartsBin summarises spares per component type. GPS is optional; motors
// are counted in sets of motorsPerBuild.
func buildPartsBin(sections []PartSection) PartsBin {
	const motorsPerBuild = 4
	var bin PartsBin
	bin.Buildable = -1
	for _, s := range sections {
		c := BinCategory{Title: s.PT.Section, Required: s.PT.Key != "gps"}
		for _, p := range s.Rows {
			if p.Available > 0 {
				c.Items = append(c.Items, BinItem{Name: strings.TrimSpace(p.Brand + " " + p.Name), Spare: p.Available})
				c.Total += p.Available
				if s.PT.Motor {
					c.Sets += p.Available / motorsPerBuild // a build uses one motor model
				} else {
					c.Sets += p.Available
				}
			}
		}
		if c.Required {
			switch {
			case bin.Buildable < 0 || c.Sets < bin.Buildable:
				bin.Buildable, bin.Limit = c.Sets, c.Title
			case c.Sets == bin.Buildable:
				bin.Limit += ", " + c.Title
			}
		}
		bin.Categories = append(bin.Categories, c)
	}
	if bin.Buildable < 0 {
		bin.Buildable = 0
	}
	return bin
}

func (a *App) listParts(r *http.Request, pt *partType) ([]PartRow, error) {
	installed, on := "COUNT(d.id)::int", "d.name"
	if pt.Motor {
		installed, on = "COALESCE(SUM(d.motor_count),0)::int", "d.name||' (×'||d.motor_count||')'"
	}
	extra := ""
	lf := pt.ListFields()
	for _, f := range lf {
		extra += "COALESCE((" + f.ListExpr + ")::text,''), "
	}
	q := fmt.Sprintf(`
        SELECT x.id, COALESCE(br.name,''), x.name, %s
               COALESCE(ic.count,0), %s, COALESCE(ic.count,0) - %s,
               COALESCE(string_agg(%s,', ' ORDER BY d.name),''),
               COALESCE(ph.id,0)
        FROM %s x
        LEFT JOIN brands br ON br.id=x.brand_id
        LEFT JOIN item_counts ic ON ic.item_type='%s' AND ic.item_id=x.id
        LEFT JOIN drones d ON d.%s=x.id AND d.status<>'retired' -- retired drones give their parts back
        LEFT JOIN LATERAL (SELECT id FROM photos WHERE owner_type='%s' AND owner_id=x.id ORDER BY created_at LIMIT 1) ph ON true
        GROUP BY x.id, br.name, ic.count, ph.id
        ORDER BY br.name, x.name`,
		extra, installed, installed, on, pt.Table, pt.Key, pt.DroneCol, pt.Key)
	rows, err := a.db.Query(r.Context(), q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PartRow
	for rows.Next() {
		var p PartRow
		p.Extra = make([]string, len(lf))
		dest := []any{&p.ID, &p.Brand, &p.Name}
		for i := range p.Extra {
			dest = append(dest, &p.Extra[i])
		}
		dest = append(dest, &p.Total, &p.Installed, &p.Available, &p.InstalledOn, &p.FirstPhotoID)
		if err := rows.Scan(dest...); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (a *App) handleInventory(w http.ResponseWriter, r *http.Request) {
	page := InventoryPage{ActiveTab: "inventory"}
	for _, pt := range partTypes {
		rows, err := a.listParts(r, pt)
		if err != nil {
			httpErr(w, err)
			return
		}
		page.Sections = append(page.Sections, PartSection{PT: pt, Rows: rows})
		for _, p := range rows {
			if p.Available < 0 {
				page.OverInstalled = append(page.OverInstalled,
					fmt.Sprintf("%s (%d installed, %d owned)", strings.TrimSpace(p.Brand+" "+p.Name), p.Installed, p.Total))
			}
		}
	}
	page.Bin = buildPartsBin(page.Sections)
	render(w, "inventory", page)
}

// ---- New / edit / delete ----

type PartFormField struct {
	partField
	Value   string
	Options []OptionItem
}

type PartFormPage struct {
	ActiveTab string
	Error     string
	PT        *partType
	ID        int
	BrandID   int
	Name      string
	Notes     string
	Quantity  string
	Fields    []PartFormField
	Brands    []OptionItem
	Photos    []DronePhotoRow
}

// formPage builds the form page with option lists, taking field values from vals.
func (a *App) partFormPage(r *http.Request, pt *partType, vals map[string]string) PartFormPage {
	page := PartFormPage{ActiveTab: "inventory", PT: pt}
	page.Brands, _ = a.brandOptions(r)
	for _, f := range pt.Fields {
		ff := PartFormField{partField: f, Value: vals[f.Col]}
		if f.Options != nil {
			ff.Options, _ = f.Options(a, r)
		}
		page.Fields = append(page.Fields, ff)
	}
	return page
}

// formArgs returns the brand/name/notes/field values from a submitted form,
// typed for the DB (ints and selects become *int, NULL when blank).
func (pt *partType) formArgs(r *http.Request, name string) []any {
	args := []any{nullID(r.FormValue("brand_id")), name, r.FormValue("notes")}
	for _, f := range pt.Fields {
		if f.Kind == "text" {
			args = append(args, strings.TrimSpace(r.FormValue(f.Col)))
		} else if f.Kind == "select" {
			args = append(args, nullID(r.FormValue(f.Col)))
		} else {
			args = append(args, nullIntPtr(r.FormValue(f.Col)))
		}
	}
	return args
}

func (pt *partType) columns() []string {
	cols := []string{"brand_id", "name", "notes"}
	for _, f := range pt.Fields {
		cols = append(cols, f.Col)
	}
	return cols
}

// formError re-renders the submitted form with an error message.
func (a *App) partFormError(w http.ResponseWriter, r *http.Request, pt *partType, id int, msg string) {
	vals := map[string]string{}
	for _, f := range pt.Fields {
		vals[f.Col] = r.FormValue(f.Col)
	}
	page := a.partFormPage(r, pt, vals)
	page.Error, page.ID, page.Notes, page.Quantity = msg, id, r.FormValue("notes"), r.FormValue("quantity")
	page.BrandID, _ = strconv.Atoi(r.FormValue("brand_id"))
	render(w, "part-form", page)
}

func (a *App) partNew(pt *partType) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if r.Method != http.MethodPost {
			render(w, "part-form", a.partFormPage(r, pt, nil))
			return
		}
		if err := r.ParseForm(); err != nil {
			httpErr(w, err)
			return
		}
		name := strings.TrimSpace(r.FormValue("name"))
		if name == "" {
			a.partFormError(w, r, pt, 0, "Name is required")
			return
		}
		cols := pt.columns()
		ph := make([]string, len(cols))
		for i := range cols {
			ph[i] = fmt.Sprintf("$%d", i+1)
		}
		var id int
		err := a.db.QueryRow(ctx, fmt.Sprintf(`INSERT INTO %s (%s) VALUES (%s) RETURNING id`,
			pt.Table, strings.Join(cols, ","), strings.Join(ph, ",")), pt.formArgs(r, name)...).Scan(&id)
		if err != nil {
			httpErr(w, err)
			return
		}
		qty, _ := strconv.Atoi(r.FormValue("quantity"))
		a.db.Exec(ctx, `INSERT INTO item_counts (item_type,item_id,count) VALUES ($1,$2,$3)`, pt.Key, id, qty)
		http.Redirect(w, r, "/inventory", http.StatusSeeOther)
	}
}

func (a *App) partEdit(pt *partType) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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
				a.partFormError(w, r, pt, id, "Name is required")
				return
			}
			cols := pt.columns()
			set := make([]string, len(cols))
			for i, c := range cols {
				set[i] = fmt.Sprintf("%s=$%d", c, i+1)
			}
			args := append(pt.formArgs(r, name), id)
			if _, err := a.db.Exec(ctx, fmt.Sprintf(`UPDATE %s SET %s WHERE id=$%d`,
				pt.Table, strings.Join(set, ","), len(args)), args...); err != nil {
				httpErr(w, err)
				return
			}
			qty, _ := strconv.Atoi(r.FormValue("quantity"))
			a.db.Exec(ctx, `INSERT INTO item_counts (item_type,item_id,count) VALUES ($1,$2,$3)
                ON CONFLICT (item_type,item_id) DO UPDATE SET count=$3`, pt.Key, id, qty)
			http.Redirect(w, r, "/inventory", http.StatusSeeOther)
			return
		}
		sel := []string{"x.id", "COALESCE(x.brand_id,0)", "x.name", "x.notes", "COALESCE(ic.count,0)::text"}
		for _, f := range pt.Fields {
			sel = append(sel, "COALESCE(x."+f.Col+"::text,'')")
		}
		var page PartFormPage
		var brandID, rid int
		var name, notes, qty string
		vals := make([]string, len(pt.Fields))
		dest := []any{&rid, &brandID, &name, &notes, &qty}
		for i := range vals {
			dest = append(dest, &vals[i])
		}
		err := a.db.QueryRow(ctx, fmt.Sprintf(`SELECT %s FROM %s x
            LEFT JOIN item_counts ic ON ic.item_type='%s' AND ic.item_id=x.id WHERE x.id=$1`,
			strings.Join(sel, ","), pt.Table, pt.Key), id).Scan(dest...)
		if err == pgx.ErrNoRows {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			httpErr(w, err)
			return
		}
		m := map[string]string{}
		for i, f := range pt.Fields {
			m[f.Col] = vals[i]
		}
		page = a.partFormPage(r, pt, m)
		page.ID, page.BrandID, page.Name, page.Notes, page.Quantity = rid, brandID, name, notes, qty
		page.Photos = a.fetchPhotos(ctx, pt.Key, id)
		render(w, "part-form", page)
	}
}

func (a *App) partDelete(pt *partType) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		id, ok := parseID(r)
		if !ok {
			http.NotFound(w, r)
			return
		}
		a.db.Exec(ctx, `DELETE FROM item_counts WHERE item_type=$1 AND item_id=$2`, pt.Key, id)
		if _, err := a.db.Exec(ctx, `DELETE FROM `+pt.Table+` WHERE id=$1`, id); err != nil {
			httpErr(w, err)
			return
		}
		http.Redirect(w, r, "/inventory", http.StatusSeeOther)
	}
}

func (a *App) partAdjust(pt *partType) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { a.adjustItemCount(w, r, pt.Key) }
}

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
