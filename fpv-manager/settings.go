package main

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

type AppConfig struct {
	FFmpegCRF     int
	FFmpegPreset  string
	VideoMaxWidth int
	VideoBitrateK int
	HLSSegmentSec int
}

func (a *App) loadConfig(ctx context.Context) AppConfig {
	cfg := AppConfig{FFmpegCRF: 23, FFmpegPreset: "fast", VideoMaxWidth: 1280, VideoBitrateK: 3000, HLSSegmentSec: 6}
	a.db.QueryRow(ctx, `SELECT ffmpeg_crf, ffmpeg_preset, video_max_width, video_bitrate_k, hls_segment_sec FROM app_config WHERE id=1`).
		Scan(&cfg.FFmpegCRF, &cfg.FFmpegPreset, &cfg.VideoMaxWidth, &cfg.VideoBitrateK, &cfg.HLSSegmentSec)
	return cfg
}

// ---- Brands ----

func (a *App) handleBrandNew(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			httpErr(w, err)
			return
		}
		name := strings.TrimSpace(r.FormValue("name"))
		if name == "" {
			render(w, "brand-form", BrandFormPage{ActiveTab: "settings", Error: "Name is required"})
			return
		}
		_, err := a.db.Exec(r.Context(), `INSERT INTO brands (name) VALUES ($1)`, name)
		if err != nil {
			render(w, "brand-form", BrandFormPage{ActiveTab: "settings", Error: "Brand name already exists"})
			return
		}
		http.Redirect(w, r, "/settings", http.StatusSeeOther)
		return
	}
	render(w, "brand-form", BrandFormPage{ActiveTab: "settings"})
}

func (a *App) handleBrandEdit(w http.ResponseWriter, r *http.Request) {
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
			render(w, "brand-form", BrandFormPage{ActiveTab: "settings", Error: "Name is required", ID: id})
			return
		}
		_, err := a.db.Exec(r.Context(), `UPDATE brands SET name=$1 WHERE id=$2`, name, id)
		if err != nil {
			render(w, "brand-form", BrandFormPage{ActiveTab: "settings", Error: "Brand name already exists", ID: id, Name: name})
			return
		}
		http.Redirect(w, r, "/settings", http.StatusSeeOther)
		return
	}
	var page BrandFormPage
	err := a.db.QueryRow(r.Context(), `SELECT id, name FROM brands WHERE id=$1`, id).
		Scan(&page.ID, &page.Name)
	if err == pgx.ErrNoRows {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		httpErr(w, err)
		return
	}
	page.ActiveTab = "settings"
	render(w, "brand-form", page)
}

func (a *App) handleBrandDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if _, err := a.db.Exec(r.Context(), `DELETE FROM brands WHERE id=$1`, id); err != nil {
		httpErr(w, err)
		return
	}
	http.Redirect(w, r, "/settings", http.StatusSeeOther)
}

// ---- Settings ----

func (a *App) handleSettings(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	page := SettingsPage{ActiveTab: "settings"}
	brandRows, _ := a.db.Query(ctx, `SELECT id, name FROM brands ORDER BY name`)
	if brandRows != nil {
		for brandRows.Next() {
			var b BrandRow
			brandRows.Scan(&b.ID, &b.Name)
			page.Brands = append(page.Brands, b)
		}
		brandRows.Close()
	}
	sizeRows, _ := a.db.Query(ctx, `SELECT id, label FROM sizes ORDER BY label::FLOAT`)
	if sizeRows != nil {
		for sizeRows.Next() {
			var s SizeRow
			sizeRows.Scan(&s.ID, &s.Label)
			page.Sizes = append(page.Sizes, s)
		}
		sizeRows.Close()
	}
	cellRows, _ := a.db.Query(ctx, `SELECT id, label FROM cells ORDER BY id`)
	if cellRows != nil {
		for cellRows.Next() {
			var c CellRow
			cellRows.Scan(&c.ID, &c.Label)
			page.Cells = append(page.Cells, c)
		}
		cellRows.Close()
	}
	rpRows, _ := a.db.Query(ctx, `SELECT id, name FROM radio_protocols ORDER BY name`)
	if rpRows != nil {
		for rpRows.Next() {
			var rp RadioProtocolRow
			rpRows.Scan(&rp.ID, &rp.Name)
			page.RadioProtocols = append(page.RadioProtocols, rp)
		}
		rpRows.Close()
	}
	mcuRows, _ := a.db.Query(ctx, `SELECT id, name FROM mcus ORDER BY name`)
	if mcuRows != nil {
		for mcuRows.Next() {
			var m MCURow
			mcuRows.Scan(&m.ID, &m.Name)
			page.MCUs = append(page.MCUs, m)
		}
		mcuRows.Close()
	}
	page.Config = a.loadConfig(ctx)
	clRows, _ := a.db.Query(ctx, `SELECT id, label, sort_order, enabled FROM checklist_items ORDER BY sort_order, id`)
	if clRows != nil {
		for clRows.Next() {
			var ci ChecklistItem
			clRows.Scan(&ci.ID, &ci.Label, &ci.SortOrder, &ci.Enabled)
			page.ChecklistItems = append(page.ChecklistItems, ci)
		}
		clRows.Close()
	}
	loggers, err := a.telemetryLoggers(r)
	if err != nil {
		httpErr(w, err)
		return
	}
	page.Loggers = loggers
	render(w, "settings", page)
}

