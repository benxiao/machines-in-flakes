package main

const inventoryTmpl = `{{define "content"}}
<div class="page-header">
  <h2>Inventory</h2>
</div>
{{if .OverInstalled}}
<details class="warn-banner">
  <summary>⚠ {{len .OverInstalled}} part{{if ne (len .OverInstalled) 1}}s are{{else}} is{{end}} installed on more drones than you own — fix with the −/+ next to Owned.</summary>
  <ul>{{range .OverInstalled}}<li>{{.}}</li>{{end}}</ul>
</details>
{{end}}
<details class="bin" open>
  <summary><span class="bin-title">Parts bin</span>
    <span class="bin-verdict">{{if gt .Bin.Buildable 0}}Spares for <b>{{.Bin.Buildable}}</b> complete quad{{if ne .Bin.Buildable 1}}s{{end}}{{else}}Not enough spares for a complete quad{{end}} · limited by {{.Bin.Limit}}</span></summary>
  <div class="bin-grid">
    {{range .Bin.Categories}}
    <div class="bin-cat{{if and .Required (eq .Sets 0)}} empty{{end}}">
      <div class="bin-cat-h">{{.Title}} <span>{{.Total}}</span></div>
      {{range .Items}}<div class="bin-item">{{.Name}} <span class="muted">×{{.Spare}}</span></div>{{else}}<div class="muted" style="font-size:12px">none spare{{if not .Required}} (optional){{end}}</div>{{end}}
    </div>
    {{end}}
  </div>
  <p class="muted" style="font-size:12px;margin:8px 0 0">Counts owned minus installed on non-retired drones; doesn't check that sizes match. Motors count in sets of 4.</p>
</details>
{{range .Sections}}{{$pt := .PT}}
<div class="section">
  <div class="section-header">
    <h3>{{$pt.Section}}</h3>
    <a href="/{{$pt.URL}}/new" class="btn btn-sm btn-secondary">+ Add {{$pt.AddLabel}}</a>
  </div>
  {{if .Rows}}
  <div class="table-wrap">
  <table class="hide-empty-cols">
  <thead><tr><th></th><th class="hide-mobile">Brand</th><th>Name</th>{{range $pt.ListFields}}<th class="hide-mobile">{{.ListHeader}}</th>{{end}}<th>Owned</th><th class="hide-mobile">Installed</th><th>Avail.</th><th class="hide-mobile">Installed On</th></tr></thead>
  <tbody>
  {{range .Rows}}
  <tr style="cursor:pointer" onclick="window.location='/{{$pt.URL}}/{{.ID}}/edit'">
    <td style="width:40px;padding:4px 6px" onclick="event.stopPropagation()">{{if .FirstPhotoID}}<img src="/photos/{{.FirstPhotoID}}" style="width:36px;height:36px;object-fit:cover;border-radius:3px;display:block;cursor:zoom-in" onclick="event.stopPropagation();openLightbox(this.src)">{{end}}</td>
    <td class="muted hide-mobile">{{dash .Brand}}</td>
    <td>{{.Name}}</td>
    {{range .Extra}}<td class="muted hide-mobile">{{dash .}}</td>{{end}}
    <td onclick="event.stopPropagation()"><span class="stepper" data-url="/{{$pt.URL}}/{{.ID}}/adjust"><button type="button" onclick="adjCount(this,-1)" aria-label="one less">−</button><b>{{.Total}}</b><button type="button" onclick="adjCount(this,1)" aria-label="one more">+</button></span></td>
    <td class="muted hide-mobile">{{.Installed}}</td>
    <td class="avail-cell" data-installed="{{.Installed}}">{{if gt .Available 0}}<span class="avail-pos">{{.Available}}</span>{{else if lt .Available 0}}<span class="avail-neg" title="More installed than owned — check Owned">{{.Available}}</span>{{else}}<span class="muted">0</span>{{end}}</td>
    <td class="hide-mobile">{{if .InstalledOn}}<span class="installed-badge">{{.InstalledOn}}</span>{{else}}<span class="muted">—</span>{{end}}</td>
  </tr>
  {{end}}
  </tbody></table></div>
  {{else}}<p class="muted">None yet. <a href="/{{$pt.URL}}/new">Add one.</a></p>{{end}}
</div>
{{end}}
{{end}}`

const partFormTmpl = `{{define "content"}}
{{$pt := .PT}}
<a class="crumb" href="/inventory">← Inventory</a>
<div class="page-header">
  <h2>{{if .ID}}Edit {{$pt.Title}}{{else}}New {{$pt.Title}}{{end}}</h2>
</div>
<div class="form-page">
{{if .Error}}<div class="error-box">{{.Error}}</div>{{end}}
<form method="POST" action="{{if .ID}}/{{$pt.URL}}/{{.ID}}/edit{{else}}/{{$pt.URL}}/new{{end}}">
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
      <input type="text" name="name" value="{{.Name}}" required autofocus placeholder="{{$pt.NameHint}}">
    </div>
  </div>
  {{if .Fields}}
  <div class="form-row" style="flex-wrap:wrap">
    {{range .Fields}}{{$f := .}}
    <div class="form-group" style="flex:1 1 220px">
      <label>{{.Label}}</label>
      {{if eq .Kind "select"}}
      <select name="{{.Col}}">
        <option value="">—</option>
        {{range .Options}}<option value="{{.ID}}" {{if eq $f.Value (intStr .ID)}}selected{{end}}>{{.Label}}{{$f.OptSuffix}}</option>{{end}}
      </select>
      {{else}}
      <input type="{{if eq .Kind "int"}}number{{else}}text{{end}}" name="{{.Col}}" value="{{.Value}}"{{if .Placeholder}} placeholder="{{.Placeholder}}"{{end}}>
      {{end}}
    </div>
    {{end}}
  </div>
  {{end}}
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
    <button class="btn btn-primary" type="submit">{{if .ID}}Save{{else}}Add {{$pt.Title}}{{end}}</button>
    <a href="/inventory" class="btn btn-cancel">Cancel</a>
    {{if .ID}}<span style="flex:1"></span><button class="btn btn-danger" type="submit" formaction="/{{$pt.URL}}/{{.ID}}/delete" formnovalidate onclick="return confirm('Delete this {{$pt.Title}}? This cannot be undone.')">Delete</button>{{end}}
  </div>
</form>
{{if .ID}}
<h3 style="margin-top:32px">Photos</h3>
{{if .Photos}}
<div style="display:grid;grid-template-columns:repeat(auto-fill,minmax(200px,1fr));gap:16px;max-width:700px;margin-bottom:16px">
{{range .Photos}}
<div style="background:var(--surface);border:1px solid var(--line);border-radius:6px;padding:10px">
  <img src="/photos/{{.ID}}" style="width:100%;border-radius:4px;display:block;max-height:200px;object-fit:cover;cursor:zoom-in" onclick="openLightbox(this.src)">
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
<form method="POST" action="/{{$pt.URL}}/{{.ID}}/photos" enctype="multipart/form-data" class="upload-form">
  <label class="btn btn-secondary">Upload Photo<input type="file" name="photo" accept="image/*" style="display:none" onchange="this.closest('form').requestSubmit()"></label>
</form>
{{end}}
</div>
{{end}}`
