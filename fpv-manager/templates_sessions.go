package main

const logListTmpl = `{{define "content"}}
<div class="page-header">
  <div class="page-header-left"><h2>Flight Log</h2></div>
  <div style="display:flex;gap:8px;flex-wrap:wrap"><a href="/log/import" class="btn btn-secondary">Import videos</a><a href="/log/new" class="btn btn-secondary">Full form</a><a href="/field" class="btn btn-primary">+ Log Session</a></div>
</div>
{{if .Sessions}}
<style>
tr.group-row td { background: var(--bg); color: var(--ink); font-weight: 600; font-size: 13px; padding: 14px 12px 6px; border-bottom: 1px solid var(--line); cursor: default; }
tr.group-row:hover td { background: var(--bg); }
.log-cards { display: none; }
.log-month { font-weight: 600; color: var(--ink); margin: 18px 0 8px; font-size: 13px; }
.log-month:first-child { margin-top: 0; }
.log-card { display: flex; gap: 12px; background: var(--surface); border: 1px solid var(--line); border-radius: 8px; padding: 10px 12px; margin-bottom: 8px; color: inherit; }
.log-card:hover { text-decoration: none; border-color: var(--accent); }
.log-card-day { flex: 0 0 38px; text-align: center; color: var(--muted); font-size: 11px; line-height: 1.2; padding-top: 2px; }
.log-card-day b { display: block; font-size: 18px; color: var(--ink); font-weight: 600; }
.log-card-main { flex: 1; min-width: 0; }
.log-card-title { font-weight: 500; color: var(--ink); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.chips { display: flex; flex-wrap: wrap; gap: 4px; margin-top: 4px; }
.chip { font-size: 11px; padding: 1px 7px; border-radius: 10px; background: var(--surface-2); color: var(--body); }
.log-card-sub { font-size: 12px; color: var(--muted); margin-top: 4px; }
.log-card-thumb { flex: 0 0 auto; width: 84px; height: 48px; object-fit: cover; border-radius: 4px; background: var(--bg); align-self: center; }
@media (max-width: 640px) { .log-table { display: none; } .log-cards { display: block; } }
</style>
<div class="table-wrap log-table">
<table class="hide-empty-cols">
<thead><tr>
  <th>Date</th><th>Title / Notes</th><th>Drone</th><th></th><th>Duration</th><th>Location</th><th>Batteries</th>
</tr></thead>
<tbody>
{{range .Sessions}}
{{if .MonthLabel}}<tr class="group-row"><td colspan="7">{{.MonthLabel}}</td></tr>{{end}}
<tr {{if .IsQuickFlight}}class="quick-flight-row"{{end}} style="cursor:pointer" onclick="window.location='/log/{{.ID}}'">
  <td class="muted" style="white-space:nowrap">{{.DayLabel}}</td>
  <td style="max-width:260px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">{{if .Title}}<strong>{{.Title}}</strong>{{else}}<span class="muted">{{dash .Notes}}</span>{{end}}</td>
  <td>{{.DroneNames}}</td>
  <td style="white-space:nowrap">{{if ne .Type "flight"}}<span class="badge {{badgeClass .Type}}">{{.Type}}</span>{{end}}{{if .ChecklistComplete}} <span title="Preflight complete" style="color:var(--ok);font-size:13px">✓</span>{{end}}</td>
  <td class="muted">{{if gt .DurationMin 0}}{{.DurationMin}}m{{else}}—{{end}}</td>
  <td class="muted">{{dash .Location}}</td>
  <td class="muted" style="font-size:12px">{{dash .BatteryList}}</td>
</tr>
{{end}}
</tbody>
</table>
</div>
<div class="log-cards">
{{range .Sessions}}
{{if .MonthLabel}}<div class="log-month">{{.MonthLabel}}</div>{{end}}
<a class="log-card{{if .IsQuickFlight}} quick-flight-row{{end}}" href="/log/{{.ID}}">
  <div class="log-card-day">{{.DayName}}<b>{{.DayNum}}</b></div>
  <div class="log-card-main">
    <div class="log-card-title">{{if .Title}}{{.Title}}{{else if .Notes}}{{.Notes}}{{else}}<span class="muted">Untitled session</span>{{end}}{{if ne .Type "flight"}} <span class="badge {{badgeClass .Type}}">{{.Type}}</span>{{end}}</div>
    <div class="chips">{{range .Drones}}<span class="chip">{{.}}</span>{{end}}</div>
    {{if or .Location .BatteryList}}<div class="log-card-sub">{{.Location}}{{if and .Location .BatteryList}} · {{end}}{{.BatteryList}}</div>{{end}}
  </div>
  {{if .FirstVideoID}}<img class="log-card-thumb" src="/videos/{{.FirstVideoID}}/poster.jpg" alt="" loading="lazy">{{end}}
</a>
{{end}}
</div>
{{else}}
<p class="muted">No sessions logged. <a href="/log/new">Log your first session.</a></p>
{{end}}
<script>
(function(){
  var show=localStorage.getItem('showQuickFlights')==='1';
  document.querySelectorAll('.quick-flight-row').forEach(function(r){r.style.display=show?'':'none';});
  // hide month headers whose sessions are all hidden
  document.querySelectorAll('tr.group-row, .log-month').forEach(function(h){
    var n=h.nextElementSibling, any=false;
    while(n && !n.classList.contains('group-row') && !n.classList.contains('log-month')){ if(n.style.display!=='none'){any=true;break;} n=n.nextElementSibling; }
    if(!any) h.style.display='none';
  });
})();
</script>
{{end}}`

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
    <label>Drones * <span class="muted" style="font-weight:normal;font-size:12px">(hold Ctrl/Cmd for multiple)</span></label>
    <select name="drone_ids" multiple size="8" style="height:auto">
      {{range .Drones}}
      <option value="{{.ID}}" {{if .Checked}}selected{{end}}>{{.Label}}</option>
      {{end}}
    </select>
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
      var sel=document.querySelector('select[name="drone_ids"]');
      var sections=document.querySelectorAll('.drone-battery-section');
      function sync(){
        var selected=Array.prototype.map.call(sel.selectedOptions,function(o){return o.value;});
        sections.forEach(function(sec){
          sec.style.display=selected.indexOf(sec.getAttribute('data-drone-id'))!==-1?'':'none';
        });
      }
      sel.addEventListener('change',sync);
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

