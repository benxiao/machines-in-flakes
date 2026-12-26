package main

// Page templates. The look follows DESIGN.md: palette roles only (theme.go),
// Inter for text, EB Garamond for page titles.

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"strings"
)

const css = `
@font-face { font-family: 'Inter'; src: url(/static/fonts/inter.woff2?v=` + fontVersion + `) format('woff2'); font-weight: 400 700; font-display: swap; }
@font-face { font-family: 'EB Garamond'; src: url(/static/fonts/eb-garamond.woff2?v=` + fontVersion + `) format('woff2'); font-weight: 400; font-display: swap; }
:root {
  --sans: 'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
  --serif: 'EB Garamond', Garamond, Georgia, serif;
}
*, *::before, *::after { box-sizing: border-box; }
button { font-family: inherit; }
body { margin: 0; font-family: var(--sans); font-size: 14px; background: var(--bg); color: var(--body); line-height: 1.5; }
a { color: var(--accent); text-decoration: none; }
a:hover { text-decoration: underline; }
.topbar { background: var(--bg); border-bottom: 1px solid var(--line); padding: 0 24px; display: flex; align-items: center; gap: 24px; position: sticky; top: 0; z-index: 50; }
.logo { font-family: var(--serif); font-size: 21px; color: var(--ink); white-space: nowrap; letter-spacing: -0.01em; }
.logo:hover { text-decoration: none; }
.logo-ver { font-family: var(--sans); font-size: 11px; color: var(--muted); margin-left: 6px; }
.topnav { display: flex; }
.topnav a { display: inline-block; padding: 14px 12px 12px; color: var(--muted); border-bottom: 2px solid transparent; white-space: nowrap; }
.topnav a:hover { color: var(--body); text-decoration: none; }
.topnav a.active { color: var(--ink); border-bottom-color: var(--accent); }
main { padding: 24px; max-width: 1600px; margin: 0 auto; }
h2 { font-family: var(--serif); font-size: 34px; font-weight: 400; letter-spacing: -0.015em; font-variant-numeric: lining-nums; color: var(--ink); line-height: 1.15; margin: 0 0 4px; }
h3 { font-size: 15px; font-weight: 600; margin: 0 0 12px; color: var(--ink); }
.page-header { display: flex; justify-content: space-between; align-items: flex-end; gap: 12px; margin-bottom: 16px; flex-wrap: wrap; }
.crumb { display: inline-block; color: var(--muted); font-size: 13px; margin-bottom: 6px; }
.crumb a { color: var(--muted); }
.muted { color: var(--muted); }
.editable { border-radius: 8px; padding: 2px 6px; margin-left: -6px; outline: none; cursor: text; }
.editable:hover { background: var(--surface); }
.editable:focus { background: var(--surface); box-shadow: 0 0 0 2px var(--primary); }

.btn { display: inline-block; padding: 7px 15px; border-radius: 8px; font-size: 13px; font-weight: 500; border: 1px solid var(--line-input); background: var(--bg); color: var(--ink); cursor: pointer; line-height: 1.4; }
.btn:hover { text-decoration: none; background: var(--surface-2); }
.btn-primary { background: var(--primary); border-color: var(--primary); color: var(--on-primary); }
.btn-primary:hover { background: var(--primary-hover); color: var(--on-primary); }
.btn-sm { padding: 3px 10px; font-size: 12px; }
.btn-danger { background: transparent; border-color: color-mix(in srgb, var(--bad) 40%, transparent); color: var(--bad); }
.btn-danger:hover { background: color-mix(in srgb, var(--bad) 10%, transparent); }
.btn-cancel { background: transparent; border-color: var(--line); color: var(--muted); }
.icon-btn { background: none; border: none; color: var(--muted); cursor: pointer; font-size: 15px; line-height: 1; padding: 6px; border-radius: 6px; min-width: 28px; }
.icon-btn:hover { color: var(--ink); background: var(--surface-2); }
.icon-btn.danger:hover { color: var(--bad); }
form.inline { display: inline; margin: 0; }

label { display: block; font-size: 13px; color: var(--muted); margin-bottom: 4px; }
input[type=text], input[type=date], input[type=number], select, textarea {
  width: 100%; padding: 7px 10px; background: var(--bg); border: 1px solid var(--line-input); border-radius: 8px; color: var(--ink); font-size: 14px; font-family: inherit; }
input:focus, select:focus, textarea:focus { outline: none; border-color: var(--primary); box-shadow: 0 0 0 3px color-mix(in srgb, var(--primary) 18%, transparent); }
:is(a, button, summary):focus-visible { outline: 2px solid var(--primary); outline-offset: 2px; }
textarea { min-height: 80px; resize: vertical; }
.form-page { max-width: 580px; }
.form-group { margin-bottom: 16px; }
.form-row { display: flex; gap: 16px; flex-wrap: wrap; }
.form-row .form-group { flex: 1; min-width: 140px; }
.form-actions { display: flex; gap: 8px; margin-top: 24px; align-items: center; }

.chip { display: inline-flex; align-items: center; gap: 5px; padding: 1px 8px; border-radius: 12px; font-size: 11.5px; font-weight: 500; white-space: nowrap; background: var(--surface-2); color: var(--body); }
.dot { width: 8px; height: 8px; border-radius: 50%; display: inline-block; flex-shrink: 0; }
.kind-bug { background: color-mix(in srgb, var(--bad) 15%, transparent); color: var(--bad); }
.kind-feature { background: color-mix(in srgb, var(--info) 15%, transparent); color: var(--info); }
.kind-task { background: transparent; color: var(--muted); border: 1px solid var(--line); }
.who { display: inline-flex; align-items: center; justify-content: center; min-width: 24px; height: 24px; padding: 0 6px; border-radius: 12px; font-size: 11px; font-weight: 600; background: var(--surface-3); color: var(--ink); }
.who-ai { background: color-mix(in srgb, var(--accent) 15%, transparent); color: var(--accent); }
.due { font-size: 12px; color: var(--muted); }
.due.overdue { color: var(--bad); font-weight: 500; }

/* Boards list */
.board-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(220px, 1fr)); gap: 14px; margin-bottom: 28px; }
.board-card { display: block; background: var(--surface); border: 1px solid var(--line); border-radius: 12px; padding: 18px; color: var(--body); }
.board-card:hover { text-decoration: none; border-color: var(--line-input); }
.board-card-name { font-family: var(--serif); font-size: 22px; color: var(--ink); }
.inline-add { display: flex; gap: 8px; max-width: 480px; }

/* Board: lane rows x columns, scrolling sideways inside its own box */
.board-scroll { overflow-x: auto; margin: 0 -24px; padding: 0 24px 12px; }
.board { display: grid; grid-template-columns: repeat(var(--cols), minmax(190px, 1fr)); gap: 0 12px; min-width: min-content; }
.col-head { display: flex; align-items: center; gap: 6px; padding: 8px 4px 8px 2px; border-bottom: 1px solid var(--line); }
.col-name { font-size: 12px; font-weight: 600; text-transform: uppercase; letter-spacing: 0.05em; color: var(--muted); }
.col-count { font-size: 12px; color: var(--faint); font-variant-numeric: tabular-nums; flex: 1; }
.lane-head { grid-column: 1 / -1; display: flex; align-items: center; gap: 6px; padding: 14px 0 6px; }
.lane-head-inner { position: sticky; left: 0; display: flex; align-items: center; gap: 6px; }
.lane-toggle { background: none; border: none; cursor: pointer; color: var(--muted); font-size: 12px; padding: 4px; width: 22px; transition: transform .15s; }
.lane.collapsed .lane-toggle { transform: rotate(-90deg); }
.lane-name { font-size: 15px; font-weight: 600; color: var(--ink); }
.lane-count { font-size: 12px; color: var(--muted); font-variant-numeric: tabular-nums; }
.lane-tools { display: flex; gap: 0; opacity: 0; transition: opacity .15s; }
.lane-head:hover .lane-tools, .lane-head:focus-within .lane-tools { opacity: 1; }
.lane { display: contents; }
.lane.collapsed .cell { display: none; }
.cell { background: var(--surface); border: 1px solid var(--line-soft); border-radius: 12px; padding: 8px; min-height: 64px; display: flex; flex-direction: column; gap: 8px; }
.cell.drag-over { border-color: var(--accent); background: color-mix(in srgb, var(--accent) 6%, var(--surface)); }
.card { background: var(--bg); border: 1px solid var(--line); border-radius: 10px; padding: 9px 11px; cursor: grab; display: flex; flex-direction: column; gap: 6px; }
.card:hover { border-color: var(--line-input); }
.card.dragging { opacity: .4; }
.card.drop-before { box-shadow: 0 -3px 0 var(--accent); }
.card-top { display: flex; align-items: center; gap: 6px; flex-wrap: wrap; }
.card-top .who { margin-left: auto; }
.card.old { display: none; }
.cell.show-old .card.old { display: flex; }
.show-older { background: none; border: 1px dashed var(--line); border-radius: 8px; color: var(--muted); font: inherit; font-size: 12px; padding: 4px; cursor: pointer; }
.show-older:hover { color: var(--ink); border-color: var(--line-input); }
.card-title { color: var(--ink); font-weight: 500; line-height: 1.35; overflow-wrap: anywhere; }
.card-title:hover { color: var(--accent); text-decoration: none; }
.card-foot { display: flex; align-items: center; gap: 8px; }
.quick-add summary { list-style: none; cursor: pointer; color: var(--faint); font-size: 13px; padding: 2px 4px; border-radius: 6px; }
.quick-add summary::-webkit-details-marker { display: none; }
.quick-add summary:hover { color: var(--accent); background: var(--surface-2); }
.quick-add input { margin-top: 4px; }
.board-tools { display: flex; gap: 12px; flex-wrap: wrap; margin-top: 28px; padding-top: 20px; border-top: 1px solid var(--line-soft); }
.board-tools form { display: flex; gap: 8px; }
.board-tools input { width: 200px; }

/* Card page */
.card-page { max-width: 760px; }
.fields { display: grid; grid-template-columns: repeat(auto-fill, minmax(200px, 1fr)); gap: 12px 16px; margin: 18px 0 28px; }
.field label { font-size: 12px; margin-bottom: 3px; }
.field .static { padding: 7px 0; color: var(--body); }
.section { margin-top: 32px; }
.section-head { display: flex; align-items: center; justify-content: space-between; gap: 8px; margin-bottom: 8px; }
.section-head h3 { margin: 0; }
.desc { background: var(--surface); border: 1px solid var(--line); border-radius: 12px; padding: 14px 16px; min-height: 56px; }
.list { display: flex; flex-direction: column; gap: 10px; margin-bottom: 16px; }
.item { background: var(--surface); border: 1px solid var(--line); border-radius: 12px; padding: 12px 14px; }
.item-head { display: flex; align-items: center; gap: 8px; margin-bottom: 6px; flex-wrap: wrap; }
.item-head strong { color: var(--ink); font-size: 13px; }
.item-body { white-space: pre-wrap; line-height: 1.6; overflow-wrap: anywhere; }
.att { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; }
.att a { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-weight: 500; }

.stamp { background: var(--surface); border: 1px solid var(--line); border-radius: 12px; padding: 12px 14px; margin: -8px 0 28px; display: flex; flex-direction: column; gap: 8px; }
.stamp-head { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
.stamp-head strong { color: var(--ink); font-size: 13px; }
.stamp-head a { margin-left: auto; font-size: 13px; }
.stamp-meta { display: flex; gap: 6px 10px; flex-wrap: wrap; font-size: 13px; align-items: baseline; }
code { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 12.5px; color: var(--ink); overflow-wrap: anywhere; }
.stamp-copy { display: flex; gap: 8px; }
.stamp-copy input { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 12.5px; }

/* Labels and users */
.table-wrap { border: 1px solid var(--line); border-radius: 12px; overflow-x: auto; max-width: 600px; margin-bottom: 24px; }
table { width: 100%; border-collapse: collapse; }
th { text-align: left; padding: 8px 12px; background: var(--surface); border-bottom: 1px solid var(--line); color: var(--muted); font-weight: 500; font-size: 12px; text-transform: uppercase; letter-spacing: 0.5px; }
td { padding: 9px 12px; border-bottom: 1px solid var(--line-soft); vertical-align: middle; }
tr:last-child td { border-bottom: none; }
input[type=color] { width: 48px; height: 36px; padding: 2px; border-radius: 8px; border: 1px solid var(--line-input); background: var(--bg); cursor: pointer; }

@media (max-width: 640px) {
  .topbar { padding: 0 14px; gap: 10px; }
  .topnav a { padding: 14px 8px 12px; }
  main { padding: 16px 14px; }
  h2 { font-size: 29px; }
  .board-scroll { margin: 0 -14px; padding: 0 14px 12px; }
  .board { grid-template-columns: repeat(var(--cols), 78vw); }
  .cell::before { content: attr(data-col-name); font-size: 11px; font-weight: 600; text-transform: uppercase; letter-spacing: 0.05em; color: var(--muted); padding: 0 2px; }
  .fields { grid-template-columns: 1fr 1fr; }
  .btn { white-space: nowrap; }
  .lane-tools { opacity: 1; }
  .btn { padding: 10px 16px; }
  .btn-sm { padding: 7px 12px; }
  .icon-btn { min-width: 36px; min-height: 36px; }
  .board-tools input { width: 100%; }
  .board-tools form { width: 100%; }
}
`

