package main

const settingsTmpl = `{{define "content"}}
<div class="page-header"><h2>Settings</h2></div>

<div class="section">
  <div class="section-header"><h3>Transcode</h3></div>
  <form id="config-form" action="/settings/config" method="POST" style="max-width:480px">
    <table style="border-collapse:collapse;width:100%">
      <tr><td style="padding:6px 12px 6px 0;color:var(--muted);white-space:nowrap;width:140px">CRF (0–51)</td><td>
        <input type="number" name="ffmpeg_crf" value="{{.Config.FFmpegCRF}}" min="0" max="51" style="width:80px" onchange="saveConfig()">
        <span class="muted" style="font-size:12px;margin-left:8px">lower = better quality</span>
      </td></tr>
      <tr><td style="padding:6px 12px 6px 0;color:var(--muted);white-space:nowrap">Preset</td><td>
        <select name="ffmpeg_preset" onchange="saveConfig()">
          <option value="ultrafast" {{if eq .Config.FFmpegPreset "ultrafast"}}selected{{end}}>ultrafast</option>
          <option value="superfast" {{if eq .Config.FFmpegPreset "superfast"}}selected{{end}}>superfast</option>
          <option value="veryfast"  {{if eq .Config.FFmpegPreset "veryfast"}}selected{{end}}>veryfast</option>
          <option value="faster"    {{if eq .Config.FFmpegPreset "faster"}}selected{{end}}>faster</option>
          <option value="fast"      {{if eq .Config.FFmpegPreset "fast"}}selected{{end}}>fast</option>
          <option value="medium"    {{if eq .Config.FFmpegPreset "medium"}}selected{{end}}>medium</option>
          <option value="slow"      {{if eq .Config.FFmpegPreset "slow"}}selected{{end}}>slow</option>
          <option value="slower"    {{if eq .Config.FFmpegPreset "slower"}}selected{{end}}>slower</option>
          <option value="veryslow"  {{if eq .Config.FFmpegPreset "veryslow"}}selected{{end}}>veryslow</option>
        </select>
      </td></tr>
      <tr><td style="padding:6px 12px 6px 0;color:var(--muted);white-space:nowrap">Max width (px)</td><td>
        <input type="number" name="video_max_width" value="{{.Config.VideoMaxWidth}}" min="480" step="16" style="width:100px" onchange="saveConfig()">
      </td></tr>
      <tr><td style="padding:6px 12px 6px 0;color:var(--muted);white-space:nowrap">Bitrate (kbps)</td><td>
        <input type="number" name="video_bitrate_k" value="{{.Config.VideoBitrateK}}" min="500" step="100" style="width:100px" onchange="saveConfig()">
      </td></tr>
      <tr><td style="padding:6px 12px 6px 0;color:var(--muted);white-space:nowrap">HLS segment (s)</td><td>
        <input type="number" name="hls_segment_sec" value="{{.Config.HLSSegmentSec}}" min="2" max="30" style="width:80px" onchange="saveConfig()">
      </td></tr>
    </table>
  </form>
<script>
var _saveConfigTimer = null;
function saveConfig() {
  clearTimeout(_saveConfigTimer);
  _saveConfigTimer = setTimeout(function() {
    var form = document.getElementById('config-form');
    fetch(form.action, {method:'POST', body:new URLSearchParams(new FormData(form))}).catch(function(e){console.error('config save failed',e);});
  }, 300);
}
</script>
</div>

<div class="section">
  <div class="section-header"><h3>Preferences</h3></div>
  <label style="display:flex;align-items:center;gap:10px;cursor:pointer">
    <input type="checkbox" id="pref-show-quick" onchange="localStorage.setItem('showQuickFlights',this.checked?'1':'0')">
    <span>Show quick flights in log</span>
  </label>
<script>
document.getElementById('pref-show-quick').checked = localStorage.getItem('showQuickFlights')==='1';
</script>
</div>

<div class="section">
  <div class="section-header">
    <h3>Preflight Checklist</h3>
    <a href="/checklist-items/new" class="btn btn-sm btn-secondary">+ Add</a>
  </div>
  {{if .ChecklistItems}}
  <div class="table-wrap"><table>
  <thead><tr><th>Item</th><th>Order</th><th>Enabled</th></tr></thead>
  <tbody>
  {{range .ChecklistItems}}<tr style="cursor:pointer" onclick="window.location='/checklist-items/{{.ID}}/edit'">
    <td><strong>{{.Label}}</strong></td>
    <td class="muted">{{.SortOrder}}</td>
    <td class="muted">{{if .Enabled}}Yes{{else}}No{{end}}</td>
  </tr>{{end}}
  </tbody></table></div>
  {{else}}<p class="muted">No checklist items yet. <a href="/checklist-items/new">Add one.</a></p>{{end}}
</div>

<div class="section">
  <div class="section-header">
    <h3>Brands</h3>
    <a href="/brands/new" class="btn btn-sm btn-secondary">+ Add</a>
  </div>
  {{if .Brands}}
  <div class="table-wrap"><table>
  <thead><tr><th>Name</th></tr></thead>
  <tbody>
  {{range .Brands}}<tr style="cursor:pointer" onclick="window.location='/brands/{{.ID}}/edit'">
    <td><strong>{{.Name}}</strong></td>
  </tr>{{end}}
  </tbody></table></div>
  {{else}}<p class="muted">No brands yet. <a href="/brands/new">Add one.</a></p>{{end}}
</div>

<div class="section">
  <div class="section-header">
    <h3>Sizes</h3>
    <a href="/sizes/new" class="btn btn-sm btn-secondary">+ Add</a>
  </div>
  {{if .Sizes}}
  <div class="table-wrap"><table>
  <thead><tr><th>Label</th></tr></thead>
  <tbody>
  {{range .Sizes}}<tr style="cursor:pointer" onclick="window.location='/sizes/{{.ID}}/edit'">
    <td><strong>{{.Label}}"</strong></td>
  </tr>{{end}}
  </tbody></table></div>
  {{else}}<p class="muted">No sizes yet. <a href="/sizes/new">Add one.</a></p>{{end}}
</div>

<div class="section">
  <div class="section-header">
    <h3>Cells</h3>
    <a href="/cells/new" class="btn btn-sm btn-secondary">+ Add</a>
  </div>
  {{if .Cells}}
  <div class="table-wrap"><table>
  <thead><tr><th>Label</th></tr></thead>
  <tbody>
  {{range .Cells}}<tr style="cursor:pointer" onclick="window.location='/cells/{{.ID}}/edit'">
    <td><strong>{{.Label}}</strong></td>
  </tr>{{end}}
  </tbody></table></div>
  {{else}}<p class="muted">No cells yet. <a href="/cells/new">Add one.</a></p>{{end}}
</div>

<div class="section">
  <div class="section-header">
    <h3>Radio Protocols</h3>
    <a href="/radio-protocols/new" class="btn btn-sm btn-secondary">+ Add</a>
  </div>
  {{if .RadioProtocols}}
  <div class="table-wrap"><table>
  <thead><tr><th>Name</th></tr></thead>
  <tbody>
  {{range .RadioProtocols}}<tr style="cursor:pointer" onclick="window.location='/radio-protocols/{{.ID}}/edit'">
    <td><strong>{{.Name}}</strong></td>
  </tr>{{end}}
  </tbody></table></div>
  {{else}}<p class="muted">No radio protocols yet. <a href="/radio-protocols/new">Add one.</a></p>{{end}}
</div>

<div class="section">
  <div class="section-header">
    <h3>MCUs</h3>
    <a href="/mcus/new" class="btn btn-sm btn-secondary">+ Add</a>
  </div>
  {{if .MCUs}}
  <div class="table-wrap"><table>
  <thead><tr><th>Name</th></tr></thead>
  <tbody>
  {{range .MCUs}}<tr style="cursor:pointer" onclick="window.location='/mcus/{{.ID}}/edit'">
    <td><strong>{{.Name}}</strong></td>
  </tr>{{end}}
  </tbody></table></div>
  {{else}}<p class="muted">No MCUs yet. <a href="/mcus/new">Add one.</a></p>{{end}}
</div>

<div class="section">
  <div class="section-header">
    <h3>Telemetry Loggers</h3>
    <a href="/telemetry-loggers/new" class="btn btn-sm btn-secondary">+ Add</a>
  </div>
  {{if .Loggers}}
  <div class="table-wrap"><table>
  <thead><tr><th>Name</th><th>Device</th><th>Firmware</th><th>Flights</th><th>Last seen</th></tr></thead>
  <tbody>
  {{range .Loggers}}<tr style="cursor:pointer" onclick="window.location='/telemetry-loggers/{{.ID}}/edit'">
    <td><strong>{{.Name}}</strong></td>
    <td>{{or .DeviceID "—"}}</td><td>{{or .Firmware "—"}}</td><td>{{.Flights}}</td>
    <td>{{or .LastSeen "never"}}</td>
  </tr>{{end}}
  </tbody></table></div>
  {{else}}<p class="muted">No telemetry loggers yet. <a href="/telemetry-loggers/new">Add one.</a></p>{{end}}
</div>
{{end}}`

