package main

// ---- Page templates ----

const droneListTmpl = `{{define "content"}}
<style>
.drone-group { margin-bottom: 36px; }
.drone-group-title { display: flex; align-items: baseline; gap: 8px; }
.drone-group-title .count { color: var(--muted); font-weight: 400; font-size: 13px; }
.drone-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 560px), 1fr)); gap: 16px; }
.drone-card { position: relative; background: var(--surface); border: 1px solid var(--line); border-radius: 12px; overflow: hidden; display: flex; flex-direction: column; transition: border-color .15s, box-shadow .15s; }
.drone-card:hover { border-color: var(--accent); box-shadow: 0 1px 3px var(--shadow); }
.drone-card:focus-within { border-color: var(--accent); }
.drone-card-link { color: inherit; }
.drone-card-link:hover { text-decoration: none; }
.drone-card-link::after { content: ""; position: absolute; inset: 0; z-index: 1; }
.drone-card-link:focus-visible { outline: none; }
.drone-card:has(.drone-card-link:focus-visible) { outline: 2px solid var(--accent); outline-offset: 2px; }
.drone-card-photo { width: 100%; aspect-ratio: 3/2; background: var(--surface-2); display: flex; align-items: center; justify-content: center; overflow: hidden; flex-shrink: 0; color: var(--faint); }
.drone-card-photo img { width: 100%; height: 100%; object-fit: cover; display: block; }
.drone-card-body { padding: 12px 14px 14px; display: flex; align-items: flex-end; gap: 12px; flex: 1; min-width: 0; }
.drone-card-text { flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 4px; }
.drone-card-top { display: flex; align-items: center; gap: 8px; }
.drone-card-name { font-family: var(--serif); font-size: 22px; line-height: 1.2; letter-spacing: -0.01em; font-variant-numeric: lining-nums; color: var(--ink); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; flex: 1; min-width: 0; }
.drone-card-meta { font-size: 13px; color: var(--muted); display: flex; flex-wrap: wrap; gap: 2px 10px; align-items: center; }
.drone-card-bottom { flex: 0 0 auto; }
.last-flown { font-size: 13px; color: var(--muted); white-space: nowrap; }
.last-flown.stale { color: var(--warn); }
.quick-flight { position: relative; z-index: 2; }
.quick-flight .btn-sm { white-space: nowrap; min-height: 36px; padding: 4px 12px; }
.sub250 { color: var(--ok); }
/* Wide cards: recently flown, with the last session. */
.drone-grid:not(.compact) .drone-card { flex-direction: row; }
.drone-grid:not(.compact) .drone-card:only-child { max-width: 920px; }
.drone-grid:not(.compact) .drone-card-photo { width: 46%; }
.drone-grid:not(.compact) .drone-card-body { flex-direction: column; align-items: stretch; padding: 18px 20px; }
.drone-grid:not(.compact) .drone-card-text { flex: 0 0 auto; }
.drone-grid:not(.compact) .drone-card-name { font-size: 26px; }
.drone-last { position: relative; z-index: 2; display: block; margin: 0 -10px; padding: 8px 10px; border-radius: 8px; color: inherit; }
.drone-last:hover { text-decoration: none; background: var(--surface-2); }
.drone-last small { display: block; font-size: 12px; color: var(--muted); }
.drone-last b { display: block; font-size: 15px; font-weight: 500; color: var(--ink); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.drone-grid:not(.compact) .quick-flight { margin-top: auto; }
/* Compact tiles: everything not flown recently. */
.drone-grid.compact { grid-template-columns: repeat(auto-fill, minmax(280px, 1fr)); gap: 10px; }
.compact .drone-card { flex-direction: row; align-items: center; border-radius: 10px; }
.compact .drone-card-photo { width: 84px; aspect-ratio: 4/3; border-radius: 6px; margin: 8px 0 8px 8px; }
.compact .drone-card-photo svg { width: 28px; height: 28px; }
.compact .drone-card-body { padding: 8px 10px 8px 12px; align-items: center; }
.compact .drone-card-text { gap: 2px; }
.compact .last-flown { order: -1; font-size: 12px; }
.compact .meta-extra { display: none; }
.compact .drone-card-name { font-size: 18px; }
.compact .drone-card-meta { flex-wrap: nowrap; white-space: nowrap; overflow: hidden; font-size: 12px; }
.compact .drone-card.retired { opacity: .6; }
@media (max-width: 640px) {
  .drone-grid { grid-template-columns: 1fr; gap: 12px; }
  .drone-grid.compact { grid-template-columns: 1fr; gap: 8px; }
  .drone-grid:not(.compact) .drone-card { flex-direction: column; }
  .drone-grid:not(.compact) .drone-card-photo { width: 100%; aspect-ratio: 16/9; }
  .drone-grid:not(.compact) .drone-card-body { padding: 14px 16px 16px; }
  .drone-grid:not(.compact) .btn { width: 100%; min-height: 44px; }
  .compact .drone-card-photo { width: 72px; aspect-ratio: 4/3; }
}
</style>
<div class="page-header">
  <div class="page-header-left">
    <h2>Drones</h2>
  </div>
  <a href="/drones/new" class="btn btn-primary">+ Add drone</a>
</div>
{{if .Stale}}
<details class="warn-banner" id="stale-banner">
  <summary>{{len .Stale}} drone{{if ne (len .Stale) 1}}s are{{else}} is{{end}} marked flying but {{if ne (len .Stale) 1}}haven't{{else}}hasn't{{end}} flown in 90+ days. Shelve {{if ne (len .Stale) 1}}them{{else}}it{{end}}?</summary>
  <form method="POST" action="/drones/shelve" style="margin-top:10px">
    <div style="display:flex;flex-wrap:wrap;gap:6px 14px;color:var(--body)">
      {{range .Stale}}<label style="display:flex;gap:6px;align-items:center;margin:0;color:var(--body);font-size:13px"><input type="checkbox" name="ids" value="{{.ID}}" checked> {{.Name}} <span class="muted">{{if ge .DaysSinceFlown 0}}{{.DaysSinceFlown}}d{{else}}never flown{{end}}</span></label>{{end}}
    </div>
    <div style="display:flex;gap:8px;margin-top:10px">
      <button class="btn btn-sm btn-secondary" type="submit">Shelve selected</button>
      <button class="btn btn-sm btn-cancel" type="button" onclick="snoozeStale()">Not now</button>
    </div>
  </form>
</details>
<script>
function snoozeStale(){ try { localStorage.setItem('staleSnoozeUntil', Date.now() + 30*864e5); } catch(e){} document.getElementById('stale-banner').style.display='none'; }
try { if (+localStorage.getItem('staleSnoozeUntil') > Date.now()) document.getElementById('stale-banner').style.display='none'; } catch(e){}
</script>
{{end}}
{{if .Drones}}
{{range .Groups}}{{if .Drones}}
<section class="drone-group">
<h3 class="drone-group-title">{{.Title}} <span class="count">{{len .Drones}}</span></h3>
{{$compact := .Compact}}
<div class="drone-grid{{if .Compact}} compact{{end}}">
{{range .Drones}}
<div class="drone-card{{if eq .Status "retired"}} retired{{end}}">
  <div class="drone-card-photo">
    {{if .FirstPhotoID}}<img src="/photos/{{.FirstPhotoID}}" alt="" loading="lazy">{{else}}<svg viewBox="0 0 32 32" width="44" height="44" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><line x1="16" y1="16" x2="7" y2="7"/><line x1="16" y1="16" x2="25" y2="7"/><line x1="16" y1="16" x2="7" y2="25"/><line x1="16" y1="16" x2="25" y2="25"/><circle cx="7" cy="7" r="3.5"/><circle cx="25" cy="7" r="3.5"/><circle cx="7" cy="25" r="3.5"/><circle cx="25" cy="25" r="3.5"/></svg>{{end}}
  </div>
  <div class="drone-card-body">
    <div class="drone-card-text">
      <div class="drone-card-top">
        <a class="drone-card-link drone-card-name" href="/drones/{{.ID}}">{{.Name}}</a>
        {{if or (eq .Status "build") (eq .Status "repairing")}}<span class="badge {{badgeClass .Status}}">{{.Status}}{{if eq .Status "repairing"}} {{.DaysInStatus}}d{{end}}</span>{{end}}
      </div>
      <div class="drone-card-meta">
        {{if .SizeInch}}<span>{{.SizeInch}}"</span>{{end}}
        {{if .CellLabel}}<span>{{.CellLabel}}</span>{{end}}
        {{if gt .FlightCount 0}}<span class="meta-extra">{{.FlightCount}} flight{{if ne .FlightCount 1}}s{{end}}</span>{{end}}
        {{if .Sub250g}}<span class="sub250 meta-extra">sub 250g</span>{{end}}
        <span class="last-flown{{if and (eq .Status "flying") (gt .DaysSinceFlown 90)}} stale{{end}}">{{if lt .DaysSinceFlown 0}}never flown{{else if eq .DaysSinceFlown 0}}flown today{{else}}{{.DaysSinceFlown}}d ago{{end}}</span>
      </div>
    </div>
    {{if not $compact}}
    {{if .LastSessionID}}<a class="drone-last" href="/log/{{.LastSessionID}}"><small>Last session</small><b>{{.LastTitle}}</b><small>{{.LastSub}}</small></a>{{end}}
    <div class="drone-card-bottom quick-flight">
      {{if .HasFlightToday}}
      <button class="btn btn-sm btn-secondary" disabled title="Already flown today">+ Flight</button>
      {{else}}
      <form class="inline" method="POST" action="/drones/{{.ID}}/quick-flight">
        <button class="btn btn-sm btn-secondary" type="submit" title="Log a quick flight" onclick="return confirm('Log a quick flight for {{.Name}}?')">+ Flight</button>
      </form>
      {{end}}
    </div>
    {{end}}
  </div>
</div>
{{end}}
</div>
</section>
{{end}}{{end}}
{{else}}
<p class="muted">No drones yet. <a href="/drones/new">Add your first drone.</a></p>
{{end}}

{{end}}`