const baseTmpl = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>{{block "title" .}}Kanban{{end}}</title>
<link rel="preload" href="/static/fonts/inter.woff2?v=` + fontVersion + `" as="font" type="font/woff2" crossorigin>
<style>{{paletteCSS}}` + css + editorCSS + `</style>
</head>
<body>
<header class="topbar">
  <a class="logo" href="/">Kanban<span class="logo-ver">{{version}}</span></a>
  <nav class="topnav">
    <a href="/" {{if eq (navOf .) "boards"}}class="active"{{end}}>Boards</a>
    <a href="/labels" {{if eq (navOf .) "labels"}}class="active"{{end}}>Labels</a>
    <a href="/users" {{if eq (navOf .) "users"}}class="active"{{end}}>Users</a>
  </nav>
</header>
<main>
{{block "content" .}}{{end}}
</main>
<script>
function post(url, data) {
  return fetch(url, {method: 'POST', headers: {'Content-Type': 'application/x-www-form-urlencoded'},
    body: new URLSearchParams(data)});
}
function postJSON(url, data) {
  return fetch(url, {method: 'POST', headers: {'Content-Type': 'application/json'}, body: JSON.stringify(data)});
}
` + editorJS + `
</script>
</body>
</html>`

const boardListTmpl = `{{define "content"}}
<div class="page-header"><h2>Boards</h2></div>
{{if .Boards}}
<div class="board-grid">
{{range .Boards}}
<a href="/boards/{{.ID}}" class="board-card">
  <div class="board-card-name">{{.Name}}</div>
  <div class="muted">{{.CardCount}} card{{if ne .CardCount 1}}s{{end}}</div>