const sessionDetailTmpl = `{{define "content"}}
<a class="crumb" href="/log">← Log</a>
<div class="page-header">
  <div class="page-header-left">
    <h2>{{if .Title}}{{.Title}}{{else}}Session #{{.ID}}{{end}}</h2>
    <div class="summary">{{.DroneNames}} &mdash; {{.Date}}</div>
  </div>
  <div>
    <a href="/log/{{.ID}}/edit" class="btn btn-secondary"><svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" style="vertical-align:-2px;margin-right:5px"><path d="M4 20h4L19 9l-4-4L4 16z"/></svg>Edit</a>
  </div>
</div>
<table style="max-width:500px;margin-bottom:24px">
<tr><td class="muted" style="padding:6px 12px 6px 0;width:120px">Drones</td><td>{{.DroneNames}}</td></tr>
<tr><td class="muted" style="padding:6px 12px 6px 0">Type</td><td><span class="badge {{badgeClass .Type}}">{{.Type}}</span></td></tr>
<tr><td class="muted" style="padding:6px 12px 6px 0">Date</td><td>{{.Date}}</td></tr>
<tr><td class="muted" style="padding:6px 12px 6px 0">Duration</td><td>{{if gt .Duration 0}}{{.Duration}} min{{if .DurationFromVideo}} <span class="muted" style="font-size:12px">(from videos)</span>{{end}}{{else}}<a class="add-link" href="/log/{{.ID}}/edit">+ add duration</a>{{end}}</td></tr>
<tr><td class="muted" style="padding:6px 12px 6px 0">Location</td><td>{{if .Location}}{{.Location}}{{else}}<a class="add-link" href="/log/{{.ID}}/edit">+ add location</a>{{end}}</td></tr>
<tr><td class="muted" style="padding:6px 12px 6px 0;vertical-align:top">Notes</td><td style="white-space:pre-wrap">{{if .Notes}}{{.Notes}}{{else}}<a class="add-link" href="/log/{{.ID}}/edit">+ add notes</a>{{end}}</td></tr>
</table>

{{if .Checklist}}
<details class="section checklist" id="checklist" style="margin-bottom:24px">
  <summary><h3 style="display:inline">Preflight Checklist</h3> <span id="cl-count" class="muted" style="font-size:13px;margin-left:6px"></span>
    <span id="cl-all-clear" style="display:none;color:var(--ok);font-size:13px;font-weight:600;margin-left:6px">✓ All clear</span></summary>
  <div class="battery-checks" id="preflight-checks" style="margin-top:10px">
    {{range .Checklist}}
    <label class="battery-check" style="{{if .Checked}}border-color:var(--ok);{{end}}">
      <input type="checkbox" data-label="{{.Label}}" {{if .Checked}}checked{{end}} onchange="saveChecklistItem(this)">
      {{.Label}}
    </label>
    {{end}}
  </div>
</details>
<script>
function updateAllClear() {
  var boxes = document.querySelectorAll('#preflight-checks input[type=checkbox]');
  var done = Array.from(boxes).filter(function(b){return b.checked;}).length;
  var allDone = boxes.length > 0 && done === boxes.length;
  document.getElementById('cl-all-clear').style.display = allDone ? '' : 'none';
  document.getElementById('cl-count').textContent = allDone ? '' : done + '/' + boxes.length;
}
(function(){ // expand on the day of the session
  var n=new Date(); n.setMinutes(n.getMinutes()-n.getTimezoneOffset());
  if (n.toISOString().slice(0,10) === '{{.Date}}') document.getElementById('checklist').open = true;
})();
function saveChecklistItem(cb) {
  var label = cb.getAttribute('data-label');
  cb.closest('label').style.borderColor = cb.checked ? 'var(--ok)' : '';
  updateAllClear();
  fetch('/log/{{.ID}}/checklist', {
    method: 'POST',
    body: new URLSearchParams({label: label, checked: cb.checked ? '1' : '0'})
  }).catch(function(e) { console.error('checklist save failed', e); });
}
updateAllClear();
</script>
{{end}}

{{if .Packs}}
<h3>Packs flown</h3>
<div style="display:flex;flex-wrap:wrap;gap:6px;margin-bottom:20px">{{range .Packs}}<a class="packchip {{.State}}" style="font-size:12px;padding:3px 10px" href="/packs/{{.PackID}}">{{.Label}}{{if .Drone}} <span style="font-weight:400;opacity:.7">· {{.Drone}}</span>{{end}}</a>{{end}}</div>
{{end}}
{{if .DroneBatteries}}
<h3>Batteries Used</h3>
<div class="table-wrap" style="max-width:600px;margin-bottom:24px">
<table>
<thead><tr><th>Drone</th><th>Brand</th><th>Name</th><th>Cell</th><th>mAh</th><th>Qty</th></tr></thead>
<tbody>
{{range .DroneBatteries}}
<tr>
  <td>{{.DroneName}}</td>
  <td class="muted">{{dash .Brand}}</td>
  <td>{{.Name}}</td>
  <td class="muted">{{dash .CellLabel}}</td>
  <td class="muted">{{.CapacityMAh}}</td>
  <td><strong>{{.Count}}</strong></td>
</tr>
{{end}}
</tbody>
</table>
</div>
{{end}}

<label class="btn btn-secondary" style="margin-bottom:8px">Upload Media<input type="file" id="media-upload-input" accept="video/*,image/*" style="display:none" onchange="handleMediaUpload(this,{{.ID}})"></label>
<h3>Videos</h3>
<div id="upload-progress" style="display:none;margin-bottom:16px;max-width:860px">
  <div style="background:var(--surface-3);border-radius:4px;height:8px;overflow:hidden">
    <div id="upload-bar" style="background:var(--accent);height:100%;width:0%;transition:width .15s"></div>
  </div>
  <div id="upload-label" style="font-size:12px;color:var(--muted);margin-top:4px">Uploading…</div>
</div>
{{if .Videos}}
<div style="display:flex;flex-direction:column;gap:20px;max-width:860px;margin-bottom:16px">
{{range .Videos}}
<div style="background:var(--surface);border:1px solid var(--line);border-radius:6px;padding:12px">
  <div class="media-card-header" style="display:flex;justify-content:space-between;align-items:center;margin-bottom:8px">
    <span class="muted" style="font-size:13px;word-break:break-all">{{.OriginalName}}</span>
    <div style="display:flex;gap:6px;align-items:center">
      <button type="button" class="btn btn-sm" onclick="toggleOriginal(this,{{.ID}})">Original</button>
      <form class="inline" method="POST" action="/videos/{{.ID}}/delete">
        <button class="btn btn-sm btn-danger" type="submit">Delete</button>
      </form>
    </div>
  </div>
  <video controls preload="none" poster="/videos/{{.ID}}/poster.jpg" style="width:100%;border-radius:4px;max-height:480px;background:#000;aspect-ratio:16/9;object-fit:contain" data-mobile="/videos/{{.ID}}/mobile.m3u8" data-original="/videos/{{.ID}}">
  </video>
  {{if $.Drones}}
  <div style="margin-top:8px">
    {{$vid := .}}
    <select name="drone_id" style="font-size:13px;max-width:260px" onchange="saveDrone({{.ID}},this.value)">
      <option value="">— no drone —</option>
      {{range $.Drones}}<option value="{{.ID}}" {{if eq .ID $vid.DroneID}}selected{{end}}>{{.Label}}</option>{{end}}
    </select>
  </div>
  {{end}}
  <div style="margin-top:10px;display:flex;gap:8px;align-items:flex-start">
    <div class="vnote-view" style="flex:1;font-size:13px;color:var(--muted);min-height:1.4em;white-space:pre-wrap;word-break:break-word">{{if .Notes}}{{.Notes}}{{else}}<span style="opacity:.5">No note</span>{{end}}</div>
    <form class="vnote-form" method="POST" action="/videos/{{.ID}}/note" style="display:none;flex:1;gap:6px;align-items:flex-start">
      <textarea name="notes" rows="2" style="flex:1;resize:vertical;width:100%">{{.Notes}}</textarea>
    </form>
    <button class="btn btn-sm btn-edit vnote-btn" onclick="vnoteEdit(this)">Edit</button>
  </div>
</div>
{{end}}
</div>
{{else}}
<p class="muted" style="margin-bottom:8px">No videos yet.</p>
{{end}}

<h3>Photos</h3>
{{if .Photos}}
<div style="display:grid;grid-template-columns:repeat(auto-fill,minmax(260px,1fr));gap:16px;max-width:860px;margin-bottom:16px">
{{range .Photos}}
<div style="background:var(--surface);border:1px solid var(--line);border-radius:6px;padding:10px">
  <img src="/photos/{{.ID}}" style="width:100%;border-radius:4px;display:block;max-height:300px;object-fit:cover;cursor:zoom-in" onclick="openLightbox('/photos/{{.ID}}')">
  <div style="margin-top:8px;display:flex;gap:8px;align-items:flex-start">
    <div class="vnote-view" style="flex:1;font-size:13px;color:var(--muted);min-height:1.4em;white-space:pre-wrap;word-break:break-word">{{if .Notes}}{{.Notes}}{{else}}<span style="opacity:.5">No note</span>{{end}}</div>
    <form class="vnote-form" method="POST" action="/photos/{{.ID}}/note" style="display:none;flex:1;gap:6px;align-items:flex-start">
      <textarea name="notes" rows="2" style="flex:1;resize:vertical;width:100%">{{.Notes}}</textarea>
    </form>
    <button class="btn btn-sm btn-edit vnote-btn" onclick="vnoteEdit(this)">Edit</button>
  </div>
  <form method="POST" action="/photos/{{.ID}}/delete" style="margin-top:6px">
    <button class="btn btn-sm btn-danger" type="submit">Delete</button>
  </form>
</div>
{{end}}
</div>
{{else}}
<p class="muted" style="margin-bottom:8px">No photos yet.</p>
{{end}}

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
function toggleOriginal(btn, id) {
  var video = btn.closest('.media-card-header').nextElementSibling;
  var showOriginal = btn.textContent === 'Original';
  attachVideo(video, showOriginal ? video.dataset.original : video.dataset.mobile);
  btn.textContent = showOriginal ? 'Mobile' : 'Original';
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
function vnoteEdit(btn) {
  var wrap = btn.parentElement;
  var view = wrap.querySelector('.vnote-view');
  var form = wrap.querySelector('.vnote-form');
  if (btn.textContent === 'Edit') {
    view.style.display = 'none';
    form.style.display = 'flex';
    form.querySelector('textarea').focus();
    btn.textContent = 'Save';
    btn.onclick = function() {
      var body = new URLSearchParams(new FormData(form));
      fetch(form.action, {method:'POST', body:body}).then(function() {
        var ta = form.querySelector('textarea');
        var newText = ta ? ta.value : '';
        view.innerHTML = newText ? newText : '<span style="opacity:.5">No note</span>';
        view.style.display = '';
        form.style.display = 'none';
        btn.textContent = 'Edit';
        btn.onclick = null;
      });
    };
  }
}
function saveDrone(videoID, droneID) {
  var body = new URLSearchParams();
  body.append('drone_id', droneID);
  fetch('/videos/'+videoID+'/drone', {method:'POST', body:body});
}
</script>
{{end}}`
