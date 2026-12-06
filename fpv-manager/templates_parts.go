package main

const inventoryTmpl = `{{define "content"}}
<div class="page-header">
  <h2>Inventory</h2>
</div>

<div class="section">
  <div class="section-header">
    <h3>Frames</h3>
    <a href="/frames/new" class="btn btn-sm btn-secondary">+ Add Frame</a>
  </div>
  {{if .Frames}}
  <div class="table-wrap">
  <table class="hide-empty-cols">
  <thead><tr><th></th><th class="hide-mobile">Brand</th><th>Name</th><th class="hide-mobile">Size</th><th>Owned</th><th class="hide-mobile">Installed</th><th>Avail.</th><th class="hide-mobile">Installed On</th></tr></thead>
  <tbody>
  {{range .Frames}}
  <tr style="cursor:pointer" onclick="window.location='/frames/{{.ID}}/edit'">
    <td style="width:40px;padding:4px 6px" onclick="event.stopPropagation()">{{if .FirstPhotoID}}<img src="/frame-photos/{{.FirstPhotoID}}" style="width:36px;height:36px;object-fit:cover;border-radius:3px;display:block;cursor:zoom-in" onclick="event.stopPropagation();openLightbox('/frame-photos/{{.FirstPhotoID}}')">{{end}}</td>
    <td class="muted hide-mobile">{{dash .Brand}}</td>
    <td>{{.Name}}</td>
    <td class="muted hide-mobile">{{if .SizeInch}}{{.SizeInch}}"{{else}}—{{end}}</td>
    <td onclick="event.stopPropagation()"><span class="stepper" data-url="/frames/{{.ID}}/adjust"><button type="button" onclick="adjCount(this,-1)" aria-label="one less">−</button><b>{{.Total}}</b><button type="button" onclick="adjCount(this,1)" aria-label="one more">+</button></span></td>
    <td class="muted hide-mobile">{{.Installed}}</td>
    <td class="avail-cell" data-installed="{{.Installed}}">{{if gt .Available 0}}<span class="avail-pos">{{.Available}}</span>{{else if lt .Available 0}}<span class="avail-neg" title="More installed than owned — check Owned">{{.Available}}</span>{{else}}<span class="muted">0</span>{{end}}</td>
    <td class="hide-mobile">{{if .InstalledOn}}<span class="installed-badge">{{.InstalledOn}}</span>{{else}}<span class="muted">—</span>{{end}}</td>
  </tr>
  {{end}}
  </tbody></table></div>
  {{else}}<p class="muted">No frames. <a href="/frames/new">Add one.</a></p>{{end}}
</div>

<div class="section">
  <div class="section-header">
    <h3>Flight Controllers</h3>
    <a href="/fcs/new" class="btn btn-sm btn-secondary">+ Add FC</a>
  </div>
  {{if .FCs}}
  <div class="table-wrap">
  <table class="hide-empty-cols">
  <thead><tr><th></th><th class="hide-mobile">Brand</th><th>Name</th><th class="hide-mobile">MCU</th><th class="hide-mobile">Firmware</th><th>Owned</th><th class="hide-mobile">Installed</th><th>Avail.</th><th class="hide-mobile">Installed On</th></tr></thead>
  <tbody>
  {{range .FCs}}
  <tr style="cursor:pointer" onclick="window.location='/fcs/{{.ID}}/edit'">
    <td style="width:40px;padding:4px 6px" onclick="event.stopPropagation()">{{if .FirstPhotoID}}<img src="/fc-photos/{{.FirstPhotoID}}" style="width:36px;height:36px;object-fit:cover;border-radius:3px;display:block;cursor:zoom-in" onclick="event.stopPropagation();openLightbox('/fc-photos/{{.FirstPhotoID}}')">{{end}}</td>
    <td class="muted hide-mobile">{{dash .Brand}}</td>
    <td>{{.Name}}</td>
    <td class="muted hide-mobile">{{dash .MCU}}</td>
    <td class="muted hide-mobile">{{dash .Firmware}}</td>
    <td onclick="event.stopPropagation()"><span class="stepper" data-url="/fcs/{{.ID}}/adjust"><button type="button" onclick="adjCount(this,-1)" aria-label="one less">−</button><b>{{.Total}}</b><button type="button" onclick="adjCount(this,1)" aria-label="one more">+</button></span></td>
    <td class="muted hide-mobile">{{.Installed}}</td>
    <td class="avail-cell" data-installed="{{.Installed}}">{{if gt .Available 0}}<span class="avail-pos">{{.Available}}</span>{{else if lt .Available 0}}<span class="avail-neg" title="More installed than owned — check Owned">{{.Available}}</span>{{else}}<span class="muted">0</span>{{end}}</td>
    <td class="hide-mobile">{{if .InstalledOn}}<span class="installed-badge">{{.InstalledOn}}</span>{{else}}<span class="muted">—</span>{{end}}</td>
  </tr>
  {{end}}
  </tbody></table></div>
  {{else}}<p class="muted">No flight controllers. <a href="/fcs/new">Add one.</a></p>{{end}}
</div>

<div class="section">
  <div class="section-header">
    <h3>ESCs</h3>
    <a href="/escs/new" class="btn btn-sm btn-secondary">+ Add ESC</a>
  </div>
  {{if .ESCs}}
  <div class="table-wrap">
  <table class="hide-empty-cols">
  <thead><tr><th></th><th class="hide-mobile">Brand</th><th>Name</th><th class="hide-mobile">Current</th><th class="hide-mobile">Max Cell</th><th>Owned</th><th class="hide-mobile">Installed</th><th>Avail.</th><th class="hide-mobile">Installed On</th></tr></thead>
  <tbody>
  {{range .ESCs}}
  <tr style="cursor:pointer" onclick="window.location='/escs/{{.ID}}/edit'">
    <td style="width:40px;padding:4px 6px" onclick="event.stopPropagation()">{{if .FirstPhotoID}}<img src="/esc-photos/{{.FirstPhotoID}}" style="width:36px;height:36px;object-fit:cover;border-radius:3px;display:block;cursor:zoom-in" onclick="event.stopPropagation();openLightbox('/esc-photos/{{.FirstPhotoID}}')">{{end}}</td>
    <td class="muted hide-mobile">{{dash .Brand}}</td>
    <td>{{.Name}}</td>
    <td class="muted hide-mobile">{{if .CurrentRating}}{{.CurrentRating}}A{{else}}—{{end}}</td>
    <td class="muted hide-mobile">{{if .CellMax}}{{.CellMax}}{{else}}—{{end}}</td>
    <td onclick="event.stopPropagation()"><span class="stepper" data-url="/escs/{{.ID}}/adjust"><button type="button" onclick="adjCount(this,-1)" aria-label="one less">−</button><b>{{.Total}}</b><button type="button" onclick="adjCount(this,1)" aria-label="one more">+</button></span></td>
    <td class="muted hide-mobile">{{.Installed}}</td>
    <td class="avail-cell" data-installed="{{.Installed}}">{{if gt .Available 0}}<span class="avail-pos">{{.Available}}</span>{{else if lt .Available 0}}<span class="avail-neg" title="More installed than owned — check Owned">{{.Available}}</span>{{else}}<span class="muted">0</span>{{end}}</td>
    <td class="hide-mobile">{{if .InstalledOn}}<span class="installed-badge">{{.InstalledOn}}</span>{{else}}<span class="muted">—</span>{{end}}</td>
  </tr>
  {{end}}
  </tbody></table></div>
  {{else}}<p class="muted">No ESCs. <a href="/escs/new">Add one.</a></p>{{end}}
</div>

<div class="section">
  <div class="section-header">
    <h3>Motors</h3>
    <a href="/motors/new" class="btn btn-sm btn-secondary">+ Add Motor</a>
  </div>
  {{if .Motors}}
  <div class="table-wrap">
  <table class="hide-empty-cols">
  <thead><tr><th></th><th class="hide-mobile">Brand</th><th>Name</th><th class="hide-mobile">Stator</th><th class="hide-mobile">KV</th><th>Owned</th><th class="hide-mobile">Installed</th><th>Avail.</th><th class="hide-mobile">Installed On</th></tr></thead>
  <tbody>
  {{range .Motors}}
  <tr style="cursor:pointer" onclick="window.location='/motors/{{.ID}}/edit'">
    <td style="width:40px;padding:4px 6px" onclick="event.stopPropagation()">{{if .FirstPhotoID}}<img src="/motor-photos/{{.FirstPhotoID}}" style="width:36px;height:36px;object-fit:cover;border-radius:3px;display:block;cursor:zoom-in" onclick="event.stopPropagation();openLightbox('/motor-photos/{{.FirstPhotoID}}')">{{end}}</td>
    <td class="muted hide-mobile">{{dash .Brand}}</td>
    <td>{{.Name}}</td>
    <td class="muted hide-mobile">{{dash .StatorSize}}</td>
    <td class="muted hide-mobile">{{if .KV}}{{.KV}}kv{{else}}—{{end}}</td>
    <td onclick="event.stopPropagation()"><span class="stepper" data-url="/motors/{{.ID}}/adjust"><button type="button" onclick="adjCount(this,-1)" aria-label="one less">−</button><b>{{.Total}}</b><button type="button" onclick="adjCount(this,1)" aria-label="one more">+</button></span></td>
    <td class="muted hide-mobile">{{.Installed}}</td>
    <td class="avail-cell" data-installed="{{.Installed}}">{{if gt .Available 0}}<span class="avail-pos">{{.Available}}</span>{{else if lt .Available 0}}<span class="avail-neg" title="More installed than owned — check Owned">{{.Available}}</span>{{else}}<span class="muted">0</span>{{end}}</td>
    <td class="hide-mobile">{{if .InstalledOn}}<span class="installed-badge">{{.InstalledOn}}</span>{{else}}<span class="muted">—</span>{{end}}</td>
  </tr>
  {{end}}
  </tbody></table></div>
  {{else}}<p class="muted">No motors. <a href="/motors/new">Add one.</a></p>{{end}}
</div>

<div class="section">
  <div class="section-header">
    <h3>VTX / Air Units</h3>
    <a href="/vtx/new" class="btn btn-sm btn-secondary">+ Add VTX</a>
  </div>
  {{if .VTXs}}
  <div class="table-wrap">
  <table class="hide-empty-cols">
  <thead><tr><th></th><th class="hide-mobile">Brand</th><th>Name</th><th>Owned</th><th class="hide-mobile">Installed</th><th>Avail.</th><th class="hide-mobile">Installed On</th></tr></thead>
  <tbody>
  {{range .VTXs}}
  <tr style="cursor:pointer" onclick="window.location='/vtx/{{.ID}}/edit'">
    <td style="width:40px;padding:4px 6px" onclick="event.stopPropagation()">{{if .FirstPhotoID}}<img src="/vtx-photos/{{.FirstPhotoID}}" style="width:36px;height:36px;object-fit:cover;border-radius:3px;display:block;cursor:zoom-in" onclick="event.stopPropagation();openLightbox('/vtx-photos/{{.FirstPhotoID}}')">{{end}}</td>
    <td class="muted hide-mobile">{{dash .Brand}}</td>
    <td>{{.Name}}</td>
    <td onclick="event.stopPropagation()"><span class="stepper" data-url="/vtx/{{.ID}}/adjust"><button type="button" onclick="adjCount(this,-1)" aria-label="one less">−</button><b>{{.Total}}</b><button type="button" onclick="adjCount(this,1)" aria-label="one more">+</button></span></td>
    <td class="muted hide-mobile">{{.Installed}}</td>
    <td class="avail-cell" data-installed="{{.Installed}}">{{if gt .Available 0}}<span class="avail-pos">{{.Available}}</span>{{else if lt .Available 0}}<span class="avail-neg" title="More installed than owned — check Owned">{{.Available}}</span>{{else}}<span class="muted">0</span>{{end}}</td>
    <td class="hide-mobile">{{if .InstalledOn}}<span class="installed-badge">{{.InstalledOn}}</span>{{else}}<span class="muted">—</span>{{end}}</td>
  </tr>
  {{end}}
  </tbody></table></div>
  {{else}}<p class="muted">No VTX units. <a href="/vtx/new">Add one.</a></p>{{end}}
</div>

<div class="section">
  <div class="section-header">
    <h3>GPS Modules</h3>
    <a href="/gps/new" class="btn btn-sm btn-secondary">+ Add GPS</a>
  </div>
  {{if .GPSs}}
  <div class="table-wrap">
  <table class="hide-empty-cols">
  <thead><tr><th></th><th class="hide-mobile">Brand</th><th>Name</th><th>Owned</th><th class="hide-mobile">Installed</th><th>Avail.</th><th class="hide-mobile">Installed On</th></tr></thead>
  <tbody>
  {{range .GPSs}}
  <tr style="cursor:pointer" onclick="window.location='/gps/{{.ID}}/edit'">
    <td style="width:40px;padding:4px 6px" onclick="event.stopPropagation()">{{if .FirstPhotoID}}<img src="/gps-photos/{{.FirstPhotoID}}" style="width:36px;height:36px;object-fit:cover;border-radius:3px;display:block;cursor:zoom-in" onclick="event.stopPropagation();openLightbox('/gps-photos/{{.FirstPhotoID}}')">{{end}}</td>
    <td class="muted hide-mobile">{{dash .Brand}}</td>
    <td>{{.Name}}</td>
    <td onclick="event.stopPropagation()"><span class="stepper" data-url="/gps/{{.ID}}/adjust"><button type="button" onclick="adjCount(this,-1)" aria-label="one less">−</button><b>{{.Total}}</b><button type="button" onclick="adjCount(this,1)" aria-label="one more">+</button></span></td>
    <td class="muted hide-mobile">{{.Installed}}</td>
    <td class="avail-cell" data-installed="{{.Installed}}">{{if gt .Available 0}}<span class="avail-pos">{{.Available}}</span>{{else if lt .Available 0}}<span class="avail-neg" title="More installed than owned — check Owned">{{.Available}}</span>{{else}}<span class="muted">0</span>{{end}}</td>
    <td class="hide-mobile">{{if .InstalledOn}}<span class="installed-badge">{{.InstalledOn}}</span>{{else}}<span class="muted">—</span>{{end}}</td>
  </tr>
  {{end}}
  </tbody></table></div>
  {{else}}<p class="muted">No GPS modules. <a href="/gps/new">Add one.</a></p>{{end}}
</div>

<div class="section">
  <div class="section-header">
    <h3>Radio Receivers</h3>
    <a href="/rx/new" class="btn btn-sm btn-secondary">+ Add RX</a>
  </div>
  {{if .RXs}}
  <div class="table-wrap">
  <table class="hide-empty-cols">
  <thead><tr><th></th><th class="hide-mobile">Brand</th><th>Name</th><th class="hide-mobile">Protocol</th><th>Owned</th><th class="hide-mobile">Installed</th><th>Avail.</th><th class="hide-mobile">Installed On</th></tr></thead>
  <tbody>
  {{range .RXs}}
  <tr style="cursor:pointer" onclick="window.location='/rx/{{.ID}}/edit'">
    <td style="width:40px;padding:4px 6px" onclick="event.stopPropagation()">{{if .FirstPhotoID}}<img src="/rx-photos/{{.FirstPhotoID}}" style="width:36px;height:36px;object-fit:cover;border-radius:3px;display:block;cursor:zoom-in" onclick="event.stopPropagation();openLightbox('/rx-photos/{{.FirstPhotoID}}')">{{end}}</td>
    <td class="muted">{{dash .Brand}}</td>
    <td>{{.Name}}</td>
    <td class="muted hide-mobile">{{dash .Protocol}}</td>
    <td onclick="event.stopPropagation()"><span class="stepper" data-url="/rx/{{.ID}}/adjust"><button type="button" onclick="adjCount(this,-1)" aria-label="one less">−</button><b>{{.Total}}</b><button type="button" onclick="adjCount(this,1)" aria-label="one more">+</button></span></td>
    <td class="muted">{{.Installed}}</td>
    <td class="avail-cell" data-installed="{{.Installed}}">{{if gt .Available 0}}<span class="avail-pos">{{.Available}}</span>{{else if lt .Available 0}}<span class="avail-neg" title="More installed than owned — check Owned">{{.Available}}</span>{{else}}<span class="muted">0</span>{{end}}</td>
    <td>{{if .InstalledOn}}<span class="installed-badge">{{.InstalledOn}}</span>{{else}}<span class="muted">—</span>{{end}}</td>
  </tr>
  {{end}}
  </tbody></table></div>
  {{else}}<p class="muted">No radio receivers. <a href="/rx/new">Add one.</a></p>{{end}}
</div>
{{end}}`

