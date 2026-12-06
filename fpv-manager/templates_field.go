package main

const fieldTmpl = `{{define "content"}}
<style>
.field { max-width: 560px; }
.field h3 { margin: 22px 0 8px; font-size: 13px; text-transform: uppercase; letter-spacing: .5px; color: #8b949e; }
.chipset { display: flex; flex-wrap: wrap; gap: 8px; }
.tchip { position: relative; }
.tchip input { position: absolute; opacity: 0; pointer-events: none; }
.tchip span { display: inline-block; padding: 9px 14px; border: 1px solid #30363d; border-radius: 20px; background: #161b22; color: #c9d1d9; cursor: pointer; font-size: 14px; user-select: none; }
.tchip input:checked + span { background: rgba(88,166,255,.15); border-color: #58a6ff; color: #f0f6fc; }
.pack-group { margin-bottom: 10px; }
.pack-group .who { font-size: 12px; color: #8b949e; margin-bottom: 6px; }
.pack { display: inline-flex; align-items: center; gap: 0; border: 1px solid #30363d; border-radius: 20px; background: #161b22; margin: 0 6px 6px 0; overflow: hidden; }
.pack.on { border-color: #3fb950; background: rgba(63,185,80,.1); }
.pack .lbl { padding: 0 10px; font-size: 13px; }
.pack button { background: none; border: none; color: #8b949e; width: 38px; height: 38px; font-size: 18px; cursor: pointer; }
.pack button:active { background: #30363d; }
.pack b { min-width: 18px; text-align: center; color: #f0f6fc; }
.place-hint { font-size: 12px; color: #8b949e; margin-top: 6px; }
.field-actions { position: sticky; bottom: 0; background: #0d1117; padding: 12px 0; margin-top: 20px; border-top: 1px solid #21262d; display: flex; gap: 10px; align-items: center; }
.field-actions .btn-primary { flex: 1; padding: 12px; font-size: 16px; }
@media (max-width: 640px) { .field-actions { bottom: calc(58px + env(safe-area-inset-bottom)); } }
details.more summary { cursor: pointer; color: #8b949e; font-size: 13px; margin-top: 18px; }
</style>
<a class="crumb" href="/log">← Log</a>
<div class="page-header"><h2>Field log</h2><a class="muted" href="/log/new" style="font-size:13px">Full form →</a></div>
<form class="field" method="POST" action="/log/new" id="field-form">
  <input type="hidden" name="type" value="flight">
  <input type="hidden" name="session_date" value="{{.Today}}">

  <h3>Drones</h3>
  <div class="chipset">
    {{range .Drones}}<label class="tchip"><input type="checkbox" name="drone_ids" value="{{.ID}}" {{if .Selected}}checked{{end}} onchange="renderPacks()"><span>{{.Name}}</span></label>{{end}}
  </div>

  <h3>Batteries</h3>
  <div id="packs"><p class="muted" style="font-size:13px">Pick a drone first.</p></div>
  <div id="pack-inputs"></div>

  <h3>Place</h3>
  <select name="location" id="place">
    <option value="">—</option>
    {{range .Places}}<option value="{{.Name}}" data-lat="{{if .Lat}}{{.Lat}}{{end}}" data-lng="{{if .Lng}}{{.Lng}}{{end}}" {{if eq .Name $.LastPlace}}selected{{end}}>{{.Label}}</option>{{end}}
  </select>
  <div class="place-hint" id="place-hint">{{if .LastPlace}}Your last place.{{end}}</div>

  <details class="more">
    <summary>Title &amp; notes (optional — add later)</summary>
    <div class="form-group" style="margin-top:10px"><input type="text" name="title" placeholder="Title"></div>
    <div class="form-group"><textarea name="notes" placeholder="Notes"></textarea></div>
  </details>

  <div class="field-actions">
    <button class="btn btn-primary" type="submit">Log session</button>
  </div>
</form>
<script>
var DRONES = { {{range .Drones}}"{{.ID}}": {name: "{{.Name}}", packs: [{{range .Batteries}}{id: {{.ID}}, label: "{{.Label}}"},{{end}}]},{{end}} };
var counts = {}; // "drone:battery" -> n
function renderPacks() {
  var box = document.getElementById('packs'), html = '';
  document.querySelectorAll('input[name=drone_ids]:checked').forEach(function(cb){
    var d = DRONES[cb.value]; if (!d) return;
    html += '<div class="pack-group"><div class="who">' + esc(d.name) + '</div>';
    if (!d.packs.length) html += '<span class="muted" style="font-size:12px">No batteries assigned to this drone (set them on the drone page).</span>';
    d.packs.forEach(function(p){
      var k = cb.value + ':' + p.id, n = counts[k] || 0;
      html += '<span class="pack' + (n ? ' on' : '') + '" data-k="' + k + '"><button type="button" onclick="bump(\'' + k + '\',-1)" aria-label="one less">−</button><span class="lbl">' + esc(p.label) + '</span><b>' + n + '</b><button type="button" onclick="bump(\'' + k + '\',1)" aria-label="one more">+</button></span>';
    });
    html += '</div>';
  });
  box.innerHTML = html || '<p class="muted" style="font-size:13px">Pick a drone first.</p>';
  syncInputs();
}
function bump(k, n) { counts[k] = Math.max(0, (counts[k] || 0) + n); renderPacks(); }
function syncInputs() {
  var out = '';
  document.querySelectorAll('input[name=drone_ids]:checked').forEach(function(cb){
    (DRONES[cb.value] || {packs: []}).packs.forEach(function(p){
      var n = counts[cb.value + ':' + p.id] || 0;
      if (n > 0) out += '<input type="hidden" name="battery_ids_' + cb.value + '" value="' + p.id + '"><input type="hidden" name="battery_count_' + cb.value + '_' + p.id + '" value="' + n + '">';
    });
  });
  document.getElementById('pack-inputs').innerHTML = out;
}
function esc(s) { var d = document.createElement('div'); d.textContent = s; return d.innerHTML; }
document.getElementById('field-form').addEventListener('submit', function(e){
  if (!document.querySelector('input[name=drone_ids]:checked')) { e.preventDefault(); alert('Pick at least one drone.'); }
});
// Nearest saved place within 3 km, when the browser allows location (HTTPS only).
(function(){
  if (!window.isSecureContext || !navigator.geolocation) return;
  navigator.geolocation.getCurrentPosition(function(pos){
    var best = null, bestKm = 3, sel = document.getElementById('place');
    Array.from(sel.options).forEach(function(o){
      if (!o.dataset.lat) return;
      var km = dist(pos.coords.latitude, pos.coords.longitude, +o.dataset.lat, +o.dataset.lng);
      if (km < bestKm) { best = o; bestKm = km; }
    });
    if (best) { sel.value = best.value; document.getElementById('place-hint').textContent = 'Picked from your location (' + bestKm.toFixed(1) + ' km).'; }
  }, function(){}, {timeout: 8000, maximumAge: 600000});
  function dist(a, b, c, d) { var R = 6371, r = Math.PI / 180, x = (d - b) * r * Math.cos((a + c) / 2 * r), y = (c - a) * r; return Math.sqrt(x * x + y * y) * R; }
})();
renderPacks();
</script>
{{end}}`