</a>
{{end}}
</div>
{{else}}
<p class="muted">No boards yet.</p>
{{end}}
<form method="POST" action="/boards" class="inline-add">
  <input type="text" name="name" placeholder="New board name" required>
  <button class="btn btn-primary" type="submit">Create board</button>
</form>
{{end}}`

const boardViewTmpl = `{{define "title"}}{{.Board.Name}} · Kanban{{end}}
{{define "content"}}
<div class="page-header">
  <h2 class="editable" contenteditable="true" spellcheck="false" data-url="/boards/{{.Board.ID}}/rename"
    onblur="rename(this)" onkeydown="enterBlurs(event)">{{.Board.Name}}</h2>
  <div style="display:flex;gap:8px">
    {{if .Archived}}<a href="/boards/{{.Board.ID}}/archive" class="btn">Archived ({{.Archived}})</a>{{end}}
    <a href="/boards/{{.Board.ID}}/cards/new" class="btn btn-primary">New card</a>
  </div>
</div>

<div class="board-scroll">
<div class="board" style="--cols:{{len .Columns}}">
  {{range .Columns}}
  <div class="col-head">
    <span class="col-name editable" contenteditable="true" spellcheck="false" data-url="/columns/{{.ID}}/rename"
      onblur="rename(this)" onkeydown="enterBlurs(event)">{{.Name}}</span>
    <span class="col-count">{{len .Cards}}</span>
    <form method="POST" action="/columns/{{.ID}}/delete" class="inline"
      onsubmit="return confirm('Delete the column {{.Name}} and all its cards?')">
      <button class="icon-btn danger" type="submit" title="Delete column" aria-label="Delete column">×</button>
    </form>
  </div>
  {{end}}

  {{range .Lanes}}{{$lane := .Lane}}
  <section class="lane" data-lane-id="{{$lane.ID}}">
    <div class="lane-head"><div class="lane-head-inner">
      <button class="lane-toggle" type="button" onclick="toggleLane(this)" aria-label="Show or hide lane">▼</button>
      {{if $lane.ID}}
      <span class="lane-name editable" contenteditable="true" spellcheck="false" data-url="/lanes/{{$lane.ID}}/rename"
        onblur="rename(this)" onkeydown="enterBlurs(event)">{{$lane.Name}}</span>
      {{else}}
      <span class="lane-name muted">{{$lane.Name}}</span>
      {{end}}
      <span class="lane-count">{{laneCount .}}</span>
      {{if $lane.ID}}
      <span class="lane-tools">
        <form method="POST" action="/lanes/{{$lane.ID}}/move" class="inline"><input type="hidden" name="dir" value="up">
          <button class="icon-btn" type="submit" title="Move lane up" aria-label="Move lane up">↑</button></form>
        <form method="POST" action="/lanes/{{$lane.ID}}/move" class="inline"><input type="hidden" name="dir" value="down">
          <button class="icon-btn" type="submit" title="Move lane down" aria-label="Move lane down">↓</button></form>
        <form method="POST" action="/lanes/{{$lane.ID}}/delete" class="inline"
          onsubmit="return confirm('Delete the lane {{$lane.Name}}? Its cards move to No lane.')">
          <button class="icon-btn danger" type="submit" title="Delete lane" aria-label="Delete lane">×</button></form>
      </span>
      {{end}}
    </div></div>
    {{range $i, $cell := .Cells}}
    <div class="cell" data-col-id="{{.ColumnID}}" data-lane-id="{{$lane.ID}}" data-col-name="{{(index $.Columns $i).Name}}"
      ondragover="cellOver(event)" ondragleave="cellLeave(event)" ondrop="cellDrop(event)">
      {{if .Older}}<button type="button" class="show-older" onclick="this.closest('.cell').classList.add('show-old'); this.remove()">Show {{.Older}} older</button>{{end}}
      {{range .Cards}}
      <div class="card{{if .Old}} old{{end}}" draggable="true" data-card-id="{{.ID}}"
        ondragstart="dragStart(event)" ondragend="dragEnd(event)" ondragover="cardOver(event)" ondragleave="cardLeave(event)">
        <div class="card-top">
          <span class="chip kind-{{.Kind}}">{{.Kind}}</span>
          {{if .LabelName}}<span class="chip"><i class="dot" style="background:{{.LabelColor}}"></i>{{.LabelName}}</span>{{end}}
          {{if .RepeatDays}}<span class="chip" title="Repeats every {{deref .RepeatDays}} days">↻ {{deref .RepeatDays}}d</span>{{end}}
          {{if .AssigneeName}}<span class="who{{if eq .AssigneeKind "agent"}} who-ai{{end}}" title="{{.AssigneeName}}">{{if eq .AssigneeKind "agent"}}AI{{else}}{{initials .AssigneeName}}{{end}}</span>{{end}}
        </div>
        <a href="/cards/{{.ID}}" class="card-title" draggable="false">{{.Title}}</a>
        {{if .DueDateStr}}<div class="due{{if .Overdue}} overdue{{end}}">{{if .Overdue}}Overdue · {{end}}Due {{.DueDateStr}}</div>{{end}}
      </div>
      {{end}}
      <details class="quick-add">
        <summary>+ add</summary>
        <form method="POST" action="/columns/{{.ColumnID}}/cards">
          <input type="hidden" name="lane_id" value="{{$lane.ID}}">
          <input type="text" name="title" placeholder="Title, then Enter" required>
        </form>
      </details>
    </div>
    {{end}}
  </section>
  {{end}}