const frameFormTmpl = `{{define "content"}}
<div class="page-header">
  <h2>{{if .ID}}Edit Frame{{else}}New Frame{{end}}</h2>
</div>
<div class="form-page">
{{if .Error}}<div class="error-box">{{.Error}}</div>{{end}}
<form method="POST">
  <div class="form-row">
    <div class="form-group">
      <label>Brand</label>
      <select name="brand_id">
        <option value="0">— no brand —</option>
        {{range .Brands}}<option value="{{.ID}}" {{if eq $.BrandID .ID}}selected{{end}}>{{.Label}}</option>{{end}}
      </select>
    </div>
    <div class="form-group">
      <label>Name *</label>
      <input type="text" name="name" value="{{.Name}}" required autofocus placeholder="e.g. Nazgul5 V3">
    </div>
  </div>
  <div class="form-row">
    <div class="form-group">
      <label>Size (in)</label>
      <select name="size_id">
        <option value="">—</option>
        {{range .Sizes}}<option value="{{.ID}}" {{if eq $.SizeID .ID}}selected{{end}}>{{.Label}}"</option>{{end}}
      </select>
    </div>
    <div class="form-group">
      <label>Weight (g)</label>
      <input type="number" name="weight_g" value="{{.WeightG}}" placeholder="e.g. 78">
    </div>
  </div>
  <div class="form-row">
    <div class="form-group">
      <label>Notes</label>
      <textarea name="notes">{{.Notes}}</textarea>
    </div>
    <div class="form-group" style="max-width:100px">
      <label>Quantity owned</label>
      <input type="number" name="quantity" value="{{if .Quantity}}{{.Quantity}}{{else}}1{{end}}" min="0">
    </div>
  </div>
  <div class="form-actions">
    <button class="btn btn-primary" type="submit">{{if .ID}}Save{{else}}Add Frame{{end}}</button>
    <a href="/inventory" class="btn btn-cancel">Cancel</a>
    {{if .ID}}<form class="inline" method="POST" action="/frames/{{.ID}}/delete"><button class="btn btn-danger" type="submit">Delete</button></form>{{end}}
  </div>
</form>
{{if .ID}}
<h3 style="margin-top:32px">Photos</h3>
{{if .Photos}}
<div style="display:grid;grid-template-columns:repeat(auto-fill,minmax(200px,1fr));gap:16px;max-width:700px;margin-bottom:16px">
{{range .Photos}}
<div style="background:#161b22;border:1px solid #30363d;border-radius:6px;padding:10px">
  <img src="/frame-photos/{{.ID}}" style="width:100%;border-radius:4px;display:block;max-height:200px;object-fit:cover">
  <form method="POST" action="/frame-photos/{{.ID}}/note" style="margin-top:8px;display:flex;gap:6px;align-items:flex-start">
    <textarea name="notes" rows="2" style="flex:1;resize:vertical;font-size:13px" placeholder="Add a note…">{{.Notes}}</textarea>
    <button class="btn btn-sm btn-edit" type="submit">Save</button>
  </form>
  <form method="POST" action="/frame-photos/{{.ID}}/delete" style="margin-top:6px">
    <button class="btn btn-sm btn-danger" type="submit">Delete</button>
  </form>
</div>
{{end}}
</div>
{{else}}
<p class="muted" style="margin-bottom:8px">No photos yet.</p>
{{end}}
<form method="POST" action="/frames/{{.ID}}/photos" enctype="multipart/form-data" class="upload-form">
  <label class="btn btn-secondary">Upload Photo<input type="file" name="photo" accept="image/*" style="display:none" onchange="this.closest('form').requestSubmit()"></label>
</form>
{{end}}
</div>
{{end}}`

