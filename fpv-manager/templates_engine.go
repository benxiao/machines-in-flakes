package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
)

// ---- Template engine ----

var pages map[string]*template.Template

var funcMap = template.FuncMap{
	"appVersion": func() string { return appVersion },
	"paletteCSS": func() template.CSS { return template.CSS(paletteCSS()) },
	"themeColor": func(dark bool) string { return paletteHex("bg", dark) },
	"formatPrice": func(cents int) string {
		return fmt.Sprintf("$%.2f", float64(cents)/100)
	},
	// yearBox: all is the session count with quick flights included.
	"yearBox": func(s YearStats, d DroneRef, all int) any {
		return struct {
			S      YearStats
			Drone  DroneRef
			Hidden int
		}{s, d, all - s.Sessions}
	},
	"dash": func(s string) string {
		if s == "" {
			return "—"
		}
		return s
	},
	"badgeClass": func(status string) string {
		switch status {
		case "flying":
			return "badge-flying"
		case "build":
			return "badge-build"
		case "retired":
			return "badge-retired"
		case "repairing":
			return "badge-repairing"
		case "shelved":
			return "badge-shelved"
		case "good":
			return "badge-good"
		case "degraded":
			return "badge-degraded"
		case "dead":
			return "badge-dead"
		case "storage":
			return "badge-storage"
		case "flight":
			return "badge-flight"
		case "maintenance":
			return "badge-maintenance"
		case "crash":
			return "badge-crash"
		case "spare":
			return "badge-spare"
		default:
			return "badge-retired"
		}
	},
	"installed": func(s string) bool {
		return s != ""
	},
	"navGroup": func(tab string) string {
		switch tab {
		case "drones", "stats":
			return "fleet"
		case "log", "weather", "places":
			return "fly"
		case "inventory", "props", "batteries":
			return "parts"
		}
		return tab
	},
	"intStr": func(i int) string {
		return strconv.Itoa(i)
	},
}

func initTemplates() {
	base := template.Must(template.New("base").Funcs(funcMap).Parse(baseTmpl))

	add := func(name, content string) {
		t := template.Must(base.Clone())
		template.Must(t.New("content").Parse(content))
		if pages == nil {
			pages = make(map[string]*template.Template)
		}
		pages[name] = t
	}

	add("drone-list", droneListTmpl)
	add("drone", droneTmpl)
	add("drone-edit", droneEditTmpl)
	add("drone-form", droneFormTmpl)
	add("inventory", inventoryTmpl)
	add("part-form", partFormTmpl)
	add("battery-list", batteryListTmpl)
	add("battery-form", batteryFormTmpl)
	add("prop-list", propListTmpl)
	add("prop-form", propFormTmpl)
	add("log-list", logListTmpl)
	add("field", fieldTmpl)
	add("video-import", videoImportTmpl)
	add("pack", packTmpl)
	add("session-form", sessionFormTmpl)
	add("session-detail", sessionDetailTmpl)
	add("place-list", placeListTmpl)
	add("place-form", placeFormTmpl)
	add("place-detail", placeDetailTmpl)
	add("settings", settingsTmpl)
	add("brand-form", brandFormTmpl)
	add("size-form", sizeFormTmpl)
	add("cell-form", cellFormTmpl)
	add("radio-protocol-form", radioProtocolFormTmpl)
	add("mcu-form", mcuFormTmpl)
	add("checklist-item-form", checklistItemFormTmpl)
	add("telemetry-logger-form", telemetryLoggerFormTmpl)
	add("weather", weatherTmpl)
	add("stats", statsTmpl)
}

