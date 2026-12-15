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
	"formatPrice": func(cents int) string {
		return fmt.Sprintf("$%.2f", float64(cents)/100)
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
*, *::before, *::after { box-sizing: border-box; }
body {
  margin: 0;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
  font-size: 14px;
  background: #0d1117;
  color: #c9d1d9;
  line-height: 1.5;
}
a { color: #58a6ff; text-decoration: none; }
a:hover { text-decoration: underline; }
.topbar {
  background: #161b22;
  border-bottom: 1px solid #30363d;
  padding: 0 24px;
  display: flex;
  align-items: center;
  gap: 24px;
  position: sticky; top: 0; z-index: 50;
}
.logo { font-size: 16px; font-weight: 600; color: #f0f6fc; white-space: nowrap; display: flex; align-items: center; }
.logo:hover { text-decoration: none; }
.logo-ver { font-size: 11px; opacity: 0.45; font-weight: 400; margin-left: 6px; }
.topnav { display: flex; flex: 1; align-items: stretch; }
.nav-group { display: flex; }
.nav-group + .nav-group { margin-left: 10px; padding-left: 10px; position: relative; }
.nav-group + .nav-group::before { content: ''; position: absolute; left: 0; top: 15px; bottom: 15px; border-left: 1px solid #30363d; }
.topnav a, .subnav a {
  display: inline-block;
  padding: 14px 12px 12px;
  color: #8b949e;
  border-bottom: 2px solid transparent;
  font-size: 14px;
  white-space: nowrap;
}
.topnav a:hover, .subnav a:hover { color: #c9d1d9; text-decoration: none; }
.topnav a.active, .subnav a.active { color: #f0f6fc; border-bottom-color: #f78166; }
.nav-settings { color: #8b949e; display: flex; align-items: center; padding: 8px; border-radius: 6px; }
.nav-settings:hover { color: #f0f6fc; background: #21262d; }
.nav-settings.active { color: #f0f6fc; }
.subnav, .bottomnav { display: none; }
main { padding: 24px; max-width: 1400px; margin: 0 auto; }
h2 { font-size: 24px; font-weight: 700; letter-spacing: -0.01em; margin: 0 0 4px; color: #f0f6fc; line-height: 1.25; }
h3 { font-size: 15px; font-weight: 600; margin: 0 0 12px; color: #c9d1d9; }
table, .summary, .badge, .drone-card-meta, .muted { font-variant-numeric: tabular-nums; }
.page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
.page-header-left h2 { margin-bottom: 4px; }
.summary { color: #8b949e; font-size: 13px; }
.crumb { display: inline-block; color: #8b949e; font-size: 13px; margin-bottom: 6px; }
.add-link { color: #8b949e; font-size: 13px; border-bottom: 1px dashed #30363d; }
.add-link:hover { color: #58a6ff; border-bottom-color: #58a6ff; text-decoration: none; }
details.checklist > summary { cursor: pointer; list-style: none; }
details.checklist > summary::-webkit-details-marker { display: none; }
details.checklist > summary::before { content: "▸"; color: #8b949e; display: inline-block; width: 14px; transition: transform .15s; }
details.checklist[open] > summary::before { transform: rotate(90deg); }
.stepper { display: inline-flex; align-items: center; border: 1px solid #30363d; border-radius: 6px; overflow: hidden; }
.stepper button { background: #21262d; border: none; color: #8b949e; width: 24px; height: 24px; cursor: pointer; font-size: 14px; line-height: 1; padding: 0; }
.stepper button:hover { color: #f0f6fc; background: #30363d; }
.stepper b { min-width: 26px; text-align: center; font-weight: 500; color: #c9d1d9; }
.avail-pos { color: #3fb950; font-weight: 500; }
.avail-neg { color: #f85149; font-weight: 600; }
@media (pointer: coarse) { .stepper button { width: 32px; height: 32px; } }
.warn-banner { background: rgba(210,153,34,.1); border: 1px solid rgba(210,153,34,.4); color: #d29922; border-radius: 8px; padding: 10px 14px; margin-bottom: 20px; font-size: 13px; }
.warn-banner summary { cursor: pointer; }
.warn-banner ul { margin: 8px 0 0; padding-left: 20px; color: #c9d1d9; }
.bin { background: #161b22; border: 1px solid #30363d; border-radius: 10px; padding: 12px 16px; margin-bottom: 28px; }
.bin > summary { cursor: pointer; display: flex; flex-wrap: wrap; gap: 4px 12px; align-items: baseline; }
.bin-title { font-weight: 600; color: #f0f6fc; }
.bin-verdict { color: #8b949e; font-size: 13px; }
.bin-verdict b { color: #3fb950; }
.bin-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(170px, 1fr)); gap: 10px; margin-top: 12px; }
.bin-cat { border: 1px solid #21262d; border-radius: 8px; padding: 8px 10px; }
.bin-cat.empty { border-color: rgba(248,81,73,.4); }
.bin-cat-h { font-size: 12px; text-transform: uppercase; letter-spacing: .4px; color: #8b949e; margin-bottom: 4px; display: flex; justify-content: space-between; }
.bin-cat.empty .bin-cat-h span { color: #f85149; }
.bin-item { font-size: 13px; }
.packchips { display: flex; flex-wrap: wrap; gap: 4px; }
.packchip { display: inline-block; min-width: 24px; text-align: center; padding: 1px 6px; border-radius: 10px; font-size: 11px; font-weight: 600; border: 1px solid #30363d; color: #c9d1d9; }
.packchip:hover { text-decoration: none; border-color: #58a6ff; }
.packchip.storage { background: rgba(139,148,158,.12); }
.packchip.charged { background: rgba(63,185,80,.18); border-color: rgba(63,185,80,.5); color: #3fb950; }
.packchip.empty { background: rgba(248,81,73,.12); border-color: rgba(248,81,73,.45); color: #f85149; }
.packchip.attn { box-shadow: 0 0 0 2px rgba(210,153,34,.7); }
.crumb:hover { color: #58a6ff; text-decoration: none; }
table { width: 100%; border-collapse: collapse; }
th {
  text-align: left;
  padding: 8px 12px;
  background: #161b22;
  border-bottom: 1px solid #30363d;
  color: #8b949e;
  font-weight: 500;
  font-size: 12px;
  text-transform: uppercase;
  letter-spacing: 0.5px;
  white-space: nowrap;
}
td {
  padding: 9px 12px;
  border-bottom: 1px solid #21262d;
  vertical-align: middle;
}
tr:last-child td { border-bottom: none; }
tr:hover td { background: #161b22; }
tr.low-stock td { background: rgba(248,81,73,0.06); }
tr.low-stock:hover td { background: rgba(248,81,73,0.12); }
tr.retired td { opacity: 0.5; }
.badge {
  display: inline-block;
  padding: 2px 8px;
  border-radius: 12px;
  font-size: 12px;
  font-weight: 500;
  white-space: nowrap;
}
.badge-flying     { background: rgba(63,185,80,0.15);  color: #3fb950; border: 1px solid rgba(63,185,80,0.4); }
.badge-build      { background: rgba(210,153,34,0.15); color: #d29922; border: 1px solid rgba(210,153,34,0.4); }
.badge-retired    { background: rgba(139,148,158,0.15);color: #8b949e; border: 1px solid rgba(139,148,158,0.4); }
.badge-repairing  { background: rgba(248,81,73,0.15);  color: #f85149; border: 1px solid rgba(248,81,73,0.4); }
.badge-good       { background: rgba(63,185,80,0.15);  color: #3fb950; border: 1px solid rgba(63,185,80,0.4); }
.badge-degraded   { background: rgba(210,153,34,0.15); color: #d29922; border: 1px solid rgba(210,153,34,0.4); }
.badge-dead       { background: rgba(248,81,73,0.15);  color: #f85149; border: 1px solid rgba(248,81,73,0.4); }
.badge-storage    { background: rgba(139,148,158,0.15);color: #8b949e; border: 1px solid rgba(139,148,158,0.4); }
.badge-flight     { background: rgba(88,166,255,0.15); color: #58a6ff; border: 1px solid rgba(88,166,255,0.4); }
.badge-maintenance{ background: rgba(210,153,34,0.15); color: #d29922; border: 1px solid rgba(210,153,34,0.4); }
.badge-crash      { background: rgba(248,81,73,0.15);  color: #f85149; border: 1px solid rgba(248,81,73,0.4); }
.badge-shelved    { background: rgba(121,192,255,0.1); color: #79c0ff; border: 1px solid rgba(121,192,255,0.35); }
.badge-spare      { background: rgba(63,185,80,0.15);  color: #3fb950; border: 1px solid rgba(63,185,80,0.4); }
.btn {
  display: inline-block;
  padding: 6px 14px;
  border-radius: 6px;
  font-size: 13px;
  font-weight: 500;
  border: 1px solid;
  cursor: pointer;
  text-decoration: none;
  line-height: 1.4;
}
.btn-primary { background: #238636; border-color: #2ea043; color: #fff; }
.btn-primary:hover { background: #2ea043; text-decoration: none; color: #fff; }
.btn-secondary { background: #21262d; border-color: #30363d; color: #c9d1d9; }
.btn-secondary:hover { background: #30363d; border-color: #8b949e; text-decoration: none; color: #f0f6fc; }
.btn:disabled { opacity: 0.35; cursor: not-allowed; }
.btn-sm { padding: 3px 10px; font-size: 12px; }
.btn-edit { background: transparent; border-color: #30363d; color: #c9d1d9; }
.btn-edit:hover { background: #21262d; text-decoration: none; color: #c9d1d9; }
.btn-danger { background: transparent; border-color: rgba(248,81,73,0.4); color: #f85149; }
.btn-danger:hover { background: rgba(248,81,73,0.1); text-decoration: none; }
.btn-cancel { background: transparent; border-color: #30363d; color: #8b949e; }
.btn-cancel:hover { background: #21262d; text-decoration: none; color: #c9d1d9; }
form.inline { display: inline; margin: 0; }
.section { margin-bottom: 40px; }
.section-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 12px; }
.section-header h3 { margin: 0; }
.table-wrap { border: 1px solid #30363d; border-radius: 6px; overflow-x: auto; }
.form-page { max-width: 580px; }
.form-group { margin-bottom: 16px; }
label { display: block; font-size: 13px; color: #8b949e; margin-bottom: 4px; }
input[type=text], input[type=number], input[type=date], input[type=datetime-local], select, textarea {
  width: 100%;
  padding: 7px 10px;
  background: #0d1117;
  border: 1px solid #30363d;
  border-radius: 6px;
  color: #c9d1d9;
  font-size: 14px;
  font-family: inherit;
}
input:focus, select:focus, textarea:focus {
  outline: none;
  border-color: #58a6ff;
}
textarea { min-height: 80px; resize: vertical; }
.form-row { display: flex; gap: 16px; }
.form-row .form-group { flex: 1; min-width: 0; }
.form-actions { display: flex; gap: 8px; margin-top: 24px; align-items: center; }
.error-box {
  color: #f85149;
  font-size: 13px;
  margin-bottom: 16px;
  padding: 10px 14px;
  background: rgba(248,81,73,0.1);
  border-radius: 6px;
  border: 1px solid rgba(248,81,73,0.3);
}
.muted { color: #8b949e; }
hr { border: none; border-top: 1px solid #30363d; margin: 32px 0; }
.battery-checks { display: flex; flex-wrap: wrap; gap: 8px; }
.battery-check {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 10px;
  border: 1px solid #30363d;
  border-radius: 6px;
  cursor: pointer;
  font-size: 13px;
}
.battery-check:hover { border-color: #58a6ff; background: #161b22; }
.battery-check input[type=checkbox] { margin: 0; cursor: pointer; }
.actions-cell { white-space: nowrap; text-align: right; }
.installed-badge {
  font-size: 12px;
  color: #58a6ff;
}
.upload-form { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; }
#drone-name:focus { border-bottom-color: #58a6ff !important; }
@media (max-width: 640px) {
  main { padding: 12px; }
  main { padding-bottom: calc(76px + env(safe-area-inset-bottom)); }
  .topbar { padding: 10px 16px; position: static; }
  .topnav, .nav-settings { display: none; }
  .subnav { display: flex; background: #161b22; border-bottom: 1px solid #30363d; padding: 0 8px; position: sticky; top: 0; z-index: 50; }
  .subnav a { flex: 1; text-align: center; padding: 11px 8px 9px; }
  .bottomnav {
    display: flex; position: fixed; left: 0; right: 0; bottom: 0; z-index: 60;
    background: #161b22; border-top: 1px solid #30363d;
    padding-bottom: env(safe-area-inset-bottom);
  }
  .bottomnav a { flex: 1; display: flex; flex-direction: column; align-items: center; gap: 2px; padding: 8px 0 6px; color: #8b949e; font-size: 11px; }
  .bottomnav a:hover { text-decoration: none; }
  .bottomnav a.active { color: #58a6ff; }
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
}
`

// ---- Base template ----

const baseTmpl = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">
<title>FPV Manager v{{appVersion}}</title>
<link rel="icon" type="image/svg+xml" href="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 32 32'%3E%3Cline x1='16' y1='16' x2='5' y2='5' stroke='%2358a6ff' stroke-width='2.5' stroke-linecap='round'/%3E%3Cline x1='16' y1='16' x2='27' y2='5' stroke='%2358a6ff' stroke-width='2.5' stroke-linecap='round'/%3E%3Cline x1='16' y1='16' x2='5' y2='27' stroke='%2358a6ff' stroke-width='2.5' stroke-linecap='round'/%3E%3Cline x1='16' y1='16' x2='27' y2='27' stroke='%2358a6ff' stroke-width='2.5' stroke-linecap='round'/%3E%3Ccircle cx='5' cy='5' r='4' fill='%2358a6ff'/%3E%3Ccircle cx='27' cy='5' r='4' fill='%2358a6ff'/%3E%3Ccircle cx='5' cy='27' r='4' fill='%2358a6ff'/%3E%3Ccircle cx='27' cy='27' r='4' fill='%2358a6ff'/%3E%3Ccircle cx='16' cy='16' r='3.5' fill='%2358a6ff'/%3E%3C/svg%3E">
<style>` + css + `</style>
</head>
<body>
<header class="topbar">
  <a href="/drones" class="logo"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32" width="20" height="20" style="vertical-align:-4px;margin-right:6px"><line x1="16" y1="16" x2="5" y2="5" stroke="#58a6ff" stroke-width="2.5" stroke-linecap="round"/><line x1="16" y1="16" x2="27" y2="5" stroke="#58a6ff" stroke-width="2.5" stroke-linecap="round"/><line x1="16" y1="16" x2="5" y2="27" stroke="#58a6ff" stroke-width="2.5" stroke-linecap="round"/><line x1="16" y1="16" x2="27" y2="27" stroke="#58a6ff" stroke-width="2.5" stroke-linecap="round"/><circle cx="5" cy="5" r="4" fill="#58a6ff"/><circle cx="27" cy="5" r="4" fill="#58a6ff"/><circle cx="5" cy="27" r="4" fill="#58a6ff"/><circle cx="27" cy="27" r="4" fill="#58a6ff"/><circle cx="16" cy="16" r="3.5" fill="#58a6ff"/></svg>FPV Manager <span class="logo-ver">v{{appVersion}}</span></a>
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
  <a href="/settings" class="nav-settings{{if eq .ActiveTab "settings"}} active{{end}}" title="Settings" aria-label="Settings"><svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><line x1="4" y1="6" x2="20" y2="6"/><line x1="4" y1="12" x2="20" y2="12"/><line x1="4" y1="18" x2="20" y2="18"/><circle cx="9" cy="6" r="2.2" fill="#161b22"/><circle cx="15" cy="12" r="2.2" fill="#161b22"/><circle cx="7" cy="18" r="2.2" fill="#161b22"/></svg></a>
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
  <a href="/settings" {{if eq $g "settings"}}class="active"{{end}}><svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><line x1="4" y1="6" x2="20" y2="6"/><line x1="4" y1="12" x2="20" y2="12"/><line x1="4" y1="18" x2="20" y2="18"/><circle cx="9" cy="6" r="2.2" fill="#161b22"/><circle cx="15" cy="12" r="2.2" fill="#161b22"/><circle cx="7" cy="18" r="2.2" fill="#161b22"/></svg><span>Settings</span></a>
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