const fcFormTmpl = `{{define "content"}}
<div class="page-header">
  <h2>{{if .ID}}Edit Flight Controller{{else}}New Flight Controller{{end}}</h2>
</div>
<div class="form-page">
{{if .Error}}<div class="error-box">{{.Error}}</div>{{end}}
<form method="POST">
  <div class="form-row">
    <div class="form-group">
      <label>Brand</label>
      <select name="brand_id">
        <option value="0">— no brand —</option>
        {{range .Brands}}<option value="{{.ID}}" {{if eq $.BrandID .ID}}selected{{end}}>{{.Label}}</option>{{end}}
      </select>
    </div>
    <div class="form-group">
      <label>Name *</label>
      <input type="text" name="name" value="{{.Name}}" required autofocus placeholder="e.g. F7 V3">
    </div>
  </div>
  <div class="form-row">
    <div class="form-group">
      <label>MCU</label>
      <select name="mcu_id">
        <option value="">— none —</option>
        {{range .MCUs}}<option value="{{.ID}}" {{if eq $.MCUID .ID}}selected{{end}}>{{.Label}}</option>{{end}}
      </select>
    </div>
    <div class="form-group">
      <label>Firmware</label>
      <input type="text" name="firmware" value="{{.Firmware}}" placeholder="e.g. Betaflight 4.5.1">
    </div>
  </div>
  <div class="form-row">
    <div class="form-group">
      <label>Notes</label>
      <textarea name="notes">{{.Notes}}</textarea>
    </div>
    <div class="form-group" style="max-width:100px">
      <label>Quantity owned</label>
      <input type="number" name="quantity" value="{{if .Quantity}}{{.Quantity}}{{else}}1{{end}}" min="0">
    </div>
  </div>
  <div class="form-actions">
    <button class="btn btn-primary" type="submit">{{if .ID}}Save{{else}}Add FC{{end}}</button>
    <a href="/inventory" class="btn btn-cancel">Cancel</a>
    {{if .ID}}<form class="inline" method="POST" action="/fcs/{{.ID}}/delete"><button class="btn btn-danger" type="submit">Delete</button></form>{{end}}
  </div>
</form>
{{if .ID}}
<h3 style="margin-top:32px">Photos</h3>
{{if .Photos}}
<div style="display:grid;grid-template-columns:repeat(auto-fill,minmax(200px,1fr));gap:16px;max-width:700px;margin-bottom:16px">
{{range .Photos}}
<div style="background:#161b22;border:1px solid #30363d;border-radius:6px;padding:10px">
  <img src="/fc-photos/{{.ID}}" style="width:100%;border-radius:4px;display:block;max-height:200px;object-fit:cover">
  <form method="POST" action="/fc-photos/{{.ID}}/note" style="margin-top:8px;display:flex;gap:6px;align-items:flex-start">
    <textarea name="notes" rows="2" style="flex:1;resize:vertical;font-size:13px" placeholder="Add a note…">{{.Notes}}</textarea>
    <button class="btn btn-sm btn-edit" type="submit">Save</button>
  </form>
  <form method="POST" action="/fc-photos/{{.ID}}/delete" style="margin-top:6px">
    <button class="btn btn-sm btn-danger" type="submit">Delete</button>
  </form>
</div>
{{end}}
</div>
{{else}}
<p class="muted" style="margin-bottom:8px">No photos yet.</p>
{{end}}
<form method="POST" action="/fcs/{{.ID}}/photos" enctype="multipart/form-data" class="upload-form">
  <label class="btn btn-secondary">Upload Photo<input type="file" name="photo" accept="image/*" style="display:none" onchange="this.closest('form').requestSubmit()"></label>
</form>
{{end}}
</div>
{{end}}`