const brandFormTmpl = `{{define "content"}}
<div class="page-header">
  <h2>{{if .ID}}Edit Brand{{else}}New Brand{{end}}</h2>
</div>
<div class="form-page">
{{if .Error}}<div class="error-box">{{.Error}}</div>{{end}}
<form method="POST">
  <div class="form-group">
    <label>Name *</label>
    <input type="text" name="name" value="{{.Name}}" required autofocus placeholder="e.g. iFlight">
  </div>
  <div class="form-actions">
    <button class="btn btn-primary" type="submit">{{if .ID}}Save{{else}}Add Brand{{end}}</button>
    <a href="/settings" class="btn btn-cancel">Cancel</a>
  </div>
</form>
{{if .ID}}
<form method="POST" action="/brands/{{.ID}}/delete" style="margin-top:8px">
  <button class="btn btn-danger" type="submit">Delete</button>
</form>
{{end}}
</div>
{{end}}`

const cellFormTmpl = `{{define "content"}}
<div class="page-header">
  <h2>{{if .ID}}Edit Cell{{else}}New Cell{{end}}</h2>
</div>
<div class="form-page">
{{if .Error}}<div class="error-box">{{.Error}}</div>{{end}}
<form method="POST">
  <div class="form-group">
    <label>Label *</label>
    <input type="text" name="label" value="{{.Label}}" required autofocus placeholder="e.g. 4S">
  </div>
  <div class="form-actions">
    <button class="btn btn-primary" type="submit">{{if .ID}}Save{{else}}Add{{end}}</button>
    <a href="/settings" class="btn btn-cancel">Cancel</a>
  </div>
</form>
{{if .ID}}
<form method="POST" action="/cells/{{.ID}}/delete" style="margin-top:8px">
  <button class="btn btn-danger" type="submit">Delete</button>
</form>
{{end}}
</div>
{{end}}`

