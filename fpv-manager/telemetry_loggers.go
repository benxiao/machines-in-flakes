package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"net"
	"net/http"
	"strings"
	"time"
)

// ---- Telemetry loggers (Settings) ----

type TelemetryLogger struct {
	ID       int
	Name     string
	DeviceID string
	Firmware string
	LastSeen string
	Flights  int
}

type TelemetryLoggerFormPage struct {
	ActiveTab string
	Error     string
	ID        int
	Name      string
	Token     string // set once, right after creating the logger
	BaseURL   string
}

// newLoggerToken returns a 120-bit token that is easy to type on a phone:
// lowercase letters and the digits 2-7.
func newLoggerToken() (string, error) {
	b := make([]byte, 15)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return strings.ToLower(base32.StdEncoding.EncodeToString(b)), nil
}

// loggerBaseURL is the address to enter on the logger. The LAN address the
// browser connected to is preferred, as the logger may not resolve host names.
func loggerBaseURL(local net.Addr, host string) string {
	if ta, ok := local.(*net.TCPAddr); ok {
		if ip := ta.IP.To4(); ip != nil && ip.IsPrivate() {
			return "http://" + (&net.TCPAddr{IP: ip, Port: ta.Port}).String()
		}
	}
	return "http://" + host
}

func (a *App) telemetryLoggers(r *http.Request) ([]TelemetryLogger, error) {
	rows, err := a.db.Query(r.Context(), `
		SELECT l.id, l.name, l.device_id, l.firmware, l.last_seen_at,
		       (SELECT count(*) FROM telemetry_flights f WHERE f.logger_id=l.id AND f.stored_at IS NOT NULL)
		FROM telemetry_loggers l ORDER BY l.name, l.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TelemetryLogger
	for rows.Next() {
		var l TelemetryLogger
		var seen *time.Time
		if err := rows.Scan(&l.ID, &l.Name, &l.DeviceID, &l.Firmware, &seen, &l.Flights); err != nil {
			return nil, err
		}
		if seen != nil {
			l.LastSeen = seen.Local().Format("2 Jan 2006 15:04")
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (a *App) handleTelemetryLoggerNew(w http.ResponseWriter, r *http.Request) {
	page := TelemetryLoggerFormPage{ActiveTab: "settings"}
	if r.Method != http.MethodPost {
		render(w, "telemetry-logger-form", page)
		return
	}
	page.Name = strings.TrimSpace(r.FormValue("name"))
	if page.Name == "" {
		page.Error = "Name is required"
		render(w, "telemetry-logger-form", page)
		return
	}
	token, err := newLoggerToken()
	if err != nil {
		httpErr(w, err)
		return
	}
	sum := sha256.Sum256([]byte(token))
	if err := a.db.QueryRow(r.Context(),
		`INSERT INTO telemetry_loggers (name,token_sha256) VALUES ($1,$2) RETURNING id`,
		page.Name, sum[:]).Scan(&page.ID); err != nil {
		httpErr(w, err)
		return
	}
	page.Token = token
	local, _ := r.Context().Value(http.LocalAddrContextKey).(net.Addr)
	page.BaseURL = loggerBaseURL(local, r.Host)
	w.Header().Set("Cache-Control", "no-store")
	render(w, "telemetry-logger-form", page)
}

func (a *App) handleTelemetryLoggerEdit(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	page := TelemetryLoggerFormPage{ActiveTab: "settings", ID: id}
	if r.Method == http.MethodPost {
		page.Name = strings.TrimSpace(r.FormValue("name"))
		if page.Name == "" {
			page.Error = "Name is required"
			render(w, "telemetry-logger-form", page)
			return
		}
		if _, err := a.db.Exec(r.Context(), `UPDATE telemetry_loggers SET name=$2 WHERE id=$1`, id, page.Name); err != nil {
			httpErr(w, err)
			return
		}
		http.Redirect(w, r, "/settings", http.StatusSeeOther)
		return
	}
	if err := a.db.QueryRow(r.Context(), `SELECT name FROM telemetry_loggers WHERE id=$1`, id).Scan(&page.Name); err != nil {
		http.NotFound(w, r)
		return
	}
	render(w, "telemetry-logger-form", page)
}

// handleTelemetryLoggerDelete revokes the logger's token. Its flights stay.
func (a *App) handleTelemetryLoggerDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if _, err := a.db.Exec(r.Context(), `DELETE FROM telemetry_loggers WHERE id=$1`, id); err != nil {
		httpErr(w, err)
		return
	}
	http.Redirect(w, r, "/settings", http.StatusSeeOther)
}
