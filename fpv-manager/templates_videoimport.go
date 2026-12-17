package main

const videoImportTmpl = `{{define "content"}}
<style>
.imp { max-width: 640px; }
.imp h3 { margin: 22px 0 8px; font-size: 13px; text-transform: uppercase; letter-spacing: .5px; color: var(--muted); }
.chipset { display: flex; flex-wrap: wrap; gap: 8px; }
.tchip { position: relative; }
.tchip input { position: absolute; opacity: 0; pointer-events: none; }
.tchip span { display: inline-block; padding: 9px 14px; border: 1px solid var(--line); border-radius: 20px; background: var(--surface); cursor: pointer; font-size: 14px; user-select: none; }
.tchip input:checked + span { background: color-mix(in srgb, var(--accent) 15%, transparent); border-color: var(--accent); color: var(--ink); }
.drop { border: 2px dashed var(--line); border-radius: 10px; padding: 28px; text-align: center; color: var(--muted); cursor: pointer; }
.drop.over { border-color: var(--accent); color: var(--body); }
.qrow { display: flex; gap: 10px; align-items: center; padding: 8px 0; border-bottom: 1px solid var(--line-soft); font-size: 13px; }
.qrow .nm { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.qrow .bar { width: 90px; height: 6px; background: var(--surface-2); border-radius: 3px; overflow: hidden; }
.qrow .bar i { display: block; height: 100%; width: 0; background: var(--accent); }
.qrow .st { min-width: 150px; text-align: right; color: var(--muted); }
</style>
<a class="crumb" href="/log">← Log</a>
<div class="page-header"><h2>Import videos</h2></div>
<div class="imp">
<p class="muted" style="margin-top:0">Each video goes to the flight session on the day it was recorded, or a new session for that day.</p>
<h3>Drones in these videos</h3>
<div class="chipset">
  {{range .Drones}}<label class="tchip"><input type="checkbox" name="drone_ids" value="{{.ID}}" {{if .Selected}}checked{{end}}><span>{{.Name}}</span></label>{{end}}
</div>
<h3>Videos</h3>
<label class="drop" id="drop">Tap to choose videos, or drop them here
  <input type="file" id="files" accept="video/*" multiple style="display:none">
</label>
<div id="queue" style="margin-top:12px"></div>
</div>
<script>
var queue = [], busy = false;
var drop = document.getElementById('drop'), input = document.getElementById('files');
input.addEventListener('change', function(){ add(input.files); input.value = ''; });
['dragover','dragenter'].forEach(function(t){ drop.addEventListener(t, function(e){ e.preventDefault(); drop.classList.add('over'); }); });
['dragleave','drop'].forEach(function(t){ drop.addEventListener(t, function(e){ e.preventDefault(); drop.classList.remove('over'); }); });
drop.addEventListener('drop', function(e){ add(e.dataTransfer.files); });
function add(files) {
  Array.from(files).forEach(function(f){
    var row = document.createElement('div'); row.className = 'qrow';
    row.innerHTML = '<span class="nm"></span><span class="bar"><i></i></span><span class="st">waiting</span>';
    row.querySelector('.nm').textContent = f.name;
    document.getElementById('queue').appendChild(row);
    queue.push({file: f, row: row});
  });
  next();
}
function next() {
  if (busy || !queue.length) return;
  busy = true;
  var job = queue.shift(), fd = new FormData();
  document.querySelectorAll('input[name=drone_ids]:checked').forEach(function(cb){ fd.append('drone_ids', cb.value); });
  fd.append('video', job.file); // after drone_ids: the server streams this part to disk
  var xhr = new XMLHttpRequest(), st = job.row.querySelector('.st'), bar = job.row.querySelector('.bar i');
  xhr.upload.onprogress = function(e){ if (e.lengthComputable) { bar.style.width = (e.loaded / e.total * 100) + '%'; st.textContent = Math.round(e.loaded / e.total * 100) + '%'; } };
  xhr.onload = function(){
    if (xhr.status === 200) {
      var r = JSON.parse(xhr.responseText);
      st.innerHTML = (r.created ? 'new session ' : 'added to ') + '<a href="/log/' + r.session_id + '">' + r.date + '</a>' + (r.dated ? '' : ' (no date in file)');
      bar.style.background = 'var(--ok)';
    } else { st.textContent = 'failed (' + xhr.status + ')'; bar.style.background = 'var(--bad)'; }
    busy = false; next();
  };
  xhr.onerror = function(){ st.textContent = 'failed'; bar.style.background = 'var(--bad)'; busy = false; next(); };
  xhr.open('POST', '/log/import'); xhr.send(fd); st.textContent = 'uploading…';
}
window.addEventListener('beforeunload', function(e){ if (busy || queue.length) { e.preventDefault(); e.returnValue = ''; } });
</script>
{{end}}`
