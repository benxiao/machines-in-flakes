package main

const weatherTmpl = `{{define "content"}}
<style>
.wx-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(300px, 1fr)); gap: 12px; margin-bottom: 32px; }
.wx-card {
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: 8px;
  padding: 16px;
}
.wx-card-top { display: flex; justify-content: space-between; align-items: flex-start; margin-bottom: 10px; }
.wx-date { font-size: 13px; font-weight: 600; color: var(--muted); text-transform: uppercase; letter-spacing: 0.5px; }
.wx-fly { display: inline-block; padding: 2px 8px; border-radius: 10px; font-size: 11px; font-weight: 600; }
.wx-fly-good    { background: color-mix(in srgb, var(--ok) 15%, transparent);  color: var(--ok); border: 1px solid color-mix(in srgb, var(--ok) 40%, transparent); }
.wx-fly-caution { background: color-mix(in srgb, var(--warn) 15%, transparent); color: var(--warn); border: 1px solid color-mix(in srgb, var(--warn) 40%, transparent); }
.wx-fly-bad     { background: color-mix(in srgb, var(--bad) 15%, transparent);  color: var(--bad); border: 1px solid color-mix(in srgb, var(--bad) 40%, transparent); }
.wx-desc { font-size: 14px; color: var(--body); margin-bottom: 12px; }
.wx-stats { display: grid; grid-template-columns: 1fr 1fr; gap: 8px; }
.wx-stat { background: var(--bg); border-radius: 6px; padding: 8px 10px; }
.wx-stat-label { font-size: 10px; color: var(--muted); text-transform: uppercase; letter-spacing: 0.4px; margin-bottom: 2px; }
.wx-stat-value { font-size: 15px; font-weight: 600; color: var(--ink); }
.wx-stat-sub { font-size: 11px; color: var(--muted); margin-top: 1px; }
.rain-bar-wrap { height: 4px; background: var(--surface-2); border-radius: 2px; margin-top: 6px; }
.rain-bar { height: 4px; border-radius: 2px; }
.rain-low  { background: var(--ok-fill); }
.rain-med  { background: var(--warn-fill); }
.rain-high { background: var(--bad-fill); }
.wind-ok      { color: var(--ok); }
.wind-caution { color: var(--warn); }
.wind-bad     { color: var(--bad); }
.hourly-section { margin-top: 8px; }
.hourly-table th, .hourly-table td { padding: 7px 10px; }
.hour-night { background: color-mix(in srgb, var(--info) 4%, transparent); }
.hour-good  { background: color-mix(in srgb, var(--ok) 5%, transparent); }
.wx-chart-section { margin-top: 10px; padding-top: 10px; border-top: 1px solid var(--line-soft); display: flex; flex-direction: column; gap: 6px; }
.wx-chart-title { font-size: 10px; color: var(--muted); text-transform: uppercase; letter-spacing: 0.4px; margin-bottom: 2px; }
.wx-chart-wrap { display: flex; gap: 4px; }
.wx-yaxis { width: 22px; position: relative; height: 48px; flex-shrink: 0; }
.wx-yaxis-max, .wx-yaxis-min { position: absolute; right: 0; font-size: 8px; color: var(--muted); line-height: 1; }
.wx-yaxis-max { top: 0; }
.wx-yaxis-min { bottom: 0; }
.wx-yaxis-label { position: absolute; right: 0; font-size: 8px; color: var(--muted); transform: translateY(-50%); line-height: 1; }
.wx-bars-wrap { position: relative; height: 48px; }
.wx-guideline { position: absolute; left: 0; right: 0; border-top: 1px dashed; z-index: 1; pointer-events: none; }
.wx-chart { display: flex; align-items: stretch; height: 100%; gap: 2px; position: relative; z-index: 2; }
.wx-chart-col { flex: 1; min-width: 0; display: flex; align-items: flex-end; position: relative; }
.wx-bar { width: 100%; min-height: 2px; border-radius: 2px 2px 0 0; }
.wx-gust-tick { position: absolute; left: 0; right: 0; height: 2px; background: color-mix(in srgb, var(--bad) 75%, transparent); pointer-events: none; }
.wx-hours-row { display: flex; gap: 2px; margin-top: 2px; }
.wx-hour-cell { flex: 1; font-size: 8px; color: var(--muted); text-align: center; min-width: 0; overflow: hidden; }
</style>

<div class="page-header">
  <div>
    <h2>Deer Park Weather</h2>
    <div class="summary">7-day forecast · Rain &amp; wind focus · Source: Open-Meteo</div>
  </div>
  <div style="display:flex;align-items:center;gap:12px">
    <span class="muted" style="font-size:12px">Updated {{.FetchedAt}}</span>
    <a href="/weather" class="btn btn-edit btn-sm">Refresh</a>
  </div>
</div>

{{if .Error}}
<div class="error-box">{{.Error}}</div>
{{else}}

<div style="display:flex;gap:12px;margin-bottom:16px;font-size:12px;color:var(--muted);align-items:center">
  <span>FPV rating:</span>
  <span class="wx-fly wx-fly-good">Fly</span> &lt;20 km/h wind, &lt;35% rain
  <span class="wx-fly wx-fly-caution">Caution</span> 20–35 km/h or 35–65% rain
  <span class="wx-fly wx-fly-bad">No-fly</span> &gt;35 km/h or &gt;65% rain
</div>

<div class="wx-grid">
{{range .Days}}
<div class="wx-card">
  <div class="wx-card-top">
    <div class="wx-date">{{.Date}}</div>
    <span class="wx-fly wx-fly-{{.FlyRating}}">{{if eq .FlyRating "good"}}Fly{{else if eq .FlyRating "caution"}}Caution{{else}}No-fly{{end}}</span>
  </div>
  <div class="wx-desc">{{.ShortText}} <span class="muted">{{.TempMin}}–{{.TempMax}}°C</span></div>
  <div class="wx-stats">
    <div class="wx-stat">
      <div class="wx-stat-label">Rain chance</div>
      <div class="wx-stat-value {{if gt .RainChance 65}}wind-bad{{else if gt .RainChance 35}}wind-caution{{else}}wind-ok{{end}}">{{.RainChance}}%</div>
      <div class="rain-bar-wrap"><div class="rain-bar {{if gt .RainChance 65}}rain-high{{else if gt .RainChance 35}}rain-med{{else}}rain-low{{end}}" style="width:{{.RainChance}}%"></div></div>
    </div>
    <div class="wx-stat">
      <div class="wx-stat-label">Max rain</div>
      <div class="wx-stat-value">{{.RainMaxMm}}</div>
    </div>
    <div class="wx-stat">
      <div class="wx-stat-label">Wind (max)</div>
      {{if .HasWind}}
      <div class="wx-stat-value {{if gt .WindSpeedKmh 35}}wind-bad{{else if gt .WindSpeedKmh 20}}wind-caution{{else}}wind-ok{{end}}">{{.WindSpeedKmh}} km/h</div>
      <div class="wx-stat-sub">{{.WindDir}}</div>
      {{else}}
      <div class="wx-stat-value muted">—</div>
      {{end}}
    </div>
    <div class="wx-stat">
      <div class="wx-stat-label">Gust (max)</div>
      {{if .HasWind}}
      <div class="wx-stat-value {{if gt .GustSpeedKmh 50}}wind-bad{{else if gt .GustSpeedKmh 30}}wind-caution{{else}}wind-ok{{end}}">{{.GustSpeedKmh}} km/h</div>
      {{else}}
      <div class="wx-stat-value muted">—</div>
      {{end}}
    </div>
  </div>
  {{if .DayHours}}
  <div class="wx-chart-section">
    <div class="wx-chart-title">Wind km/h</div>
    <div class="wx-chart-wrap">
      <div class="wx-yaxis">
        <span class="wx-yaxis-max">{{.WindMaxLabel}}</span>
        {{range .WindGuides}}<span class="wx-yaxis-label" style="top:{{.TopPct}}%">{{.Label}}</span>{{end}}
        <span class="wx-yaxis-min">0</span>
      </div>
      <div style="flex:1">
        <div class="wx-bars-wrap">
          {{range .WindGuides}}<div class="wx-guideline" style="top:{{.TopPct}}%;border-top-color:{{.Color}}"></div>{{end}}
          <div class="wx-chart">{{range .DayHours}}<div class="wx-chart-col"><div class="wx-bar" style="height:{{.WindBarH}}%;background:{{.WindFill}}"></div>{{if .GustBarH}}<div class="wx-gust-tick" style="bottom:{{.GustBarH}}%"></div>{{end}}</div>{{end}}</div>
        </div>
        <div class="wx-hours-row">{{range .DayHours}}<div class="wx-hour-cell">{{.Label}}</div>{{end}}</div>
      </div>
    </div>
    <div class="wx-chart-title">Rain %</div>
    <div class="wx-chart-wrap">
      <div class="wx-yaxis">
        <span class="wx-yaxis-max">100</span>
        {{range .RainGuides}}<span class="wx-yaxis-label" style="top:{{.TopPct}}%">{{.Label}}</span>{{end}}
        <span class="wx-yaxis-min">0</span>
      </div>
      <div style="flex:1">
        <div class="wx-bars-wrap">
          {{range .RainGuides}}<div class="wx-guideline" style="top:{{.TopPct}}%;border-top-color:{{.Color}}"></div>{{end}}
          <div class="wx-chart">{{range .DayHours}}<div class="wx-chart-col"><div class="wx-bar" style="height:{{.RainBarH}}%;background:var(--rain)"></div></div>{{end}}</div>
        </div>
        <div class="wx-hours-row">{{range .DayHours}}<div class="wx-hour-cell">{{.Label}}</div>{{end}}</div>
      </div>
    </div>
  </div>
  {{end}}
</div>
{{end}}
</div>

{{end}}
{{end}}`