</div>
</div>

<div class="board-tools">
  <form method="POST" action="/boards/{{.Board.ID}}/lanes">
    <input type="text" name="name" placeholder="New lane" required>
    <button class="btn" type="submit">Add lane</button>
  </form>
  <form method="POST" action="/boards/{{.Board.ID}}/columns">
    <input type="text" name="name" placeholder="New column" required>
    <button class="btn" type="submit">Add column</button>
  </form>
  <form method="POST" action="/boards/{{.Board.ID}}/delete" onsubmit="return confirm('Delete this board and all its cards?')" style="margin-left:auto">
    <button class="btn btn-danger" type="submit">Delete board</button>
  </form>
</div>

<script>
let dragId = null;
function clearMarks() {
  document.querySelectorAll('.drop-before').forEach(el => el.classList.remove('drop-before'));
  document.querySelectorAll('.drag-over').forEach(el => el.classList.remove('drag-over'));
}
function dragStart(e) {
  dragId = +e.currentTarget.dataset.cardId;
  e.currentTarget.classList.add('dragging');
  e.dataTransfer.effectAllowed = 'move';
  e.dataTransfer.setData('text/plain', String(dragId));
}
function dragEnd(e) { e.currentTarget.classList.remove('dragging'); clearMarks(); }
function cardOver(e) {
  if (+e.currentTarget.dataset.cardId === dragId) return;
  e.preventDefault();
  document.querySelectorAll('.drop-before').forEach(el => el.classList.remove('drop-before'));
  e.currentTarget.classList.add('drop-before');
}
function cardLeave(e) { e.currentTarget.classList.remove('drop-before'); }
function cellOver(e) { if (dragId === null) return; e.preventDefault(); e.currentTarget.classList.add('drag-over'); }
function cellLeave(e) { if (!e.currentTarget.contains(e.relatedTarget)) e.currentTarget.classList.remove('drag-over'); }
function cellDrop(e) {
  e.preventDefault();
  const cell = e.currentTarget;
  const before = e.target.closest('.card');
  const beforeId = before && +before.dataset.cardId !== dragId ? +before.dataset.cardId : 0;
  clearMarks();
  if (dragId === null) return;
  postJSON('/api/move', {card_id: dragId, column_id: +cell.dataset.colId, lane_id: +cell.dataset.laneId, before_id: beforeId})
    .then(r => { if (r.ok) location.reload(); else r.text().then(alert); });
}
function enterBlurs(e) { if (e.key === 'Enter') { e.preventDefault(); e.target.blur(); } }
function rename(el) {
  const name = el.textContent.trim();
  if (name) post(el.dataset.url, {name: name});
}
function laneKey(lane) { return 'kanban-lane-collapsed-' + lane.dataset.laneId; }
function toggleLane(btn) {
  const lane = btn.closest('.lane');
  lane.classList.toggle('collapsed');
  localStorage.setItem(laneKey(lane), lane.classList.contains('collapsed') ? '1' : '');
}
document.querySelectorAll('.lane').forEach(lane => {
  if (localStorage.getItem(laneKey(lane))) lane.classList.add('collapsed');
});
document.querySelectorAll('.quick-add').forEach(d => d.addEventListener('toggle', () => {
  if (d.open) d.querySelector('input[name=title]').focus();
}));
</script>
{{end}}`

const cardViewTmpl = `{{define "title"}}{{.Card.Title}} · Kanban{{end}}
{{define "content"}}
<div class="card-page">
<span class="crumb"><a href="/boards/{{.BoardID}}">{{.BoardName}}</a> / {{.ColumnName}}{{if .Card.LaneName}} / {{.Card.LaneName}}{{end}}</span>
<h2 class="editable" id="card-title" contenteditable="true" spellcheck="false"
  onblur="saveField('title', this.innerText.trim())" onkeydown="enterBlurs(event)">{{.Card.Title}}</h2>

