package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func (a *App) handleDronePhotoUpload(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoUpload(w, r, "drone_photos", "drone_id", "/drones/%d/edit")
}
func (a *App) handleDronePhotoServe(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoServe(w, r, "drone_photos")
}
func (a *App) handleDronePhotoDelete(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoDelete(w, r, "drone_photos", "drone_id", "/drones/%d/edit")
}
func (a *App) handleDronePhotoNote(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoNote(w, r, "drone_photos", "drone_id", "/drones/%d/edit")
}

// ---- Item photo helpers ----

func (a *App) itemPhotoUpload(w http.ResponseWriter, r *http.Request, table, fkCol, redirectFmt string) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	ctx := r.Context()
	if err := r.ParseMultipartForm(256 << 20); err != nil {
		httpErr(w, err)
		return
	}
	file, header, err := r.FormFile("photo")
	if err != nil {
		http.Redirect(w, r, fmt.Sprintf(redirectFmt, id), http.StatusSeeOther)
		return
	}
	defer file.Close()

	ext := filepath.Ext(header.Filename)
	filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	dst := filepath.Join(a.videoDir, filename)
	out, err := os.Create(dst)
	if err != nil {
		httpErr(w, err)
		return
	}
	if _, err := io.Copy(out, file); err != nil {
		out.Close()
		os.Remove(dst)
		httpErr(w, err)
		return
	}
	out.Close()

	_, err = a.db.Exec(ctx,
		`INSERT INTO `+table+` (`+fkCol+`,filename,original_name) VALUES ($1,$2,$3)`,
		id, filename, header.Filename)
	if err != nil {
		os.Remove(dst)
		httpErr(w, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf(redirectFmt, id), http.StatusSeeOther)
}

func (a *App) itemPhotoServe(w http.ResponseWriter, r *http.Request, table string) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	var filename string
	err := a.db.QueryRow(r.Context(), `SELECT filename FROM `+table+` WHERE id=$1`, id).Scan(&filename)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, filepath.Join(a.videoDir, filename))
}

func (a *App) itemPhotoDelete(w http.ResponseWriter, r *http.Request, table, fkCol, redirectFmt string) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	ctx := r.Context()
	var filename string
	var itemID int
	err := a.db.QueryRow(ctx,
		`SELECT `+fkCol+`,filename FROM `+table+` WHERE id=$1`, id).Scan(&itemID, &filename)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	a.db.Exec(ctx, `DELETE FROM `+table+` WHERE id=$1`, id)
	os.Remove(filepath.Join(a.videoDir, filename))
	http.Redirect(w, r, fmt.Sprintf(redirectFmt, itemID), http.StatusSeeOther)
}

func (a *App) itemPhotoNote(w http.ResponseWriter, r *http.Request, table, fkCol, redirectFmt string) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	ctx := r.Context()
	if err := r.ParseForm(); err != nil {
		httpErr(w, err)
		return
	}
	var itemID int
	err := a.db.QueryRow(ctx, `SELECT `+fkCol+` FROM `+table+` WHERE id=$1`, id).Scan(&itemID)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	a.db.Exec(ctx, `UPDATE `+table+` SET notes=$1 WHERE id=$2`, r.FormValue("notes"), id)
	http.Redirect(w, r, fmt.Sprintf(redirectFmt, itemID), http.StatusSeeOther)
}

// ---- Frame photos ----

func (a *App) handleFramePhotoUpload(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoUpload(w, r, "frame_photos", "frame_id", "/frames/%d/edit")
}
func (a *App) handleFramePhotoServe(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoServe(w, r, "frame_photos")
}
func (a *App) handleFramePhotoDelete(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoDelete(w, r, "frame_photos", "frame_id", "/frames/%d/edit")
}
func (a *App) handleFramePhotoNote(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoNote(w, r, "frame_photos", "frame_id", "/frames/%d/edit")
}

// ---- FC photos ----

func (a *App) handleFCPhotoUpload(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoUpload(w, r, "fc_photos", "fc_id", "/fcs/%d/edit")
}
func (a *App) handleFCPhotoServe(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoServe(w, r, "fc_photos")
}
func (a *App) handleFCPhotoDelete(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoDelete(w, r, "fc_photos", "fc_id", "/fcs/%d/edit")
}
func (a *App) handleFCPhotoNote(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoNote(w, r, "fc_photos", "fc_id", "/fcs/%d/edit")
}