const escFormTmpl = `{{define "content"}}
<div class="page-header">
  <h2>{{if .ID}}Edit ESC{{else}}New ESC{{end}}</h2>
</div>
<div class="form-page">
{{if .Error}}<div class="error-box">{{.Error}}</div>{{end}}
<form method="POST">
  <div class="form-row">
    <div class="form-group">
      <label>Brand</label>
      <select name="brand_id">
        <option value="0">— no brand —</option>
        {{range .Brands}}<option value="{{.ID}}" {{if eq $.BrandID .ID}}selected{{end}}>{{.Label}}</option>{{end}}
      </select>
    </div>
    <div class="form-group">
      <label>Name *</label>
      <input type="text" name="name" value="{{.Name}}" required autofocus placeholder="e.g. F50 Pro 4-in-1">
    </div>
  </div>
  <div class="form-row">
    <div class="form-group">
      <label>Current Rating (A)</label>
      <input type="number" name="current_rating" value="{{.CurrentRating}}" placeholder="e.g. 45">
    </div>
    <div class="form-group">
      <label>Max Cell</label>
      <select name="cell_max_id">
        <option value="">— none —</option>
        {{range .Cells}}<option value="{{.ID}}" {{if eq $.CellMaxID .ID}}selected{{end}}>{{.Label}}</option>{{end}}
      </select>
    </div>
  </div>
  <div class="form-row">
    <div class="form-group">
      <label>Notes</label>
      <textarea name="notes">{{.Notes}}</textarea>
    </div>
    <div class="form-group" style="max-width:100px">
      <label>Quantity owned</label>
      <input type="number" name="quantity" value="{{if .Quantity}}{{.Quantity}}{{else}}1{{end}}" min="0">
    </div>
  </div>
  <div class="form-actions">
    <button class="btn btn-primary" type="submit">{{if .ID}}Save{{else}}Add ESC{{end}}</button>
    <a href="/inventory" class="btn btn-cancel">Cancel</a>
    {{if .ID}}<form class="inline" method="POST" action="/escs/{{.ID}}/delete"><button class="btn btn-danger" type="submit">Delete</button></form>{{end}}
  </div>
</form>
{{if .ID}}
<h3 style="margin-top:32px">Photos</h3>
{{if .Photos}}
<div style="display:grid;grid-template-columns:repeat(auto-fill,minmax(200px,1fr));gap:16px;max-width:700px;margin-bottom:16px">
{{range .Photos}}
<div style="background:#161b22;border:1px solid #30363d;border-radius:6px;padding:10px">
  <img src="/esc-photos/{{.ID}}" style="width:100%;border-radius:4px;display:block;max-height:200px;object-fit:cover">
  <form method="POST" action="/esc-photos/{{.ID}}/note" style="margin-top:8px;display:flex;gap:6px;align-items:flex-start">
    <textarea name="notes" rows="2" style="flex:1;resize:vertical;font-size:13px" placeholder="Add a note…">{{.Notes}}</textarea>
    <button class="btn btn-sm btn-edit" type="submit">Save</button>
  </form>
  <form method="POST" action="/esc-photos/{{.ID}}/delete" style="margin-top:6px">
    <button class="btn btn-sm btn-danger" type="submit">Delete</button>
  </form>
</div>
{{end}}
</div>
{{else}}
<p class="muted" style="margin-bottom:8px">No photos yet.</p>
{{end}}
<form method="POST" action="/escs/{{.ID}}/photos" enctype="multipart/form-data" class="upload-form">
  <label class="btn btn-secondary">Upload Photo<input type="file" name="photo" accept="image/*" style="display:none" onchange="this.closest('form').requestSubmit()"></label>
</form>
{{end}}
</div>
{{end}}`