const sizeFormTmpl = `{{define "content"}}
<div class="page-header">
  <h2>{{if .ID}}Edit Size{{else}}New Size{{end}}</h2>
</div>
<div class="form-page">
{{if .Error}}<div class="error-box">{{.Error}}</div>{{end}}
<form method="POST">
  <div class="form-group">
    <label>Label (inches) *</label>
    <input type="text" name="label" value="{{.Label}}" required autofocus placeholder="e.g. 5">
  </div>
  <div class="form-actions">
    <button class="btn btn-primary" type="submit">{{if .ID}}Save{{else}}Add Size{{end}}</button>
    <a href="/settings" class="btn btn-cancel">Cancel</a>
  </div>
</form>
{{if .ID}}
<form method="POST" action="/sizes/{{.ID}}/delete" style="margin-top:8px">
  <button class="btn btn-danger" type="submit">Delete</button>
</form>
{{end}}
</div>
{{end}}`

const mcuFormTmpl = `{{define "content"}}
<div class="page-header">
  <h2>{{if .ID}}Edit MCU{{else}}New MCU{{end}}</h2>
</div>
<div class="form-page">
{{if .Error}}<div class="error-box">{{.Error}}</div>{{end}}
<form method="POST">
  <div class="form-group">
    <label>Name *</label>
    <input type="text" name="name" value="{{.Name}}" required autofocus placeholder="e.g. F405">
  </div>
  <div class="form-actions">
    <button class="btn btn-primary" type="submit">{{if .ID}}Save{{else}}Add MCU{{end}}</button>
    <a href="/settings" class="btn btn-cancel">Cancel</a>
  </div>
</form>
{{if .ID}}
<form method="POST" action="/mcus/{{.ID}}/delete" style="margin-top:8px">
  <button class="btn btn-danger" type="submit">Delete</button>
</form>
{{end}}
</div>
{{end}}`

