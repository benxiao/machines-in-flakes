package main

const fieldTmpl = `{{define "content"}}
<style>
.field { max-width: 560px; }
.field h3 { margin: 22px 0 8px; font-size: 13px; text-transform: uppercase; letter-spacing: .5px; color: var(--muted); }
.chipset { display: flex; flex-wrap: wrap; gap: 8px; }
.tchip { position: relative; }
.tchip input { position: absolute; opacity: 0; pointer-events: none; }
.tchip span { display: inline-block; padding: 9px 14px; border: 1px solid var(--line); border-radius: 20px; background: var(--surface); color: var(--body); cursor: pointer; font-size: 14px; user-select: none; }
.tchip input:checked + span { background: color-mix(in srgb, var(--accent) 15%, transparent); border-color: var(--accent); color: var(--ink); }
.pack-group { margin-bottom: 10px; }
.pack-group .who { font-size: 12px; color: var(--muted); margin-bottom: 6px; }
.model { display: flex; flex-wrap: wrap; align-items: center; gap: 6px; margin-bottom: 6px; }
.model .mname { font-size: 13px; color: var(--body); min-width: 96px; }
.pk { min-width: 40px; height: 38px; padding: 0 10px; border: 1px solid var(--line); border-radius: 19px; background: var(--surface); color: var(--body); font-size: 14px; font-weight: 600; cursor: pointer; }
.pk.charged { border-color: color-mix(in srgb, var(--ok) 50%, transparent); }
.pk.empty { color: var(--muted); border-style: dashed; }
.pk.on { background: var(--ok); border-color: var(--ok); color: var(--bg); }
.pk.taken { opacity: .3; }
.place-hint { font-size: 12px; color: var(--muted); margin-top: 6px; }
.field-actions { position: sticky; bottom: 0; background: var(--bg); padding: 12px 0; margin-top: 20px; border-top: 1px solid var(--line-soft); display: flex; gap: 10px; align-items: center; }
.field-actions .btn-primary { flex: 1; padding: 12px; font-size: 16px; }
@media (max-width: 640px) { .field-actions { bottom: calc(58px + env(safe-area-inset-bottom)); } }
details.more summary { cursor: pointer; color: var(--muted); font-size: 13px; margin-top: 18px; }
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
var DRONES = { {{range .Drones}}"{{.ID}}": {name: "{{.Name}}", models: [{{range .Batteries}}{label: "{{.Label}}", packs: [{{range .Packs}}{id: {{.ID}}, label: "{{.Label}}", state: "{{.State}}"},{{end}}]},{{end}}]},{{end}} };
var used = {}; // pack id -> drone id it flew on
function renderPacks() {
  var box = document.getElementById('packs'), html = '', on = {};
  document.querySelectorAll('input[name=drone_ids]:checked').forEach(function(cb){ on[cb.value] = 1; });
  Object.keys(used).forEach(function(p){ if (!on[used[p]]) delete used[p]; }); // drone unticked
  Object.keys(on).forEach(function(did){
    var d = DRONES[did]; if (!d) return;
    html += '<div class="pack-group"><div class="who">' + esc(d.name) + '</div>';
    if (!d.models.length) html += '<span class="muted" style="font-size:12px">No batteries assigned to this drone (set them on the drone page).</span>';
    d.models.forEach(function(m){
      if (!m.packs.length) return;
      html += '<div class="model"><span class="mname">' + esc(m.label) + '</span>';
      m.packs.forEach(function(p){
        var cls = 'pk ' + p.state + (used[p.id] == did ? ' on' : used[p.id] ? ' taken' : '');
        html += '<button type="button" class="' + cls + '" title="' + p.state + '" onclick="togglePack(' + p.id + ',' + did + ')">' + esc(p.label) + '</button>';
      });
      html += '</div>';
    });
    html += '</div>';
  });
  box.innerHTML = html || '<p class="muted" style="font-size:13px">Pick a drone first.</p>';
  var out = '';
  Object.keys(used).forEach(function(p){ out += '<input type="hidden" name="pack_ids_' + used[p] + '" value="' + p + '">'; });
  document.getElementById('pack-inputs').innerHTML = out;
}
// Tap a pack to mark it flown on this drone; tap again to clear. A pack used on
// another drone moves here.
function togglePack(pid, did) { if (used[pid] == did) delete used[pid]; else used[pid] = did; renderPacks(); }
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