const motorFormTmpl = `{{define "content"}}
<div class="page-header">
  <h2>{{if .ID}}Edit Motor{{else}}New Motor{{end}}</h2>
</div>
<div class="form-page">
{{if .Error}}<div class="error-box">{{.Error}}</div>{{end}}
<form method="POST">
  <div class="form-row">
    <div class="form-group">
      <label>Brand</label>
      <select name="brand_id">
        <option value="0">— no brand —</option>
        {{range .Brands}}<option value="{{.ID}}" {{if eq $.BrandID .ID}}selected{{end}}>{{.Label}}</option>{{end}}
      </select>
    </div>
    <div class="form-group">
      <label>Name *</label>
      <input type="text" name="name" value="{{.Name}}" required autofocus placeholder="e.g. F1507 3800KV">
    </div>
  </div>
  <div class="form-row">
    <div class="form-group">
      <label>Stator Size</label>
      <input type="text" name="stator_size" value="{{.StatorSize}}" placeholder="e.g. 1507">
    </div>
    <div class="form-group">
      <label>KV</label>
      <input type="number" name="kv" value="{{.KV}}" placeholder="e.g. 3800">
    </div>
    <div class="form-group" style="max-width:100px">
      <label>Quantity owned</label>
      <input type="number" name="quantity" value="{{if .Quantity}}{{.Quantity}}{{else}}1{{end}}" min="0">
    </div>
  </div>
  <div class="form-group">
    <label>Notes</label>
    <textarea name="notes">{{.Notes}}</textarea>
  </div>
  <div class="form-actions">
    <button class="btn btn-primary" type="submit">{{if .ID}}Save{{else}}Add Motor{{end}}</button>
    <a href="/inventory" class="btn btn-cancel">Cancel</a>
    {{if .ID}}<form class="inline" method="POST" action="/motors/{{.ID}}/delete"><button class="btn btn-danger" type="submit">Delete</button></form>{{end}}
  </div>
</form>
{{if .ID}}
<h3 style="margin-top:32px">Photos</h3>
{{if .Photos}}
<div style="display:grid;grid-template-columns:repeat(auto-fill,minmax(200px,1fr));gap:16px;max-width:700px;margin-bottom:16px">
{{range .Photos}}
<div style="background:#161b22;border:1px solid #30363d;border-radius:6px;padding:10px">
  <img src="/motor-photos/{{.ID}}" style="width:100%;border-radius:4px;display:block;max-height:200px;object-fit:cover">
  <form method="POST" action="/motor-photos/{{.ID}}/note" style="margin-top:8px;display:flex;gap:6px;align-items:flex-start">
    <textarea name="notes" rows="2" style="flex:1;resize:vertical;font-size:13px" placeholder="Add a note…">{{.Notes}}</textarea>
    <button class="btn btn-sm btn-edit" type="submit">Save</button>
  </form>
  <form method="POST" action="/motor-photos/{{.ID}}/delete" style="margin-top:6px">
    <button class="btn btn-sm btn-danger" type="submit">Delete</button>
  </form>
</div>
{{end}}
</div>
{{else}}
<p class="muted" style="margin-bottom:8px">No photos yet.</p>
{{end}}
<form method="POST" action="/motors/{{.ID}}/photos" enctype="multipart/form-data" class="upload-form">
  <label class="btn btn-secondary">Upload Photo<input type="file" name="photo" accept="image/*" style="display:none" onchange="this.closest('form').requestSubmit()"></label>
</form>
{{end}}
</div>
{{end}}`

