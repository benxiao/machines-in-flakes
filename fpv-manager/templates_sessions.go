package main

const logListTmpl = `{{define "log-year"}}
<h3>{{.S.Year}}{{if .Drone.ID}} · {{.Drone.Name}}{{end}}</h3>
<dl class="log-year-nums"><div><dt>session{{if ne .S.Sessions 1}}s{{end}}</dt><dd>{{.S.Sessions}}</dd></div>{{if .S.Time}}<div><dt>in the air</dt><dd>{{.S.Time}}</dd></div>{{end}}</dl>
{{if .Hidden}}<p class="log-year-more">Plus {{.Hidden}} quick flight{{if ne .Hidden 1}}s{{end}}, hidden here.</p>{{end}}
{{if not .Drone.ID}}{{if .S.Top}}<h3>Most flown</h3>
{{range .S.Top}}<a class="log-top" href="/log?drone={{.ID}}"><span>{{.Name}}</span><b>{{.Count}}</b><i><u style="width:{{.BarPct}}%"></u></i></a>{{end}}{{end}}
{{else}}<a href="/drones/{{.Drone.ID}}">Open {{.Drone.Name}}</a>{{end}}
{{end}}{{define "content"}}
<div class="log">
<div class="page-header">
  <div class="page-header-left"><h2>Flight Log</h2></div>
  <div class="log-actions"><a href="/log/import" class="add-link">Import videos</a><a href="/log/new" class="add-link">Full form</a><a href="/field" class="btn btn-primary">+ Log session</a></div>
</div>
<style>
.log-actions { display: flex; gap: 20px; align-items: center; flex-wrap: wrap; }
.log-actions .add-link { border-bottom: 0; text-decoration: underline dashed var(--line); text-underline-offset: 4px; }
.log-cols { display: grid; grid-template-columns: minmax(0, 1fr) 280px; gap: 0 48px; align-items: start; }
.log-filter { margin: 0 0 24px; }
.log-year { position: sticky; top: 72px; background: var(--surface); border: 1px solid var(--line); border-radius: 12px; padding: 16px 18px; margin-top: 35px; }
.log-year-nums { display: flex; gap: 28px; margin: 0 0 20px; }
.log-year-nums div { display: flex; flex-direction: column-reverse; }
.log-year-nums dt { font-size: 12px; color: var(--muted); }
.log-year-nums dd { margin: 0; font-size: 22px; font-weight: 600; line-height: 1.25; color: var(--ink); font-variant-numeric: tabular-nums; white-space: nowrap; }
.log-year-more { margin: -10px 0 20px; font-size: 12px; color: var(--muted); }
.log-top { display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: 4px 12px; padding: 6px 0; color: var(--body); font-size: 13px; }
.log-top:hover { text-decoration: none; color: var(--ink); }
.log-top span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.log-top b { font-weight: 500; font-variant-numeric: tabular-nums; }
.log-top i { grid-column: 1 / -1; height: 6px; border-radius: 3px; background: var(--surface-3); overflow: hidden; }
.log-top u { display: block; height: 100%; border-radius: 3px; background: var(--accent-fill); }
@media (max-width: 1080px) { .log-cols { grid-template-columns: minmax(0, 1fr); } .log-year { display: none; } }
.log-month { display: flex; justify-content: space-between; align-items: baseline; gap: 12px; margin: 32px 4px 8px; }
#log-quick-note + .log-group .log-month { margin-top: 4px; }
.log-month h3 { margin: 0; }
.log-month span { font-size: 13px; color: var(--muted); font-variant-numeric: tabular-nums; }
.log-list { border: 1px solid var(--line); border-radius: 12px; overflow: hidden; }
.log-row { display: grid; grid-template-columns: 44px 128px minmax(0, 1fr) auto; grid-template-areas: "day thumb main dur"; gap: 0 16px; align-items: center; padding: 12px 16px; color: inherit; border-top: 1px solid var(--line-soft); }
.log-row:first-child { border-top: 0; }
.log-row:hover { text-decoration: none; background: var(--surface); }
.log-row:focus-visible { outline: 2px solid var(--accent); outline-offset: -2px; }
.log-day { grid-area: day; text-align: center; font-size: 11px; line-height: 1.25; color: var(--muted); }
.log-day b { display: block; font-size: 19px; font-weight: 600; color: var(--ink); font-variant-numeric: tabular-nums; }
.log-thumb.none { display: flex; align-items: center; justify-content: center; color: var(--faint); }
.log-thumb { grid-area: thumb; display: block; width: 100%; aspect-ratio: 16 / 9; border-radius: 6px; object-fit: cover; background: var(--surface-2); }
.log-main { grid-area: main; min-width: 0; }
.log-title { font-size: 15px; font-weight: 500; color: var(--ink); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.log-title .badge { margin-left: 6px; vertical-align: 1px; }
.log-sub { margin-top: 3px; font-size: 13px; color: var(--muted); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.log-dur { grid-area: dur; min-width: 5ch; text-align: right; font-size: 15px; color: var(--ink); font-variant-numeric: tabular-nums; }
.log-dur small { font-size: 12px; color: var(--muted); }
.log-sub.on-phone { display: none; }
@media (max-width: 640px) {
  .log-actions { gap: 16px; width: 100%; }
  .log-filter { flex-wrap: nowrap; overflow-x: auto; margin: 0 -12px 20px; padding: 2px 12px; scrollbar-width: none; }
  .log-actions .add-link { padding: 12px 0; }
  .log-actions .btn { margin-left: auto; }
  .log-row { grid-template-columns: 36px minmax(0, 1fr) 112px; grid-template-areas: "day main thumb"; gap: 0 12px; padding: 12px; }
  .log-thumb.none, .log-dur, .log-sub.on-desktop { display: none; }
  .log-sub.on-phone { display: block; }
}
</style>
{{if gt (len .Drones) 1}}
<nav class="linkchips log-filter" aria-label="Filter by drone">
  <a class="linkchip{{if not .Drone.ID}} active{{end}}" href="/log"{{if not .Drone.ID}} aria-current="true"{{end}}>All</a>
  {{range .Drones}}<a class="linkchip{{if .Active}} active{{else if .QuickOnly}} quick-only{{end}}" href="/log?drone={{.ID}}"{{if .Active}} aria-current="true"{{end}}>{{.Name}}</a>{{end}}
</nav>
{{end}}
{{if .Months}}
<div class="log-cols">
<div>
<p class="muted" id="log-quick-note" hidden>Only quick flights here. They are hidden; turn them on in <a href="/settings">Settings</a>.</p>
{{range .Months}}
<section class="log-group">
  <div class="log-month"><h3>{{.Label}}</h3><span class="log-summary">{{.Summary}}</span></div>
  <div class="log-list">
  {{range .Sessions}}
  <a class="log-row{{if .IsQuickFlight}} quick-flight-row{{end}}" href="/log/{{.ID}}" data-min="{{.DurationMin}}">
    <div class="log-day">{{.DayName}}<b>{{.DayNum}}</b></div>
    {{if .FirstVideoID}}<img class="log-thumb" src="/videos/{{.FirstVideoID}}/poster.jpg" alt="" loading="lazy">{{else}}<span class="log-thumb none"><svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="3" y="6" width="13" height="12" rx="2"/><path d="M16 10l5-3v10l-5-3"/></svg></span>{{end}}
    <div class="log-main">
      <div class="log-title">{{.ListTitle}}{{if ne .Type "flight"}}<span class="badge {{badgeClass .Type}}">{{.Type}}</span>{{end}}</div>
      {{if .ListSub}}<div class="log-sub on-desktop">{{.ListSub}}</div>{{end}}
      {{if .ListSubPhone}}<div class="log-sub on-phone">{{.ListSubPhone}}</div>{{end}}
    </div>
    <div class="log-dur">{{if gt .DurationMin 0}}{{.DurationMin}}<small> min</small>{{end}}</div>
  </a>
  {{end}}
  </div>
</section>
{{end}}
</div>
<aside class="log-year" data-quick="0">{{template "log-year" (yearBox .Year .Drone .YearQuick.Sessions)}}</aside>
<aside class="log-year" data-quick="1" hidden>{{template "log-year" (yearBox .YearQuick .Drone .YearQuick.Sessions)}}</aside>
</div>
{{else}}
<p class="muted">No sessions logged yet. <a href="/field">Log your first session.</a></p>
{{end}}
</div>
<script>
(function(){
  var chips = document.querySelector('.log-filter'), on = chips && chips.querySelector('.active');
  if (on) chips.scrollLeft = on.offsetLeft - chips.offsetLeft - 60;
  if (localStorage.getItem('showQuickFlights') === '1') {
    document.querySelectorAll('.log-year').forEach(function(y){ y.hidden = y.dataset.quick === '0'; });
    // Summaries from the server leave quick flights out; count them back in.
    document.querySelectorAll('.log-group').forEach(function(g){
      var rows = g.querySelectorAll('.log-row'), min = 0;
      rows.forEach(function(r){ min += +r.dataset.min; });
      g.querySelector('.log-summary').textContent = logSummary(rows.length, min);
    });
    return;
  }
  document.querySelectorAll('.quick-flight-row, .quick-only').forEach(function(r){ r.remove(); });
  document.querySelectorAll('.log-group').forEach(function(g){ if (!g.querySelector('.log-row')) g.remove(); });
  var note = document.getElementById('log-quick-note');
  if (note) note.hidden = !!document.querySelector('.log-group');
  // logSummary and fmtMinutes must match the Go functions in sessions.go.
  function fmtMinutes(m){ return m < 60 ? m + ' min' : m % 60 === 0 ? (m/60) + ' h' : Math.floor(m/60) + ' h ' + (m%60) + ' min'; }
  function logSummary(n, m){ if (!n) return ''; var s = n === 1 ? '1 session' : n + ' sessions'; return m > 0 ? s + ' · ' + fmtMinutes(m) : s; }
})();
</script>
{{end}}
`

