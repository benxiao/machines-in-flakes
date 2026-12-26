package main

const batteryListTmpl = `{{define "content"}}
<style>
.b-brand { display: none; }
/* Phones: the table becomes one card per battery. */
@media (max-width: 640px) {
  .bat-wrap { border: 0; border-radius: 0; overflow: visible; }
  .bat-wrap table, .bat-wrap tbody { display: block; }
  .bat-wrap thead { display: none; }
  .bat-wrap tr { display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: 12px; align-items: center; background: var(--surface); border: 1px solid var(--line); border-radius: 12px; padding: 12px 14px; margin-bottom: 10px; }
  .bat-wrap td { display: none; padding: 0; border: 0; }
  .bat-wrap tr:hover td { background: none; }
  .bat-wrap td.b-name, .bat-wrap td.b-owned { display: block; }
  .bat-wrap td.b-packs { display: block; grid-column: 1 / -1; }
  .b-brand { display: inline; }
  .b-name a { font-size: 15px; color: var(--ink); }
  .b-sub { font-size: 13px; }
  .b-packs .packchips { gap: 8px; }
  .b-packs .packchip { min-width: 40px; height: 40px; line-height: 38px; padding: 0 8px; border-radius: 20px; font-size: 14px; background-color: var(--bg); }
  .b-packs .packchip.charged { background: color-mix(in srgb, var(--ok) 18%, transparent); }
  .b-packs .packchip.empty { background: color-mix(in srgb, var(--bad) 12%, transparent); }
  .bat-wrap .stepper button { width: 40px; height: 40px; }
}
</style>
<div class="page-header">
  <div class="page-header-left"><h2>Batteries</h2></div>
  <a href="/batteries/new" class="btn btn-primary">+ Add Battery</a>
</div>
{{if .Attention}}
<details class="warn-banner">
  <summary>⚠ {{len .Attention}} pack{{if ne (len .Attention) 1}}s have{{else}} has{{end}} been charged or empty for {{3}}+ days — take {{if ne (len .Attention) 1}}them{{else}}it{{end}} to storage voltage.</summary>
  <ul>{{range .Attention}}<li>{{.}}</li>{{end}}</ul>
</details>
{{end}}
<p class="muted" style="font-size:12px;margin:-6px 0 12px">Packs: <span class="packchip storage">storage</span> <span class="packchip charged">charged</span> <span class="packchip empty">empty</span> — tap one to change it or log IR.</p>
{{if .Batteries}}
<div class="table-wrap bat-wrap">
<table class="hide-empty-cols">
<thead><tr>
  <th></th><th class="hide-mobile">Brand</th><th>Name</th><th class="hide-mobile">Cell</th><th>mAh</th><th class="hide-mobile">Weight</th><th>Owned</th><th>Packs</th><th title="Total packs used across sessions">Cycles</th><th class="hide-mobile">Last Used</th><th>Assigned To</th>
</tr></thead>
<tbody>
{{range .Batteries}}
<tr>
  <td style="width:40px;padding:4px 6px">{{if .FirstPhotoID}}<img src="/photos/{{.FirstPhotoID}}" style="width:36px;height:36px;object-fit:cover;border-radius:3px;display:block;cursor:zoom-in" onclick="openLightbox('/photos/{{.FirstPhotoID}}')">{{end}}</td>
  <td class="muted hide-mobile">{{dash .Brand}}</td>
  <td class="b-name"><a class="row-link" href="/batteries/{{.ID}}/edit"><span class="b-brand">{{.Brand}} </span>{{.Name}}</a><span class="only-mobile muted b-sub">{{if .CellLabel}}{{.CellLabel}} · {{end}}{{.CapacityMAh}} mAh{{if .Cycles}} · {{.Cycles}} cycles{{end}}{{if gt .DaysSince 0}} · {{.DaysSince}}d ago{{else if eq .DaysSince 0}} · today{{end}}</span></td>
  <td class="muted hide-mobile">{{dash .CellLabel}}</td>
  <td class="muted">{{.CapacityMAh}}</td>
  <td class="muted hide-mobile">{{if .WeightG}}{{.WeightG}}g{{else}}—{{end}}</td>
  <td class="b-owned"><span class="stepper" data-url="/batteries/{{.ID}}/adjust"><button type="button" onclick="adjCount(this,-1)" aria-label="one less">−</button><b>{{.Total}}</b><button type="button" onclick="adjCount(this,1)" aria-label="one more">+</button></span></td>
  <td class="b-packs"><span class="packchips">{{range .Packs}}<a class="packchip {{.State}}{{if .PackNeedsAttention}} attn{{end}}" href="/packs/{{.ID}}" title="{{.State}} for {{.IdleDays}}d">{{.Label}}</a>{{end}}</span></td>
  <td class="muted">{{if .Cycles}}{{.Cycles}}{{else}}—{{end}}</td>
  <td class="hide-mobile">{{if lt .DaysSince 0}}<span class="muted">never</span>{{else if eq .DaysSince 0}}<span class="muted">today</span>{{else if .Stale}}<span style="color:var(--warn)" title="Not used in over 30 days — check storage charge">{{.DaysSince}}d ago ⚠</span>{{else}}<span class="muted">{{.DaysSince}}d ago</span>{{end}}</td>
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
      <label>Packs owned</label>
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
    {{if .ID}}<span style="flex:1"></span><button class="btn btn-danger" type="submit" formaction="/batteries/{{.ID}}/delete" formnovalidate onclick="return confirm(\'Delete this? This cannot be undone.\')">Delete</button>{{end}}
  </div>
</form>
{{if .ID}}
<h3 style="margin-top:32px">Packs</h3>
{{if .Packs}}<div class="packchips" style="gap:6px">{{range .Packs}}<a class="packchip {{.State}}{{if .PackNeedsAttention}} attn{{end}}" style="font-size:13px;padding:4px 10px" href="/packs/{{.ID}}">{{.Label}}</a>{{end}}</div>
<p class="muted" style="font-size:12px">Changing "Packs owned" adds packs (next letter) or retires the newest. Open a pack to rename, retire, change its charge state or log IR.</p>
{{else}}<p class="muted">No active packs.</p>{{end}}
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
<form method="POST" action="/batteries/{{.ID}}/photos" enctype="multipart/form-data" class="upload-form">
  <label class="btn btn-secondary">Upload Photo<input type="file" name="photo" accept="image/*" style="display:none" onchange="this.closest('form').requestSubmit()"></label>
</form>
{{end}}
</div>
{{end}}`