const vtxFormTmpl = `{{define "content"}}
<div class="page-header">
  <h2>{{if .ID}}Edit VTX / Air Unit{{else}}New VTX / Air Unit{{end}}</h2>
</div>
<div class="form-page">
{{if .Error}}<div class="error-box">{{.Error}}</div>{{end}}
<form method="POST">
  <div class="form-row">
    <div class="form-group">
      <label>Brand</label>
      <select name="brand_id">
        <option value="0">— no brand —</option>
        {{range .Brands}}<option value="{{.ID}}" {{if eq $.BrandID .ID}}selected{{end}}>{{.Label}}</option>{{end}}
      </select>
    </div>
    <div class="form-group">
      <label>Name *</label>
      <input type="text" name="name" value="{{.Name}}" required autofocus placeholder="e.g. O3 Air Unit">
    </div>
  </div>
  <div class="form-row">
    <div class="form-group">
      <label>Weight (g)</label>
      <input type="number" name="weight_g" value="{{.WeightG}}" placeholder="e.g. 28">
    </div>
  </div>
  <div class="form-row">
    <div class="form-group">
      <label>Notes</label>
      <textarea name="notes">{{.Notes}}</textarea>
    </div>
    <div class="form-group" style="max-width:100px">
      <label>Quantity owned</label>
      <input type="number" name="quantity" value="{{if .Quantity}}{{.Quantity}}{{else}}1{{end}}" min="0">
    </div>
  </div>
  <div class="form-actions">
    <button class="btn btn-primary" type="submit">{{if .ID}}Save{{else}}Add VTX{{end}}</button>
    <a href="/inventory" class="btn btn-cancel">Cancel</a>
    {{if .ID}}<form class="inline" method="POST" action="/vtx/{{.ID}}/delete"><button class="btn btn-danger" type="submit">Delete</button></form>{{end}}
  </div>
</form>
{{if .ID}}
<h3 style="margin-top:32px">Photos</h3>
{{if .Photos}}
<div style="display:grid;grid-template-columns:repeat(auto-fill,minmax(200px,1fr));gap:16px;max-width:700px;margin-bottom:16px">
{{range .Photos}}
<div style="background:#161b22;border:1px solid #30363d;border-radius:6px;padding:10px">
  <img src="/vtx-photos/{{.ID}}" style="width:100%;border-radius:4px;display:block;max-height:200px;object-fit:cover">
  <form method="POST" action="/vtx-photos/{{.ID}}/note" style="margin-top:8px;display:flex;gap:6px;align-items:flex-start">
    <textarea name="notes" rows="2" style="flex:1;resize:vertical;font-size:13px" placeholder="Add a note…">{{.Notes}}</textarea>
    <button class="btn btn-sm btn-edit" type="submit">Save</button>
  </form>
  <form method="POST" action="/vtx-photos/{{.ID}}/delete" style="margin-top:6px">
    <button class="btn btn-sm btn-danger" type="submit">Delete</button>
  </form>
</div>
{{end}}
</div>
{{else}}
<p class="muted" style="margin-bottom:8px">No photos yet.</p>
{{end}}
<form method="POST" action="/vtx/{{.ID}}/photos" enctype="multipart/form-data" class="upload-form">
  <label class="btn btn-secondary">Upload Photo<input type="file" name="photo" accept="image/*" style="display:none" onchange="this.closest('form').requestSubmit()"></label>
</form>
{{end}}
</div>
{{end}}`