<div class="fields">
  <div class="field">
    <label>Type</label>
    <select onchange="saveField('kind', this.value)">
      {{range kinds}}<option value="{{.}}" {{if eq . $.Card.Kind}}selected{{end}}>{{.}}</option>{{end}}
    </select>
  </div>
  <div class="field">
    <label>Assignee</label>
    <select onchange="saveField('assignee_id', this.value)">
      <option value="">nobody</option>
      {{range .Users}}<option value="{{.ID}}" {{if eq .ID (deref $.Card.AssigneeID)}}selected{{end}}>{{.Name}}{{if eq .Kind "agent"}} (AI){{end}}</option>{{end}}
    </select>
  </div>
  <div class="field">
    <label>Column</label>
    <select onchange="moveTo(+this.value)">
      {{range .Columns}}<option value="{{.ID}}" {{if eq .ID $.Card.ColumnID}}selected{{end}}>{{.Name}}</option>{{end}}
    </select>
  </div>
  <div class="field">
    <label>Lane</label>
    <select onchange="saveField('lane_id', this.value)">
      <option value="">No lane</option>
      {{range .Lanes}}<option value="{{.ID}}" {{if eq .ID (deref $.Card.LaneID)}}selected{{end}}>{{.Name}}</option>{{end}}
    </select>
  </div>
  <div class="field">
    <label>Due</label>
    <input type="date" value="{{.Card.DueDateStr}}" onchange="saveField('due_date', this.value)">
  </div>
  <div class="field">
    <label>Label</label>
    <select onchange="saveField('label_id', this.value)">
      <option value="">none</option>
      {{range .Labels}}<option value="{{.ID}}" {{if eq .ID (deref $.Card.LabelID)}}selected{{end}}>{{.Name}}</option>{{end}}
    </select>
  </div>
  <div class="field">
    <label>Repeat every (days)</label>
    <input type="number" min="1" inputmode="numeric" placeholder="never" value="{{with .Card.RepeatDays}}{{.}}{{end}}"
      onchange="saveField('repeat_days', +this.value > 0 ? this.value : '')">
  </div>
  <div class="field">
    <label>Created</label>
    <div class="static">{{.Card.CreatedAt.Local.Format "2 Jan 2006"}}{{if .Card.CreatedByName}} by {{.Card.CreatedByName}}{{end}}</div>
  </div>
