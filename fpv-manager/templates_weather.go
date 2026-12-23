package main

const weatherTmpl = `{{define "content"}}
<style>
.wind-ok      { color: var(--ok); }
.wind-caution { color: var(--warn); }
.wind-bad     { color: var(--bad); }
.wx-chart-section { margin-top: 10px; padding-top: 10px; border-top: 1px solid var(--line-soft); display: flex; flex-direction: column; gap: 6px; }
.wx-chart-title { font-size: 11px; color: var(--muted); text-transform: uppercase; letter-spacing: 0.4px; margin-bottom: 2px; }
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
.wx-next { border-radius: 12px; padding: 18px 20px; margin-bottom: 16px; border: 1px solid; }
.wx-next-good { background: color-mix(in srgb, var(--ok) 10%, transparent); border-color: color-mix(in srgb, var(--ok) 40%, transparent); }
.wx-next-caution { background: color-mix(in srgb, var(--warn) 10%, transparent); border-color: color-mix(in srgb, var(--warn) 40%, transparent); }
.wx-next-bad { background: var(--surface); border-color: var(--line); }
.wx-next-title { font-family: var(--serif); font-size: 26px; line-height: 1.2; letter-spacing: -0.01em; font-variant-numeric: lining-nums; color: var(--ink); }
.wx-better { margin-top: 10px; font-size: 15px; font-weight: 600; color: var(--ink); }
.wx-days { border: 1px solid var(--line); border-radius: 12px; overflow: hidden; }
.wx-day + .wx-day { border-top: 1px solid var(--line); }
.wx-day > summary { list-style: none; cursor: pointer; display: grid; grid-template-columns: 150px minmax(200px, 1fr) 150px 170px 14px; gap: 4px 18px; align-items: center; padding: 12px 16px; }
.wx-day > summary::-webkit-details-marker { display: none; }
.wx-day > summary:hover, .wx-day[open] > summary { background: var(--surface); }
.wx-when, .wx-day .wx-sub { white-space: nowrap; }
.wx-when { font-weight: 600; color: var(--ink); }
.wx-sub { font-size: 12px; color: var(--muted); font-weight: 400; }
.wx-win { font-size: 12px; font-weight: 500; }
.wx-chev { color: var(--muted); transition: transform .15s; }
.wx-day[open] .wx-chev { transform: rotate(90deg); }
.wx-ribbon { display: flex; gap: 2px; }
.wx-hr { flex: 1; min-width: 0; text-align: center; font-size: 12px; color: var(--muted); font-variant-numeric: tabular-nums; }
.wx-hr i { display: block; height: 16px; border-radius: 3px; margin-bottom: 2px; }
.wx-hr.good i { background: var(--ok-fill); }
.wx-hr.caution i { background: var(--warn-fill); }
.wx-hr.bad i { background: var(--bad-fill); }
.wx-hr.past i { opacity: .25; }
.wx-detail { padding: 4px 16px 16px; background: var(--surface); }
.wx-detail .wx-chart-section { display: grid; grid-template-columns: 1fr 1fr; gap: 6px 28px; margin-top: 0; }
.wx-detail .wx-yaxis, .wx-detail .wx-bars-wrap { height: 80px; }
.wx-detail .wx-chart-title, .wx-detail .wx-hour-cell, .wx-detail .wx-yaxis span { font-size: 11px; }
.wx-rules { margin: 14px 0 32px; font-size: 13px; color: var(--muted); }
.wx-rules summary { cursor: pointer; }
.wx-rules p { margin: 8px 0 0; }
@media (max-width: 760px) {
  .wx-next { padding: 14px 16px; }
  .wx-next-title { font-size: 23px; }
  .wx-day > summary { grid-template-columns: 1fr; gap: 6px 10px; padding: 11px 14px; }
  .wx-ribbon { grid-column: 1 / -1; grid-row: 2; }
  .wx-nums { grid-column: 1 / -1; display: flex; justify-content: space-between; align-items: baseline; gap: 10px; }
  .wx-sky, .wx-chev { display: none; }
  .wx-detail .wx-chart-section { grid-template-columns: 1fr; }
}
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

<div class="wx-next wx-next-{{.NextRating}}">
  <div class="wx-next-title">{{.NextTitle}}</div>
  {{range .Days}}{{if .Open}}<div class="muted" style="font-size:13px;margin-top:4px">{{.ShortText}}, {{.TempMin}}–{{.TempMax}}°C. Over the whole day: wind up to {{.WindSpeedKmh}} km/h, gusts {{.GustSpeedKmh}}, rain {{.RainChance}}%.</div>{{end}}{{end}}
  {{if .NextBetter}}<div class="wx-better">{{.NextBetter}}</div>{{end}}
</div>

<div class="wx-days">
{{range .Days}}
<details class="wx-day"{{if .Open}} open{{end}}>
  <summary>
    <div><span class="wx-when">{{.When}}</span> <span class="wx-sub">{{.Date}}</span></div>
    <div class="wx-ribbon">{{range .DayHours}}<div class="wx-hr {{.Rating}}{{if .Past}} past{{end}}" title="{{.Title}}"><i></i>{{.Label}}</div>{{end}}</div>
    <div class="wx-sky">{{.ShortText}}<div class="wx-sub">{{.TempMin}}–{{.TempMax}}°C</div></div>
    <div class="wx-nums"><div>{{if ge .Good.To 1}}<span class="wx-win wind-ok">Good {{.Good}}</span>{{else if ge .Care.To 1}}<span class="wx-win wind-caution">With care {{.Care}}</span>{{else}}<span class="wx-win wind-bad">No window</span>{{end}}</div><div class="wx-sub">gusts {{.GustSpeedKmh}} · rain {{.RainChance}}%</div></div>
    <span class="wx-chev">▸</span>
  </summary>
  <div class="wx-detail">
  {{if .DayHours}}
  <div class="wx-chart-section">
    <div><div class="wx-chart-title">Wind km/h <span style="text-transform:none">(red ticks: gusts)</span></div>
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
    </div><div><div class="wx-chart-title">Rain %</div>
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
  </div></div>
  {{end}}
  <div class="wx-sub" style="margin-top:8px">Wind up to {{.WindSpeedKmh}} km/h {{.WindDir}} · {{.RainMaxMm}} of rain over the day</div>
  </div>
</details>
{{end}}
</div>

<details class="wx-rules"><summary>How hours are rated</summary>
<p><b class="wind-ok">Good</b>: wind up to 20 km/h, gusts up to 30, rain chance up to 35%.<br>
<b class="wind-caution">Caution</b>: wind up to 35, gusts up to 50, rain up to 65%.<br>
<b class="wind-bad">No-fly</b>: anything above that. Each day shows its longest good run, or its longest flyable one if no hour is good.</p></details>

{{end}}
{{end}}`
