package main

const placeListTmpl = `{{define "content"}}
<div class="page-header">
  <div class="page-header-left"><h2>Places</h2></div>
  <a href="/places/new" class="btn btn-primary">+ Add Place</a>
</div>
{{if .Places}}
<div class="table-wrap">
<table>
<thead><tr>
  <th>Name</th><th class="hide-mobile">Type</th><th class="hide-mobile">Address</th><th class="hide-mobile">Notes</th>
</tr></thead>
<tbody>
{{range .Places}}
<tr style="cursor:pointer" onclick="window.location='/places/{{.ID}}/edit'">
  <td><strong>{{.Name}}</strong>{{if .ShortName}} <span class="muted">· {{.ShortName}}</span>{{end}}</td>
  <td class="muted hide-mobile">{{.PlaceType}}</td>
  <td class="muted hide-mobile">{{dash .Address}}</td>
  <td class="muted hide-mobile" style="max-width:220px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">{{dash .Notes}}</td>
</tr>
{{end}}
</tbody>
</table>
</div>
<link rel="stylesheet" href="https://unpkg.com/leaflet@1.9.4/dist/leaflet.css">
<script src="https://unpkg.com/leaflet@1.9.4/dist/leaflet.js"></script>
<div id="places-map" style="height:360px;border-radius:6px;border:1px solid var(--line);margin-top:24px"></div>
<script>
(function(){
  var map = L.map('places-map');
  L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png',{
    attribution:'&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors'
  }).addTo(map);
  var group = L.featureGroup().addTo(map);
  {{range .Places}}{{if .HasCoords}}
  L.marker([{{.LatStr}},{{.LngStr}}]).addTo(group)
    .bindPopup('<a href="/places/{{.ID}}"><strong>{{.Name}}</strong></a><br><span style="color:var(--muted)">{{.PlaceType}}</span>');
  {{end}}{{end}}
  if (group.getLayers().length > 0) {
    map.fitBounds(group.getBounds().pad(0.2));
  } else {
    map.setView([20,0],2);
  }
})();
</script>
{{else}}
<p class="muted">No places yet. <a href="/places/new">Add your first flying spot.</a></p>
{{end}}
{{end}}`

const placeFormTmpl = `{{define "content"}}
<div class="page-header">
  <h2>{{if .ID}}Edit Place{{else}}New Place{{end}}</h2>
</div>
<div class="form-page">
{{if .Error}}<div class="error-box">{{.Error}}</div>{{end}}
<form method="POST">
  <div class="form-group">
    <label>Name *</label>
    <input type="text" name="name" value="{{.Name}}" required autofocus placeholder="e.g. Riverside Park Field">
  </div>
  <div class="form-group" style="max-width:260px">
    <label>Short name <span class="muted">— shown in the log</span></label>
    <input type="text" name="short_name" value="{{.ShortName}}" placeholder="e.g. Wyndham">
  </div>
  <div class="form-group">
    <label>Address *</label>
    <input type="text" name="address" value="{{.Address}}" required placeholder="e.g. 123 Main St, Springfield, CA">
  </div>
  <div class="form-group" style="max-width:200px">
    <label>Type</label>
    <select name="place_type">
      <option value="field"    {{if eq .PlaceType "field"}}selected{{end}}>field</option>
      <option value="park"     {{if eq .PlaceType "park"}}selected{{end}}>park</option>
      <option value="backyard" {{if eq .PlaceType "backyard"}}selected{{end}}>backyard</option>
      <option value="rooftop"  {{if eq .PlaceType "rooftop"}}selected{{end}}>rooftop</option>
      <option value="other"    {{if eq .PlaceType "other"}}selected{{end}}>other</option>
    </select>
  </div>
  <div class="form-group">
    <label>Notes</label>
    <textarea name="notes" placeholder="e.g. No flying after sunset, LAANC authorization required">{{.Notes}}</textarea>
  </div>
  <div class="form-actions">
    <button class="btn btn-primary" type="submit">{{if .ID}}Save Changes{{else}}Add Place{{end}}</button>
    <a href="/places" class="btn btn-cancel">Cancel</a>
    {{if .ID}}<span style="flex:1"></span><button class="btn btn-danger" type="submit" formaction="/places/{{.ID}}/delete" formnovalidate onclick="return confirm(\'Delete this? This cannot be undone.\')">Delete</button>{{end}}
  </div>
</form>
<p class="muted" style="margin-top:16px;font-size:12px">The address will be geocoded automatically to show a map pin.</p>
</div>
{{end}}`

const placeDetailTmpl = `{{define "content"}}
<div class="page-header">
  <div class="page-header-left">
    <h2>{{.Name}}</h2>
    <div class="summary">{{.PlaceType}} &mdash; {{.Address}}</div>
  </div>
  <div>
    <a href="/places/{{.ID}}/edit" class="btn btn-edit">Edit</a>
    <form class="inline" method="POST" action="/places/{{.ID}}/delete">
      <button class="btn btn-danger" type="submit">Delete</button>
    </form>
  </div>
</div>

<table style="max-width:500px;margin-bottom:24px">
<tr><td class="muted" style="padding:6px 12px 6px 0;width:100px">Type</td><td>{{.PlaceType}}</td></tr>
<tr><td class="muted" style="padding:6px 12px 6px 0">Address</td><td>{{dash .Address}}</td></tr>
{{if .HasCoords}}
<tr><td class="muted" style="padding:6px 12px 6px 0">Coordinates</td><td class="muted" style="font-size:12px">{{.LatStr}}, {{.LngStr}}</td></tr>
{{end}}
<tr><td class="muted" style="padding:6px 12px 6px 0;vertical-align:top">Notes</td><td style="white-space:pre-wrap">{{dash .Notes}}</td></tr>
</table>

{{if .HasCoords}}
<link rel="stylesheet" href="https://unpkg.com/leaflet@1.9.4/dist/leaflet.css">
<script src="https://unpkg.com/leaflet@1.9.4/dist/leaflet.js"></script>
<div id="map" style="height:420px;border-radius:6px;border:1px solid var(--line);margin-bottom:24px"></div>
<script>
(function(){
  var lat={{.LatStr}}, lng={{.LngStr}};
  var map=L.map('map').setView([lat,lng],15);
  L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png',{
    attribution:'&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors'
  }).addTo(map);
  L.marker([lat,lng]).addTo(map).bindPopup("{{.Name}}").openPopup();
})();
</script>
{{else}}
<div style="background:var(--surface);border:1px solid var(--line);border-radius:6px;padding:20px;color:var(--muted);font-size:13px;margin-bottom:24px">
  No map coordinates available. <a href="/places/{{.ID}}/edit">Edit the place</a> to re-save and retry geocoding.
</div>
{{end}}

<p><a href="/places">&larr; Back to places</a></p>
{{end}}`