const gpsFormTmpl = `{{define "content"}}
<div class="page-header">
  <h2>{{if .ID}}Edit GPS Module{{else}}New GPS Module{{end}}</h2>
</div>
<div class="form-page">
{{if .Error}}<div class="error-box">{{.Error}}</div>{{end}}
<form method="POST">
  <div class="form-row">
    <div class="form-group">
      <label>Brand</label>
      <select name="brand_id">
        <option value="0">— no brand —</option>
        {{range .Brands}}<option value="{{.ID}}" {{if eq $.BrandID .ID}}selected{{end}}>{{.Label}}</option>{{end}}
      </select>
    </div>
    <div class="form-group">
      <label>Name *</label>
      <input type="text" name="name" value="{{.Name}}" required autofocus placeholder="e.g. BN-880">
    </div>
    <div class="form-group" style="max-width:100px">
      <label>Quantity owned</label>
      <input type="number" name="quantity" value="{{if .Quantity}}{{.Quantity}}{{else}}1{{end}}" min="0">
    </div>
  </div>
  <div class="form-group">
    <label>Notes</label>
    <textarea name="notes">{{.Notes}}</textarea>
  </div>
  <div class="form-actions">
    <button class="btn btn-primary" type="submit">{{if .ID}}Save{{else}}Add GPS{{end}}</button>
    <a href="/inventory" class="btn btn-cancel">Cancel</a>
    {{if .ID}}<form class="inline" method="POST" action="/gps/{{.ID}}/delete"><button class="btn btn-danger" type="submit">Delete</button></form>{{end}}
  </div>
</form>
{{if .ID}}
<h3 style="margin-top:32px">Photos</h3>
{{if .Photos}}
<div style="display:grid;grid-template-columns:repeat(auto-fill,minmax(200px,1fr));gap:16px;max-width:700px;margin-bottom:16px">
{{range .Photos}}
<div style="background:#161b22;border:1px solid #30363d;border-radius:6px;padding:10px">
  <img src="/gps-photos/{{.ID}}" style="width:100%;border-radius:4px;display:block;max-height:200px;object-fit:cover">
  <form method="POST" action="/gps-photos/{{.ID}}/note" style="margin-top:8px;display:flex;gap:6px;align-items:flex-start">
    <textarea name="notes" rows="2" style="flex:1;resize:vertical;font-size:13px" placeholder="Add a note…">{{.Notes}}</textarea>
    <button class="btn btn-sm btn-edit" type="submit">Save</button>
  </form>
  <form method="POST" action="/gps-photos/{{.ID}}/delete" style="margin-top:6px">
    <button class="btn btn-sm btn-danger" type="submit">Delete</button>
  </form>
</div>
{{end}}
</div>
{{else}}
<p class="muted" style="margin-bottom:8px">No photos yet.</p>
{{end}}
<form method="POST" action="/gps/{{.ID}}/photos" enctype="multipart/form-data" class="upload-form">
  <label class="btn btn-secondary">Upload Photo<input type="file" name="photo" accept="image/*" style="display:none" onchange="this.closest('form').requestSubmit()"></label>
</form>
{{end}}
</div>
{{end}}`

