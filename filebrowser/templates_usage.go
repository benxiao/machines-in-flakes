package main

const usageTmpl = `{{define "content"}}
<h2 style="margin:0 0 2px">Usage</h2>
<div class="summary" style="margin-bottom:16px">How often each control is pressed, per page. Controls not pressed in 90 days are dimmed.</div>
{{if not .Groups}}<p class="muted">No usage recorded yet.</p>{{end}}
{{range .Groups}}
<div class="stats-panel">
  <h3 style="margin:0 0 12px">{{.Page}} <span class="muted" style="font-size:13px;font-weight:400">{{.Total30}} presses in 30 days</span></h3>
  <div class="table-wrap">
  <table>
  <thead><tr>
    <th>Control</th><th>7d</th><th>30d</th><th>90d</th><th>Phone 30d</th><th>Desktop 30d</th><th>Last used</th>
  </tr></thead>
  <tbody>
  {{range .Rows}}
  <tr{{if eq .D90 0}} style="opacity:.5"{{end}}>
    <td>{{.Control}}</td><td>{{.D7}}</td><td>{{.D30}}</td><td>{{.D90}}</td><td>{{.Phone30}}</td><td>{{.Desktop30}}</td>
    <td class="muted">{{if .LastUsed}}{{.LastUsed}}{{else}}never{{end}}</td>
  </tr>
  {{end}}
  </tbody>
  </table>
  </div>
</div>
{{end}}
{{end}}`