</div>

{{with .LatestStamp}}{{if .SessionID}}
<div class="stamp">
  <div class="stamp-head"><span class="who who-ai">AI</span> <strong>Claude session</strong>
    {{if .URL}}<a href="{{.URL}}" target="_blank" rel="noopener">open on claude.ai</a>{{end}}</div>
  <div class="stamp-meta"><span class="muted">Folder</span> <code>{{if .Cwd}}{{.Cwd}}{{else}}unknown{{end}}</code>
    <span class="muted">Session</span> <code>{{.SessionID}}</code></div>
  {{with resume .Cwd .SessionID}}
  <div class="stamp-copy"><input type="text" readonly value="{{.}}" id="resume-cmd" onclick="this.select()">
    <button class="btn btn-sm" type="button" onclick="copyResume(this)">Copy</button></div>
  {{end}}
</div>
{{end}}{{end}}

<div class="section-head"><h3>Description</h3>
  <button class="btn btn-sm" type="button" id="desc-edit-btn" onclick="editDesc(true)">Edit</button></div>
<div id="desc-view" class="desc md" ondblclick="editDesc(true)">{{if .Card.Description}}{{md .Card.Description}}{{else}}<span class="muted">No description yet.</span>{{end}}</div>
<div id="desc-edit" hidden>
  <div class="editor" data-card="{{.Card.ID}}">` + editorToolbar + `
    <textarea id="desc-text" rows="8" placeholder="Markdown: **bold**, # heading, - list. Paste or drop photos.">{{.Card.Description}}</textarea>
  </div>
  <div class="editor-foot">
    <button class="btn btn-primary btn-sm" type="button" onclick="saveDesc()">Save</button>
    <button class="btn btn-cancel btn-sm" type="button" onclick="editDesc(false)">Cancel</button>
  </div>
</div>

<div class="section" id="attachments">
  <h3>Attachments <span class="muted">({{len .Attachments}})</span></h3>
  {{if .Attachments}}<div class="list">
  {{range .Attachments}}
  <div class="item att">
    <a href="/attachments/{{.ID}}">{{.OriginalName}}</a>
    <span class="muted">{{fmtSize .SizeBytes}} · {{.CreatedAt}}</span>
    <form method="POST" action="/attachments/{{.ID}}/delete" class="inline" onsubmit="return confirm('Delete this attachment?')">
      <button class="icon-btn danger" type="submit" title="Delete attachment" aria-label="Delete attachment">×</button>
    </form>
  </div>
  {{end}}
  </div>{{end}}
  <form method="POST" action="/cards/{{.Card.ID}}/attachments" enctype="multipart/form-data" class="inline-add">
    <input type="file" name="file" required>
    <button class="btn btn-sm" type="submit">Upload</button>
  </form>
</div>

<div class="section" id="comments">
  <h3>Comments <span class="muted">({{len .Comments}})</span></h3>
  {{if .Comments}}<div class="list">
  {{range .Comments}}
  <div class="item">
    <div class="item-head">
      <strong>{{if .UserName}}{{.UserName}}{{else}}Someone{{end}}</strong>
      {{if eq .UserKind "agent"}}<span class="who who-ai">AI</span>{{end}}
      <span class="muted">{{.CreatedAt}}</span>
      {{if .SessionID}}<span class="muted" title="{{.SessionCwd}} · session {{.SessionID}}">· {{if .SessionCwd}}{{base .SessionCwd}}{{else}}session{{end}}</span>{{end}}
      <form method="POST" action="/comments/{{.ID}}/delete" class="inline" style="margin-left:auto" onsubmit="return confirm('Delete this comment?')">
        <button class="icon-btn danger" type="submit" title="Delete comment" aria-label="Delete comment">×</button>
      </form>
    </div>
    <div class="md">{{md .Body}}</div>
  </div>
  {{end}}
  </div>{{end}}
  <form method="POST" action="/cards/{{.Card.ID}}/comments">
    <div class="editor" data-card="{{.Card.ID}}">` + editorToolbar + `
      <textarea name="body" rows="3" placeholder="Write a comment. Paste or drop photos." required></textarea>
    </div>
    <div class="editor-foot"><button class="btn btn-primary" type="submit">Comment</button></div>
  </form>
</div>

<div class="section">
  <form method="POST" action="/cards/{{.Card.ID}}/delete" onsubmit="return confirm('Delete this card?')">
    <button class="btn btn-danger btn-sm" type="submit">Delete card</button>
  </form>