const droneEditTmpl = `{{define "content"}}
<a class="crumb" href="/drones/{{.ID}}">← {{.Name}}</a>
<div class="page-header">
  <div class="page-header-left" style="gap:12px;align-items:center">
    <input type="text" id="drone-name" value="{{.Name}}" oninput="saveDrone()" onblur="saveDrone()"
      style="background:none;border:none;border-radius:0;border-bottom:1px solid transparent;padding:2px 0;min-width:160px;width:auto;outline:none">
    <span id="status-badge" class="badge {{badgeClass .Status}}">{{.Status}}</span>
  </div>
  <div style="display:flex;gap:8px;align-items:center">
    <a href="/drones/{{.ID}}" class="btn btn-cancel">View</a>
    <form class="inline" method="POST" action="/drones/{{.ID}}/delete">
      <button class="btn btn-danger" type="submit">Delete</button>
    </form>
  </div>
</div>

<form id="drone-form" action="/drones/{{.ID}}/save" method="POST">
<div class="section">
  <div class="drone-cols" style="display:grid;grid-template-columns:1fr 1fr;gap:24px;max-width:900px">
    <div>
      <table style="border-collapse:collapse;width:100%">
        <tr><td style="padding:5px 12px 5px 0;color:var(--muted);white-space:nowrap;width:90px">Status</td><td>
          <select name="status" onchange="changeStatus(this)">
            <option value="build"     data-class="{{badgeClass "build"}}"     {{if eq .Status "build"}}selected{{end}}>build</option>
            <option value="flying"    data-class="{{badgeClass "flying"}}"    {{if eq .Status "flying"}}selected{{end}}>flying</option>
            <option value="repairing" data-class="{{badgeClass "repairing"}}" {{if eq .Status "repairing"}}selected{{end}}>repairing</option>
            <option value="shelved"   data-class="{{badgeClass "shelved"}}"   {{if eq .Status "shelved"}}selected{{end}}>shelved</option>
            <option value="retired"   data-class="{{badgeClass "retired"}}"   {{if eq .Status "retired"}}selected{{end}}>retired</option>
          </select>
        </td></tr>
        <tr><td style="padding:5px 12px 5px 0;color:var(--muted);white-space:nowrap">Size</td><td>
          <select name="size_id" onchange="filterFrames();saveDrone()">
            <option value="">—</option>
            {{range .Sizes}}<option value="{{.ID}}" {{if eq $.SizeID .ID}}selected{{end}}>{{.Label}}"</option>{{end}}
          </select>
        </td></tr>
        <tr><td style="padding:5px 12px 5px 0;color:var(--muted);white-space:nowrap">Cell Count</td><td>
          <select name="cell_id" onchange="saveDrone()">
            <option value="">—</option>
            {{range .Cells}}<option value="{{.ID}}" {{if eq $.CellID .ID}}selected{{end}}>{{.Label}}</option>{{end}}
          </select>
        </td></tr>
        <tr><td style="padding:5px 12px 5px 0;color:var(--muted);white-space:nowrap">Weight (g)</td><td>
          <input type="number" name="weight_g" value="{{.WeightG}}" min="0" placeholder="e.g. 250" onchange="saveDrone()" style="width:100px">
        </td></tr>
        <tr><td style="padding:5px 12px 5px 0;color:var(--muted);white-space:nowrap">Build Date</td><td>
          <input type="date" name="build_date" value="{{.BuildDate}}" onchange="saveDrone()">
        </td></tr>
        <tr><td style="padding:5px 12px 5px 0;color:var(--muted);white-space:nowrap">Sub 250g</td><td>
          <input type="checkbox" name="sub_250g" {{if .Sub250g}}checked{{end}} onchange="saveDrone()">
        </td></tr>
        <tr><td style="padding:5px 12px 5px 0;color:var(--muted);white-space:nowrap;vertical-align:top;padding-top:8px">Batteries</td><td>
          {{if .Batteries}}
          <div class="battery-checks" id="bat-checks">
            {{range .Batteries}}
            <label class="battery-check">
              <input type="checkbox" name="battery_ids" value="{{.ID}}" {{if .Checked}}checked{{end}} onchange="saveBatteries()">
              {{.Label}}
            </label>
            {{end}}
          </div>
          {{else}}<span class="muted">—</span>{{end}}
        </td></tr>
        <tr><td style="padding:5px 12px 5px 0;color:var(--muted);white-space:nowrap">Props</td><td><span class="muted">{{dash .PropNames}}</span></td></tr>
      </table>
    </div>
    <div>
      <table style="border-collapse:collapse;width:100%">
        <tr><td style="padding:5px 12px 5px 0;color:var(--muted);white-space:nowrap;width:90px">Frame</td><td>
          <select name="frame_id" onchange="saveDrone()">
            <option value="">— none —</option>
            {{range .Frames}}<option value="{{.ID}}" data-size-id="{{.SizeID}}" {{if eq $.FrameID .ID}}selected{{end}}>{{.Label}}</option>{{end}}
          </select>
        </td></tr>
        <tr><td style="padding:5px 12px 5px 0;color:var(--muted);white-space:nowrap">FC</td><td>
          <select name="fc_id" onchange="saveDrone()">
            <option value="">— none —</option>
            {{range .FCs}}<option value="{{.ID}}" {{if eq $.FCID .ID}}selected{{end}}>{{.Label}}</option>{{end}}
          </select>
        </td></tr>
        <tr><td style="padding:5px 12px 5px 0;color:var(--muted);white-space:nowrap">ESC</td><td>
          <select name="esc_id" onchange="saveDrone()">
            <option value="">— none —</option>
            {{range .ESCs}}<option value="{{.ID}}" {{if eq $.ESCID .ID}}selected{{end}}>{{.Label}}</option>{{end}}
          </select>
        </td></tr>
        <tr><td style="padding:5px 12px 5px 0;color:var(--muted);white-space:nowrap">VTX</td><td>
          <select name="vtx_id" onchange="saveDrone()">
            <option value="">— none —</option>
            {{range .VTXs}}<option value="{{.ID}}" {{if eq $.VTXID .ID}}selected{{end}}>{{.Label}}</option>{{end}}
          </select>
        </td></tr>
        <tr><td style="padding:5px 12px 5px 0;color:var(--muted);white-space:nowrap">Motors</td><td><div class="drone-motor-row" style="display:flex;gap:8px;align-items:center">
          <select name="motor_id" onchange="saveDrone()">
            <option value="">— none —</option>
            {{range .Motors}}<option value="{{.ID}}" {{if eq $.MotorID .ID}}selected{{end}}>{{.Label}}</option>{{end}}
          </select>
          <input type="number" name="motor_count" value="{{if .MotorCount}}{{.MotorCount}}{{else}}4{{end}}" min="1" onchange="saveDrone()" style="width:60px" title="Motor count">
        </div></td></tr>
        <tr><td style="padding:5px 12px 5px 0;color:var(--muted);white-space:nowrap">GPS</td><td>
          <select name="gps_id" onchange="saveDrone()">
            <option value="">— none —</option>
            {{range .GPSs}}<option value="{{.ID}}" {{if eq $.GPSID .ID}}selected{{end}}>{{.Label}}</option>{{end}}
          </select>
        </td></tr>
        <tr><td style="padding:5px 12px 5px 0;color:var(--muted);white-space:nowrap">RX</td><td>
          <select name="rx_id" onchange="saveDrone()">
            <option value="">— none —</option>
            {{range .RXs}}<option value="{{.ID}}" {{if eq $.RXID .ID}}selected{{end}}>{{.Label}}</option>{{end}}
          </select>
        </td></tr>
        <tr><td style="padding:5px 12px 5px 0;color:var(--muted);white-space:nowrap;vertical-align:top;padding-top:8px">Notes</td><td>
          <textarea name="notes" rows="4" style="width:100%;resize:vertical" onchange="saveDrone()">{{.Notes}}</textarea>
        </td></tr>
      </table>
    </div>
  </div>
</div>
</form>
<script>
function changeStatus(sel) {
  var opt = sel.options[sel.selectedIndex];
  var badge = document.getElementById('status-badge');
  badge.textContent = opt.value;
  badge.className = 'badge ' + (opt.getAttribute('data-class') || '');
  saveDroneNow();
}
var _saveDroneTimer = null;
function saveDroneNow() {
  clearTimeout(_saveDroneTimer);
  var form = document.getElementById('drone-form');
  var body = new URLSearchParams(new FormData(form));
  body.set('name', document.getElementById('drone-name').value);
  fetch(form.action, {method:'POST', body:body}).then(function(r) {
    if (!r.ok) console.error('save failed', r.status);
  }).catch(function(e) { console.error('save failed', e); });
}
function saveDrone() {
  clearTimeout(_saveDroneTimer);
  _saveDroneTimer = setTimeout(saveDroneNow, 300);
}
function saveBatteries() {
  var checks = document.querySelectorAll('#bat-checks input[type=checkbox]');
  var body = new URLSearchParams();
  checks.forEach(function(cb) { if (cb.checked) body.append('battery_ids', cb.value); });
  fetch('/drones/{{.ID}}/batteries', {method:'POST', body:body}).catch(function(e) { console.error('save failed', e); });
}
function filterFrames() {
  var sizeSelect = document.querySelector('select[name="size_id"]');
  var frameSelect = document.querySelector('select[name="frame_id"]');
  if (!sizeSelect || !frameSelect) return;
  var sizeVal = sizeSelect.value;
  Array.prototype.forEach.call(frameSelect.options, function(opt) {
    if (!opt.value) return;
    var frameSizeId = opt.getAttribute('data-size-id') || '0';
    var hide = sizeVal && frameSizeId !== '0' && frameSizeId !== sizeVal;
    opt.hidden = hide;
    if (hide && opt.selected) { opt.selected = false; frameSelect.value = ''; }
  });
}
filterFrames();
</script>
<script>
// Label part options with how many are spare, and warn when the pick has none.
(function(){
  var SPARE = {{.Spare}} || {};
  Object.keys(SPARE).forEach(function(col){
    var sel = document.querySelector('select[name="' + col + '"]'); if (!sel) return;
    var cur = sel.value;
    Array.from(sel.options).forEach(function(o){
      if (!o.value || !(o.value in SPARE[col])) return;
      var n = SPARE[col][o.value];
      o.dataset.spare = n;
      o.text = o.text + (o.value === cur ? '' : n > 0 ? '  · ' + n + ' spare' : '  · none spare');
    });
    var warn = document.createElement('div');
    warn.className = 'spare-warn'; warn.style.cssText = 'color:var(--warn);font-size:12px;margin-top:4px;display:none';
    sel.insertAdjacentElement('afterend', warn);
    function check(){
      var o = sel.options[sel.selectedIndex], need = 1;
      if (col === 'motor_id') { var mc = document.querySelector('input[name="motor_count"]'); need = mc ? (+mc.value || 4) : 4; }
      var n = o && o.dataset.spare !== undefined ? +o.dataset.spare : null;
      if (n !== null && n < need) {
        warn.textContent = sel.value === cur
          ? '⚠ Over-installed: other drones already use ' + (n <= 0 ? 'all you own' : 'all but ' + n) + ' — check Owned in Inventory.'
          : '⚠ You own ' + (n <= 0 ? 'no spare' : 'only ' + n + ' spare') + (col === 'motor_id' ? ' (need ' + need + ')' : '') + ' — this will show as over-installed in Inventory.';
        warn.style.display = '';
      }
      else warn.style.display = 'none';
    }
    sel.addEventListener('change', check); check();
  });
})();
</script>
{{end}}`

