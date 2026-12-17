package main

const packTmpl = `{{define "content"}}
<style>
.state-btns { display: flex; gap: 6px; flex-wrap: wrap; }
.state-btns button { padding: 8px 14px; border-radius: 20px; border: 1px solid var(--line); background: var(--surface); color: var(--body); cursor: pointer; font-size: 13px; }
.state-btns button.on { border-color: var(--accent); background: color-mix(in srgb, var(--accent) 15%, transparent); color: var(--ink); }
.pack-stats { display: flex; gap: 12px; flex-wrap: wrap; margin: 16px 0 24px; }
.pack-stats div { background: var(--surface); border: 1px solid var(--line); border-radius: 8px; padding: 10px 16px; }
.pack-stats b { display: block; font-size: 22px; color: var(--ink); font-weight: 600; }
.pack-stats span { font-size: 12px; color: var(--muted); }
.ir-form { display: grid; grid-template-columns: 150px 120px 1fr auto; gap: 10px; align-items: end; max-width: 620px; margin-bottom: 12px; }
@media (max-width: 640px) { .ir-form { grid-template-columns: 1fr 1fr; } .ir-form .ir-notes { grid-column: 1 / -1; } }
</style>
<a class="crumb" href="/batteries">← Batteries</a>
<div class="page-header">
  <div class="page-header-left">
    <h2>{{.Model}} · {{.Label}}</h2>
    {{if .Retired}}<span class="badge badge-retired">retired</span>{{end}}
  </div>
</div>
{{if not .Retired}}
<form method="POST" action="/packs/{{.ID}}">
  <input type="hidden" name="action" value="state">
  <div class="state-btns">
    <button name="state" value="storage" class="{{if eq .State "storage"}}on{{end}}">Storage</button>
    <button name="state" value="charged" class="{{if eq .State "charged"}}on{{end}}">Charged</button>
    <button name="state" value="empty" class="{{if eq .State "empty"}}on{{end}}">Empty</button>
  </div>
</form>
<p class="muted" style="font-size:12px;margin:6px 0 0">{{.State}} for {{.IdleDays}} day{{if ne .IdleDays 1}}s{{end}}{{if and (ne .State "storage") (ge .IdleDays 3)}} — <span style="color:var(--warn)">take it to storage voltage</span>{{end}}</p>
{{end}}
<div class="pack-stats">
  <div><b>{{.Cycles}}</b><span>cycles{{if .HistoryCycles}} ({{.HistoryCycles}} before per-pack logging){{end}}</span></div>
  <div><b>{{if .Readings}}{{with index .Readings 0}}{{printf "%.1f" .IRmOhm}}{{end}}{{else}}—{{end}}</b><span>latest IR, mΩ/cell</span></div>
</div>

<div class="section">
  <h3>Internal resistance</h3>
  <form method="POST" action="/packs/{{.ID}}" class="ir-form">
    <input type="hidden" name="action" value="reading">
    <div><label>Date</label><input type="date" name="measured_on" value="{{.Today}}"></div>
    <div><label>IR (mΩ/cell)</label><input type="number" name="ir_mohm" step="0.1" min="0" required></div>
    <div class="ir-notes"><label>Notes</label><input type="text" name="notes" placeholder="optional"></div>
    <div><button class="btn btn-secondary" type="submit">Add</button></div>
  </form>
  {{if .Readings}}
  <div class="table-wrap" style="max-width:560px"><table>
    <thead><tr><th>Date</th><th>IR mΩ/cell</th><th>Notes</th><th></th></tr></thead>
    <tbody>{{range .Readings}}<tr><td class="muted">{{.MeasuredOn}}</td><td>{{printf "%.1f" .IRmOhm}}</td><td class="muted">{{.Notes}}</td>
      <td class="actions-cell"><form class="inline" method="POST" action="/pack-readings/{{.ID}}/delete"><button class="btn btn-sm btn-danger" type="submit">Delete</button></form></td></tr>{{end}}</tbody>
  </table></div>
  {{end}}
</div>

{{if .Sessions}}
<div class="section">
  <h3>Flown in</h3>
  {{range .Sessions}}<div style="font-size:13px;padding:4px 0"><a href="/log/{{.ID}}">{{.Date}}</a> {{if .Title}}{{.Title}}{{end}} <span class="muted">{{.Drone}}{{if gt .Uses 1}} ×{{.Uses}}{{end}}</span></div>{{end}}
</div>
{{end}}

<div class="section" style="max-width:560px">
  <h3>Details</h3>
  <form method="POST" action="/packs/{{.ID}}">
    <input type="hidden" name="action" value="edit">
    <div class="form-row">
      <div class="form-group" style="max-width:120px"><label>Label</label><input type="text" name="label" value="{{.Label}}" required></div>
      <div class="form-group" style="max-width:200px"><label>Cycles before logging</label><input type="number" name="history_cycles" value="{{.HistoryCycles}}" min="0"></div>
    </div>
    <div class="form-group"><label>Notes</label><textarea name="notes">{{.Notes}}</textarea></div>
    <div class="form-actions">
      <button class="btn btn-primary" type="submit">Save</button>
      <span style="flex:1"></span>
      {{if .Retired}}<button class="btn btn-secondary" type="submit" name="action" value="unretire" formnovalidate>Un-retire</button>
      {{else}}<button class="btn btn-danger" type="submit" name="action" value="retire" formnovalidate onclick="return confirm('Retire pack {{.Label}}? It stops counting as owned.')">Retire pack</button>{{end}}
    </div>
  </form>
</div>
{{end}}`