const rxFormTmpl = `{{define "content"}}
<div class="page-header">
  <h2>{{if .ID}}Edit Radio Receiver{{else}}New Radio Receiver{{end}}</h2>
</div>
<div class="form-page">
{{if .Error}}<div class="error-box">{{.Error}}</div>{{end}}
<form method="POST">
  <div class="form-row">
    <div class="form-group">
      <label>Brand</label>
      <select name="brand_id">
        <option value="0">— no brand —</option>
        {{range .Brands}}<option value="{{.ID}}" {{if eq $.BrandID .ID}}selected{{end}}>{{.Label}}</option>{{end}}
      </select>
    </div>
    <div class="form-group">
      <label>Name *</label>
      <input type="text" name="name" value="{{.Name}}" required autofocus placeholder="e.g. EP1 Nano">
    </div>
  </div>
  <div class="form-row">
    <div class="form-group">
      <label>Protocol</label>
      <select name="protocol_id">
        <option value="">— none —</option>
        {{range .Protocols}}<option value="{{.ID}}" {{if eq $.ProtocolID .ID}}selected{{end}}>{{.Label}}</option>{{end}}
      </select>
    </div>
    <div class="form-group" style="max-width:100px">
      <label>Quantity owned</label>
      <input type="number" name="quantity" value="{{if .Quantity}}{{.Quantity}}{{else}}1{{end}}" min="0">
    </div>
  </div>
  <div class="form-group">
    <label>Notes</label>
    <textarea name="notes">{{.Notes}}</textarea>
  </div>
  <div class="form-actions">
    <button class="btn btn-primary" type="submit">{{if .ID}}Save{{else}}Add RX{{end}}</button>
    <a href="/inventory" class="btn btn-cancel">Cancel</a>
    {{if .ID}}<form class="inline" method="POST" action="/rx/{{.ID}}/delete"><button class="btn btn-danger" type="submit">Delete</button></form>{{end}}
  </div>
</form>
{{if .ID}}
<h3 style="margin-top:32px">Photos</h3>
{{if .Photos}}
<div style="display:grid;grid-template-columns:repeat(auto-fill,minmax(200px,1fr));gap:16px;max-width:700px;margin-bottom:16px">
{{range .Photos}}
<div style="background:#161b22;border:1px solid #30363d;border-radius:6px;padding:10px">
  <img src="/rx-photos/{{.ID}}" style="width:100%;border-radius:4px;display:block;max-height:200px;object-fit:cover">
  <form method="POST" action="/rx-photos/{{.ID}}/note" style="margin-top:8px;display:flex;gap:6px;align-items:flex-start">
    <textarea name="notes" rows="2" style="flex:1;resize:vertical;font-size:13px" placeholder="Add a note…">{{.Notes}}</textarea>
    <button class="btn btn-sm btn-edit" type="submit">Save</button>
  </form>
  <form method="POST" action="/rx-photos/{{.ID}}/delete" style="margin-top:6px">
    <button class="btn btn-sm btn-danger" type="submit">Delete</button>
  </form>
</div>
{{end}}
</div>
{{else}}
<p class="muted" style="margin-bottom:8px">No photos yet.</p>
{{end}}
<form method="POST" action="/rx/{{.ID}}/photos" enctype="multipart/form-data" class="upload-form">
  <label class="btn btn-secondary">Upload Photo<input type="file" name="photo" accept="image/*" style="display:none" onchange="this.closest('form').requestSubmit()"></label>
</form>
{{end}}
</div>
{{end}}`