func (a *App) handleConfigSave(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		httpErr(w, err)
		return
	}
	crf, _ := strconv.Atoi(r.FormValue("ffmpeg_crf"))
	if crf < 0 {
		crf = 0
	} else if crf > 51 {
		crf = 51
	}
	preset := r.FormValue("ffmpeg_preset")
	validPresets := map[string]bool{"ultrafast": true, "superfast": true, "veryfast": true, "faster": true, "fast": true, "medium": true, "slow": true, "slower": true, "veryslow": true}
	if !validPresets[preset] {
		preset = "fast"
	}
	maxW, _ := strconv.Atoi(r.FormValue("video_max_width"))
	if maxW < 480 {
		maxW = 480
	}
	bitrateK, _ := strconv.Atoi(r.FormValue("video_bitrate_k"))
	if bitrateK < 500 {
		bitrateK = 500
	}
	hlsSec, _ := strconv.Atoi(r.FormValue("hls_segment_sec"))
	if hlsSec < 2 {
		hlsSec = 2
	} else if hlsSec > 30 {
		hlsSec = 30
	}
	a.db.Exec(r.Context(), `
		INSERT INTO app_config (id, ffmpeg_crf, ffmpeg_preset, video_max_width, video_bitrate_k, hls_segment_sec)
		VALUES (1, $1, $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE SET
			ffmpeg_crf=$1, ffmpeg_preset=$2, video_max_width=$3, video_bitrate_k=$4, hls_segment_sec=$5`,
		crf, preset, maxW, bitrateK, hlsSec)
	w.WriteHeader(http.StatusNoContent)
}

// ---- Radio Protocols ----

func (a *App) handleRadioProtocolNew(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			httpErr(w, err)
			return
		}
		name := strings.TrimSpace(r.FormValue("name"))
		if name == "" {
			render(w, "radio-protocol-form", RadioProtocolFormPage{ActiveTab: "settings", Error: "Name is required"})
			return
		}
		_, err := a.db.Exec(r.Context(), `INSERT INTO radio_protocols (name) VALUES ($1)`, name)
		if err != nil {
			render(w, "radio-protocol-form", RadioProtocolFormPage{ActiveTab: "settings", Error: "Protocol already exists"})
			return
		}
		http.Redirect(w, r, "/settings", http.StatusSeeOther)
		return
	}
	render(w, "radio-protocol-form", RadioProtocolFormPage{ActiveTab: "settings"})
}

func (a *App) handleRadioProtocolEdit(w http.ResponseWriter, r *http.Request) {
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
			render(w, "radio-protocol-form", RadioProtocolFormPage{ActiveTab: "settings", Error: "Name is required", ID: id})
			return
		}
		_, err := a.db.Exec(r.Context(), `UPDATE radio_protocols SET name=$1 WHERE id=$2`, name, id)
		if err != nil {
			render(w, "radio-protocol-form", RadioProtocolFormPage{ActiveTab: "settings", Error: "Protocol already exists", ID: id, Name: name})
			return
		}
		http.Redirect(w, r, "/settings", http.StatusSeeOther)
		return
	}
	var page RadioProtocolFormPage
	err := a.db.QueryRow(r.Context(), `SELECT id, name FROM radio_protocols WHERE id=$1`, id).
		Scan(&page.ID, &page.Name)
	if err == pgx.ErrNoRows {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		httpErr(w, err)
		return
	}
	page.ActiveTab = "settings"
	render(w, "radio-protocol-form", page)
}

