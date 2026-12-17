package main

// Column order matters: the global mobile rule hides table columns 4-6, so
// those slots hold the non-essential ones (leech/sources/score, and
// categories/source/version in the plugin table).
const torrentsTmpl = `{{define "content"}}
<style>
.ts-form { display:grid; grid-template-columns:minmax(0,1fr) auto auto; gap:8px; align-items:center; margin-bottom:12px; }
.ts-form input[type=text] { width:100%; min-width:0; margin:0; padding:8px 10px; background:var(--surface); border:1px solid var(--line); border-radius:6px; color:var(--body); font-size:14px; }
.ts-form select { flex:0 0 auto; width:auto; margin:0; padding:8px; background:var(--surface); border:1px solid var(--line); border-radius:6px; color:var(--body); }
.ts-form .btn { flex:0 0 auto; width:auto; margin:0; }
.ts-rank { display:flex; align-items:center; gap:8px; flex-wrap:wrap; font-size:13px; color:var(--muted); margin-bottom:10px; }
.ts-rank input[type=range] { width:180px; max-width:50vw; }
.ts-chips { display:flex; flex-wrap:wrap; gap:6px; margin-bottom:12px; }
.ts-chip { font-size:12px; padding:3px 9px; border-radius:12px; border:1px solid var(--line); color:var(--muted); white-space:nowrap; }
.ts-chip.ok { color:var(--ok); border-color:color-mix(in srgb, var(--ok) 40%, transparent); }
.ts-chip.error { color:var(--bad); border-color:color-mix(in srgb, var(--bad) 40%, transparent); }
.ts-chip.timeout { color:var(--warn); border-color:color-mix(in srgb, var(--warn) 40%, transparent); }
.ts-chip.running { color:var(--body); }
.ts-chip.running::after { content:"…"; }
.ts-name { word-break:break-word; }
.ts-name a { color:var(--body); text-decoration:none; }
.ts-name a:hover { text-decoration:underline; }
.ts-sub { font-size:11px; color:var(--muted); }
th.sortable { cursor:pointer; user-select:none; white-space:nowrap; }
th.sortable.on { color:var(--ink); }
td.num, th.num { text-align:right; white-space:nowrap; font-variant-numeric:tabular-nums; }
.ts-actions { white-space:nowrap; text-align:right; }
.ts-err { color:var(--bad); font-size:12px; }
.ts-src { width:100%; height:320px; font-family:monospace; font-size:12px; background:var(--bg); color:var(--body); border:1px solid var(--line); border-radius:6px; padding:8px; white-space:pre; overflow:auto; box-sizing:border-box; }
.ts-warn { background:color-mix(in srgb, var(--warn) 12%, transparent); border:1px solid color-mix(in srgb, var(--warn) 40%, transparent); border-radius:6px; padding:8px 10px; font-size:13px; margin:8px 0; }
.ts-off td { opacity:0.5; }
.ts-tabs { display:inline-flex; gap:2px; padding:3px; background:var(--surface-2); border-radius:10px; margin-bottom:14px; }
.ts-tabs .btn { border:0; border-radius:8px; color:var(--muted); background:transparent; min-height:34px; }
.ts-tabs .btn.active { background:var(--bg); color:var(--ink); box-shadow:0 1px 2px var(--shadow); }
.ts-copy svg { width:14px; height:14px; vertical-align:-2px; }
@media (max-width: 640px) {
  .ts-rank input[type=range] { width:100%; max-width:none; }
  /* results: keep name/seeds/age/send; size and copy give the name room */
  #ts-wrap th:nth-child(7), #ts-wrap td:nth-child(7), .ts-copy { display:none; }
  .ts-name { min-width:45vw; }
}
</style>

<div class="page-header">
  <div class="page-header-left"><h2>Torrents</h2></div>
  <div class="ts-tabs">
    <button class="btn btn-sm btn-edit" id="tab-search" data-tab="search">Search</button>
    <button class="btn btn-sm btn-edit" id="tab-plugins" data-tab="plugins">Plugins</button>
  </div>
</div>
{{if not .QbtConfigured}}<div class="error-box">qBittorrent isn't configured, so Send won't work. Add FB_QBT_URL, FB_QBT_USER and FB_QBT_PASS to filebrowser/.env.</div>{{end}}

<div id="pane-search">
  <form class="ts-form" id="ts-form">
    <input type="text" id="ts-q" placeholder="Search torrents…" autocomplete="off" autofocus>
    <select id="ts-cat">{{range .Categories}}<option value="{{.}}">{{.}}</option>{{end}}</select>
    <button class="btn btn-primary" type="submit" id="ts-go">Search</button>
  </form>
  <div class="ts-rank">
    <span>Rank by seeders, halving every</span>
    <input type="range" id="ts-hl" min="0" max="8" step="1" >
    <strong id="ts-hl-label"></strong>
    <span id="ts-count"></span>
  </div>
  <div class="ts-chips" id="ts-chips"></div>
  <div class="table-wrap" id="ts-wrap" style="display:none">
  <table>
    <thead><tr>
      <th class="sortable" data-k="name">Name</th>
      <th class="sortable num" data-k="seeds">Seeds</th>
      <th class="sortable num" data-k="age">Age</th>
      <th class="num">Leech</th>
      <th>Sources</th>
      <th class="sortable num" data-k="score">Score</th>
      <th class="sortable num" data-k="size">Size</th>
      <th></th>
    </tr></thead>
    <tbody id="ts-body"></tbody>
  </table>
  </div>
  <p class="muted" id="ts-empty"></p>
</div>

<div id="pane-plugins" style="display:none">
  <div class="section">
    <div class="section-header"><h3>Add plugin</h3></div>
    <p class="muted" style="margin:0 0 10px;font-size:13px">qBittorrent nova3 search plugins (see the <a href="https://github.com/qbittorrent/search-plugins/wiki/Unofficial-search-plugins" target="_blank" rel="noopener">unofficial plugins list</a>). Plugins run in a sandbox with network access but no access to your files. The file name must match the plugin's class name.</p>
    <form class="ts-form" id="pl-form">
      <input type="text" id="pl-url" placeholder="https://raw.githubusercontent.com/…/plugin.py" autocomplete="off">
      <button class="btn btn-edit" type="submit">Preview</button>
      <label class="btn" style="margin:0">Upload .py<input type="file" accept=".py" id="pl-file" style="display:none"></label>
    </form>
    <div id="pl-preview" style="display:none"></div>
  </div>
  <div class="section">
    <div class="section-header"><h3>Installed plugins</h3></div>
    <div class="table-wrap">
    <table>
      <thead><tr>
        <th>Plugin</th>
        <th>Status</th>
        <th>Last search</th>
        <th>Categories</th>
        <th>Source</th>
        <th>Version</th>
        <th></th>
      </tr></thead>
      <tbody id="pl-body"></tbody>
    </table>
    </div>
  </div>
</div>

<script>
(function(){
var HL = [3, 7, 14, 30, 60, 90, 180, 365, Infinity];
var HL_LABEL = ['3 days','week','2 weeks','month','2 months','3 months','6 months','year','never (seeds only)'];
var UNKNOWN_AGE_DAYS = 180;
var COPY_ICON = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="9" y="9" width="13" height="13" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/></svg>';
var results = new Map(); // key -> merged result
var engineNames = {};
var sortKey = 'score', sortDir = -1;
var controller = null;
var renderPending = false;

function lsGet(k, d) { try { var v = localStorage.getItem(k); return v === null ? d : v; } catch(e) { return d; } }
function lsSet(k, v) { try { localStorage.setItem(k, v); } catch(e) {} }
function esc(s) { return String(s == null ? '' : s).replace(/[&<>"']/g, function(c){ return {'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]; }); }
function fmtSize(n) {
  if (n == null || n < 0) return '—';
  var u = ['B','KB','MB','GB','TB'], i = 0;
  while (n >= 1024 && i < u.length - 1) { n /= 1024; i++; }
  return (i ? n.toFixed(n < 10 ? 2 : 1) : n) + ' ' + u[i];
}
function ageDays(r) { return r.pub > 0 ? Math.max(0, (Date.now()/1000 - r.pub) / 86400) : null; }
function fmtAge(r) {
  var d = ageDays(r);
  if (d === null) return '—';
  if (d < 1) return Math.max(1, Math.round(d*24)) + 'h';
  if (d < 60) return Math.round(d) + 'd';
  if (d < 730) return Math.round(d/30) + 'mo';
  return (d/365).toFixed(1) + 'y';
}
function halfLife() { return HL[+document.getElementById('ts-hl').value]; }
// score = ln(1 + seeds) x 0.5^(age / half-life); unknown age counts as 180 days
function score(r, hl) {
  var s = Math.log1p(Math.max(0, r.seeds));
  if (hl === Infinity) return s;
  var d = ageDays(r); if (d === null) d = UNKNOWN_AGE_DAYS;
  return s * Math.pow(0.5, d / hl);
}

// Same torrent from several engines (same infohash) becomes one row:
// most seeds, earliest publish date, every engine listed.
function merge(r) {
  var key = r.hash || r.link;
  var m = results.get(key);
  if (!m) {
    m = Object.assign({}, r, { engines: [r.engine], links: {} });
    m.links[r.engine] = r.link;
    results.set(key, m);
    return;
  }
  if (m.engines.indexOf(r.engine) < 0) m.engines.push(r.engine);
  m.links[r.engine] = r.link;
  if (r.seeds > m.seeds) { m.seeds = r.seeds; m.leech = r.leech; }
  if (r.pub > 0 && (m.pub <= 0 || r.pub < m.pub)) m.pub = r.pub;
  if (m.size < 0 && r.size >= 0) m.size = r.size;
  if (!m.desc && r.desc) m.desc = r.desc;
  // prefer a magnet so Send doesn't need the plugin to resolve a page
  if (m.link.indexOf('magnet:') !== 0 && r.link.indexOf('magnet:') === 0) { m.link = r.link; m.engine = r.engine; }
}

function scheduleRender() {
  if (renderPending) return;
  renderPending = true;
  requestAnimationFrame(function(){ renderPending = false; render(); });
}

function render() {
  var hl = halfLife();
  var rows = Array.from(results.values());
  rows.forEach(function(r){ r._score = score(r, hl); });
  var get = {
    score: function(r){ return r._score; },
    seeds: function(r){ return r.seeds; },
    age: function(r){ var d = ageDays(r); return d === null ? Infinity : d; },
    size: function(r){ return r.size; },
    name: function(r){ return r.name.toLowerCase(); }
  }[sortKey];
  rows.sort(function(a, b){ var x = get(a), y = get(b); return x < y ? -sortDir : x > y ? sortDir : 0; });
  var shown = rows.slice(0, 500);
  var html = shown.map(function(r){
    var key = r.hash || r.link;
    var name = r.desc ? '<a href="'+esc(r.desc)+'" target="_blank" rel="noopener noreferrer">'+esc(r.name)+'</a>' : esc(r.name);
    var copy = r.link.indexOf('magnet:') === 0
      ? '<button class="btn btn-sm btn-edit ts-copy" title="Copy magnet link" data-copy="'+esc(key)+'">'+COPY_ICON+'</button> ' : '';
    return '<tr>' +
      '<td class="ts-name">'+name+'</td>' +
      '<td class="num">'+(r.seeds < 0 ? '—' : r.seeds)+'</td>' +
      '<td class="num">'+fmtAge(r)+'</td>' +
      '<td class="num">'+(r.leech < 0 ? '—' : r.leech)+'</td>' +
      '<td class="muted" style="font-size:12px">'+esc(r.engines.map(function(e){ return engineNames[e] || e; }).join(', '))+'</td>' +
      '<td class="num muted">'+(r._score >= 1 ? r._score.toFixed(2) : r._score.toPrecision(2))+'</td>' +
      '<td class="num">'+fmtSize(r.size)+'</td>' +
      '<td class="ts-actions">'+copy+'<button class="btn btn-sm btn-edit" data-track="torrent-send" data-send="'+esc(key)+'">'+(r._sent ? ic('check') + ' Sent' : 'Send')+'</button>'+(r._err ? '<div class="ts-err">'+esc(r._err)+'</div>' : '')+'</td>' +
      '</tr>';
  }).join('');
  document.getElementById('ts-body').innerHTML = html;
  document.getElementById('ts-wrap').style.display = rows.length ? '' : 'none';
  document.getElementById('ts-count').textContent = rows.length ? '· ' + rows.length + ' results' + (rows.length > shown.length ? ' (top ' + shown.length + ' shown)' : '') : '';
  document.querySelectorAll('th.sortable').forEach(function(th){
    var on = th.dataset.k === sortKey;
    th.classList.toggle('on', on);
    th.textContent = th.textContent.replace(/ [▲▼]$/, '') + (on ? (sortDir < 0 ? ' ▼' : ' ▲') : '');
  });
}

function renderChips(state) {
  document.getElementById('ts-chips').innerHTML = Object.keys(state).map(function(e){
    var s = state[e];
    var label = esc(engineNames[e] || e) + (s.status === 'running' ? '' : ' · ' + (s.status === 'ok' ? s.count : s.status + (s.count ? ' (' + s.count + ')' : '')));
    return '<span class="ts-chip '+s.status+'" title="'+esc(s.error || (s.ms ? (s.ms/1000).toFixed(1)+'s' : ''))+'">'+label+'</span>';
  }).join('');
}

async function runSearch(ev) {
  ev.preventDefault();
  var q = document.getElementById('ts-q').value.trim();
  var cat = document.getElementById('ts-cat').value;
  if (!q) return;
  lsSet('ts_cat', cat);
  if (controller) controller.abort();
  controller = new AbortController();
  results.clear();
  render();
  var state = {};
  document.getElementById('ts-empty').textContent = '';
  var btn = document.getElementById('ts-go');
  btn.disabled = true;
  try {
    var resp = await fetch('/api/torrents/search?q=' + encodeURIComponent(q) + '&cat=' + encodeURIComponent(cat), { signal: controller.signal });
    if (!resp.ok) throw new Error(await resp.text());
    var reader = resp.body.getReader(), dec = new TextDecoder(), buf = '';
    for (;;) {
      var chunk = await reader.read();
      if (chunk.done) break;
      buf += dec.decode(chunk.value, { stream: true });
      var lines = buf.split('\n'); buf = lines.pop();
      lines.forEach(function(line){
        if (!line) return;
        var e = JSON.parse(line);
        if (e.type === 'start') {
          (e.engines || []).forEach(function(x){ engineNames[x.engine] = x.name; state[x.engine] = { status: x.status }; });
          if (!e.engines || !e.engines.length) document.getElementById('ts-empty').textContent = 'No plugins enabled. Add or enable some under Plugins.';
          renderChips(state);
        } else if (e.type === 'results') {
          e.results.forEach(merge);
          state[e.engine].count = (state[e.engine].count || 0) + e.results.length;
          scheduleRender();
        } else if (e.type === 'engine') {
          state[e.engine] = e;
          renderChips(state);
        }
      });
    }
    if (!results.size && !document.getElementById('ts-empty').textContent) document.getElementById('ts-empty').textContent = 'No results.';
  } catch (err) {
    if (err.name !== 'AbortError') document.getElementById('ts-empty').textContent = 'Search failed: ' + err.message;
  } finally {
    btn.disabled = false;
    render();
  }
}
document.getElementById('ts-form').addEventListener('submit', runSearch);

function hlChanged() {
  var i = +document.getElementById('ts-hl').value;
  document.getElementById('ts-hl-label').textContent = HL_LABEL[i];
  lsSet('ts_hl', i);
  scheduleRender();
}
document.getElementById('ts-hl').addEventListener('input', hlChanged);

document.querySelectorAll('th.sortable').forEach(function(th){
  th.addEventListener('click', function(){
    var k = th.dataset.k;
    if (k === sortKey) sortDir = -sortDir;
    else { sortKey = k; sortDir = (k === 'name' || k === 'age') ? 1 : -1; }
    render();
  });
});

document.getElementById('ts-body').addEventListener('click', async function(ev){
  var b = ev.target.closest('button'); if (!b) return;
  var r = results.get(b.dataset.send || b.dataset.copy); if (!r) return;
  if (b.dataset.copy) {
    try { await navigator.clipboard.writeText(r.link); b.textContent = 'Copied'; }
    catch (e) { prompt('Magnet link', r.link); }
    return;
  }
  b.disabled = true; b.textContent = 'Sending…';
  try {
    var resp = await fetch('/api/torrents/add', { method: 'POST', headers: {'Content-Type': 'application/json'}, body: JSON.stringify({ engine: r.engine, link: r.link }) });
    if (!resp.ok) throw new Error((await resp.text()).trim());
    r._sent = true; r._err = '';
  } catch (e) { r._err = e.message; }
  render();
});

// ---- plugins ----
var preview = null;

function showTab(t) {
  document.getElementById('pane-search').style.display = t === 'search' ? '' : 'none';
  document.getElementById('pane-plugins').style.display = t === 'plugins' ? '' : 'none';
  ['search', 'plugins'].forEach(function(n){
    var el = document.getElementById('tab-' + n);
    el.classList.toggle('active', n === t);
    el.classList.toggle('btn-edit', n !== t);
  });
  lsSet('ts_tab', t);
  if (t === 'plugins') loadPlugins();
}
document.querySelectorAll('[data-tab]').forEach(function(b){ b.addEventListener('click', function(){ showTab(b.dataset.tab); }); });

async function loadPlugins() {
  var resp = await fetch('/api/torrents/plugins');
  var list = await resp.json();
  document.getElementById('pl-body').innerHTML = list.length ? list.map(function(p){
    engineNames[p.name] = p.display_name;
    var last = p.last ? (p.last.status === 'ok' ? p.last.count + ' results' : p.last.status + (p.last.count ? ' (' + p.last.count + ')' : '')) + ' · ' + (p.last.ms/1000).toFixed(1) + 's' : '—';
    var src = p.source_url ? '<a href="'+esc(p.source_url)+'" target="_blank" rel="noopener noreferrer">link</a>' : 'uploaded';
    return '<tr class="'+(p.enabled ? '' : 'ts-off')+'">' +
      '<td><strong>'+esc(p.display_name)+'</strong><div class="ts-sub">'+esc(p.name)+(p.site_url ? ' · <a href="'+esc(p.site_url)+'" target="_blank" rel="noopener noreferrer">'+esc(p.site_url.replace(/^https?:\/\//,'').replace(/\/$/,''))+'</a>' : '')+'</div></td>' +
      '<td>'+(p.enabled ? 'Enabled' : 'Disabled')+'</td>' +
      '<td class="muted" style="font-size:12px" title="'+esc(p.last && p.last.error || '')+'">'+esc(last)+'</td>' +
      '<td class="muted" style="font-size:12px">'+esc((p.categories || ['?']).join(', '))+'</td>' +
      '<td style="font-size:12px">'+src+'</td>' +
      '<td class="muted">'+esc(p.version || '—')+'</td>' +
      '<td class="actions-cell" style="white-space:nowrap">' +
        '<button class="btn btn-sm btn-edit" data-toggle="'+esc(p.name)+'">'+(p.enabled ? 'Disable' : 'Enable')+'</button> ' +
        '<button class="btn btn-sm btn-danger" data-del="'+esc(p.name)+'" data-label="'+esc(p.display_name)+'">Delete</button>' +
      '</td></tr>';
  }).join('') : '<tr><td colspan="7" class="muted">No plugins installed.</td></tr>';
}

document.getElementById('pl-body').addEventListener('click', async function(ev){
  var b = ev.target.closest('button'); if (!b) return;
  if (b.dataset.toggle) {
    b.disabled = true;
    await fetch('/api/torrents/plugins/' + encodeURIComponent(b.dataset.toggle) + '/toggle', { method: 'POST' });
  } else if (b.dataset.del) {
    if (!confirm('Delete plugin ' + b.dataset.label + '? You can add it again later from its URL.')) return;
    b.disabled = true;
    await fetch('/api/torrents/plugins/' + encodeURIComponent(b.dataset.del) + '/delete', { method: 'POST' });
  }
  loadPlugins();
});

async function doPreview(body) {
  var box = document.getElementById('pl-preview');
  box.style.display = ''; box.innerHTML = '<p class="muted">Loading plugin in the sandbox…</p>';
  preview = null;
  try {
    var resp = await fetch('/api/torrents/plugins/preview', { method: 'POST', headers: {'Content-Type': 'application/json'}, body: JSON.stringify(body) });
    if (!resp.ok) throw new Error((await resp.text()).trim());
    preview = await resp.json();
  } catch (e) {
    box.innerHTML = '<div class="error-box">'+esc(e.message)+'</div>';
    return;
  }
  var p = preview;
  box.innerHTML =
    '<p><strong>'+esc(p.display_name)+'</strong> <span class="muted">('+esc(p.name)+')</span> · '+esc(p.site_url)+'<br><span class="muted" style="font-size:13px">Categories: '+esc((p.categories || []).join(', '))+'</span></p>' +
    (p.exists ? '<div class="ts-warn">A plugin named <strong>'+esc(p.name)+'</strong> is already installed. Saving replaces it.</div>' : '') +
    (p.warnings && p.warnings.length ? '<div class="ts-warn">Worth a look before adding — this plugin '+esc(p.warnings.join('; '))+'. It still runs inside the sandbox.</div>' : '') +
    '<textarea class="ts-src" readonly>'+esc(p.source)+'</textarea>' +
    '<div class="form-actions" style="margin-top:8px"><button class="btn btn-primary" id="pl-save">'+(p.exists ? 'Replace plugin' : 'Add plugin')+'</button> <button class="btn btn-cancel" id="pl-cancel">Cancel</button></div>';
  document.getElementById('pl-cancel').onclick = function(){ box.style.display = 'none'; preview = null; };
  document.getElementById('pl-save').onclick = async function(){
    this.disabled = true;
    var resp = await fetch('/api/torrents/plugins', { method: 'POST', headers: {'Content-Type': 'application/json'}, body: JSON.stringify({ name: p.name, source: p.source, source_url: p.source_url || '' }) });
    if (!resp.ok) { box.insertAdjacentHTML('beforeend', '<div class="error-box">'+esc((await resp.text()).trim())+'</div>'); this.disabled = false; return; }
    box.style.display = 'none'; preview = null;
    document.getElementById('pl-url').value = '';
    loadPlugins();
  };
}

document.getElementById('pl-form').addEventListener('submit', function(ev) {
  ev.preventDefault();
  var u = document.getElementById('pl-url').value.trim();
  if (u) doPreview({ url: u });
});
document.getElementById('pl-file').addEventListener('change', function() {
  var input = this, f = input.files[0]; if (!f) return;
  f.text().then(function(src){ doPreview({ filename: f.name, source: src }); });
  input.value = '';
});

// restore per-viewer preferences
document.getElementById('ts-hl').value = lsGet('ts_hl', '3');
var cat = lsGet('ts_cat', 'all');
if (document.querySelector('#ts-cat option[value="'+cat+'"]')) document.getElementById('ts-cat').value = cat;
hlChanged();
showTab(lsGet('ts_tab', 'search') === 'plugins' ? 'plugins' : 'search');
})();
</script>
{{end}}`