const droneTmpl = `{{define "content"}}
<a class="crumb" href="/drones">← Drones</a>
<div class="page-header">
  <div class="page-header-left" style="gap:12px;align-items:center">
    <h2 style="margin:0">{{.Name}}</h2>
    <span class="badge {{badgeClass .Status}}">{{.Status}}</span>
    {{if eq .Status "repairing"}}<span style="color:var(--warn);font-size:13px">for {{.DaysInStatus}} day{{if ne .DaysInStatus 1}}s{{end}}</span>{{end}}
  </div>
  <div style="display:flex;gap:8px;align-items:center">
    {{if ne .Status "retired"}}{{if .FlownToday}}<button class="btn btn-secondary" disabled title="Already flown today">+ Flight</button>{{else}}<form class="inline" method="POST" action="/drones/{{.ID}}/quick-flight"><input type="hidden" name="back" value="drone"><button class="btn btn-secondary" type="submit" title="Log a quick flight" onclick="return confirm('Log a quick flight for {{.Name}}?')">+ Flight</button></form>{{end}}{{end}}
    <a href="/drones/{{.ID}}/edit" class="btn btn-secondary"><svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" style="vertical-align:-2px;margin-right:5px"><path d="M4 20h4L19 9l-4-4L4 16z"/></svg>Edit</a>
  </div>
</div>

<style>
.drone-hero { display: grid; grid-template-columns: minmax(0, 1.2fr) minmax(0, 1fr); gap: 24px; margin-bottom: 32px; align-items: start; }
.hero-photo { position: relative; aspect-ratio: 3/2; background: var(--surface); border: 1px solid var(--line); border-radius: 12px; overflow: hidden; display: flex; align-items: center; justify-content: center; color: var(--faint); }
.hero-photo img { width: 100%; height: 100%; object-fit: cover; cursor: zoom-in; display: block; }
.thumbs { display: flex; gap: 8px; margin-top: 8px; flex-wrap: wrap; }
.thumb { position: relative; width: 64px; height: 48px; border-radius: 6px; overflow: hidden; border: 1px solid var(--line); }
.thumb img { width: 100%; height: 100%; object-fit: cover; cursor: pointer; display: block; }
.thumb.active { border-color: var(--accent); }
.hero-del { position: absolute; top: 8px; right: 8px; margin: 0; opacity: 0; transition: opacity .15s; }
.hero-photo:hover .hero-del, .hero-del:focus-within { opacity: 1; }
.hero-del button { width: 40px; height: 40px; display: flex; align-items: center; justify-content: center; background: var(--photo-scrim); border: none; color: var(--on-photo); border-radius: 8px; cursor: pointer; }
.thumb-add { width: 64px; height: 48px; border: 1px dashed var(--line); border-radius: 6px; display: flex; align-items: center; justify-content: center; color: var(--muted); cursor: pointer; font-size: 20px; margin: 0; }
.thumb-add:hover { border-color: var(--accent); color: var(--accent); }
.spec-card { background: var(--surface); border: 1px solid var(--line); border-radius: 12px; padding: 6px 16px; }
.spec-row { display: grid; grid-template-columns: 90px 1fr; gap: 12px; padding: 8px 0; border-bottom: 1px solid var(--line-soft); font-size: 13px; }
.spec-row:last-child { border-bottom: none; }
.spec-row dt { color: var(--muted); }
.spec-row dd { margin: 0; color: var(--body); }
.tl-head { display: flex; align-items: center; justify-content: space-between; margin-bottom: 12px; max-width: 760px; }
.tl-head h3 { margin: 0; }
.log-form { display: none; background: var(--surface); border: 1px solid var(--line); border-radius: 12px; padding: 16px; margin-bottom: 16px; max-width: 760px; }
.log-form.open { display: block; }
.timeline { display: flex; flex-direction: column; gap: 8px; max-width: 760px; }
.tl-item { background: var(--surface); border: 1px solid var(--line); border-left: 3px solid var(--line); border-radius: 6px; padding: 10px 14px; display: flex; gap: 12px; align-items: flex-start; }
.tl-item.flight { border-left-color: var(--info); }
.tl-item.crash { border-left-color: var(--bad); }
.tl-item.maint { border-left-color: var(--warn); }
.tl-icon { flex: 0 0 auto; padding-top: 2px; color: var(--muted); }
.tl-item.flight .tl-icon { color: var(--info); }
.tl-item.crash .tl-icon { color: var(--bad); }
.tl-item.maint .tl-icon { color: var(--warn); }
.tl-date { flex: 0 0 auto; color: var(--muted); font-size: 13px; white-space: nowrap; padding-top: 1px; min-width: 52px; }
.tl-main { flex: 1; min-width: 0; }
.tl-main a.tl-title { color: var(--body); font-weight: 500; }
.tl-body { white-space: pre-wrap; word-break: break-word; }
.tl-edit-btn { flex: 0 0 auto; width: 40px; height: 40px; margin: -9px -10px -9px 0; display: flex; align-items: center; justify-content: center; background: none; border: none; color: var(--muted); cursor: pointer; border-radius: 8px; opacity: 0; }
.tl-item:hover .tl-edit-btn, .tl-edit-btn:focus { opacity: 1; }
.tl-edit-btn:hover { color: var(--ink); background: var(--surface-2); }
.timeline:not(.all) .older { display: none; }
.drone-history { margin: 24px 0 0; }
.dle-form { display: none; flex-direction: column; gap: 8px; }
@media (max-width: 900px) { .drone-hero { grid-template-columns: 1fr; } }
@media (pointer: coarse) { .tl-edit-btn, .hero-del { opacity: 1; } }
@media (max-width: 640px) { .tl-date { min-width: 0; } .tl-item { flex-wrap: wrap; } }
</style>

<div class="drone-hero">
  <div>
    <div class="hero-photo">
      {{if .Photos}}{{with index .Photos 0}}<img id="hero-img" src="/photos/{{.ID}}" alt="" onclick="openLightbox(this.src)">
      <form class="hero-del" id="hero-del" method="POST" action="/photos/{{.ID}}/delete" onsubmit="return confirm('Delete this photo?')"><button type="submit" title="Delete this photo" aria-label="Delete this photo"><svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 7h16M10 11v6M14 11v6M6 7l1 13h10l1-13M9 7V4h6v3"/></svg></button></form>{{end}}
      {{else}}<svg viewBox="0 0 32 32" width="64" height="64" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><line x1="16" y1="16" x2="7" y2="7"/><line x1="16" y1="16" x2="25" y2="7"/><line x1="16" y1="16" x2="7" y2="25"/><line x1="16" y1="16" x2="25" y2="25"/><circle cx="7" cy="7" r="3.5"/><circle cx="25" cy="7" r="3.5"/><circle cx="7" cy="25" r="3.5"/><circle cx="25" cy="25" r="3.5"/></svg>{{end}}
    </div>
    <div class="thumbs">
      {{range $i, $p := .Photos}}
      <div class="thumb{{if eq $i 0}} active{{end}}">
        <img src="/photos/{{$p.ID}}" alt="" loading="lazy" onclick="showHero(this)" data-del="/photos/{{$p.ID}}/delete">
      </div>
      {{end}}
      <form method="POST" action="/drones/{{.ID}}/photos" enctype="multipart/form-data" style="margin:0">
        <label class="thumb-add" title="Upload photo">+<input type="file" name="photo" accept="image/*" style="display:none" onchange="this.closest('form').requestSubmit()"></label>
      </form>
    </div>
  </div>
  <div>
    {{if eq .Status "retired"}}<p class="muted" style="font-size:13px;margin:0 0 10px">Retired — these parts count as spare in Inventory. Set the status back to flying to reclaim them.</p>{{end}}
    {{if .Spec}}
    <dl class="spec-card" style="margin:0">
      {{range .Spec}}<div class="spec-row"><dt>{{.Label}}</dt><dd>{{.Value}}</dd></div>{{end}}
    </dl>
    {{else}}
    <div class="spec-card" style="padding:16px"><span class="muted">No parts recorded yet.</span> <a href="/drones/{{.ID}}/edit">Add the build →</a></div>
    {{end}}
<div class="section drone-history">
  <div class="tl-head">
    <h3>History</h3>
    <button class="btn btn-sm btn-secondary" type="button" onclick="toggleLogForm()">+ Log entry</button>
  </div>
  <div class="log-form" id="log-form">
  <form method="POST" action="/drones/{{.ID}}/log" style="display:flex;flex-direction:column;gap:10px">
    <div style="display:flex;gap:12px;align-items:flex-start;flex-wrap:wrap">
      <div class="form-group" style="flex:0 0 auto;margin:0">
        <label>Date &amp; Time</label>
        <input type="datetime-local" name="logged_at" id="log_at" style="width:200px">
      </div>
      <div class="form-group" style="flex:1 1 300px;margin:0">
        <label>Note</label>
        <textarea name="body" id="log_body" rows="3" placeholder="e.g. replaced motor, adjusted PID, tuned rates…" style="resize:vertical"></textarea>
      </div>
    </div>
    {{if .Parts}}
    <div style="display:flex;gap:12px;align-items:flex-end;flex-wrap:wrap">
      <div class="form-group" style="flex:1 1 300px;max-width:420px;margin:0">
        <label>Part used (optional — decrements stock)</label>
        <select name="part">
          <option value="">— none —</option>
          {{range .Parts}}<option value="{{.Value}}">{{.Label}}</option>{{end}}
        </select>
      </div>
      <div class="form-group" style="max-width:80px;margin:0">
        <label>Qty</label>
        <input type="number" name="part_qty" value="1" min="1">
      </div>
    </div>
    {{end}}
    <div style="display:flex;gap:8px"><button class="btn btn-primary" type="submit">Add entry</button><button class="btn btn-cancel" type="button" onclick="toggleLogForm()">Cancel</button></div>
  </form>
  </div>

{{if .Timeline}}
<div class="timeline">
{{range $i, $e := .Timeline}}
{{if eq .Kind "session"}}
<div class="tl-item {{if ge $i 6}}older {{end}}{{if eq .SessionType "crash"}}crash{{else if eq .SessionType "maintenance"}}maint{{else}}flight{{end}}">
  <span class="tl-icon"><svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M2 16l20-8-8 14-3-6z"/></svg></span>
  <span class="tl-date">{{.Date}}</span>
  <div class="tl-main">
    <a class="tl-title" href="/log/{{.SessionID}}">{{if .SessionTitle}}{{.SessionTitle}}{{else}}<span class="muted">Untitled session</span>{{end}}</a>
    {{if ne .SessionType "flight"}}<span class="badge {{badgeClass .SessionType}}" style="margin-left:6px">{{.SessionType}}</span>{{end}}
    {{if .Location}}<span class="muted" style="font-size:13px;margin-left:8px">@ {{.Location}}</span>{{end}}
  </div>
  {{if gt .DurationMin 0}}<span class="muted" style="font-size:13px">{{.DurationMin}} min</span>{{end}}
</div>
{{else}}
<div class="tl-item {{if ge $i 6}}older {{end}}maint">
  <span class="tl-icon"><svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg></span>
  <span class="tl-date">{{.LoggedAt}}</span>
  <div class="tl-main">
    <div class="tl-body">{{.Body}}</div>
    <form class="dle-form" method="POST" action="/drone-log/{{.LogID}}/edit">
      <div style="display:flex;gap:8px;flex-wrap:wrap;align-items:flex-start">
        <input type="datetime-local" name="logged_at" value="{{.LoggedAtInput}}" style="flex:0 0 auto;width:auto;font-size:13px">
        <textarea name="body" rows="3" style="flex:1;min-width:200px;resize:vertical;font-size:14px">{{.Body}}</textarea>
      </div>
      <div style="display:flex;gap:6px;align-items:center">
        <button class="btn btn-sm btn-primary" type="submit">Save</button>
        <button class="btn btn-sm btn-cancel" type="button" onclick="dleClose(this)">Cancel</button>
        <span style="flex:1"></span>
        <button class="btn btn-sm btn-danger" type="submit" formaction="/drone-log/{{.LogID}}/delete" onclick="return confirm('Delete this log entry?')">Delete</button>
      </div>
    </form>
  </div>
  <button class="tl-edit-btn" type="button" title="Edit entry" aria-label="Edit entry" onclick="dleOpen(this)"><svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 20h4L19 9l-4-4L4 16z"/></svg></button>
</div>
{{end}}
{{end}}
</div>
{{if gt (len .Timeline) 6}}<button class="btn btn-sm btn-secondary" type="button" style="margin-top:10px" onclick="this.previousElementSibling.classList.add('all');this.remove()">Show all {{len .Timeline}}</button>{{end}}
{{else}}
<p class="muted">No history yet.</p>
{{end}}
</div>
  </div>
</div>
<script>
function toggleLogForm(){var f=document.getElementById('log-form');f.classList.toggle('open');if(f.classList.contains('open')){var el=document.getElementById('log_at');if(el&&!el.value){var n=new Date();n.setMinutes(n.getMinutes()-n.getTimezoneOffset());el.value=n.toISOString().slice(0,16);}document.getElementById('log_body').focus();}}
function showHero(img){var h=document.getElementById('hero-img');if(h)h.src=img.src;var d=document.getElementById('hero-del');if(d)d.action=img.dataset.del;document.querySelectorAll('.thumb').forEach(function(t){t.classList.toggle('active',t.contains(img));});}
function dleOpen(btn){var it=btn.closest('.tl-item');it.querySelector('.tl-body').style.display='none';it.querySelector('.dle-form').style.display='flex';btn.style.display='none';}
function dleClose(btn){var it=btn.closest('.tl-item');it.querySelector('.tl-body').style.display='';it.querySelector('.dle-form').style.display='none';it.querySelector('.tl-edit-btn').style.display='';}
</script>
{{end}}`