// ---- ESC photos ----

func (a *App) handleESCPhotoUpload(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoUpload(w, r, "esc_photos", "esc_id", "/escs/%d/edit")
}
func (a *App) handleESCPhotoServe(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoServe(w, r, "esc_photos")
}
func (a *App) handleESCPhotoDelete(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoDelete(w, r, "esc_photos", "esc_id", "/escs/%d/edit")
}
func (a *App) handleESCPhotoNote(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoNote(w, r, "esc_photos", "esc_id", "/escs/%d/edit")
}

// ---- Motor photos ----

func (a *App) handleMotorPhotoUpload(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoUpload(w, r, "motor_photos", "motor_id", "/motors/%d/edit")
}
func (a *App) handleMotorPhotoServe(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoServe(w, r, "motor_photos")
}
func (a *App) handleMotorPhotoDelete(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoDelete(w, r, "motor_photos", "motor_id", "/motors/%d/edit")
}
func (a *App) handleMotorPhotoNote(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoNote(w, r, "motor_photos", "motor_id", "/motors/%d/edit")
}

// ---- VTX photos ----

func (a *App) handleVTXPhotoUpload(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoUpload(w, r, "vtx_photos", "vtx_id", "/vtx/%d/edit")
}
func (a *App) handleVTXPhotoServe(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoServe(w, r, "vtx_photos")
}
func (a *App) handleVTXPhotoDelete(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoDelete(w, r, "vtx_photos", "vtx_id", "/vtx/%d/edit")
}
func (a *App) handleVTXPhotoNote(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoNote(w, r, "vtx_photos", "vtx_id", "/vtx/%d/edit")
}

// ---- GPS photos ----

func (a *App) handleGPSPhotoUpload(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoUpload(w, r, "gps_photos", "gps_id", "/gps/%d/edit")
}
func (a *App) handleGPSPhotoServe(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoServe(w, r, "gps_photos")
}
func (a *App) handleGPSPhotoDelete(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoDelete(w, r, "gps_photos", "gps_id", "/gps/%d/edit")
}
func (a *App) handleGPSPhotoNote(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoNote(w, r, "gps_photos", "gps_id", "/gps/%d/edit")
}

// ---- RX photos ----

func (a *App) handleRXPhotoUpload(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoUpload(w, r, "rx_photos", "rx_id", "/rx/%d/edit")
}
func (a *App) handleRXPhotoServe(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoServe(w, r, "rx_photos")
}
func (a *App) handleRXPhotoDelete(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoDelete(w, r, "rx_photos", "rx_id", "/rx/%d/edit")
}
func (a *App) handleRXPhotoNote(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoNote(w, r, "rx_photos", "rx_id", "/rx/%d/edit")
}

// ---- Battery photos ----

func (a *App) handleBatteryPhotoUpload(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoUpload(w, r, "battery_photos", "battery_id", "/batteries/%d/edit")
}
func (a *App) handleBatteryPhotoServe(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoServe(w, r, "battery_photos")
}
func (a *App) handleBatteryPhotoDelete(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoDelete(w, r, "battery_photos", "battery_id", "/batteries/%d/edit")
}
func (a *App) handleBatteryPhotoNote(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoNote(w, r, "battery_photos", "battery_id", "/batteries/%d/edit")
}

// ---- Prop photos ----

func (a *App) handlePropPhotoUpload(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoUpload(w, r, "prop_photos", "prop_id", "/props/%d/edit")
}
func (a *App) handlePropPhotoServe(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoServe(w, r, "prop_photos")
}
func (a *App) handlePropPhotoDelete(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoDelete(w, r, "prop_photos", "prop_id", "/props/%d/edit")
}
func (a *App) handlePropPhotoNote(w http.ResponseWriter, r *http.Request) {
	a.itemPhotoNote(w, r, "prop_photos", "prop_id", "/props/%d/edit")
}

func (a *App) fetchItemPhotos(ctx context.Context, table, fkCol string, id int) []DronePhotoRow {
	rows, err := a.db.Query(ctx,
		`SELECT id, original_name, notes FROM `+table+` WHERE `+fkCol+`=$1 ORDER BY created_at`, id)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var photos []DronePhotoRow
	for rows.Next() {
		var p DronePhotoRow
		if rows.Scan(&p.ID, &p.OriginalName, &p.Notes) == nil {
			photos = append(photos, p)
		}
	}
	return photos
}