const sessionFormTmpl = `{{define "content"}}
<div class="page-header">
  <h2>{{if .ID}}Edit Session{{else}}Log Session{{end}}</h2>
</div>
<div class="form-page">
{{if .Error}}<div class="error-box">{{.Error}}</div>{{end}}
<form method="POST">
  <div class="form-group">
    <label>Title</label>
    <input type="text" name="title" value="{{.Title}}" placeholder="e.g. Golden hour at the park">
  </div>
  <div class="form-group">
    <label>Drones *</label>
    <div class="chipset">
      {{range .Drones}}<label class="tchip"><input type="checkbox" name="drone_ids" value="{{.ID}}" {{if .Checked}}checked{{end}}><span>{{.Label}}</span></label>{{end}}
    </div>
  </div>
  <div class="form-row">
    <div class="form-group">
      <label>Type</label>
      <select name="type">
        <option value="flight"      {{if eq .Type "flight"}}selected{{end}}>flight</option>
        <option value="maintenance" {{if eq .Type "maintenance"}}selected{{end}}>maintenance</option>
        <option value="crash"       {{if eq .Type "crash"}}selected{{end}}>crash</option>
      </select>
    </div>
  </div>
  <div class="form-row">
    <div class="form-group">
      <label>Date</label>
      <input type="date" name="session_date" value="{{.SessionDate}}" required>
    </div>
    <div class="form-group">
      <label>Duration (minutes)</label>
      <input type="number" name="duration_min" value="{{.DurationMin}}" min="0">
    </div>
    <div class="form-group">
      <label>Location</label>
      {{if .Places}}
      <select id="loc-sel" onchange="locSelChange(this)">
        <option value="">— none —</option>
        {{range .Places}}<option value="{{.Label}}">{{.Label}}</option>{{end}}
        <option value="__other__">Other…</option>
      </select>
      {{end}}
      <input type="text" id="loc-txt" name="location" value="{{.Location}}" style="margin-top:6px" placeholder="Type a location…">
      {{if .Places}}
      <script>
      (function(){
        var sel=document.getElementById('loc-sel'),txt=document.getElementById('loc-txt');
        function syncSel(){
          var v=txt.value;
          var found=[].some.call(sel.options,function(o){return o.value===v&&o.value!==''&&o.value!=='__other__';});
          sel.value=found?v:'__other__';
        }
        syncSel();
        txt.style.display=sel.value==='__other__'?'':'none';
        window.locSelChange=function(s){
          if(s.value!=='__other__'){txt.value=s.value;}
          txt.style.display=s.value==='__other__'?'':'none';
          if(s.value==='__other__')txt.focus();
        };
      })();
      </script>
      {{end}}
    </div>
  </div>
  {{if .DroneBatterySections}}
  <div class="form-group">
    <label>Batteries Used <span class="muted" style="font-weight:normal;font-size:12px">(per drone, select drones above first)</span></label>
    {{range .DroneBatterySections}}
    {{if .Batteries}}
    {{$droneID := .DroneID}}
    <div class="drone-battery-section" data-drone-id="{{.DroneID}}" style="display:none;margin-bottom:10px;padding:8px;border:1px solid var(--line-soft);border-radius:6px">
      <div style="font-weight:600;margin-bottom:6px">{{.DroneName}}</div>
      <div style="display:flex;flex-direction:column;gap:6px">
        {{range .Batteries}}
        <div style="display:flex;align-items:center;gap:8px">
          <label class="battery-check" style="margin:0">
            <input type="checkbox" name="battery_ids_{{$droneID}}" value="{{.ID}}" {{if .Checked}}checked{{end}}>
            {{.Label}}
          </label>
          <input type="number" name="battery_count_{{$droneID}}_{{.ID}}" value="{{if gt .Count 0}}{{.Count}}{{else}}1{{end}}" min="1" style="width:52px;padding:2px 6px">
        </div>
        {{end}}
      </div>
    </div>
    {{end}}
    {{end}}
    <script>
    (function(){
      var boxes=document.querySelectorAll('input[name="drone_ids"]');
      var sections=document.querySelectorAll('.drone-battery-section');
      function sync(){
        var selected=[];
        boxes.forEach(function(b){ if(b.checked) selected.push(b.value); });
        sections.forEach(function(sec){
          sec.style.display=selected.indexOf(sec.getAttribute('data-drone-id'))!==-1?'':'none';
        });
      }
      boxes.forEach(function(b){ b.addEventListener('change',sync); });
      sync();
    })();
    </script>
  </div>
  {{end}}
  <div class="form-group">
    <label>Notes</label>
    <textarea name="notes">{{.Notes}}</textarea>
  </div>
  <div class="form-actions">
    <button class="btn btn-primary" type="submit">{{if .ID}}Save{{else}}Log Session{{end}}</button>
    <a href="/log" class="btn btn-cancel">Cancel</a>
    {{if .ID}}<a href="/log/{{.ID}}" class="btn btn-cancel">View</a>{{end}}
  </div>
</form>
{{if .ID}}
<form method="POST" action="/log/{{.ID}}/delete" style="margin-top:8px">
  <button class="btn btn-danger" type="submit">Delete</button>
</form>
{{end}}
</div>
{{end}}`