</div>
</div>
<script>
const CARD_ID = {{.Card.ID}};
function enterBlurs(e) { if (e.key === 'Enter') { e.preventDefault(); e.target.blur(); } }
function saveField(field, value) {
  postJSON('/api/cards/' + CARD_ID + '/update', {field: field, value: String(value)})
    .then(r => { if (!r.ok) r.text().then(alert); });
}
function copyResume(btn) {
  const input = document.getElementById('resume-cmd');
  const done = () => { btn.textContent = 'Copied'; setTimeout(() => btn.textContent = 'Copy', 1500); };
  if (navigator.clipboard && window.isSecureContext) {
    navigator.clipboard.writeText(input.value).then(done);
  } else { // plain http: the clipboard API is off, fall back to a selection copy
    input.select(); document.execCommand('copy'); done();
  }
}
function editDesc(on) {
  document.getElementById('desc-view').hidden = on;
  document.getElementById('desc-edit-btn').hidden = on;
  document.getElementById('desc-edit').hidden = !on;
  if (on) document.getElementById('desc-text').focus();
}
function saveDesc() {
  postJSON('/api/cards/' + CARD_ID + '/update', {field: 'description', value: document.getElementById('desc-text').value})
    .then(r => { if (r.ok) location.reload(); else r.text().then(alert); });
}
function moveTo(colId) {
  postJSON('/api/move', {card_id: CARD_ID, column_id: colId, before_id: 0}) // no lane_id: keep the card's current lane
    .then(r => { if (r.ok) location.reload(); else r.text().then(alert); });
}
</script>
{{end}}`

const cardNewTmpl = `{{define "title"}}New card · Kanban{{end}}
{{define "content"}}
<div class="form-page">
<span class="crumb"><a href="/boards/{{.Board.ID}}">{{.Board.Name}}</a> / New card</span>
<h2>New card</h2>
<form method="POST">
  <div class="form-group"><label>Title</label><input type="text" name="title" autofocus required></div>
  <div class="form-group"><label>Description</label>
    <div class="editor">` + editorToolbar + `<textarea name="description" rows="5" placeholder="Markdown. Photos can be added once the card exists."></textarea></div></div>
  <div class="form-row">
    <div class="form-group"><label>Type</label>
      <select name="kind">{{range kinds}}<option value="{{.}}" {{if eq . "task"}}selected{{end}}>{{.}}</option>{{end}}</select></div>
    <div class="form-group"><label>Assignee</label>
      <select name="assignee_id">{{range .Users}}<option value="{{.ID}}" {{if eq .Kind "human"}}selected{{end}}>{{.Name}}{{if eq .Kind "agent"}} (AI){{end}}</option>{{end}}</select></div>
  </div>
  <div class="form-row">
    <div class="form-group"><label>Column</label>
      <select name="column_id" required>{{range .Columns}}<option value="{{.ID}}">{{.Name}}</option>{{end}}</select></div>
    <div class="form-group"><label>Lane</label>
      <select name="lane_id"><option value="">No lane</option>{{range .Lanes}}<option value="{{.ID}}">{{.Name}}</option>{{end}}</select></div>
  </div>
  <div class="form-row">
    <div class="form-group"><label>Due</label><input type="date" name="due_date"></div>
    <div class="form-group"><label>Repeat every (days)</label><input type="number" name="repeat_days" min="1" inputmode="numeric" placeholder="never"></div>
  </div>
  <div class="form-row">
    <div class="form-group"><label>Label</label>
      <select name="label_id"><option value="">none</option>{{range .Labels}}<option value="{{.ID}}">{{.Name}}</option>{{end}}</select></div>
  </div>
  <p class="muted" style="font-size:13px">A repeating card leaves a fresh copy in the first column when it moves to Done, due that many days later. Cancelling it stops the repeats.</p>
  <div class="form-actions">
    <button class="btn btn-primary" type="submit">Create card</button>
    <a href="/boards/{{.Board.ID}}" class="btn btn-cancel">Cancel</a>
  </div>
</form>
</div>
{{end}}`

const cardEditTmpl = `{{define "title"}}Edit · Kanban{{end}}
{{define "content"}}
<div class="form-page">
<span class="crumb"><a href="/boards/{{.BoardID}}">{{.BoardName}}</a> / <a href="/cards/{{.Card.ID}}">{{.Card.Title}}</a></span>
<h2>Edit card</h2>
<form method="POST">
  <div class="form-group"><label>Title</label><input type="text" name="title" value="{{.Card.Title}}" required></div>
  <div class="form-group"><label>Description</label><textarea name="description" rows="8">{{.Card.Description}}</textarea></div>
  <div class="form-row">
    <div class="form-group"><label>Due</label><input type="date" name="due_date" value="{{.Card.DueDateStr}}"></div>
    <div class="form-group"><label>Label</label>
      <select name="label_id"><option value="">none</option>{{range .Labels}}<option value="{{.ID}}" {{if eq .ID (deref $.Card.LabelID)}}selected{{end}}>{{.Name}}</option>{{end}}</select></div>
  </div>
  <div class="form-actions">
    <button class="btn btn-primary" type="submit">Save</button>
    <a href="/cards/{{.Card.ID}}" class="btn btn-cancel">Cancel</a>
  </div>