func render(w http.ResponseWriter, name string, data any) {
	t, ok := pages[name]
	if !ok {
		http.Error(w, "template not found: "+name, 500)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.Execute(w, data); err != nil {
		log.Printf("render %s: %v", name, err)
	}
}

// ---- CSS ----

const css = `
@font-face { font-family: 'Inter'; src: url(/static/fonts/inter.woff2?v=` + fontVersion + `) format('woff2'); font-weight: 400 700; font-display: swap; }
@font-face { font-family: 'EB Garamond'; src: url(/static/fonts/eb-garamond.woff2?v=` + fontVersion + `) format('woff2'); font-weight: 400; font-display: swap; }
:root {
  --sans: 'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
  --serif: 'EB Garamond', Garamond, Georgia, serif;
}
*, *::before, *::after { box-sizing: border-box; }
button { font-family: inherit; }
body {
  margin: 0;
  font-family: var(--sans);
  font-size: 14px;
  background: var(--bg);
  color: var(--body);
  line-height: 1.5;
}
a { color: var(--accent); text-decoration: none; }
a:hover { text-decoration: underline; }
.topbar {
  background: var(--bg);
  border-bottom: 1px solid var(--line);
  padding: 0 24px;
  display: flex;
  align-items: center;
  gap: 24px;
  position: sticky; top: 0; z-index: 50;
}
.logo { font-family: var(--serif); font-size: 21px; font-weight: 400; letter-spacing: -0.01em; color: var(--ink); white-space: nowrap; display: flex; align-items: center; }
.logo:hover { text-decoration: none; }
.logo-ver { font-family: var(--sans); letter-spacing: 0; font-size: 11px; color: var(--muted); font-weight: 400; margin-left: 6px; }
.topnav { display: flex; flex: 1; align-items: stretch; }
.nav-group { display: flex; }
.nav-group + .nav-group { margin-left: 10px; padding-left: 10px; position: relative; }
.nav-group + .nav-group::before { content: ''; position: absolute; left: 0; top: 15px; bottom: 15px; border-left: 1px solid var(--line); }
.topnav a, .subnav a {
  display: inline-block;
  padding: 14px 12px 12px;
  color: var(--muted);
  border-bottom: 2px solid transparent;
  font-size: 14px;
  white-space: nowrap;
}
.topnav a:hover, .subnav a:hover { color: var(--body); text-decoration: none; }
.topnav a.active, .subnav a.active { color: var(--ink); border-bottom-color: var(--accent); }
.nav-settings { color: var(--muted); display: flex; align-items: center; padding: 8px; border-radius: 6px; }
.nav-settings:hover { color: var(--ink); background: var(--surface-2); }
.nav-settings.active { color: var(--ink); }
.subnav, .bottomnav { display: none; }
main { padding: 24px; max-width: 1400px; margin: 0 auto; }
h2, #drone-name { font-family: var(--serif); font-size: 34px; font-weight: 400; letter-spacing: -0.015em; font-variant-numeric: lining-nums; color: var(--ink); line-height: 1.15; }
h2 { margin: 0 0 4px; }
h3 { font-size: 15px; font-weight: 600; margin: 0 0 12px; color: var(--ink); }
table, .summary, .badge, .drone-card-meta, .muted { font-variant-numeric: tabular-nums; }
.page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
.page-header-left h2 { margin-bottom: 4px; }
.summary { color: var(--muted); font-size: 13px; }
.crumb { display: inline-block; color: var(--muted); font-size: 13px; margin-bottom: 6px; }
/* Tap chips: checkboxes that look like pills (drone pickers). */
.chipset { display: flex; flex-wrap: wrap; gap: 8px; }
.tchip { position: relative; margin: 0; }
.tchip input { position: absolute; opacity: 0; pointer-events: none; }
.tchip span { display: inline-block; padding: 9px 14px; border: 1px solid var(--line); border-radius: 20px; background: var(--surface); color: var(--body); cursor: pointer; font-size: 14px; user-select: none; }
.tchip input:checked + span { background: color-mix(in srgb, var(--accent) 15%, transparent); border-color: var(--accent); color: var(--ink); }
.tchip input:focus-visible + span { outline: 2px solid var(--accent); outline-offset: 2px; }
.add-link { color: var(--muted); font-size: 13px; border-bottom: 1px dashed var(--line); }
.add-link:hover { color: var(--accent); border-bottom-color: var(--accent); text-decoration: none; }
details.checklist > summary { cursor: pointer; list-style: none; }
details.checklist > summary::-webkit-details-marker { display: none; }
details.checklist > summary::before { content: "▸"; color: var(--muted); display: inline-block; width: 14px; transition: transform .15s; }
details.checklist[open] > summary::before { transform: rotate(90deg); }
.stepper { display: inline-flex; align-items: center; border: 1px solid var(--line); border-radius: 6px; overflow: hidden; }
.stepper button { background: var(--surface-2); border: none; color: var(--muted); width: 24px; height: 24px; cursor: pointer; font-size: 14px; line-height: 1; padding: 0; }
.stepper button:hover { color: var(--ink); background: var(--surface-3); }
.stepper b { min-width: 26px; text-align: center; font-weight: 500; color: var(--body); }
.avail-pos { color: var(--ok); font-weight: 500; }
.avail-neg { color: var(--bad); font-weight: 600; }
@media (pointer: coarse) { .stepper button { width: 32px; height: 32px; } }
.warn-banner { background: color-mix(in srgb, var(--warn) 10%, transparent); border: 1px solid color-mix(in srgb, var(--warn) 40%, transparent); color: var(--warn); border-radius: 8px; padding: 10px 14px; margin-bottom: 20px; font-size: 13px; }
.warn-banner summary { cursor: pointer; }
.warn-banner ul { margin: 8px 0 0; padding-left: 20px; color: var(--body); }
.bin { background: var(--surface); border: 1px solid var(--line); border-radius: 12px; padding: 12px 16px; margin-bottom: 28px; }
.bin > summary { cursor: pointer; display: flex; flex-wrap: wrap; gap: 4px 12px; align-items: baseline; }
.bin-title { font-weight: 600; color: var(--ink); }
.bin-verdict { color: var(--muted); font-size: 13px; }
.bin-verdict b { color: var(--ok); }
.bin-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(170px, 1fr)); gap: 10px; margin-top: 12px; }
.bin-cat { border: 1px solid var(--line-soft); border-radius: 8px; padding: 8px 10px; }
.bin-cat.empty { border-color: color-mix(in srgb, var(--bad) 40%, transparent); }
.bin-cat-h { font-size: 12px; text-transform: uppercase; letter-spacing: .4px; color: var(--muted); margin-bottom: 4px; display: flex; justify-content: space-between; }
.bin-cat.empty .bin-cat-h span { color: var(--bad); }
.bin-item { font-size: 13px; }
.packchips { display: flex; flex-wrap: wrap; gap: 4px; }
.packchip { display: inline-block; min-width: 24px; text-align: center; padding: 1px 6px; border-radius: 10px; font-size: 11px; font-weight: 600; border: 1px solid var(--line); color: var(--body); }
.packchip:hover { text-decoration: none; border-color: var(--accent); }
.packchip.storage { background: color-mix(in srgb, var(--muted) 12%, transparent); }
.packchip.charged { background: color-mix(in srgb, var(--ok) 18%, transparent); border-color: color-mix(in srgb, var(--ok) 50%, transparent); color: var(--ok); }
.packchip.empty { background: color-mix(in srgb, var(--bad) 12%, transparent); border-color: color-mix(in srgb, var(--bad) 45%, transparent); color: var(--bad); }
.packchip.attn { box-shadow: 0 0 0 2px color-mix(in srgb, var(--warn) 70%, transparent); }
.crumb:hover { color: var(--accent); text-decoration: none; }
table { width: 100%; border-collapse: collapse; }
th {
  text-align: left;
  padding: 8px 12px;
  background: var(--surface);
  border-bottom: 1px solid var(--line);
  color: var(--muted);
  font-weight: 500;
  font-size: 12px;
  text-transform: uppercase;
  letter-spacing: 0.5px;
  white-space: nowrap;
}
td {
  padding: 9px 12px;
  border-bottom: 1px solid var(--line-soft);
  vertical-align: middle;
}
tr:last-child td { border-bottom: none; }
/* A list row opened by one real link, stretched over the row. Controls in the
   row sit above it. */
tr:has(.row-link) { position: relative; }
.row-link { color: inherit; font-weight: 500; }
.row-link:hover { text-decoration: none; }
.row-link::after { content: ""; position: absolute; inset: 0; z-index: 1; }
.row-link:focus-visible { outline: none; }
.row-link:focus-visible::after { outline: 2px solid var(--accent); outline-offset: -2px; }
tr:has(.row-link) :is(.stepper, .packchips, img) { position: relative; z-index: 2; }
/* Links that look like pills: filters and short lists. */
.linkchips { display: flex; flex-wrap: wrap; gap: 8px; }
.linkchip { display: inline-flex; align-items: center; min-height: 34px; padding: 5px 13px; border: 1px solid var(--line); border-radius: 20px; background: var(--surface); color: var(--body); font-size: 13px; white-space: nowrap; }
.linkchip:hover { text-decoration: none; background: var(--surface-2); color: var(--ink); }
.linkchip.active { background: color-mix(in srgb, var(--accent) 15%, transparent); border-color: var(--accent); color: var(--ink); }
.only-mobile { display: none; }
tr:hover td { background: var(--surface); }
tr.low-stock td { background: color-mix(in srgb, var(--bad) 6%, transparent); }
tr.low-stock:hover td { background: color-mix(in srgb, var(--bad) 12%, transparent); }
tr.retired td { opacity: 0.5; }
.badge {
  display: inline-block;
  padding: 2px 8px;
  border-radius: 12px;
  font-size: 12px;
  font-weight: 500;
  white-space: nowrap;
}
.badge-flying     { background: color-mix(in srgb, var(--ok) 15%, transparent);  color: var(--ok); border: 1px solid color-mix(in srgb, var(--ok) 40%, transparent); }
.badge-build      { background: color-mix(in srgb, var(--warn) 15%, transparent); color: var(--warn); border: 1px solid color-mix(in srgb, var(--warn) 40%, transparent); }
.badge-retired    { background: color-mix(in srgb, var(--muted) 15%, transparent);color: var(--muted); border: 1px solid color-mix(in srgb, var(--muted) 40%, transparent); }
.badge-repairing  { background: color-mix(in srgb, var(--bad) 15%, transparent);  color: var(--bad); border: 1px solid color-mix(in srgb, var(--bad) 40%, transparent); }
.badge-good       { background: color-mix(in srgb, var(--ok) 15%, transparent);  color: var(--ok); border: 1px solid color-mix(in srgb, var(--ok) 40%, transparent); }
.badge-degraded   { background: color-mix(in srgb, var(--warn) 15%, transparent); color: var(--warn); border: 1px solid color-mix(in srgb, var(--warn) 40%, transparent); }
.badge-dead       { background: color-mix(in srgb, var(--bad) 15%, transparent);  color: var(--bad); border: 1px solid color-mix(in srgb, var(--bad) 40%, transparent); }
.badge-storage    { background: color-mix(in srgb, var(--muted) 15%, transparent);color: var(--muted); border: 1px solid color-mix(in srgb, var(--muted) 40%, transparent); }
.badge-flight     { background: color-mix(in srgb, var(--info) 15%, transparent); color: var(--info); border: 1px solid color-mix(in srgb, var(--info) 40%, transparent); }
.badge-maintenance{ background: color-mix(in srgb, var(--warn) 15%, transparent); color: var(--warn); border: 1px solid color-mix(in srgb, var(--warn) 40%, transparent); }
.badge-crash      { background: color-mix(in srgb, var(--bad) 15%, transparent);  color: var(--bad); border: 1px solid color-mix(in srgb, var(--bad) 40%, transparent); }
.badge-shelved    { background: color-mix(in srgb, var(--shelved) 10%, transparent); color: var(--shelved); border: 1px solid color-mix(in srgb, var(--shelved) 35%, transparent); }
.badge-spare      { background: color-mix(in srgb, var(--ok) 15%, transparent);  color: var(--ok); border: 1px solid color-mix(in srgb, var(--ok) 40%, transparent); }
.btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 7px 15px;
  border-radius: 8px;
  font-size: 13px;
  font-weight: 500;
  border: 1px solid var(--line-input);
  background: var(--bg);
  color: var(--ink);
  cursor: pointer;
  text-decoration: none;
  line-height: 1.4;
}
.btn-primary { background: var(--primary); border-color: var(--primary); color: var(--on-primary); }
.btn-primary:hover { background: var(--primary-hover); text-decoration: none; color: var(--on-primary); }
.btn-secondary { background: var(--bg); border-color: var(--line-input); color: var(--ink); }
.btn-secondary:hover { background: var(--surface-2); border-color: var(--line-input); text-decoration: none; color: var(--ink); }
.btn:disabled { opacity: 0.35; cursor: not-allowed; }
.btn-sm { padding: 3px 10px; font-size: 12px; }
.btn-edit { background: transparent; border-color: var(--line); color: var(--body); }
.btn-edit:hover { background: var(--surface-2); text-decoration: none; color: var(--body); }
.btn-danger { background: transparent; border-color: color-mix(in srgb, var(--bad) 40%, transparent); color: var(--bad); }
.btn-danger:hover { background: color-mix(in srgb, var(--bad) 10%, transparent); text-decoration: none; }
.btn-cancel { background: transparent; border-color: var(--line); color: var(--muted); }
.btn-cancel:hover { background: var(--surface-2); text-decoration: none; color: var(--body); }
form.inline { display: inline; margin: 0; }
.section { margin-bottom: 40px; }
.section-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 12px; }
.section-header h3 { margin: 0; }
.table-wrap { border: 1px solid var(--line); border-radius: 12px; overflow-x: auto; }
.form-page { max-width: 580px; }
.form-group { margin-bottom: 16px; }
label { display: block; font-size: 13px; color: var(--muted); margin-bottom: 4px; }
input[type=text], input[type=number], input[type=date], input[type=datetime-local], select, textarea {
  width: 100%;
  padding: 7px 10px;
  background: var(--bg);
  border: 1px solid var(--line-input);
  border-radius: 8px;
  color: var(--ink);
  font-size: 14px;
  font-family: inherit;
}
input:focus, select:focus, textarea:focus {
  outline: none;
  border-color: var(--primary);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--primary) 18%, transparent);
}
:is(a, button, summary):focus-visible { outline: 2px solid var(--primary); outline-offset: 2px; }
input[type=checkbox], input[type=radio] { accent-color: var(--primary); }
textarea { min-height: 80px; resize: vertical; }
.form-row { display: flex; gap: 16px; }
.form-row .form-group { flex: 1; min-width: 0; }
.form-actions { display: flex; gap: 8px; margin-top: 24px; align-items: center; }
.error-box {
  color: var(--bad);
  font-size: 13px;
  margin-bottom: 16px;
  padding: 10px 14px;
  background: color-mix(in srgb, var(--bad) 10%, transparent);
  border-radius: 6px;
  border: 1px solid color-mix(in srgb, var(--bad) 30%, transparent);
}
.muted { color: var(--muted); }
hr { border: none; border-top: 1px solid var(--line); margin: 32px 0; }
.battery-checks { display: flex; flex-wrap: wrap; gap: 8px; }
.battery-check {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 10px;
  border: 1px solid var(--line);
  border-radius: 6px;
  cursor: pointer;
  font-size: 13px;
}
.battery-check:hover { border-color: var(--accent); background: var(--surface); }
.battery-check input[type=checkbox] { margin: 0; cursor: pointer; }
.actions-cell { white-space: nowrap; text-align: right; }
.installed-badge {
  font-size: 12px;
  color: var(--info);
}
.upload-form { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; }
#drone-name { field-sizing: content; }
#drone-name:focus { box-shadow: none; border-bottom-color: var(--accent) !important; }
@media (max-width: 640px) {
  main { padding: 12px; }
  main { padding-bottom: calc(76px + env(safe-area-inset-bottom)); }
  .topbar { padding: 10px 16px; position: static; }
  .topnav, .nav-settings { display: none; }
  h2, #drone-name { font-size: 29px; }
  .subnav { display: flex; background: var(--bg); border-bottom: 1px solid var(--line); padding: 0 8px; position: sticky; top: 0; z-index: 50; }
  .subnav a { flex: 1; text-align: center; padding: 11px 8px 9px; }
  .bottomnav {
    display: flex; position: fixed; left: 0; right: 0; bottom: 0; z-index: 60;
    background: var(--bg); border-top: 1px solid var(--line);
    padding-bottom: env(safe-area-inset-bottom);
  }
  .bottomnav a { flex: 1; display: flex; flex-direction: column; align-items: center; gap: 2px; padding: 8px 0 6px; color: var(--muted); font-size: 11px; }
  .bottomnav a:hover { text-decoration: none; }
  .bottomnav a.active { color: var(--accent); }
  .page-header { flex-wrap: wrap; gap: 10px; }
  .section-header { flex-wrap: wrap; gap: 8px; }
  .form-row { flex-direction: column; gap: 0; }
  .form-page { max-width: 100%; }
  .form-actions { flex-wrap: wrap; }
  .form-row .form-group[style*="max-width"] { max-width: 100% !important; }
  .btn { min-height: 44px; padding: 10px 16px; }
  .btn-sm { min-height: 36px; padding: 6px 12px; font-size: 13px; }
  .dle-entry-row { flex-direction: column !important; }
  .dle-entry-btns { align-self: flex-end; }
  .media-card-header { flex-wrap: wrap; gap: 8px; }
  .drone-cols { grid-template-columns: 1fr !important; }
  #drone-name { width: 100%; min-width: 0; box-sizing: border-box; }
  .drone-motor-row { flex-wrap: wrap; }
  .hide-mobile { display: none !important; }
  .only-mobile { display: block; }
  .linkchip { min-height: 40px; padding: 8px 15px; font-size: 14px; }
}
`

// ---- Base template ----

const baseTmpl = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">
<meta name="theme-color" media="(prefers-color-scheme: light)" content="{{themeColor false}}">
<meta name="theme-color" media="(prefers-color-scheme: dark)" content="{{themeColor true}}">
<link rel="preload" href="/static/fonts/inter.woff2?v=` + fontVersion + `" as="font" type="font/woff2" crossorigin>
<title>FPV Manager v{{appVersion}}</title>
<link rel="icon" type="image/svg+xml" href="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 32 32'%3E%3Cline x1='16' y1='16' x2='5' y2='5' stroke='%23c4694d' stroke-width='2.5' stroke-linecap='round'/%3E%3Cline x1='16' y1='16' x2='27' y2='5' stroke='%23c4694d' stroke-width='2.5' stroke-linecap='round'/%3E%3Cline x1='16' y1='16' x2='5' y2='27' stroke='%23c4694d' stroke-width='2.5' stroke-linecap='round'/%3E%3Cline x1='16' y1='16' x2='27' y2='27' stroke='%23c4694d' stroke-width='2.5' stroke-linecap='round'/%3E%3Ccircle cx='5' cy='5' r='4' fill='%23c4694d'/%3E%3Ccircle cx='27' cy='5' r='4' fill='%23c4694d'/%3E%3Ccircle cx='5' cy='27' r='4' fill='%23c4694d'/%3E%3Ccircle cx='27' cy='27' r='4' fill='%23c4694d'/%3E%3Ccircle cx='16' cy='16' r='3.5' fill='%23c4694d'/%3E%3C/svg%3E">
<style>{{paletteCSS}}` + css + `</style>
</head>
<body>
<header class="topbar">
  <a href="/drones" class="logo"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32" width="20" height="20" style="vertical-align:-4px;margin-right:6px"><line x1="16" y1="16" x2="5" y2="5" style="stroke:var(--accent)" stroke-width="2.5" stroke-linecap="round"/><line x1="16" y1="16" x2="27" y2="5" style="stroke:var(--accent)" stroke-width="2.5" stroke-linecap="round"/><line x1="16" y1="16" x2="5" y2="27" style="stroke:var(--accent)" stroke-width="2.5" stroke-linecap="round"/><line x1="16" y1="16" x2="27" y2="27" style="stroke:var(--accent)" stroke-width="2.5" stroke-linecap="round"/><circle cx="5" cy="5" r="4" style="fill:var(--accent)"/><circle cx="27" cy="5" r="4" style="fill:var(--accent)"/><circle cx="5" cy="27" r="4" style="fill:var(--accent)"/><circle cx="27" cy="27" r="4" style="fill:var(--accent)"/><circle cx="16" cy="16" r="3.5" style="fill:var(--accent)"/></svg>FPV Manager <span class="logo-ver">v{{appVersion}}</span></a>
  <nav class="topnav">
    <span class="nav-group">
      <a href="/drones" {{if eq .ActiveTab "drones"}}class="active"{{end}}>Drones</a>
      <a href="/stats" {{if eq .ActiveTab "stats"}}class="active"{{end}}>Stats</a>
    </span>
    <span class="nav-group">
      <a href="/log" {{if eq .ActiveTab "log"}}class="active"{{end}}>Log</a>
      <a href="/weather" {{if eq .ActiveTab "weather"}}class="active"{{end}}>Weather</a>
      <a href="/places" {{if eq .ActiveTab "places"}}class="active"{{end}}>Places</a>
    </span>
    <span class="nav-group">
      <a href="/inventory" {{if eq .ActiveTab "inventory"}}class="active"{{end}}>Inventory</a>
      <a href="/props" {{if eq .ActiveTab "props"}}class="active"{{end}}>Props</a>
      <a href="/batteries" {{if eq .ActiveTab "batteries"}}class="active"{{end}}>Batteries</a>
    </span>
  </nav>
  <a href="/settings" class="nav-settings{{if eq .ActiveTab "settings"}} active{{end}}" title="Settings" aria-label="Settings"><svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><line x1="4" y1="6" x2="20" y2="6"/><line x1="4" y1="12" x2="20" y2="12"/><line x1="4" y1="18" x2="20" y2="18"/><circle cx="9" cy="6" r="2.2" style="fill:var(--bg)"/><circle cx="15" cy="12" r="2.2" style="fill:var(--bg)"/><circle cx="7" cy="18" r="2.2" style="fill:var(--bg)"/></svg></a>
</header>
{{$g := navGroup .ActiveTab}}
{{if eq $g "fleet"}}<nav class="subnav"><a href="/drones" {{if eq .ActiveTab "drones"}}class="active"{{end}}>Drones</a><a href="/stats" {{if eq .ActiveTab "stats"}}class="active"{{end}}>Stats</a></nav>
{{else if eq $g "fly"}}<nav class="subnav"><a href="/log" {{if eq .ActiveTab "log"}}class="active"{{end}}>Log</a><a href="/weather" {{if eq .ActiveTab "weather"}}class="active"{{end}}>Weather</a><a href="/places" {{if eq .ActiveTab "places"}}class="active"{{end}}>Places</a></nav>
{{else if eq $g "parts"}}<nav class="subnav"><a href="/inventory" {{if eq .ActiveTab "inventory"}}class="active"{{end}}>Inventory</a><a href="/props" {{if eq .ActiveTab "props"}}class="active"{{end}}>Props</a><a href="/batteries" {{if eq .ActiveTab "batteries"}}class="active"{{end}}>Batteries</a></nav>
{{end}}
<nav class="bottomnav">
  <a href="/drones" {{if eq $g "fleet"}}class="active"{{end}}><svg viewBox="0 0 32 32" width="22" height="22" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round"><line x1="16" y1="16" x2="7" y2="7"/><line x1="16" y1="16" x2="25" y2="7"/><line x1="16" y1="16" x2="7" y2="25"/><line x1="16" y1="16" x2="25" y2="25"/><circle cx="7" cy="7" r="3.5"/><circle cx="25" cy="7" r="3.5"/><circle cx="7" cy="25" r="3.5"/><circle cx="25" cy="25" r="3.5"/></svg><span>Fleet</span></a>
  <a href="/log" {{if eq $g "fly"}}class="active"{{end}}><svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="4" y="3" width="16" height="18" rx="2"/><line x1="8" y1="8" x2="16" y2="8"/><line x1="8" y1="12" x2="16" y2="12"/><line x1="8" y1="16" x2="13" y2="16"/></svg><span>Fly</span></a>
  <a href="/inventory" {{if eq $g "parts"}}class="active"{{end}}><svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round"><path d="M12 2 21 7v10l-9 5-9-5V7z"/><path d="M3 7l9 5 9-5M12 12v10"/></svg><span>Parts</span></a>
  <a href="/settings" {{if eq $g "settings"}}class="active"{{end}}><svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><line x1="4" y1="6" x2="20" y2="6"/><line x1="4" y1="12" x2="20" y2="12"/><line x1="4" y1="18" x2="20" y2="18"/><circle cx="9" cy="6" r="2.2" style="fill:var(--bg)"/><circle cx="15" cy="12" r="2.2" style="fill:var(--bg)"/><circle cx="7" cy="18" r="2.2" style="fill:var(--bg)"/></svg><span>Settings</span></a>
</nav>
<main>
{{template "content" .}}
</main>
<div id="lightbox" style="display:none;position:fixed;inset:0;background:rgba(0,0,0,.85);z-index:9999;align-items:center;justify-content:center" onclick="closeLightbox()">
  <img id="lightbox-img" src="" style="max-width:90vw;max-height:90vh;border-radius:8px;object-fit:contain;box-shadow:0 8px 40px rgba(0,0,0,.6)">
</div>
<script>
function openLightbox(src){var lb=document.getElementById('lightbox');document.getElementById('lightbox-img').src=src;lb.style.display='flex';}
function closeLightbox(){document.getElementById('lightbox').style.display='none';}
document.addEventListener('keydown',function(e){if(e.key==='Escape')closeLightbox();});
// Hide columns that are empty ("—" or blank) in every body row.
document.querySelectorAll('table.hide-empty-cols').forEach(function(t){
  var rows=t.tBodies[0]?Array.from(t.tBodies[0].rows).filter(function(r){return !r.classList.contains('group-row');}):[]; if(!rows.length)return;
  var heads=t.tHead?t.tHead.rows[0].cells:[];
  for(var i=heads.length-1;i>=0;i--){
    var empty=rows.every(function(r){var c=r.cells[i];if(!c)return true;var v=c.textContent.trim();return (v===''||v==='—')&&!c.querySelector('img,svg,input,button,select,form');});
    if(empty){heads[i].style.display='none';rows.forEach(function(r){if(r.cells[i])r.cells[i].style.display='none';});}
  }
});
// Owned −/+ stepper: POST ±1 to the item's adjust URL and update the row in place.
function adjCount(btn, n) {
  var st = btn.closest('.stepper'), b = st.querySelector('b');
  var owned = Math.max(0, parseInt(b.textContent, 10) + n);
  fetch(st.dataset.url, {method: 'POST', body: new URLSearchParams({count: n}), redirect: 'manual'}).then(function(){
    b.textContent = owned;
    var av = btn.closest('tr').querySelector('.avail-cell');
    if (av) {
      var a = owned - parseInt(av.dataset.installed, 10);
      av.innerHTML = a > 0 ? '<span class="avail-pos">'+a+'</span>' : a < 0 ? '<span class="avail-neg" title="More installed than owned — check Owned">'+a+'</span>' : '<span class="muted">0</span>';
    }
  }).catch(function(e){ alert('Update failed: ' + e); });
}
document.addEventListener('submit', function(e) {
  var action = e.target.getAttribute('action') || '';
  if (action.indexOf('/delete') !== -1) {
    if (!confirm('Are you sure you want to delete this? This cannot be undone.')) {
      e.preventDefault();
    }
  }
});
</script>
</body>
</html>`