const radioProtocolFormTmpl = `{{define "content"}}
<div class="page-header">
  <h2>{{if .ID}}Edit Radio Protocol{{else}}New Radio Protocol{{end}}</h2>
</div>
<div class="form-page">
{{if .Error}}<div class="error-box">{{.Error}}</div>{{end}}
<form method="POST">
  <div class="form-group">
    <label>Name *</label>
    <input type="text" name="name" value="{{.Name}}" required autofocus placeholder="e.g. ELRS 2.4GHz">
  </div>
  <div class="form-actions">
    <button class="btn btn-primary" type="submit">{{if .ID}}Save{{else}}Add Protocol{{end}}</button>
    <a href="/settings" class="btn btn-cancel">Cancel</a>
  </div>
</form>
{{if .ID}}
<form method="POST" action="/radio-protocols/{{.ID}}/delete" style="margin-top:8px">
  <button class="btn btn-danger" type="submit">Delete</button>
</form>
{{end}}
</div>
{{end}}`

const checklistItemFormTmpl = `{{define "content"}}
<div class="page-header">
  <h2>{{if .ID}}Edit Checklist Item{{else}}New Checklist Item{{end}}</h2>
</div>
<div class="form-page">
{{if .Error}}<div class="error-box">{{.Error}}</div>{{end}}
<form method="POST">
  <div class="form-group">
    <label>Label *</label>
    <input type="text" name="label" value="{{.Label}}" required autofocus placeholder="e.g. Props secure">
  </div>
  <div class="form-group">
    <label>Sort Order</label>
    <input type="number" name="sort_order" value="{{.SortOrder}}" min="0" style="width:80px">
    <span class="muted" style="font-size:12px;margin-left:8px">lower = appears first</span>
  </div>
  <div class="form-group">
    <label style="display:flex;align-items:center;gap:8px;cursor:pointer">
      <input type="checkbox" name="enabled" value="1" {{if .Enabled}}checked{{end}}>
      Enabled (shown in preflight checklist)
    </label>
  </div>
  <div class="form-actions">
    <button class="btn btn-primary" type="submit">{{if .ID}}Save{{else}}Add Item{{end}}</button>
    <a href="/settings" class="btn btn-cancel">Cancel</a>
  </div>
</form>
{{if .ID}}
<form method="POST" action="/checklist-items/{{.ID}}/delete" style="margin-top:8px">
  <button class="btn btn-danger" type="submit">Delete</button>
</form>
{{end}}
</div>
{{end}}`