func (a *App) handleRadioProtocolDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if _, err := a.db.Exec(r.Context(), `DELETE FROM radio_protocols WHERE id=$1`, id); err != nil {
		httpErr(w, err)
		return
	}
	http.Redirect(w, r, "/settings", http.StatusSeeOther)
}

// ---- MCUs ----

func (a *App) handleMCUNew(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			httpErr(w, err)
			return
		}
		name := strings.TrimSpace(r.FormValue("name"))
		if name == "" {
			render(w, "mcu-form", MCUFormPage{ActiveTab: "settings", Error: "Name is required"})
			return
		}
		_, err := a.db.Exec(r.Context(), `INSERT INTO mcus (name) VALUES ($1)`, name)
		if err != nil {
			render(w, "mcu-form", MCUFormPage{ActiveTab: "settings", Error: "MCU already exists"})
			return
		}
		http.Redirect(w, r, "/settings", http.StatusSeeOther)
		return
	}
	render(w, "mcu-form", MCUFormPage{ActiveTab: "settings"})
}

func (a *App) handleMCUEdit(w http.ResponseWriter, r *http.Request) {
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
			render(w, "mcu-form", MCUFormPage{ActiveTab: "settings", Error: "Name is required", ID: id})
			return
		}
		_, err := a.db.Exec(r.Context(), `UPDATE mcus SET name=$1 WHERE id=$2`, name, id)
		if err != nil {
			render(w, "mcu-form", MCUFormPage{ActiveTab: "settings", Error: "MCU already exists", ID: id, Name: name})
			return
		}
		http.Redirect(w, r, "/settings", http.StatusSeeOther)
		return
	}
	var page MCUFormPage
	err := a.db.QueryRow(r.Context(), `SELECT id, name FROM mcus WHERE id=$1`, id).
		Scan(&page.ID, &page.Name)
	if err == pgx.ErrNoRows {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		httpErr(w, err)
		return
	}
	page.ActiveTab = "settings"
	render(w, "mcu-form", page)
}

func (a *App) handleMCUDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if _, err := a.db.Exec(r.Context(), `DELETE FROM mcus WHERE id=$1`, id); err != nil {
		httpErr(w, err)
		return
	}
	http.Redirect(w, r, "/settings", http.StatusSeeOther)
}

// ---- Sizes ----

func (a *App) sizeOptions(r *http.Request) ([]OptionItem, error) {
	return a.queryOptions(r, `SELECT id, label FROM sizes ORDER BY label::FLOAT`)
}

func (a *App) handleSizeNew(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			httpErr(w, err)
			return
		}
		label := strings.TrimSpace(r.FormValue("label"))
		if label == "" {
			render(w, "size-form", SizeFormPage{ActiveTab: "settings", Error: "Label is required"})
			return
		}
		_, err := a.db.Exec(r.Context(), `INSERT INTO sizes (label) VALUES ($1)`, label)
		if err != nil {
			render(w, "size-form", SizeFormPage{ActiveTab: "settings", Error: "Size already exists"})
			return
		}
		http.Redirect(w, r, "/settings", http.StatusSeeOther)
		return
	}
	render(w, "size-form", SizeFormPage{ActiveTab: "settings"})
}

func (a *App) handleSizeEdit(w http.ResponseWriter, r *http.Request) {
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
		label := strings.TrimSpace(r.FormValue("label"))
		if label == "" {
			render(w, "size-form", SizeFormPage{ActiveTab: "settings", Error: "Label is required", ID: id})
			return
		}
		_, err := a.db.Exec(r.Context(), `UPDATE sizes SET label=$1 WHERE id=$2`, label, id)
		if err != nil {
			render(w, "size-form", SizeFormPage{ActiveTab: "settings", Error: "Size already exists", ID: id, Label: label})
			return
		}
		http.Redirect(w, r, "/settings", http.StatusSeeOther)
		return
	}
	var page SizeFormPage
	err := a.db.QueryRow(r.Context(), `SELECT id, label FROM sizes WHERE id=$1`, id).
		Scan(&page.ID, &page.Label)
	if err == pgx.ErrNoRows {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		httpErr(w, err)
		return
	}
	page.ActiveTab = "settings"
	render(w, "size-form", page)
}

func (a *App) handleSizeDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if _, err := a.db.Exec(r.Context(), `DELETE FROM sizes WHERE id=$1`, id); err != nil {
		httpErr(w, err)
		return
	}
	http.Redirect(w, r, "/settings", http.StatusSeeOther)
}

// ---- Cells ----

func (a *App) cellOptions(r *http.Request) ([]OptionItem, error) {
	return a.queryOptions(r, `SELECT id, label FROM cells ORDER BY id`)
}

