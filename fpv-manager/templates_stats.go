package main

const statsTmpl = `{{define "content"}}
<style>
.stat-cards { display:flex;gap:12px;flex-wrap:wrap;margin-bottom:24px; }
.stat-card {
  background:var(--surface);border:1px solid var(--line);border-radius:10px;
  padding:14px 20px;min-width:120px;flex:0 1 auto;
}
.stat-card .num { font-size:26px;font-weight:600;color:var(--ink);line-height:1.2; }
.stat-card .lbl { font-size:12px;color:var(--muted);margin-top:2px; }
.heatmap-wrap { overflow-x:auto;padding-bottom:6px; }
.heatmap { display:flex;gap:4px; }
.heat-col { display:flex;flex-direction:column;gap:4px; }
.heat-month { font-size:10px;color:var(--muted);height:14px;white-space:nowrap; }
.heat-cell { width:15px;height:15px;border-radius:3px;background:var(--surface-2); }
.heat-cell.l1 { background:color-mix(in srgb, var(--ok) 35%, var(--surface-2)); }
.heat-cell.l2 { background:color-mix(in srgb, var(--ok) 65%, var(--surface-2)); }
.heat-cell.l3 { background:var(--ok); }
.heat-cell.blank { background:transparent; }
.bar-row { display:flex;align-items:center;gap:10px;padding:6px 0;border-bottom:1px solid var(--line-soft); }
.bar-name { flex:0 0 200px;font-size:13px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis; }
.bar-track { flex:1;height:14px;background:var(--surface-2);border-radius:3px;overflow:hidden; }
.bar-fill { height:100%;background:var(--accent-fill);border-radius:3px; }
.bar-fill.green { background:var(--ok-fill); }
.bar-val { flex:0 0 auto;font-size:13px;color:var(--body);min-width:24px;text-align:right; }
.bar-last { flex:0 0 110px;font-size:12px;color:var(--muted);text-align:right;white-space:nowrap; }
.bar-last.warn { color:var(--warn); }
.bar-row.dim { opacity:.5; }
.usage > summary { cursor:pointer;font-size:15px;font-weight:600;color:var(--ink);padding:8px 0; }
.stats-grid { display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1fr);gap:0 40px;align-items:start; }
.stats-grid .section { margin-bottom:32px; }
@media (max-width:1000px){ .stats-grid { grid-template-columns:minmax(0,1fr); } }
@media (max-width:640px){ .stat-cards{flex-wrap:nowrap;gap:8px} .stat-card{flex:1 1 0;min-width:0;padding:10px 12px} .stat-card .num{font-size:22px} .bar-name{flex-basis:120px} .bar-last{flex-basis:70px} .heat-cell{width:11px;height:11px} .heatmap,.heat-col{gap:3px} }
</style>
<div class="page-header">
  <div class="page-header-left"><h2>Stats</h2></div>
</div>

<div class="stat-cards">
  <div class="stat-card"><div class="num">{{.TotalFlights}}</div><div class="lbl">flight sessions</div></div>
  <div class="stat-card"><div class="num">{{.FlightDays}}</div><div class="lbl">days flown</div></div>
  <div class="stat-card"><div class="num">{{.FlyingDrones}}<span style="font-size:15px;color:var(--muted)">/{{.TotalDrones}}</span></div><div class="lbl">drones flying</div></div>
  {{if .TotalMinutes}}<div class="stat-card"><div class="num">{{.TotalMinutes}}</div><div class="lbl">minutes logged</div></div>{{end}}
  {{if .Crashes}}<div class="stat-card"><div class="num" style="color:var(--bad)">{{.Crashes}}</div><div class="lbl">crashes</div></div>{{end}}
</div>

<div class="stats-grid">
<div>
<div class="section">
<h3 style="margin-bottom:12px">Activity <span class="muted" style="font-weight:400;font-size:12px">(sessions per day, last 6 months)</span></h3>
<div class="heatmap-wrap">
<div class="heatmap">
{{range .Weeks}}
  <div class="heat-col">
    <div class="heat-month">{{.MonthLabel}}</div>
    {{range .Days}}
    <div class="heat-cell{{if .Blank}} blank{{else if .Level}} l{{.Level}}{{end}}" {{if not .Blank}}title="{{.Date}}: {{.Count}} session{{if ne .Count 1}}s{{end}}"{{end}}></div>
    {{end}}
  </div>
{{end}}
</div>
</div>
</div>

<div class="section">
<h3 style="margin-bottom:8px">Battery usage <span class="muted" style="font-weight:400;font-size:12px">(packs used across sessions)</span></h3>
{{if .BatteryStats}}
<div>
{{range .BatteryStats}}
<div class="bar-row">
  <div class="bar-name"><a href="/batteries/{{.ID}}/edit" style="color:var(--body)">{{.Label}}</a></div>
  <div class="bar-track"><div class="bar-fill green" style="width:{{.BarPct}}%"></div></div>
  <div class="bar-val">{{.Cycles}}</div>
  <div class="bar-last{{if gt .DaysSince 30}} warn{{end}}">{{if lt .DaysSince 0}}never used{{else if eq .DaysSince 0}}today{{else}}{{.DaysSince}}d ago{{end}}</div>
</div>
{{end}}
</div>
{{else}}<p class="muted">No batteries yet.</p>{{end}}
</div>
</div>
<div>
<div class="section">
<h3 style="margin-bottom:8px">Flights per drone</h3>
{{if .DroneStats}}
<div>
{{range .DroneStats}}
<div class="bar-row{{if eq .Status "retired"}} dim{{end}}">
  <div class="bar-name"><a href="/drones/{{.ID}}" style="color:var(--body)">{{.Name}}</a> {{if ne .Status "flying"}}<span class="badge {{badgeClass .Status}}" style="font-size:10px">{{.Status}}</span>{{end}}</div>
  <div class="bar-track"><div class="bar-fill" style="width:{{.BarPct}}%"></div></div>
  <div class="bar-val">{{.Flights}}</div>
  <div class="bar-last{{if and (eq .Status "flying") (gt .DaysSince 90)}} warn{{end}}">{{if lt .DaysSince 0}}never flown{{else if eq .DaysSince 0}}today{{else}}{{.DaysSince}}d ago{{end}}</div>
</div>
{{end}}
</div>
{{else}}<p class="muted">No drones yet.</p>{{end}}
</div>

</div>
</div>

<details class="section usage" id="usage">
<summary>How the app is used <span class="muted" style="font-weight:400;font-size:12px">(last {{if lt .Usage.Days 90}}{{.Usage.Days}} day{{if ne .Usage.Days 1}}s{{end}}{{else}}90 days{{end}}{{if .Usage.Since}}, tracking since {{.Usage.Since}}{{end}})</span></summary>
{{if not .Usage.Since}}<p class="muted">Nothing recorded yet — page views and actions are counted from now on.</p>
{{else}}
<div class="stats-grid">
<div>
<h3 style="font-size:13px;margin:12px 0 4px" class="muted">Pages viewed <span style="font-weight:400">· count, then mobile / desktop</span></h3>
{{range .Usage.Pages}}
<div class="bar-row">
  <div class="bar-name" style="font-family:ui-monospace,monospace;font-size:12px" title="{{.Pattern}}">{{.Pattern}}</div>
  <div class="bar-track"><div class="bar-fill" style="width:{{.BarPct}}%"></div></div>
  <div class="bar-val">{{.Total}}</div>
  <div class="bar-last" title="mobile / desktop · last {{.LastSeen}}">{{.Mobile}} / {{.Desktop}}</div>
</div>
{{end}}
</div>
<div>
<h3 style="font-size:13px;margin:12px 0 4px" class="muted">Actions</h3>
{{range .Usage.Actions}}
<div class="bar-row">
  <div class="bar-name" style="font-family:ui-monospace,monospace;font-size:12px" title="{{.Pattern}}">{{.Pattern}}</div>
  <div class="bar-track"><div class="bar-fill green" style="width:{{.BarPct}}%"></div></div>
  <div class="bar-val">{{.Total}}</div>
  <div class="bar-last" title="mobile / desktop · last {{.LastSeen}}">{{.Mobile}} / {{.Desktop}}</div>
</div>
{{else}}<p class="muted">No actions yet.</p>{{end}}
{{if and .Usage.Unvisited (ge .Usage.Days 14)}}
<h3 style="font-size:13px;margin:18px 0 4px" class="muted">Never opened</h3>
<p style="font-family:ui-monospace,monospace;font-size:12px;color:var(--muted);line-height:1.8">{{range $i, $p := .Usage.Unvisited}}{{if $i}} · {{end}}{{$p}}{{end}}</p>
{{end}}
</div>
</div>
{{end}}
</details>
<script>document.querySelectorAll('.heatmap-wrap').forEach(function(h){ h.scrollLeft = h.scrollWidth; });</script>
{{end}}`