</form>
</div>
{{end}}`

const labelListTmpl = `{{define "title"}}Labels · Kanban{{end}}
{{define "content"}}
<div class="page-header"><h2>Labels</h2></div>
{{if .Labels}}
<div class="table-wrap"><table>
<thead><tr><th>Label</th><th></th></tr></thead>
<tbody>
{{range .Labels}}
<tr>
  <td><span class="chip"><i class="dot" style="background:{{.Color}}"></i>{{.Name}}</span></td>
  <td style="text-align:right">
    <form method="POST" action="/labels/{{.ID}}/delete" class="inline" onsubmit="return confirm('Delete this label?')">
      <button class="btn btn-sm btn-danger" type="submit">Delete</button>
    </form>
  </td>
</tr>
{{end}}
</tbody></table></div>
{{else}}<p class="muted">No labels yet.</p>{{end}}
<form method="POST" action="/labels" class="inline-add" style="align-items:flex-end">
  <div style="flex:1"><label>Name</label><input type="text" name="name" required></div>
  <div><label>Colour</label><input type="color" name="color" value="{{labelColour}}"></div>
  <button class="btn btn-primary" type="submit">Add label</button>
</form>
{{end}}`

const userListTmpl = `{{define "title"}}Users · Kanban{{end}}
{{define "content"}}
<div class="page-header"><h2>Users</h2></div>
{{if .Users}}
<div class="table-wrap"><table>
<thead><tr><th>Name</th><th>Kind</th><th></th></tr></thead>
<tbody>
{{range .Users}}
<tr>
  <td>{{.Name}} {{if eq .Kind "agent"}}<span class="who who-ai">AI</span>{{end}}</td>
  <td class="muted">{{.Kind}}</td>
  <td style="text-align:right">
    <form method="POST" action="/users/{{.ID}}/delete" class="inline" onsubmit="return confirm('Delete this user?')">
      <button class="btn btn-sm btn-danger" type="submit">Delete</button>
    </form>
  </td>
</tr>
{{end}}
</tbody></table></div>
{{else}}<p class="muted">No users yet.</p>{{end}}
<form method="POST" action="/users" class="inline-add" style="align-items:flex-end">
  <div style="flex:1"><label>Name</label><input type="text" name="name" required></div>
  <div><label>Kind</label><select name="kind"><option value="human">Human</option><option value="agent">Agent</option></select></div>
  <button class="btn btn-primary" type="submit">Add user</button>
</form>
{{end}}`

// ── Template engine ───────────────────────────────────────────────────────────

var pages map[string]*template.Template

// initials of a name: "Ran Xiao" -> "RX".
func initials(name string) string {
	var b strings.Builder
	for _, w := range strings.Fields(name) {
		b.WriteString(strings.ToUpper(string([]rune(w)[:1])))
		if b.Len() >= 2 {
			break
		}
	}
	return b.String()
}

// navOf says which top tab a page belongs to.
func navOf(data any) string {
	switch data.(type) {
	case LabelListPage:
		return "labels"
	case UserListPage:
		return "users"
	}
	return "boards"
}

func initTemplates() {
	funcMap := template.FuncMap{
		"fmtSize": func(b int64) string {
			switch {
			case b < 1024:
				return fmt.Sprintf("%dB", b)
			case b < 1024*1024:
				return fmt.Sprintf("%.1fKB", float64(b)/1024)
			case b < 1024*1024*1024:
				return fmt.Sprintf("%.1fMB", float64(b)/1024/1024)
			default:
				return fmt.Sprintf("%.1fGB", float64(b)/1024/1024/1024)
			}
		},
		"deref": func(p *int) int {
			if p == nil {
				return 0
			}
			return *p
		},
		"initials":    initials,
		"resume":      resumeCommand,
		"md":          renderMarkdown,
		"base":        filepath.Base,
		"navOf":       navOf,
		"kinds":       func() []string { return []string{"task", "bug", "feature"} },
		"paletteCSS":  func() template.CSS { return template.CSS(paletteCSS()) },
		"labelColour": defaultLabelColour,
		"version":     func() string { return appVersion },
		"laneCount": func(row LaneRow) int {
			n := 0
			for _, c := range row.Cells {
				n += len(c.Cards)
			}
			return n
		},
	}
	base := template.Must(template.New("base").Funcs(funcMap).Parse(baseTmpl))
	pages = map[string]*template.Template{}
	add := func(name, tmpl string) {
		pages[name] = template.Must(template.Must(base.Clone()).Parse(tmpl))
	}
	add("board-list", boardListTmpl)
	add("board-view", boardViewTmpl)
	add("archive", archiveTmpl)
	add("card-view", cardViewTmpl)
	add("card-new", cardNewTmpl)
	add("card-edit", cardEditTmpl)
	add("label-list", labelListTmpl)
	add("user-list", userListTmpl)
}

func render(w http.ResponseWriter, name string, data any) {
	t, ok := pages[name]
	if !ok {
		http.Error(w, "template not found: "+name, 500)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.Execute(w, data); err != nil {
		log.Printf("render %s: %v", name, err)
	}
}
