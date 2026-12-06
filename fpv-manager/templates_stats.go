package main

const statsTmpl = `{{define "content"}}
<style>
.stat-cards { display:flex;gap:12px;flex-wrap:wrap;margin-bottom:24px; }
.stat-card {
  background:#161b22;border:1px solid #30363d;border-radius:10px;
  padding:14px 20px;min-width:120px;flex:0 1 auto;
}
.stat-card .num { font-size:26px;font-weight:600;color:#58a6ff;line-height:1.2; }
.stat-card .lbl { font-size:12px;color:#8b949e;margin-top:2px; }
.heatmap-wrap { overflow-x:auto;padding-bottom:6px; }
.heatmap { display:flex;gap:4px; }
.heat-col { display:flex;flex-direction:column;gap:4px; }
.heat-month { font-size:10px;color:#8b949e;height:14px;white-space:nowrap; }
.heat-cell { width:15px;height:15px;border-radius:3px;background:#21262d; }
.heat-cell.l1 { background:#0e4429; }
.heat-cell.l2 { background:#26a641; }
.heat-cell.l3 { background:#39d353; }
.heat-cell.blank { background:transparent; }
.bar-row { display:flex;align-items:center;gap:10px;padding:6px 0;border-bottom:1px solid #21262d; }
.bar-name { flex:0 0 200px;font-size:13px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis; }
.bar-track { flex:1;height:14px;background:#21262d;border-radius:3px;overflow:hidden; }
.bar-fill { height:100%;background:#58a6ff;border-radius:3px; }
.bar-fill.green { background:#3fb950; }
.bar-val { flex:0 0 auto;font-size:13px;color:#c9d1d9;min-width:24px;text-align:right; }
.bar-last { flex:0 0 110px;font-size:12px;color:#8b949e;text-align:right;white-space:nowrap; }
.bar-last.warn { color:#d29922; }
.bar-row.dim { opacity:.5; }
.stats-grid { display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1fr);gap:0 40px;align-items:start; }
.stats-grid .section { margin-bottom:32px; }
@media (max-width:1000px){ .stats-grid { grid-template-columns:1fr; } }
@media (max-width:640px){ .stat-cards{flex-wrap:nowrap;gap:8px} .stat-card{flex:1 1 0;min-width:0;padding:10px 12px} .stat-card .num{font-size:22px} .bar-name{flex-basis:120px} .bar-last{flex-basis:70px} .heat-cell{width:11px;height:11px} .heatmap,.heat-col{gap:3px} }
</style>
<div class="page-header">
  <div class="page-header-left"><h2>Stats</h2></div>
</div>

<div class="stat-cards">
  <div class="stat-card"><div class="num">{{.TotalFlights}}</div><div class="lbl">flight sessions</div></div>
  <div class="stat-card"><div class="num">{{.FlightDays}}</div><div class="lbl">days flown</div></div>
  <div class="stat-card"><div class="num">{{.FlyingDrones}}<span style="font-size:15px;color:#8b949e">/{{.TotalDrones}}</span></div><div class="lbl">drones flying</div></div>
  {{if .TotalMinutes}}<div class="stat-card"><div class="num">{{.TotalMinutes}}</div><div class="lbl">minutes logged</div></div>{{end}}
  {{if .Crashes}}<div class="stat-card"><div class="num" style="color:#f85149">{{.Crashes}}</div><div class="lbl">crashes</div></div>{{end}}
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
  <div class="bar-name"><a href="/batteries/{{.ID}}/edit" style="color:#c9d1d9">{{.Label}}</a></div>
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
  <div class="bar-name"><a href="/drones/{{.ID}}" style="color:#c9d1d9">{{.Name}}</a> {{if ne .Status "flying"}}<span class="badge {{badgeClass .Status}}" style="font-size:10px">{{.Status}}</span>{{end}}</div>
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
{{end}}`
