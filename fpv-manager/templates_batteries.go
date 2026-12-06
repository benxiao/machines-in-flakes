package main

const batteryListTmpl = `{{define "content"}}
<div class="page-header">
  <div class="page-header-left"><h2>Batteries</h2></div>
  <a href="/batteries/new" class="btn btn-primary">+ Add Battery</a>
</div>
{{if .Batteries}}
<div class="table-wrap">
<table class="hide-empty-cols">
<thead><tr>
  <th></th><th class="hide-mobile">Brand</th><th>Name</th><th class="hide-mobile">Cell</th><th>mAh</th><th class="hide-mobile">Weight</th><th>Owned</th><th title="Total packs used across sessions">Cycles</th><th class="hide-mobile">Last Used</th><th>Assigned To</th>
</tr></thead>
<tbody>
{{range .Batteries}}
<tr style="cursor:pointer" onclick="window.location='/batteries/{{.ID}}/edit'">
  <td style="width:40px;padding:4px 6px" onclick="event.stopPropagation()">{{if .FirstPhotoID}}<img src="/battery-photos/{{.FirstPhotoID}}" style="width:36px;height:36px;object-fit:cover;border-radius:3px;display:block;cursor:zoom-in" onclick="event.stopPropagation();openLightbox('/battery-photos/{{.FirstPhotoID}}')">{{end}}</td>
  <td class="muted hide-mobile">{{dash .Brand}}</td>
  <td><strong>{{.Name}}</strong></td>
  <td class="muted hide-mobile">{{dash .CellLabel}}</td>
  <td class="muted">{{.CapacityMAh}}</td>
  <td class="muted hide-mobile">{{if .WeightG}}{{.WeightG}}g{{else}}—{{end}}</td>
  <td onclick="event.stopPropagation()"><span class="stepper" data-url="/batteries/{{.ID}}/adjust"><button type="button" onclick="adjCount(this,-1)" aria-label="one less">−</button><b>{{.Total}}</b><button type="button" onclick="adjCount(this,1)" aria-label="one more">+</button></span></td>
  <td class="muted">{{if .Cycles}}{{.Cycles}}{{else}}—{{end}}</td>
  <td class="hide-mobile">{{if lt .DaysSince 0}}<span class="muted">never</span>{{else if .Stale}}<span style="color:#d29922" title="Not used in over 30 days — check storage charge">{{.DaysSince}}d ago ⚠</span>{{else}}<span class="muted">{{.DaysSince}}d ago</span>{{end}}</td>
  <td>{{if .AssignedTo}}<span class="installed-badge">{{.AssignedTo}}</span>{{else}}<span class="muted">—</span>{{end}}</td>
</tr>
{{end}}
</tbody>
</table>
</div>
{{else}}
<p class="muted">No batteries. <a href="/batteries/new">Add one.</a></p>
{{end}}
{{end}}`

const batteryFormTmpl = `{{define "content"}}
<div class="page-header">
  <h2>{{if .ID}}Edit Battery{{else}}New Battery{{end}}</h2>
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
      <input type="text" name="name" value="{{.Name}}" required autofocus placeholder="e.g. 650mAh 4S">
    </div>
  </div>
  <div class="form-row">
    <div class="form-group">
      <label>Cell Count *</label>
      <select name="cell_id" required>
        <option value="">—</option>
        {{range .Cells}}<option value="{{.ID}}" {{if eq $.CellID .ID}}selected{{end}}>{{.Label}}</option>{{end}}
      </select>
    </div>
    <div class="form-group">
      <label>Capacity (mAh) *</label>
      <input type="number" name="capacity_mah" value="{{.CapacityMAh}}" required placeholder="e.g. 650">
    </div>
    <div class="form-group" style="max-width:110px">
      <label>Weight (g)</label>
      <input type="number" name="weight_g" value="{{.WeightG}}" placeholder="e.g. 95" min="0">
    </div>
    <div class="form-group" style="max-width:100px">
      <label>Quantity owned</label>
      <input type="number" name="quantity" value="{{if .Quantity}}{{.Quantity}}{{else}}1{{end}}" min="0">
    </div>
  </div>
  <div class="form-group">
    <label>Notes</label>
    <input type="text" name="notes" value="{{.Notes}}" placeholder="optional">
  </div>
  <div class="form-actions">
    <button class="btn btn-primary" type="submit">{{if .ID}}Save{{else}}Add Battery{{end}}</button>
    <a href="/batteries" class="btn btn-cancel">Cancel</a>
    {{if .ID}}<form class="inline" method="POST" action="/batteries/{{.ID}}/delete"><button class="btn btn-danger" type="submit">Delete</button></form>{{end}}
  </div>
</form>
{{if .ID}}
<h3 style="margin-top:32px">Photos</h3>
{{if .Photos}}
<div style="display:grid;grid-template-columns:repeat(auto-fill,minmax(200px,1fr));gap:16px;max-width:700px;margin-bottom:16px">
{{range .Photos}}
<div style="background:#161b22;border:1px solid #30363d;border-radius:6px;padding:10px">
  <img src="/battery-photos/{{.ID}}" style="width:100%;border-radius:4px;display:block;max-height:200px;object-fit:cover">
  <form method="POST" action="/battery-photos/{{.ID}}/note" style="margin-top:8px;display:flex;gap:6px;align-items:flex-start">
    <textarea name="notes" rows="2" style="flex:1;resize:vertical;font-size:13px" placeholder="Add a note…">{{.Notes}}</textarea>
    <button class="btn btn-sm btn-edit" type="submit">Save</button>
  </form>
  <form method="POST" action="/battery-photos/{{.ID}}/delete" style="margin-top:6px">
    <button class="btn btn-sm btn-danger" type="submit">Delete</button>
  </form>
</div>
{{end}}
</div>
{{else}}
<p class="muted" style="margin-bottom:8px">No photos yet.</p>
{{end}}
<form method="POST" action="/batteries/{{.ID}}/photos" enctype="multipart/form-data" class="upload-form">
  <label class="btn btn-secondary">Upload Photo<input type="file" name="photo" accept="image/*" style="display:none" onchange="this.closest('form').requestSubmit()"></label>
</form>
{{end}}
</div>
{{end}}`