const sessionDetailTmpl = `{{define "note"}}<div class="note">
  <button class="note-view{{if not .Notes}} empty{{end}}" type="button" onclick="noteOpen(this)" title="Edit note">{{if .Notes}}{{.Notes}}{{else}}Add a note{{end}}</button>
  <form class="note-form" method="POST" onsubmit="return noteSave(this)" hidden>
    <textarea name="notes" rows="2" aria-label="Note">{{.Notes}}</textarea>
    <div><button class="btn btn-sm btn-primary" type="submit">Save</button> <button class="btn btn-sm btn-cancel" type="button" onclick="noteClose(this.form)">Cancel</button></div>
  </form>
</div>{{end}}
{{define "checklist"}}<details class="checklist" id="checklist"{{if .IsToday}} open{{end}}>
  <summary>Preflight checklist <span id="cl-count" class="muted"></span><span id="cl-all-clear" class="wind-ok" hidden>✓ All clear</span></summary>
  <div class="battery-checks" id="preflight-checks">
    {{range .Checklist}}<label class="battery-check"><input type="checkbox" data-label="{{.Label}}" {{if .Checked}}checked{{end}} onchange="saveChecklistItem(this)"> {{.Label}}</label>{{end}}
  </div>
</details>{{end}}
{{define "content"}}
<style>
.ses-head { display: flex; justify-content: space-between; align-items: flex-start; gap: 12px; margin-bottom: 16px; }
.ses-head h2 { text-wrap: balance; }
.ses { display: grid; grid-template-columns: minmax(0, 1fr) 300px; gap: 32px; align-items: start; }
.ses-today { margin-bottom: 16px; }
.clip { margin: 0 0 28px; }
.clip video { display: block; width: 100%; aspect-ratio: 16/9; max-height: 72vh; object-fit: contain; background: var(--letterbox); border-radius: 12px; }
.clip-bar { display: flex; align-items: flex-start; gap: 10px; padding-top: 6px; }
.clip-drone { font-weight: 500; color: var(--ink); padding-top: 7px; white-space: nowrap; }
.clip-drone:empty { display: none; }
.note { flex: 1; min-width: 0; }
.note-view { display: block; width: 100%; min-height: 36px; padding: 7px 0; border: 0; background: none; color: var(--body); font-size: 14px; line-height: 1.5; text-align: left; white-space: pre-wrap; overflow-wrap: anywhere; cursor: text; }
.note-view.empty { color: var(--muted); }
.note-view:hover { color: var(--ink); }
.note-form textarea { min-height: 60px; margin-bottom: 8px; }
.menu { position: relative; flex: 0 0 auto; }
.menu > summary { list-style: none; width: 36px; height: 36px; display: grid; place-items: center; border-radius: 8px; color: var(--muted); cursor: pointer; }
.menu > summary::-webkit-details-marker { display: none; }
.menu > summary:hover, .menu[open] > summary { background: var(--surface-2); color: var(--ink); }
.menu-panel { position: absolute; right: 0; top: calc(100% + 4px); z-index: 40; width: 250px; padding: 14px; background: var(--bg); border: 1px solid var(--line); border-radius: 12px; box-shadow: 0 8px 24px var(--shadow); display: grid; gap: 12px; }
.menu.up .menu-panel { top: auto; bottom: calc(100% + 4px); }
.menu-panel .btn { width: 100%; text-align: center; }
.menu-panel form { margin: 0; }
.menu-file { font-size: 12px; color: var(--muted); overflow-wrap: anywhere; }
.shots { display: grid; grid-template-columns: repeat(auto-fill, minmax(220px, 1fr)); gap: 20px 16px; margin-bottom: 24px; }
.shots img { display: block; width: 100%; aspect-ratio: 4/3; object-fit: cover; border-radius: 12px; cursor: zoom-in; }
.ses-empty { padding: 36px 20px; text-align: center; border: 1px dashed var(--line-input); border-radius: 12px; color: var(--muted); }
.ses-empty p { margin: 0 0 14px; }
.ses-side { position: sticky; top: 72px; }
.ses-side dl { margin: 0; }
.ses-side dt { font-size: 12px; color: var(--muted); }
.ses-side dd { margin: 2px 0 14px; color: var(--ink); overflow-wrap: anywhere; }
.ses-side .pre { white-space: pre-wrap; }
.ses-side .packchips { margin-top: 4px; }
.ses-side .packchip { font-size: 12px; padding: 3px 10px; }
.checklist > summary { color: var(--ink); font-weight: 500; padding: 6px 0; }
.checklist .battery-checks { margin-top: 8px; }
.battery-check:has(input:checked) { border-color: var(--ok); }
.wind-ok { color: var(--ok); }
@media (max-width: 900px) {
  .ses { grid-template-columns: minmax(0, 1fr); gap: 8px; }
  .ses-side { position: static; border-top: 1px solid var(--line); padding-top: 20px; }
}
@media (max-width: 640px) {
  .ses-head { margin-bottom: 12px; }
  .clip { margin-bottom: 22px; }
  .clip video { width: calc(100% + 24px); margin: 0 -12px; border-radius: 0; }
}
@media (pointer: coarse) { .menu > summary { width: 44px; height: 44px; } .note-view { min-height: 44px; padding: 11px 0; } .clip-drone { padding-top: 11px; } .checklist > summary { padding: 11px 0; } .battery-check { padding: 11px 14px; } }
</style>
<a class="crumb" href="/log">← Log</a>
<div class="ses-head">
  <div>
    <h2>{{if .Title}}{{.Title}}{{else if .DroneNames}}{{.DroneNames}}{{else}}Session #{{.ID}}{{end}}</h2>
    <div class="summary">{{if ne .Type "flight"}}<span class="badge {{badgeClass .Type}}">{{.Type}}</span> {{end}}{{.DateLabel}}{{if and .Title .DroneNames}} · {{.DroneNames}}{{end}}{{if gt .Duration 0}} · <span{{if .DurationFromVideo}} title="Total length of the videos"{{end}}>{{.Duration}} min</span>{{end}}</div>
  </div>
  <a href="/log/{{.ID}}/edit" class="btn btn-secondary">Edit</a>
</div>

{{if and .IsToday .Checklist}}<div class="ses-today">{{template "checklist" .}}</div>{{end}}

<div class="ses">
<div>
  {{range .Videos}}{{$vid := .}}
  <figure class="clip" id="video-{{.ID}}">
    <video controls playsinline preload="none" poster="/videos/{{.ID}}/poster.jpg" data-mobile="/videos/{{.ID}}/mobile.m3u8" data-original="/videos/{{.ID}}"></video>
    <figcaption class="clip-bar" data-note="/videos/{{.ID}}/note">
      {{if gt (len $.Drones) 1}}<span class="clip-drone">{{.DroneName}}</span>{{end}}
      {{template "note" .}}
      <details class="menu">
        <summary aria-label="Video options" title="Video options"><svg viewBox="0 0 24 24" width="18" height="18" fill="currentColor"><circle cx="5" cy="12" r="1.8"/><circle cx="12" cy="12" r="1.8"/><circle cx="19" cy="12" r="1.8"/></svg></summary>
        <div class="menu-panel">
          {{if $.Drones}}<label style="margin:0">Drone
            <select onchange="saveDrone(this,{{.ID}})" style="margin-top:4px">
              <option value="">— not set —</option>
              {{range $.Drones}}<option value="{{.ID}}" {{if eq .ID $vid.DroneID}}selected{{end}}>{{.Label}}</option>{{end}}
            </select></label>{{end}}
          <button type="button" class="btn btn-sm btn-secondary" onclick="toggleOriginal(this)">Play original quality</button>
          <div class="menu-file">{{.OriginalName}}</div>
          <form method="POST" action="/videos/{{.ID}}/delete"><button class="btn btn-sm btn-danger" type="submit">Delete video</button></form>
        </div>
      </details>
    </figcaption>
  </figure>
  {{end}}

  {{if .Photos}}
  {{if .Videos}}<h3>Photos</h3>{{end}}
  <div class="shots">
    {{range .Photos}}
    <figure style="margin:0">
      <img src="/photos/{{.ID}}" alt="{{.Notes}}" loading="lazy" onclick="openLightbox(this.src)">
      <figcaption class="clip-bar" data-note="/photos/{{.ID}}/note">
        {{template "note" .}}
        <details class="menu">
          <summary aria-label="Photo options" title="Photo options"><svg viewBox="0 0 24 24" width="18" height="18" fill="currentColor"><circle cx="5" cy="12" r="1.8"/><circle cx="12" cy="12" r="1.8"/><circle cx="19" cy="12" r="1.8"/></svg></summary>
          <div class="menu-panel"><div class="menu-file">{{.OriginalName}}</div>
          <form method="POST" action="/photos/{{.ID}}/delete"><button class="btn btn-sm btn-danger" type="submit">Delete photo</button></form></div>
        </details>
      </figcaption>
    </figure>
    {{end}}
  </div>
  {{end}}

  <div{{if not (or .Videos .Photos)}} class="ses-empty"{{end}} style="margin-bottom:24px">
    {{if not (or .Videos .Photos)}}<p>No videos or photos from this session yet.</p>{{end}}
    <label class="btn btn-secondary" style="margin:0">+ Add video or photo<input type="file" id="media-upload-input" accept="video/*,image/*" style="display:none" onchange="handleMediaUpload(this,{{.ID}})"></label>
    <div id="upload-progress" style="display:none;margin-top:14px">
      <div style="background:var(--surface-3);border-radius:4px;height:8px;overflow:hidden">
        <div id="upload-bar" style="background:var(--accent-fill);height:100%;width:0%;transition:width .15s"></div>
      </div>
      <div id="upload-label" style="font-size:12px;color:var(--muted);margin-top:4px">Uploading…</div>
    </div>
  </div>
</div>

<aside class="ses-side">
  <h3>Details</h3>
  <dl>
    {{if .Notes}}<dt>Notes</dt><dd class="pre">{{.Notes}}</dd>{{end}}
    {{if .Location}}<dt>Place</dt><dd>{{.Location}}</dd>{{end}}
    {{if .Packs}}<dt>Packs flown</dt><dd class="packchips">{{range .Packs}}<a class="packchip {{.State}}" href="/packs/{{.PackID}}">{{.Label}}{{if .Drone}} <span style="font-weight:400">· {{.Drone}}</span>{{end}}</a>{{end}}</dd>{{end}}
    {{if .DroneBatteries}}<dt>Batteries</dt><dd>{{range .DroneBatteries}}<div>{{if .Brand}}{{.Brand}} {{end}}{{.Name}}{{if .CellLabel}} {{.CellLabel}}{{end}} × {{.Count}}{{if gt (len $.Drones) 1}} <span class="muted">{{.DroneName}}</span>{{end}}</div>{{end}}</dd>{{end}}
  </dl>
  {{if .Missing}}<p style="margin:0 0 14px"><a class="add-link" href="/log/{{.ID}}/edit">+ Add {{.Missing}}</a></p>{{end}}
  {{if and .Checklist (not .IsToday)}}{{template "checklist" .}}{{end}}
</aside>
</div>

<script src="https://cdn.jsdelivr.net/npm/hls.js@1.4"></script>
<script>
function attachVideo(video, src) {
  if (video.hlsInstance) { video.hlsInstance.destroy(); video.hlsInstance = null; }
  var isHls = src.indexOf('.m3u8') !== -1;
  if (isHls && typeof Hls !== 'undefined' && Hls.isSupported()) {
    var hls = new Hls();
    hls.loadSource(src);
    hls.attachMedia(video);
    video.hlsInstance = hls;
  } else if (isHls && video.canPlayType('application/vnd.apple.mpegurl')) {
    video.src = src;
    video.load();
  } else {
    video.src = src;
    video.load();
  }
}
function toggleOriginal(btn) {
  var video = btn.closest('.clip').querySelector('video');
  var toOriginal = btn.dataset.original !== '1';
  attachVideo(video, toOriginal ? video.dataset.original : video.dataset.mobile);
  btn.dataset.original = toOriginal ? '1' : '';
  btn.textContent = toOriginal ? 'Play mobile quality' : 'Play original quality';
  btn.closest('.menu').open = false;
  video.play().catch(function(){});
}
document.querySelectorAll('video[data-mobile]').forEach(function(v){ attachVideo(v, v.dataset.mobile); });
function handleMediaUpload(input, sessionId) {
  var file = input.files[0];
  if (!file) return;
  // Some browsers report no MIME type (or a non-video one) for .MOV etc., so fall back to the extension.
  var isVideo = file.type.startsWith('video/') ||
    /\.(mov|mp4|m4v|mkv|avi|webm|mts|m2ts|ts|3gp|lrv|insv)$/i.test(file.name);
  var action = isVideo ? '/log/' + sessionId + '/videos' : '/log/' + sessionId + '/photos';
  var fieldName = isVideo ? 'video' : 'photo';
  var fd = new FormData();
  fd.append(fieldName, file);
  var bar = document.getElementById('upload-bar');
  var label = document.getElementById('upload-label');
  var progress = document.getElementById('upload-progress');
  progress.style.display = 'block';
  bar.style.width = '0%';
  var xhr = new XMLHttpRequest();
  xhr.upload.onprogress = function(e) {
    if (e.lengthComputable) {
      var pct = Math.round(e.loaded / e.total * 100);
      bar.style.width = pct + '%';
      label.textContent = 'Uploading… ' + pct + '%';
    }
  };
  xhr.onload = function() {
    if (xhr.status < 400) {
      bar.style.width = '100%';
      label.textContent = 'Done!';
      window.location.reload();
    } else {
      label.textContent = 'Upload failed.';
    }
  };
  xhr.onerror = function() { label.textContent = 'Upload failed.'; };
  xhr.open('POST', action);
  xhr.send(fd);
  input.value = '';
}
function noteOpen(view) {
  var form = view.nextElementSibling;
  view.hidden = true; form.hidden = false; form.notes.focus();
}
function noteClose(form) {
  form.notes.value = form.notes.defaultValue;
  form.hidden = true; form.previousElementSibling.hidden = false;
}
function noteSave(form) {
  var text = form.notes.value.trim(), view = form.previousElementSibling;
  post(form.closest('[data-note]').dataset.note, {notes: text}).then(function(){
    form.notes.defaultValue = text;
    view.textContent = text || 'Add a note';
    view.classList.toggle('empty', !text);
    noteClose(form);
  }).catch(function(){ alert('The note was not saved. Try again.'); });
  return false;
}
function saveDrone(sel, videoID) {
  post('/videos/' + videoID + '/drone', {drone_id: sel.value}).then(function(){
    var name = sel.closest('.clip').querySelector('.clip-drone');
    if (name) name.textContent = sel.value ? sel.selectedOptions[0].textContent : '';
  }).catch(function(){ alert('The drone was not saved. Try again.'); });
}
// These endpoints answer with a redirect back to this page; don't follow it.
function post(url, data) {
  return fetch(url, {method: 'POST', body: new URLSearchParams(data), redirect: 'manual'}).then(function(r){
    if (r.type !== 'opaqueredirect' && !r.ok) throw new Error(r.status);
  });
}
function updateAllClear() {
  var boxes = Array.from(document.querySelectorAll('#preflight-checks input'));
  if (!boxes.length) return;
  var done = boxes.filter(function(b){ return b.checked; }).length, all = done === boxes.length;
  document.getElementById('cl-all-clear').hidden = !all;
  document.getElementById('cl-count').textContent = all ? '' : done + '/' + boxes.length;
}
function saveChecklistItem(cb) {
  updateAllClear();
  post('/log/{{.ID}}/checklist', {label: cb.dataset.label, checked: cb.checked ? '1' : '0'}).catch(function(){
    cb.checked = !cb.checked; updateAllClear();
    alert('The checklist was not saved. Try again.');
  });
}
updateAllClear();
// Option menus open upwards when there is no room below (the phone's bottom bar
// covers the last 70px), and close on an outside click or Escape.
document.querySelectorAll('.menu').forEach(function(m){
  m.addEventListener('toggle', function(){
    m.classList.remove('up');
    if (m.open && m.querySelector('.menu-panel').getBoundingClientRect().bottom > innerHeight - 70) m.classList.add('up');
  });
});
function closeMenus(except) { document.querySelectorAll('.menu[open]').forEach(function(m){ if (m !== except) m.open = false; }); }
document.addEventListener('click', function(e){ closeMenus(e.target.closest('.menu')); });
document.addEventListener('keydown', function(e){
  if (e.key !== 'Escape') return;
  var m = document.querySelector('.menu[open]');
  if (m) { m.open = false; m.querySelector('summary').focus(); }
});
</script>
{{end}}`