func (a *App) handleCellNew(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			httpErr(w, err)
			return
		}
		label := strings.TrimSpace(r.FormValue("label"))
		if label == "" {
			render(w, "cell-form", CellFormPage{ActiveTab: "settings", Error: "Label is required"})
			return
		}
		_, err := a.db.Exec(r.Context(), `INSERT INTO cells (label) VALUES ($1)`, label)
		if err != nil {
			render(w, "cell-form", CellFormPage{ActiveTab: "settings", Error: "Cell already exists"})
			return
		}
		http.Redirect(w, r, "/settings", http.StatusSeeOther)
		return
	}
	render(w, "cell-form", CellFormPage{ActiveTab: "settings"})
}

func (a *App) handleCellEdit(w http.ResponseWriter, r *http.Request) {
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
		label := strings.TrimSpace(r.FormValue("label"))
		if label == "" {
			render(w, "cell-form", CellFormPage{ActiveTab: "settings", Error: "Label is required", ID: id})
			return
		}
		_, err := a.db.Exec(r.Context(), `UPDATE cells SET label=$1 WHERE id=$2`, label, id)
		if err != nil {
			render(w, "cell-form", CellFormPage{ActiveTab: "settings", Error: "Cell already exists", ID: id, Label: label})
			return
		}
		http.Redirect(w, r, "/settings", http.StatusSeeOther)
		return
	}
	var page CellFormPage
	err := a.db.QueryRow(r.Context(), `SELECT id, label FROM cells WHERE id=$1`, id).
		Scan(&page.ID, &page.Label)
	if err == pgx.ErrNoRows {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		httpErr(w, err)
		return
	}
	page.ActiveTab = "settings"
	render(w, "cell-form", page)
}

func (a *App) handleCellDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if _, err := a.db.Exec(r.Context(), `DELETE FROM cells WHERE id=$1`, id); err != nil {
		httpErr(w, err)
		return
	}
	http.Redirect(w, r, "/settings", http.StatusSeeOther)
}

// ---- Checklist Items ----

func (a *App) handleChecklistItemNew(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			httpErr(w, err)
			return
		}
		label := strings.TrimSpace(r.FormValue("label"))
		if label == "" {
			render(w, "checklist-item-form", ChecklistItemFormPage{ActiveTab: "settings", Error: "Label is required", Enabled: true})
			return
		}
		so, _ := strconv.Atoi(r.FormValue("sort_order"))
		enabled := r.FormValue("enabled") == "1"
		if _, err := a.db.Exec(r.Context(),
			`INSERT INTO checklist_items (label, sort_order, enabled) VALUES ($1,$2,$3)`, label, so, enabled); err != nil {
			httpErr(w, err)
			return
		}
		http.Redirect(w, r, "/settings", http.StatusSeeOther)
		return
	}
	render(w, "checklist-item-form", ChecklistItemFormPage{ActiveTab: "settings", Enabled: true})
}

func (a *App) handleChecklistItemEdit(w http.ResponseWriter, r *http.Request) {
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
		label := strings.TrimSpace(r.FormValue("label"))
		if label == "" {
			render(w, "checklist-item-form", ChecklistItemFormPage{ActiveTab: "settings", Error: "Label is required", ID: id})
			return
		}
		so, _ := strconv.Atoi(r.FormValue("sort_order"))
		enabled := r.FormValue("enabled") == "1"
		if _, err := a.db.Exec(r.Context(),
			`UPDATE checklist_items SET label=$1, sort_order=$2, enabled=$3 WHERE id=$4`, label, so, enabled, id); err != nil {
			httpErr(w, err)
			return
		}
		http.Redirect(w, r, "/settings", http.StatusSeeOther)
		return
	}
	var page ChecklistItemFormPage
	err := a.db.QueryRow(r.Context(),
		`SELECT id, label, sort_order, enabled FROM checklist_items WHERE id=$1`, id).
		Scan(&page.ID, &page.Label, &page.SortOrder, &page.Enabled)
	if err == pgx.ErrNoRows {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		httpErr(w, err)
		return
	}
	page.ActiveTab = "settings"
	render(w, "checklist-item-form", page)
}

func (a *App) handleChecklistItemDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if _, err := a.db.Exec(r.Context(), `DELETE FROM checklist_items WHERE id=$1`, id); err != nil {
		httpErr(w, err)
		return
	}
	http.Redirect(w, r, "/settings", http.StatusSeeOther)
}