const droneFormTmpl = `{{define "content"}}
<div class="page-header">
  <h2>{{if .ID}}Edit Drone{{else}}New Drone{{end}}</h2>
</div>
<div class="form-page">
{{if .Error}}<div class="error-box">{{.Error}}</div>{{end}}
<form method="POST">
  <div class="form-group">
    <label>Name *</label>
    <input type="text" name="name" value="{{.Name}}" required autofocus>
  </div>
  <div class="form-row">
    <div class="form-group">
      <label>Status</label>
      <select name="status">
        <option value="build"   {{if eq .Status "build"}}selected{{end}}>build</option>
        <option value="flying"  {{if eq .Status "flying"}}selected{{end}}>flying</option>
        <option value="retired" {{if eq .Status "retired"}}selected{{end}}>retired</option>
        <option value="repairing" {{if eq .Status "repairing"}}selected{{end}}>repairing</option>
        <option value="shelved" {{if eq .Status "shelved"}}selected{{end}}>shelved</option>
      </select>
    </div>
    <div class="form-group">
      <label>Build Date</label>
      <input type="date" name="build_date" value="{{.BuildDate}}">
    </div>
    <div class="form-group">
      <label>Size (in)</label>
      <select name="size_id">
        <option value="">—</option>
        {{range .Sizes}}<option value="{{.ID}}" {{if eq $.SizeID .ID}}selected{{end}}>{{.Label}}"</option>{{end}}
      </select>
    </div>
    <div class="form-group">
      <label>Cell Count</label>
      <select name="cell_id">
        <option value="">—</option>
        {{range .Cells}}<option value="{{.ID}}" {{if eq $.CellID .ID}}selected{{end}}>{{.Label}}</option>{{end}}
      </select>
    </div>
    <div class="form-group" style="max-width:120px">
      <label>Weight (g)</label>
      <input type="number" name="weight_g" value="{{.WeightG}}" placeholder="e.g. 250" min="0">
    </div>
    <div class="form-group" style="justify-content:flex-end;padding-bottom:6px">
      <label style="display:flex;align-items:center;gap:8px;cursor:pointer">
        <input type="checkbox" name="sub_250g" {{if .Sub250g}}checked{{end}}>
        Sub 250g
      </label>
    </div>
  </div>
  <div class="form-row">
    <div class="form-group">
      <label>Frame</label>
      <select name="frame_id">
        <option value="">— none —</option>
        {{range .Frames}}
        <option value="{{.ID}}" data-size-id="{{.SizeID}}" {{if eq $.FrameID .ID}}selected{{end}}>{{.Label}}</option>
        {{end}}
      </select>
    </div>
    <div class="form-group">
      <label>Flight Controller</label>
      <select name="fc_id">
        <option value="">— none —</option>
        {{range .FCs}}
        <option value="{{.ID}}" {{if eq $.FCID .ID}}selected{{end}}>{{.Label}}</option>
        {{end}}
      </select>
    </div>
  </div>
  <div class="form-row">
    <div class="form-group">
      <label>ESC</label>
      <select name="esc_id">
        <option value="">— none —</option>
        {{range .ESCs}}
        <option value="{{.ID}}" {{if eq $.ESCID .ID}}selected{{end}}>{{.Label}}</option>
        {{end}}
      </select>
    </div>
    <div class="form-group">
      <label>VTX / Air Unit</label>
      <select name="vtx_id">
        <option value="">— none —</option>
        {{range .VTXs}}
        <option value="{{.ID}}" {{if eq $.VTXID .ID}}selected{{end}}>{{.Label}}</option>
        {{end}}
      </select>
    </div>
  </div>
  <div class="form-row">
    <div class="form-group">
      <label>Motors</label>
      <select name="motor_id">
        <option value="">— none —</option>
        {{range .Motors}}
        <option value="{{.ID}}" {{if eq $.MotorID .ID}}selected{{end}}>{{.Label}}</option>
        {{end}}
      </select>
    </div>
    <div class="form-group" style="max-width:100px">
      <label>Motor count</label>
      <input type="number" name="motor_count" value="{{if .MotorCount}}{{.MotorCount}}{{else}}4{{end}}" min="1">
    </div>
  </div>
  <div class="form-row">
    <div class="form-group">
      <label>GPS Module</label>
      <select name="gps_id">
        <option value="">— none —</option>
        {{range .GPSs}}
        <option value="{{.ID}}" {{if eq $.GPSID .ID}}selected{{end}}>{{.Label}}</option>
        {{end}}
      </select>
    </div>
    <div class="form-group">
      <label>Radio Receiver</label>
      <select name="rx_id">
        <option value="">— none —</option>
        {{range .RXs}}
        <option value="{{.ID}}" {{if eq $.RXID .ID}}selected{{end}}>{{.Label}}</option>
        {{end}}
      </select>
    </div>
  </div>
  {{if .Batteries}}
  <div class="form-group">
    <label>Batteries</label>
    <div class="battery-checks">
      {{range .Batteries}}
      <label class="battery-check">
        <input type="checkbox" name="battery_ids" value="{{.ID}}" {{if .Checked}}checked{{end}}>
        {{.Label}}
      </label>
      {{end}}
    </div>
  </div>
  {{end}}
  {{if .Props}}
  <div class="form-group">
    <label>Props</label>
    <div class="battery-checks">
      {{range .Props}}
      <label class="battery-check">
        <input type="checkbox" name="prop_ids" value="{{.ID}}" {{if .Checked}}checked{{end}}>
        {{.Label}}
      </label>
      {{end}}
    </div>
  </div>
  {{end}}
  <div class="form-group">
    <label>Notes</label>
    <textarea name="notes">{{.Notes}}</textarea>
  </div>
  <div class="form-actions">
    <button class="btn btn-primary" type="submit">{{if .ID}}Save Changes{{else}}Create Drone{{end}}</button>
    <a href="/drones" class="btn btn-cancel">Cancel</a>
  </div>
</form>

{{if .ID}}
<h3 style="margin-top:32px">Photos</h3>
{{if .Photos}}
<div style="display:grid;grid-template-columns:repeat(auto-fill,minmax(200px,1fr));gap:16px;max-width:700px;margin-bottom:16px">
{{range .Photos}}
<div style="background:var(--surface);border:1px solid var(--line);border-radius:6px;padding:10px">
  <img src="/photos/{{.ID}}" style="width:100%;border-radius:4px;display:block;max-height:200px;object-fit:cover">
  <form method="POST" action="/photos/{{.ID}}/note" style="margin-top:8px;display:flex;gap:6px;align-items:flex-start">
    <textarea name="notes" rows="2" style="flex:1;resize:vertical;font-size:13px" placeholder="Add a note…">{{.Notes}}</textarea>
    <button class="btn btn-sm btn-edit" type="submit">Save</button>
  </form>
  <form method="POST" action="/photos/{{.ID}}/delete" style="margin-top:6px">
    <button class="btn btn-sm btn-danger" type="submit">Delete</button>
  </form>
</div>
{{end}}
</div>
{{else}}
<p class="muted" style="margin-bottom:8px">No photos yet.</p>
{{end}}
<form method="POST" action="/drones/{{.ID}}/photos" enctype="multipart/form-data" class="upload-form">
  <label class="btn btn-secondary">Upload Photo<input type="file" name="photo" accept="image/*" style="display:none" onchange="this.closest('form').requestSubmit()"></label>
</form>
{{end}}
</div>
<script>
(function() {
  var sizeSelect = document.querySelector('select[name="size_id"]');
  var frameSelect = document.querySelector('select[name="frame_id"]');
  if (!sizeSelect || !frameSelect) return;
  function filterFrames() {
    var sizeVal = sizeSelect.value;
    Array.prototype.forEach.call(frameSelect.options, function(opt) {
      if (!opt.value) return;
      var frameSizeId = opt.getAttribute('data-size-id') || '0';
      var hide = sizeVal && frameSizeId !== '0' && frameSizeId !== sizeVal;
      opt.hidden = hide;
      if (hide && opt.selected) { opt.selected = false; frameSelect.value = ''; }
    });
  }
  sizeSelect.addEventListener('change', filterFrames);
  filterFrames();
})();
</script>
<script>
// Label part options with how many are spare, and warn when the pick has none.
(function(){
  var SPARE = {{.Spare}} || {};
  Object.keys(SPARE).forEach(function(col){
    var sel = document.querySelector('select[name="' + col + '"]'); if (!sel) return;
    var cur = sel.value;
    Array.from(sel.options).forEach(function(o){
      if (!o.value || !(o.value in SPARE[col])) return;
      var n = SPARE[col][o.value];
      o.dataset.spare = n;
      o.text = o.text + (o.value === cur ? '' : n > 0 ? '  · ' + n + ' spare' : '  · none spare');
    });
    var warn = document.createElement('div');
    warn.className = 'spare-warn'; warn.style.cssText = 'color:var(--warn);font-size:12px;margin-top:4px;display:none';
    sel.insertAdjacentElement('afterend', warn);
    function check(){
      var o = sel.options[sel.selectedIndex], need = 1;
      if (col === 'motor_id') { var mc = document.querySelector('input[name="motor_count"]'); need = mc ? (+mc.value || 4) : 4; }
      var n = o && o.dataset.spare !== undefined ? +o.dataset.spare : null;
      if (n !== null && n < need) {
        warn.textContent = sel.value === cur
          ? '⚠ Over-installed: other drones already use ' + (n <= 0 ? 'all you own' : 'all but ' + n) + ' — check Owned in Inventory.'
          : '⚠ You own ' + (n <= 0 ? 'no spare' : 'only ' + n + ' spare') + (col === 'motor_id' ? ' (need ' + need + ')' : '') + ' — this will show as over-installed in Inventory.';
        warn.style.display = '';
      }
      else warn.style.display = 'none';
    }
    sel.addEventListener('change', check); check();
  });
})();
</script>
{{end}}`
