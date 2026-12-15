package main

const telemetryLoggerFormTmpl = `{{define "content"}}
<div class="page-header">
  <h2>{{if .Token}}{{.Name}} added{{else if .ID}}Edit Telemetry Logger{{else}}New Telemetry Logger{{end}}</h2>
</div>
<div class="form-page">
{{if .Error}}<div class="error-box">{{.Error}}</div>{{end}}
{{if .Token}}
<p>Enter these on the logger's setup page (hold BOOT for 3 s to open it).</p>
<div class="form-group">
  <label>FPV Manager URL</label>
  <input type="text" readonly value="{{.BaseURL}}" onclick="this.select()">
</div>
<div class="form-group">
  <label>API token</label>
  <input type="text" readonly value="{{.Token}}" onclick="this.select()" style="font-family:monospace">
</div>
<p class="muted">The token is only shown now. If you lose it, delete this logger and add it again; its flights stay.</p>
<div class="form-actions"><a href="/settings" class="btn btn-primary">Done</a></div>
{{else}}
<form method="POST">
  <div class="form-group">
    <label>Name *</label>
    <input type="text" name="name" value="{{.Name}}" required autofocus placeholder="e.g. Pocket logger 1">
  </div>
  <div class="form-actions">
    <button class="btn btn-primary" type="submit">{{if .ID}}Save{{else}}Add Logger{{end}}</button>
    <a href="/settings" class="btn btn-cancel">Cancel</a>
  </div>
</form>
{{if .ID}}
<form method="POST" action="/telemetry-loggers/{{.ID}}/delete" style="margin-top:8px"
      onsubmit="return confirm('Delete this logger? It can no longer upload. Flights it already sent are kept.')">
  <button class="btn btn-danger" type="submit">Delete</button>
</form>
{{end}}
{{end}}
</div>
{{end}}`
