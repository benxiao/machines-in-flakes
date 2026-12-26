package main

// ---- CSS ----

// themeVars is shared by the main app stylesheet and the standalone login
// page, which doesn't otherwise share a <style> block with it.
var themeVars = fontFaces + paletteCSS() + `
:root {
  --sans: 'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
  --serif: 'EB Garamond', Garamond, Georgia, serif;
}
`

var css = themeVars + `
*, *::before, *::after { box-sizing: border-box; }
body {
  margin: 0;
  font-family: var(--sans);
  accent-color: var(--accent);
  font-size: 14px;
  -webkit-font-smoothing: antialiased;
  background: var(--bg);
  color: var(--body);
  line-height: 1.5;
}
a { color: var(--accent); text-decoration: none; }
a:hover { text-decoration: underline; }
header.topbar { display:flex; align-items:center; gap:10px; height:56px; padding:0 16px 0 20px; background:var(--surface); border-bottom:1px solid var(--line); position:relative; z-index:400; }
.logo { display:flex; align-items:center; gap:8px; font-size:16px; font-weight:600; color:var(--ink); white-space:nowrap; flex-shrink:0; }
.logo:hover { text-decoration:none; }
.logo .i { color:var(--accent); width:20px; height:20px; }
.logo .ver { font-size:11px; font-weight:400; color:var(--muted); }
nav.tabs { display:flex; align-self:stretch; margin-left:12px; }
nav.tabs a { display:flex; align-items:center; gap:7px; padding:0 12px; color:var(--muted); font-size:14px; border-bottom:2px solid transparent; border-top:2px solid transparent; white-space:nowrap; }
nav.tabs a:hover { color:var(--body); text-decoration:none; }
nav.tabs a.active { color:var(--ink); border-bottom-color:var(--primary); }
.header-search-wrap { flex:1; display:flex; justify-content:flex-end; min-width:0; }
.search-ico { position:absolute; left:11px; top:0; height:34px; display:flex; align-items:center; color:var(--muted); pointer-events:none; }
.icon-btn { display:inline-flex; align-items:center; justify-content:center; width:36px; height:36px; border-radius:8px; background:transparent; border:1px solid transparent; color:var(--muted); cursor:pointer; font-size:18px; padding:0; flex-shrink:0; }
.icon-btn:hover, .icon-btn.active { background:var(--surface-2); color:var(--body); }
#search-toggle { display:none; }
.when-light { display:none; }
[data-theme=light] .when-light { display:inline-flex; }
[data-theme=light] .when-dark { display:none; }
.more-wrap { position:relative; flex-shrink:0; }
.more-menu { display:none; position:absolute; right:0; top:calc(100% + 6px); min-width:190px; background:var(--surface); border:1px solid var(--line); border-radius:8px; padding:4px; box-shadow:0 8px 24px var(--shadow); z-index:600; }
.more-menu.open { display:block; }
.more-menu a, .more-menu button { display:flex; align-items:center; gap:10px; width:100%; padding:8px 10px; border-radius:6px; color:var(--body); font-size:14px; background:none; border:0; cursor:pointer; font-family:inherit; text-align:left; }
.more-menu a:hover, .more-menu button:hover { background:var(--surface-2); text-decoration:none; }
.more-menu a.active { color:var(--ink); background:var(--surface-3); }
.more-menu .i { color:var(--muted); font-size:16px; }
.more-menu form { margin:0; }
.more-sep { border:0; border-top:1px solid var(--line); margin:4px 0; }
.tabbar { display:none; }
@media (min-width: 641px) and (max-width: 1000px) {
  nav.tabs a span, .logo .ver { display:none; }
  nav.tabs a { padding:0 10px; }
  nav.tabs { margin-left:4px; }
}
@media (min-width: 641px) and (max-width: 760px) {
  .logo span { display:none; }
}
/* Paths in tables: plain text that reads as a link on hover. */
a.path-link { color:var(--body); overflow-wrap:anywhere; }
a.path-link:hover { color:var(--accent); }
/* Folder player: cover, the folder's name, and a way back to it. */
.fp-head { display:flex; align-items:flex-end; gap:16px; margin:4px 0 18px; }
.fp-cover { width:88px; height:88px; border-radius:10px; object-fit:cover; flex-shrink:0; box-shadow:0 2px 8px var(--shadow); }
.fp-head-text { min-width:0; }
.fp-head h2 { margin:2px 0 2px; overflow-wrap:anywhere; }
.fp-back { display:inline-flex; align-items:center; gap:2px; min-height:32px; margin-left:-4px; color:var(--muted); font-size:13px; }
.fp-back:hover { color:var(--ink); text-decoration:none; }
.fp-meta { color:var(--muted); font-size:13px; }
/* Playlists: one link per playlist; deleting is on the playlist itself. */
.plist { max-width:760px; border-top:1px solid var(--line-soft); }
.plist-row { display:flex; align-items:center; gap:12px; min-height:56px; padding:8px 6px; border-bottom:1px solid var(--line-soft); color:var(--body); border-radius:6px; }
.plist-row:hover { background:var(--surface); text-decoration:none; }
.plist-ico { flex:0 0 36px; height:36px; border-radius:8px; display:flex; align-items:center; justify-content:center; background:color-mix(in srgb, var(--kind-audio) 14%, transparent); color:var(--kind-audio); }
.plist-name { flex:1; min-width:0; font-size:15px; color:var(--ink); overflow-wrap:anywhere; }
.plist-n { color:var(--muted); font-size:13px; white-space:nowrap; font-variant-numeric:tabular-nums; }
.pl-kind { flex-shrink:0; color:var(--kind-audio); display:inline-flex; }
.pl-x { flex-shrink:0; width:36px; height:36px; margin:-6px -6px -6px 0; display:inline-flex; align-items:center; justify-content:center; background:none; border:0; border-radius:8px; color:var(--muted); cursor:pointer; font-size:15px; }
.pl-x:hover, .pl-x:focus-visible { color:var(--bad); background:color-mix(in srgb, var(--bad) 10%, transparent); }
/* Media grid: folders of video, and Recently added. 16:9 tiles with
   readable names; on phones, rows with the thumbnail beside the name. */
.view-grid.media-grid { grid-template-columns:repeat(auto-fill, minmax(210px, 1fr)); gap:14px; }
.media-grid .grid-card { position:relative; align-items:stretch; text-align:left; padding:6px; }
.media-grid .grid-thumb, .media-grid .grid-icon { width:100%; height:auto; aspect-ratio:16/9; border-radius:8px; background:var(--surface-2); margin-bottom:8px; }
.media-grid .grid-name { max-width:none; font-size:14px; line-height:1.35; color:var(--ink); }
@media (max-width: 640px) {
  .view-grid.media-grid { grid-template-columns:1fr; gap:2px; }
  .media-grid .grid-card { flex-direction:row; align-items:center; gap:12px; padding:6px 0; }
  .media-grid .grid-thumb, .media-grid .grid-icon { width:136px; margin:0; }
  .media-grid .grid-name { flex:1; -webkit-line-clamp:3; }
}
/* Recent: what you were in the middle of, as rows with progress. */
.cont { margin-bottom:32px; max-width:860px; }
.cont-h { font-size:15px; font-weight:600; color:var(--ink); margin:0 0 10px; }
.cont-list { display:flex; flex-direction:column; gap:4px; }
.cont-row { display:flex; align-items:center; gap:14px; padding:8px; border-radius:10px; cursor:pointer; color:var(--body); }
.cont-row:hover { background:var(--surface); }
.cont-row:focus-visible { outline:2px solid var(--accent); outline-offset:-2px; }
.cont-thumb { position:relative; flex:0 0 auto; width:144px; aspect-ratio:16/9; border-radius:8px; overflow:hidden; background:var(--surface-2); color:var(--kind-video); display:flex; align-items:center; justify-content:center; }
.cont-thumb.audio { width:81px; aspect-ratio:1; color:var(--kind-audio); margin:0 31px 0 32px; }
.cont-thumb img { position:absolute; inset:0; width:100%; height:100%; object-fit:cover; }
.cont-bar { position:absolute; left:0; right:0; bottom:0; height:4px; background:color-mix(in srgb, var(--scrim) 45%, transparent); }
.cont-bar i { display:block; height:100%; background:var(--accent); }
.cont-text { flex:1; min-width:0; }
.cont-title { font-size:15px; line-height:1.35; color:var(--ink); overflow:hidden; display:-webkit-box; -webkit-line-clamp:2; -webkit-box-orient:vertical; overflow-wrap:anywhere; }
.cont-sub { margin-top:3px; font-size:13px; color:var(--muted); white-space:nowrap; overflow:hidden; text-overflow:ellipsis; font-variant-numeric:tabular-nums; }
.cont-play { flex:0 0 auto; width:40px; height:40px; border-radius:50%; display:flex; align-items:center; justify-content:center; color:var(--accent); background:color-mix(in srgb, var(--accent) 12%, transparent); }
@media (max-width: 640px) {
  .cont-row { gap:12px; padding:6px 0; }
  .cont-thumb { width:120px; }
  .cont-thumb.audio { width:68px; margin:0 26px; }
  .cont-play { display:none; }
}
/* Track list: the default view of a music folder. */
.trk { max-width: 760px; }
.trk-head { display:flex; gap:18px; align-items:flex-end; margin:4px 0 20px; }
.trk-art { position:relative; flex:0 0 auto; width:132px; aspect-ratio:1; border-radius:10px; overflow:hidden; background:var(--surface-2); color:var(--kind-audio); display:flex; align-items:center; justify-content:center; }
.trk-art img { position:absolute; inset:0; width:100%; height:100%; object-fit:cover; }
.trk-meta { min-width:0; }
.trk-title { font-family:var(--serif); font-weight:400; font-size:30px; line-height:1.1; letter-spacing:-.01em; color:var(--ink); margin:0 0 6px; overflow-wrap:anywhere; }
.trk-sub { color:var(--muted); font-size:13px; margin-bottom:12px; }
.btn.trk-play { display:inline-flex; align-items:center; gap:8px; min-height:44px; padding:0 22px 0 18px; font-size:15px; border-radius:22px; }
.trk-list { border-top:1px solid var(--line-soft); margin-bottom:16px; }
.trk-row { display:flex; align-items:center; gap:12px; min-height:52px; padding:8px 6px; border-bottom:1px solid var(--line-soft); color:var(--body); cursor:pointer; border-radius:6px; }
.trk-row:hover { background:var(--surface); text-decoration:none; }
.trk-row:focus-visible { outline:2px solid var(--accent); outline-offset:-2px; }
.trk-n { flex:0 0 28px; text-align:right; color:var(--muted); font-size:13px; font-variant-numeric:tabular-nums; }
.trk-dir .trk-n { color:var(--kind-folder); font-size:16px; text-align:center; }
.trk-name { flex:1; min-width:0; font-size:15px; line-height:1.35; color:var(--ink); }
.trk-plays { flex:0 0 auto; color:var(--muted); font-size:12px; font-variant-numeric:tabular-nums; }
.trk-go { color:var(--faint); }
.trk-row .fav-star { margin:0; }
.trk-more { margin:0 0 24px; }
.trk-more .add-link { background:none; border:0; cursor:pointer; font:inherit; color:var(--muted); font-size:13px; text-decoration:underline dashed var(--line); text-underline-offset:4px; }
body.view-tracks #btn-play-all { display:none !important; }
.menu-phone { display:none; }
@media (max-width: 640px) {
  .menu-phone { display:block; }
  #upload-btn, #btn-new-folder { display:none !important; }
}
@media (max-width: 640px) {
  .trk-head { gap:14px; }
  .trk-art { width:104px; }
  .trk-title { font-size:25px; }
}
.toolbar { display:flex; gap:8px; align-items:center; flex-wrap:wrap; }
.toolbar .btn { display:inline-flex; align-items:center; gap:6px; }
.folder-find { position:relative; flex:0 1 240px; margin-left:auto; }
#folder-find { width:100%; height:34px; padding:6px 34px; background:var(--bg); border:1px solid var(--line); border-radius:20px; color:var(--body); font-size:14px; font-family:inherit; }
#folder-find:focus { outline:none; border-color:var(--accent); }
.folder-find-x { position:absolute; right:2px; top:0; width:32px; height:34px; display:flex; align-items:center; justify-content:center; padding:0; background:none; border:0; color:var(--muted); cursor:pointer; }
.folder-find-x:hover { color:var(--body); }
.folder-find-x[hidden] { display:none; }
.folder-find-status { margin:-4px 0 10px; color:var(--muted); font-size:13px; text-align:right; }
.vm-wrap { position:relative; }
.menu-head { padding:6px 10px 2px; font-size:11px; text-transform:uppercase; letter-spacing:.04em; color:var(--muted); }
.more-menu .mk { margin-left:auto; visibility:hidden; color:var(--accent); }
.more-menu .checked .mk, .more-menu .active .mk { visibility:visible; }
main { padding: 24px; }
h2 { font-family: var(--serif); font-size: 30px; font-weight: 400; line-height: 1.15; letter-spacing: -0.01em; margin: 0 0 4px; color: var(--ink); font-variant-numeric: lining-nums; }
h3 { font-size: 16px; font-weight: 600; margin: 0 0 12px; color: var(--ink); }
.page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
.page-header-left h2 { margin-bottom: 4px; }
.summary { color: var(--muted); font-size: 13px; }
table { width: 100%; border-collapse: collapse; }
th {
  text-align: left;
  padding: 8px 12px;
  background: var(--surface);
  border-bottom: 1px solid var(--line);
  color: var(--muted);
  font-weight: 500;
  font-size: 12px;
  text-transform: uppercase;
  letter-spacing: 0.5px;
  white-space: nowrap;
}
td {
  padding: 9px 12px;
  border-bottom: 1px solid var(--surface-2);
  vertical-align: middle;
}
tr:last-child td { border-bottom: none; }
tr:hover td { background: var(--surface); }
.badge {
  display: inline-block;
  padding: 2px 8px;
  border-radius: 12px;
  font-size: 12px;
  font-weight: 500;
  white-space: nowrap;
}
.badge-photo   { background: color-mix(in srgb, var(--kind-photo) 15%, transparent); color: var(--kind-photo); border: 1px solid color-mix(in srgb, var(--kind-photo) 40%, transparent); }
.badge-video   { background: color-mix(in srgb, var(--kind-video) 15%, transparent); color: var(--kind-video); border: 1px solid color-mix(in srgb, var(--kind-video) 40%, transparent); }
.badge-pdf     { background: color-mix(in srgb, var(--bad) 15%, transparent);  color: var(--bad); border: 1px solid color-mix(in srgb, var(--bad) 40%, transparent); }
.badge-text    { background: color-mix(in srgb, var(--kind-text) 15%, transparent); color: var(--kind-text); border: 1px solid color-mix(in srgb, var(--kind-text) 40%, transparent); }
.badge-other   { background: color-mix(in srgb, var(--muted) 15%, transparent); color: var(--muted); border: 1px solid color-mix(in srgb, var(--muted) 40%, transparent); }
.badge-audio   { background: color-mix(in srgb, var(--kind-audio) 15%, transparent); color: var(--kind-audio); border: 1px solid color-mix(in srgb, var(--kind-audio) 40%, transparent); }
.badge-dir     { background: color-mix(in srgb, var(--kind-folder) 12%, transparent); color: var(--kind-folder); border: 1px solid color-mix(in srgb, var(--kind-folder) 30%, transparent); }
.badge-archive { background: color-mix(in srgb, var(--kind-archive) 15%, transparent); color: var(--kind-archive); border: 1px solid color-mix(in srgb, var(--kind-archive) 40%, transparent); }
.browse-layout { display:flex; margin:-24px; min-height:calc(100vh - 108px); }
.browse-sidebar { width:max-content; min-width:120px; max-width:180px; flex-shrink:0; border-right:1px solid var(--line); padding:0; position:relative; transition:width 0.18s; display:flex; flex-direction:column; }
.browse-sidebar.collapsed { width:28px; }
.browse-sidebar.collapsed .sidebar-paths { display:none; }
.sidebar-toggle { background:transparent; border:none; color:var(--muted); cursor:pointer; font-size:16px; line-height:1; padding:6px 4px; text-align:center; width:100%; flex-shrink:0; }
.sidebar-toggle:hover { color:var(--ink); }
.sidebar-path-picker { display:none; }
.browse-sidebar.collapsed .sidebar-toggle { padding:8px 4px; }
.sidebar-paths { overflow-y:auto; overflow-x:hidden; flex:1; padding:4px 0; }
.browse-sidebar-item { display:block; padding:8px 16px; color:var(--muted); font-size:13px; font-family:var(--sans); white-space:nowrap; overflow:hidden; text-overflow:ellipsis; text-decoration:none; cursor:pointer; }
.browse-sidebar-item:hover { background:var(--surface); color:var(--body); text-decoration:none; }
.browse-sidebar-item.active { background:var(--surface-3); color:var(--ink); border-left:3px solid var(--accent); padding-left:13px; }
.browse-main { flex:1; min-width:0; padding:16px 24px; overflow-x:clip; overflow-y:visible; }
.header-search { position:relative; width:100%; max-width:260px; transition:max-width .2s; }
.header-search:focus-within, .header-search:has(.search-panel:not([style*="none"])) { max-width:440px; }
@media (min-width: 641px) { .header-search .search-panel { left:auto; width:min(560px, calc(100vw - 32px)); } }
#search-q { width:100%; height:34px; padding:6px 14px 6px 34px; background:var(--bg); border:1px solid var(--line); border-radius:20px; color:var(--body); font-size:14px; font-family:inherit; }
#search-q:focus { outline:none; border-color:var(--accent); }
.search-panel { position:absolute; top:calc(100% + 6px); left:0; right:0; background:var(--surface); border:1px solid var(--line); border-radius:12px; z-index:500; max-height:70vh; overflow-y:auto; box-shadow:0 8px 24px var(--shadow); }
.search-filters { display:flex; gap:6px; padding:10px 12px; border-bottom:1px solid var(--line-soft); flex-wrap:wrap; position:sticky; top:0; background:var(--surface); z-index:1; }
.sf-chip { background:transparent; border:1px solid var(--line); color:var(--muted); border-radius:16px; padding:5px 12px; font-size:13px; cursor:pointer; }
.sf-chip:hover { color:var(--body); }
.sf-chip.active { background:var(--ink); border-color:var(--ink); color:var(--bg); }
.search-result-group { border-bottom:1px solid var(--line-soft); padding:4px 0; }
.search-result-group:last-child { border-bottom:none; }
.search-result { display:flex; gap:12px; padding:8px 12px; cursor:pointer; align-items:center; }
.search-result:hover, .sr-file:hover { background:var(--surface-2); }
.search-result-thumb { width:56px; height:42px; flex-shrink:0; border-radius:8px; overflow:hidden; background:color-mix(in srgb, var(--kind-folder) 14%, transparent); color:var(--kind-folder); display:flex; align-items:center; justify-content:center; }
.search-result-thumb img { width:100%; height:100%; object-fit:cover; display:block; }
.search-result-name { font-size:14px; font-weight:500; color:var(--ink); margin-bottom:2px; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }
.search-result-dir { font-size:12px; color:var(--muted); font-variant-numeric:tabular-nums; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }
.sr-expand { background:transparent; border:none; color:var(--muted); cursor:pointer; font-size:14px; padding:6px 8px; flex-shrink:0; border-radius:6px; }
.sr-expand:hover { background:var(--surface-2); color:var(--body); }
.sr-file { display:flex; gap:10px; align-items:center; padding:6px 12px 6px 80px; cursor:pointer; font-size:13px; color:var(--body); min-height:36px; }
.sr-kind { flex-shrink:0; display:inline-flex; }
.sr-kind.video { color:var(--kind-video); } .sr-kind.audio { color:var(--kind-audio); } .sr-kind.photo { color:var(--kind-photo); } .sr-kind.text { color:var(--kind-text); } .sr-kind.archive { color:var(--kind-archive); }
.sr-file-name { overflow:hidden; text-overflow:ellipsis; white-space:nowrap; min-width:0; }
.sr-more { padding:6px 12px 8px 32px; font-size:11px; color:var(--muted); cursor:pointer; }
.sr-more:hover { color:var(--accent); }
.sel-spacer { height: 60px; }
.view-toggle { display:flex; gap:4px; }
.btn-view { background:transparent; border:1px solid var(--line); color:var(--muted); border-radius:6px; padding:4px 10px; font-size:13px; cursor:pointer; line-height:1.4; }
.btn-view:hover { background:var(--surface-2); color:var(--body); }
.btn-view.active { background:var(--surface-2); border-color:var(--accent); color:var(--body); }
.view-grid { display:grid; grid-template-columns:repeat(auto-fill,minmax(110px,1fr)); gap:6px; }
.grid-card { display:flex; flex-direction:column; align-items:center; padding:10px 6px 8px; border:1px solid transparent; border-radius:6px; cursor:pointer; text-align:center; background:transparent; color:var(--body); text-decoration:none; position:relative; user-select:none; }
.grid-card:hover { background:var(--surface); border-color:var(--line); }
.grid-card:hover .grid-chk { opacity:1; }
.grid-thumb { width:88px; height:66px; overflow:hidden; border-radius:4px; margin-bottom:6px; background:var(--bg); display:flex; align-items:center; justify-content:center; flex-shrink:0; }
.grid-thumb img { width:100%; height:100%; object-fit:cover; display:block; }
.grid-icon { width:88px; height:66px; display:flex; align-items:center; justify-content:center; margin-bottom:6px; flex-shrink:0; }
.grid-name { font-size:12px; line-height:1.3; overflow:hidden; display:-webkit-box; -webkit-line-clamp:2; -webkit-box-orient:vertical; max-width:104px; width:100%; word-break:break-word; }
.fav-star { color:var(--star); margin-right:5px; }
.fav-star[hidden] { display:none; }
.fav-star .i, .pl-unstar-btn .i { fill:currentColor; }
.btn .i { margin-right:1px; }
.grid-plays { position:absolute; top:6px; right:6px; font-size:10px; background:color-mix(in srgb, var(--scrim) 60%, transparent); color:var(--on-scrim); border-radius:4px; padding:1px 4px; }
.continue-row { display:flex; gap:10px; overflow-x:auto; -webkit-overflow-scrolling:touch; padding-bottom:4px; margin-bottom:20px; }
.continue-row .grid-card { flex:0 0 104px; }
.continue-resume { font-size:10px; color:var(--muted); margin-top:2px; }
.grid-chk { position:absolute; top:6px; left:6px; opacity:0; transition:opacity 0.1s; z-index:2; }
.grid-card.grid-checked .grid-chk { opacity:1; }
.grid-card.grid-checked { border-color:var(--accent); background:var(--surface-3); }
#ext-menu { position:fixed; z-index:300; background:var(--surface); border:1px solid var(--line); border-radius:6px; padding:4px; min-width:170px; max-height:60vh; overflow-y:auto; box-shadow:0 8px 24px var(--shadow); }
.ext-menu-item { display:flex; align-items:center; gap:8px; padding:6px 10px; border-radius:4px; cursor:pointer; font-size:13px; color:var(--body); white-space:nowrap; }
.ext-menu-item:hover { background:var(--surface-2); }
.ext-menu-item .mark { color:var(--accent); font-size:11px; width:12px; flex-shrink:0; }
.ext-menu-item .cnt { color:var(--muted); font-size:12px; }
.ext-menu-sep { border-top:1px solid var(--line); margin:4px 0; }
#btn-select.filter-on { color:var(--accent); border-color:var(--accent); }
#modal-zoom-wrap.iz-grabbing { cursor: grabbing; }
/* Zoomable image must render at natural size; the transform handles all sizing.
   Override the .modal-body img max-width/height constraints below. */
#modal-zoom-wrap img { max-width: none !important; max-height: none !important; width: auto; height: auto; }
.pl-layout { display: flex; flex-direction: column; gap: 12px; }
.pl-player { width: 100%; min-width: 0; }
.pl-player video, .pl-player audio { width: 100%; max-height: 70vh; display: block; background: var(--letterbox); }
.pl-sidebar { width: 100%; border: 1px solid var(--line); border-radius: 6px; max-height: 400px; overflow-y: auto; }
.pl-item { display: flex; align-items: center; gap: 8px; padding: 8px 12px; border-bottom: 1px solid var(--surface-2); cursor: pointer; }
.pl-drag { cursor:grab; color:var(--line); padding:0 4px; font-size:14px; flex-shrink:0; user-select:none; line-height:1; }
.pl-drag:hover { color:var(--muted); }
.pl-item.dragging { opacity:0.35; }
.pl-item.drag-over { border-top:2px solid var(--accent); margin-top:-1px; }
.pl-item:last-child { border-bottom: none; }
.pl-item:hover { background: var(--surface); }
.pl-item.active { background: color-mix(in srgb, var(--accent) 10%, transparent); border-left: 3px solid var(--accent); padding-left: 9px; }
.pl-item-name { flex: 1; min-width: 0; font-size: 14px; line-height: 1.35; overflow-wrap: anywhere; }
.pl-controls { display: flex; gap: 10px; align-items: center; margin-top: 10px; flex-wrap: wrap; }
.pl-title { font-size: 17px; font-weight: 500; line-height: 1.35; color: var(--ink); overflow: hidden; display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; margin-bottom: 10px; min-height: 1.35em; }
.pl-badge { color: var(--muted); font-size: 12px; }
.btn {
  display: inline-block;
  padding: 6px 14px;
  border-radius: 6px;
  font-size: 13px;
  font-weight: 500;
  border: 1px solid var(--line);
  background: transparent;
  color: var(--body);
  font-family: inherit;
  cursor: pointer;
  text-decoration: none;
  line-height: 1.4;
}
.btn:hover { background: var(--surface-2); text-decoration: none; }
.btn-primary { background: var(--primary); border-color: var(--primary); color: var(--on-primary); }
.btn-primary:hover { background: var(--primary-hover); border-color: var(--primary-hover); text-decoration: none; color: var(--on-primary); }
.btn-sm { padding: 3px 10px; font-size: 12px; }
.btn-edit { background: transparent; border-color: var(--line); color: var(--body); }
.btn-edit:hover { background: var(--surface-2); text-decoration: none; color: var(--body); }
.btn-danger { background: transparent; border-color: color-mix(in srgb, var(--bad) 40%, transparent); color: var(--bad); }
.btn-danger:hover { background: color-mix(in srgb, var(--bad) 10%, transparent); text-decoration: none; }
.btn-cancel { background: transparent; border-color: var(--line); color: var(--muted); }
.btn-cancel:hover { background: var(--surface-2); text-decoration: none; color: var(--body); }
form.inline { display: inline; margin: 0; }
.section { margin-bottom: 40px; }
.section-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 12px; }
.table-wrap { border: 1px solid var(--line); border-radius: 6px; overflow-x: auto; }
.form-page { max-width: 580px; }
.form-group { margin-bottom: 16px; }
label { display: block; font-size: 13px; color: var(--muted); margin-bottom: 4px; }
input[type=text], input[type=number], input[type=password], select {
  width: 100%;
  padding: 7px 10px;
  background: var(--bg);
  border: 1px solid var(--line);
  border-radius: 6px;
  color: var(--body);
  font-size: 14px;
  font-family: inherit;
}
input:focus, select:focus { outline: none; border-color: var(--accent); }
.form-actions { display: flex; gap: 8px; margin-top: 24px; align-items: center; }
.error-box {
  color: var(--bad);
  font-size: 13px;
  margin-bottom: 16px;
  padding: 10px 14px;
  background: color-mix(in srgb, var(--bad) 10%, transparent);
  border-radius: 6px;
  border: 1px solid color-mix(in srgb, var(--bad) 30%, transparent);
}
.muted { color: var(--muted); }
.actions-cell { white-space: nowrap; text-align: right; }
.breadcrumb {
  display: flex;
  align-items: center;
  gap: 6px;
  color: var(--muted);
  font-size: 14px;
  margin-bottom: 16px;
  flex-wrap: wrap;
}
.breadcrumb a { color: var(--accent); }
.breadcrumb .sep { color: var(--line); }
.breadcrumb .current { color: var(--ink); font-weight: 500; }
.file-row { cursor: pointer; }
.dir-row td { cursor: pointer; }
.root-card {
  display: block;
  padding: 16px 20px;
  border: 1px solid var(--line);
  border-radius: 8px;
  margin-bottom: 10px;
  background: var(--surface);
  color: var(--body);
  text-decoration: none;
}
.root-card:hover { border-color: var(--accent); background: var(--surface-3); text-decoration: none; color: var(--body); }
.root-card-path { font-size: 15px; color: var(--accent); font-family: var(--sans); }
.root-card-meta { font-size: 12px; color: var(--muted); margin-top: 4px; }
/* Preview modal */
.modal-overlay {
  display: none;
  position: fixed;
  inset: 0;
  background: color-mix(in srgb, var(--scrim) 88%, transparent);
  z-index: 1000;
  align-items: center;
  justify-content: center;
}
.modal-overlay.open { display: flex; }
.modal-box {
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: 8px;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  max-width: 92vw;
  max-height: 92vh;
  cursor: default;
}
.modal-header {
  padding: 10px 16px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  border-bottom: 1px solid var(--line);
  flex-shrink: 0;
}
.modal-title { color: var(--ink); font-size: 15px; font-weight: 500; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; max-width: 70vw; }
.modal-close { color: var(--muted); cursor: pointer; font-size: 22px; line-height: 1; width: 40px; height: 40px; margin: -6px -10px -6px 8px; display: inline-flex; align-items: center; justify-content: center; border-radius: 50%; flex-shrink: 0; }
.modal-close:hover { background: var(--surface-2); }
.modal-close:hover { color: var(--ink); }
.modal-nav-btn { position: absolute; top: 50%; transform: translateY(-50%); background: color-mix(in srgb, var(--scrim) 45%, transparent); color: var(--on-scrim); border: 1px solid color-mix(in srgb, var(--on-scrim) 18%, transparent); font-size: 36px; width: 48px; height: 48px; cursor: pointer; z-index: 10; border-radius: 50%; display: inline-flex; align-items: center; justify-content: center; line-height: 1; padding: 0; user-select: none; }
.modal-nav-btn:hover { background: color-mix(in srgb, var(--scrim) 75%, transparent); }
.modal-nav-prev { left: 8px; }
.modal-nav-next { right: 8px; }
.modal-body { overflow: auto; flex: 1; display: flex; align-items: center; justify-content: center; }
.modal-body img   { max-width: 90vw; max-height: 85vh; display: block; }
.modal-body video { max-width: 90vw; max-height: 85vh; display: block; }
.modal-box.modal-wide { width: 92vw; }
.modal-box.modal-wide .modal-body video { width: 100%; max-height: calc(92vh - 90px); }
.modal-bar { background: var(--bg); border-top: 1px solid var(--line); }
.modal-hint { border-top-color: var(--line-soft); color: var(--muted); }
#modal-iz-hint { padding: 4px 0; }
.iz-hint-touch { display: none; }
@media (pointer: coarse) { .iz-hint-mouse { display: none; } .iz-hint-touch { display: inline; } }
#modal-photo-controls { padding: 10px; }
.modal-box.modal-photo { width: 98vw; max-width: 98vw; height: 98vh; max-height: 98vh; }
.modal-box.modal-photo .modal-header { padding: 4px 12px; }
.modal-box.modal-photo #modal-iz-hint { padding: 2px 0; }
.modal-box.modal-photo #modal-photo-controls { padding: 4px 10px; }
/* Photos and video sit on black in either theme, with light controls. */
.modal-box.modal-photo, .modal-box.modal-wide { background: var(--letterbox); border-color: transparent; }
.modal-box.modal-photo .modal-header, .modal-box.modal-wide .modal-header { border-bottom: 0; }
.modal-box.modal-photo .modal-title, .modal-box.modal-wide .modal-title { color: var(--on-scrim); }
.modal-box.modal-photo .modal-close, .modal-box.modal-wide .modal-close { color: color-mix(in srgb, var(--on-scrim) 75%, transparent); }
.modal-box.modal-photo .modal-close:hover, .modal-box.modal-wide .modal-close:hover { color: var(--on-scrim); background: color-mix(in srgb, var(--on-scrim) 12%, transparent); }
.modal-box.modal-photo .modal-bar, .modal-box.modal-wide .modal-bar { background: transparent; border-top: 0; color: color-mix(in srgb, var(--on-scrim) 60%, transparent); }
.modal-box.modal-photo .btn, .modal-box.modal-wide .btn { color: var(--on-scrim); border-color: color-mix(in srgb, var(--on-scrim) 22%, transparent); background: transparent; }
.modal-box.modal-photo .btn:hover, .modal-box.modal-wide .btn:hover { background: color-mix(in srgb, var(--on-scrim) 12%, transparent); }
.modal-box.modal-wide .btn-primary { background: var(--primary); border-color: var(--primary); color: var(--on-primary); }
.modal-box.modal-wide #modal-resume-badge, .modal-box.modal-wide .pl-speed-label, .modal-box.modal-wide .pl-speed-icon { color: color-mix(in srgb, var(--on-scrim) 65%, transparent); }
.modal-body iframe { width: 82vw; height: 84vh; border: none; display: block; }
.modal-body pre {
  padding: 16px;
  margin: 0;
  max-width: 80vw;
  max-height: 80vh;
  overflow: auto;
  color: var(--body);
  font-size: 13px;
  white-space: pre-wrap;
  word-break: break-all;
  font-family: monospace;
}
.pl-unstar-btn { background:none; border:none; color:var(--star); cursor:pointer; font-size:13px; padding:0 3px; flex-shrink:0; line-height:1; opacity:0.5; transition:opacity 0.15s; }
.pl-unstar-btn:hover { opacity:1; }
.fav-item { display:flex; align-items:center; gap:8px; padding:8px 12px; border-bottom:1px solid var(--surface-2); cursor:pointer; }
.fav-item:hover { background:var(--surface); }
.fav-item.active { background:color-mix(in srgb, var(--accent) 10%, transparent); border-left:3px solid var(--accent); padding-left:9px; }
.fav-item.dragging { opacity:0.35; }
.fav-item.drag-over { border-top:2px solid var(--accent); margin-top:-1px; }
.fav-item-icon { flex-shrink:0; font-size:14px; color:var(--muted); }
.fav-item-info { flex:1; min-width:0; display:flex; flex-direction:column; gap:1px; }
.fav-item-name { font-size:13px; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }
.fav-item-path { font-size:11px; color:var(--muted); overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }
.fav-item-count { font-size:11px; color:var(--muted); flex-shrink:0; background:var(--surface-2); border-radius:8px; padding:1px 6px; }
/* Custom playlist audio player */
.pl-audio-ui { padding:12px 14px; background:var(--bg); border-radius:8px; border:1px solid var(--line); margin-bottom:10px; box-sizing:border-box; width:100%; overflow:hidden; }
.pl-seek-wrap { width:100%; margin-bottom:10px; }
.pl-bookmarks-row { display:flex; gap:6px; overflow-x:auto; -webkit-overflow-scrolling:touch; margin:-2px 0 8px; padding-bottom:2px; }
.pl-bookmark-chip { display:flex; align-items:center; gap:5px; flex-shrink:0; background:var(--surface-2); border:1px solid var(--line); border-radius:12px; padding:3px 6px 3px 10px; font-size:11px; color:var(--muted); cursor:pointer; white-space:nowrap; }
.pl-bookmark-chip:hover { border-color:var(--accent); color:var(--body); }
.pl-bookmark-chip .pl-bm-del { color:var(--muted); opacity:0.5; padding:0 2px; }
.pl-bookmark-chip .pl-bm-del:hover { opacity:1; color:var(--bad); }
input.pl-seek { -webkit-appearance:none; appearance:none; width:100%; height:4px; background:var(--line); border-radius:2px; outline:none; cursor:pointer; display:block; margin-bottom:5px; }
input.pl-seek::-webkit-slider-thumb { -webkit-appearance:none; width:14px; height:14px; border-radius:50%; background:var(--accent); cursor:pointer; }
input.pl-seek::-moz-range-thumb { width:14px; height:14px; border-radius:50%; background:var(--accent); border:none; cursor:pointer; }
.pl-time-row { display:flex; justify-content:space-between; font-size:11px; color:var(--muted); }
.pl-transport { display:grid; grid-template-columns:1fr auto 1fr; align-items:center; }
.pl-transport-btns { display:flex; align-items:center; justify-content:center; gap:16px; }
.pl-nav-btn { background:transparent; border:0; border-radius:50%; width:44px; height:44px; cursor:pointer; color:var(--body); font-size:14px; display:flex; align-items:center; justify-content:center; padding:0; line-height:1; }
.pl-nav-btn:hover { background:var(--surface-2); color:var(--ink); }
.pl-mode-btn { position:relative; display:inline-flex; align-items:center; justify-content:center; gap:3px; background:transparent; border:none; border-radius:8px; width:34px; height:34px; cursor:pointer; font-size:18px; color:var(--muted); padding:0; line-height:1; }
.pl-mode-btn:hover { background:var(--surface-2); color:var(--body); }
/* Active modes: accent colour, tint and a dot, so on/off reads at a glance. */
.pl-mode-btn.active { color:var(--accent); background:color-mix(in srgb, var(--accent) 18%, transparent); }
.pl-mode-btn.active::after { content:''; position:absolute; bottom:3px; left:50%; width:4px; height:4px; margin-left:-2px; border-radius:50%; background:var(--accent); }
#pl-sleep-btn.active { width:auto; padding:0 7px; }
.sleep-min { font-size:11px; font-weight:600; }
.title-with-icon { display:flex; align-items:center; gap:8px; }
.title-with-icon .i { color:var(--muted); font-size:22px; }
#pl-play-btn { background:var(--primary); border:0; border-radius:50%; width:56px; height:56px; cursor:pointer; color:var(--on-primary); font-size:22px; display:flex; align-items:center; justify-content:center; padding:0; line-height:1; }
#pl-play-btn:hover { background:var(--primary-hover); }
#pl-play-btn:active, .pl-nav-btn:active { transform:scale(0.96); }
.pl-vol-wrap { display:flex; align-items:center; gap:5px; justify-self:end; }
.pl-vol-icon { color:var(--muted); font-size:16px; cursor:default; user-select:none; display:inline-flex; }
input.pl-vol { -webkit-appearance:none; appearance:none; width:70px; height:4px; background:var(--line); border-radius:2px; outline:none; cursor:pointer; }
input.pl-vol::-webkit-slider-thumb { -webkit-appearance:none; width:11px; height:11px; border-radius:50%; background:var(--accent); cursor:pointer; }
input.pl-vol::-moz-range-thumb { width:11px; height:11px; border-radius:50%; background:var(--accent); border:none; cursor:pointer; }
@media (pointer: coarse) { .pl-vol-wrap { display:none; } }
.pl-speed-wrap { display:flex; align-items:center; gap:5px; justify-self:start; }
.pl-speed-icon { color:var(--muted); font-size:15px; cursor:default; user-select:none; display:inline-flex; }
.pl-speed-label { color:var(--muted); font-size:11px; cursor:pointer; user-select:none; min-width:34px; white-space:nowrap; }
.pl-speed-label:hover { color:var(--accent); text-decoration:underline; }
input.pl-speed { -webkit-appearance:none; appearance:none; width:70px; height:4px; background:var(--line); border-radius:2px; outline:none; cursor:pointer; }
input.pl-speed::-webkit-slider-thumb { -webkit-appearance:none; width:11px; height:11px; border-radius:50%; background:var(--accent); cursor:pointer; }
input.pl-speed::-moz-range-thumb { width:11px; height:11px; border-radius:50%; background:var(--accent); border:none; cursor:pointer; }
/* Stats page */
.stat-cards { display:flex; gap:12px; flex-wrap:wrap; margin-bottom:20px; }
.stat-card { background:var(--surface); border:1px solid var(--line); border-radius:8px; padding:12px 16px; flex:1; min-width:130px; }
.stat-card-label { font-size:11px; text-transform:uppercase; letter-spacing:0.5px; color:var(--muted); margin-bottom:6px; white-space:nowrap; }
.stat-card-video { color:var(--kind-video); font-size:14px; font-variant-numeric:tabular-nums; white-space:nowrap; }
.stat-card-audio { color:var(--kind-audio); font-size:14px; font-variant-numeric:tabular-nums; white-space:nowrap; }
.i { width:1em; height:1em; vertical-align:-0.125em; flex-shrink:0; }
.stats-panel { background:var(--surface); border:1px solid var(--line); border-radius:8px; padding:16px; margin-bottom:20px; }
/* GitHub-style activity heatmap: week columns, Monday-start day rows */
.hm-scroll { overflow-x:auto; -webkit-overflow-scrolling:touch; padding-bottom:4px; }
.hm-inner { display:inline-flex; flex-direction:column; }
.hm-months { display:flex; gap:3px; margin-left:30px; margin-bottom:4px; font-size:10px; color:var(--muted); }
.hm-months > div { width:11px; flex-shrink:0; white-space:nowrap; overflow:visible; }
.hm-dow { display:flex; flex-direction:column; gap:3px; width:30px; flex-shrink:0; font-size:9px; color:var(--muted); }
.hm-dow > span { height:11px; line-height:11px; }
.hm-grid { display:flex; gap:3px; }
.hm-col { display:flex; flex-direction:column; gap:3px; }
.hm-cell { width:11px; height:11px; border-radius:2px; background:var(--surface-2); flex-shrink:0; cursor:pointer; }
.hm-cell.hmx { visibility:hidden; }
.hm-cell.hmv1 { background:color-mix(in srgb, var(--kind-video) 25%, transparent); }
.hm-cell.hmv2 { background:color-mix(in srgb, var(--kind-video) 45%, transparent); }
.hm-cell.hmv3 { background:color-mix(in srgb, var(--kind-video) 70%, transparent); }
.hm-cell.hmv4 { background:var(--kind-video); }
.hm-cell.hma1 { background:color-mix(in srgb, var(--kind-audio) 25%, transparent); }
.hm-cell.hma2 { background:color-mix(in srgb, var(--kind-audio) 45%, transparent); }
.hm-cell.hma3 { background:color-mix(in srgb, var(--kind-audio) 70%, transparent); }
.hm-cell.hma4 { background:var(--kind-audio); }
.hm-legend { display:flex; align-items:center; gap:6px; margin-top:10px; font-size:11px; color:var(--muted); flex-wrap:wrap; }
.hm-legend .hm-cell { cursor:default; }
@media (max-width: 640px) {
  main { padding: 12px; }
  header.topbar { height:auto; min-height:52px; padding:4px 6px 4px 14px; gap:2px; flex-wrap:wrap; }
  nav.tabs { display:none; }
  .logo .ver { display:none; }
  .header-search-wrap { display:none; order:5; flex-basis:100%; padding:2px 8px 10px 0; }
  header.topbar.search-open .header-search-wrap { display:flex; }
  .header-search, .header-search:focus-within { max-width:none; }
  #search-toggle { display:inline-flex; margin-left:auto; }
  .icon-btn { width:44px; height:44px; }
  .folder-find { order:3; flex:1 0 100%; }
  #folder-find { height:44px; font-size:16px; padding:8px 44px 8px 36px; }
  .folder-find .search-ico { height:44px; }
  .folder-find-x { width:44px; height:44px; right:0; }
  .folder-find-status { text-align:left; }
  .toolbar { flex-wrap:nowrap; }
  .toolbar .tb-label { display:none; }
  .toolbar .btn-sm { min-height:40px; padding:8px 12px; font-size:16px; }
  .tabbar { display:flex; position:fixed; left:0; right:0; bottom:0; z-index:450; box-sizing:border-box; height:calc(58px + env(safe-area-inset-bottom)); background:var(--surface); border-top:1px solid var(--line); padding-bottom:env(safe-area-inset-bottom); }
  .tabbar a { flex:1; display:flex; flex-direction:column; align-items:center; justify-content:center; gap:3px; font-size:11px; color:var(--muted); }
  .tabbar a .i { width:22px; height:22px; }
  .tabbar a.active { color:var(--accent); }
  .tabbar a:hover { text-decoration:none; }
  body { padding-bottom:calc(58px + env(safe-area-inset-bottom)); }
  #sel-bar { bottom:calc(58px + env(safe-area-inset-bottom)) !important; }
  .page-header { flex-direction: column; align-items: flex-start; gap: 10px; }
  .section-header { flex-wrap: wrap; gap: 8px; }
  .btn { min-height: 44px; padding: 10px 16px; }
  .btn-sm { min-height: 36px; padding: 6px 12px; font-size: 13px; }
  /* Hide non-essential table columns on small screens */
  table th:nth-child(4), table td:nth-child(4),
  table th:nth-child(5), table td:nth-child(5),
  table th:nth-child(6), table td:nth-child(6) { display: none; }
  /* Modal: let media fill the screen width */
  .modal-box { max-width: 100vw; max-height: 100vh; width: 100vw; border-radius: 0; }
  /* Photo viewer: true fullscreen; dvh tracks the visible viewport as browser chrome hides */
  .modal-box.modal-photo { width: 100vw; max-width: 100vw; height: 100vh; height: 100dvh; max-height: 100vh; max-height: 100dvh; }
  .modal-box.modal-wide .modal-body video { max-height: 52vh; }
  .modal-body video { max-width: 100vw; max-height: 52vh; width: 100%; }
  .modal-body audio { width: 90vw; }
  .modal-body iframe { width: 98vw; height: 72vh; }
  .modal-body pre { max-width: 96vw; max-height: 60vh; font-size: 12px; }
  .modal-body img { max-width: 96vw; max-height: 70vh; }
  /* Grid: slightly smaller cards, 2+ per row always comfortable */
  .view-grid { grid-template-columns: repeat(auto-fill, minmax(90px, 1fr)); gap: 4px; }
  .grid-thumb, .grid-icon { width: 74px; height: 56px; }
  /* Bulk-select bar: tighter on narrow screens */
  #sel-bar { padding: 8px 12px; gap: 6px; }
  #sel-pl { padding: 8px; font-size: 14px; }
  /* View toggle: compact */
  .btn-view { padding: 4px 8px; font-size: 12px; }
  /* Prevent iOS auto-zoom on form inputs */
  input[type=text], input[type=number], input[type=password], select { font-size: 16px; }
  /* Search: full-width fixed panel on mobile */
  .search-panel { border-radius:0 0 8px 8px; }
  .search-result { padding:8px 10px; gap:8px; }
  .search-result-thumb { width:48px; height:36px; }
  .sr-file { padding-left:70px; }
  /* Browse: on mobile the sidebar is a single "current root" button that
     drops a scrollable panel of every root, instead of a horizontal tab
     row (with 10+ roots, a tab row shows one full-width tab and hides the
     rest off-screen with no indication they exist). */
  .browse-layout { flex-direction:column; margin:-12px; min-height:0; }
  .browse-sidebar { width:100% !important; max-width:none; border-right:none; border-bottom:1px solid var(--line); flex-direction:row; transition:none; }
  .sidebar-toggle { display:none; }
  .sidebar-path-picker { display:flex; align-items:center; justify-content:space-between; gap:6px; width:100%; padding:10px 14px; background:transparent; border:none; color:var(--body); font-size:14px; font-family:var(--sans); text-align:left; cursor:pointer; min-height:44px; }
  /* !important guards against .browse-sidebar.collapsed .sidebar-paths
     (base rule, higher specificity) hiding this if a desktop session on the
     same browser left "collapsed" set in localStorage. */
  .sidebar-paths { display:none; position:fixed; z-index:300; left:8px; right:8px; background:var(--surface); border:1px solid var(--line); border-radius:6px; padding:4px; max-height:60vh; overflow-y:auto; box-shadow:0 8px 24px var(--shadow); flex-direction:column; }
  .sidebar-paths.open { display:flex !important; }
  .browse-sidebar-item { padding:10px 14px; font-size:14px; min-height:44px; display:flex; align-items:center; border-radius:4px; }
  .browse-main { padding:12px; }
  /* Settings: single column */
  .settings-grid { grid-template-columns:1fr !important; }
  /* Taller rows for tap targets */
  td { padding:11px 8px; }
  /* Touch has no hover: grid checkboxes must always be visible */
  .grid-chk { opacity:0.85; width:18px; height:18px; }
  .row-check { width:20px; height:20px; }
  /* Bigger tap targets */
  .modal-close { padding:8px 12px; font-size:24px; }
  .sf-chip { padding:8px 14px; }
  .sr-file { min-height:40px; }
  .sr-expand { width:44px; min-height:44px; font-size:16px; }
  .sr-more { padding:10px 12px 12px 32px; }
  .pl-item { padding:11px 12px; }
  .pl-item.active { padding-left:9px; }
  /* HTML5 drag doesn't work on touch; reclaim the row space */
  .pl-drag { display:none; }
  .pl-mode-btn { width:40px; height:40px; font-size:17px; }
  /* Stack the player transport: buttons row on top, speed slider centered below
     (volume is already hidden on touch). One grid row each, instead of the
     desktop 1fr-auto-1fr columns that collide at phone widths. */
  .pl-transport { grid-template-columns:1fr; row-gap:14px; justify-items:center; }
  .pl-transport-btns { order:-1; gap:4px; width:100%; justify-content:space-between; }
  .pl-speed-wrap { justify-self:center; }
  input.pl-speed { width:140px; }
  /* Selection bar wraps to multiple rows with admin buttons */
  .sel-spacer { height:130px; }
}
`

// ---- Base template ----

var baseTmpl = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>File Browser</title>
<link rel="icon" type="image/svg+xml" href="/favicon.svg">
` + themeScript + `
<script>
// Sprite icon markup for scripts (same output as the Go icon template func);
// defined in head so inline page scripts can use it.
function ic(n) { return '<svg class="i" aria-hidden="true"><use href="#i-' + n + '"/></svg>'; }
// A track's name without its extension; must match stem() in tracks.go.
function trackName(n) { var m = /\.[A-Za-z0-9]*[A-Za-z][A-Za-z0-9]*$/.exec(n || ''); return m && m.index > 0 && m[0].length <= 6 ? n.slice(0, m.index) : (n || ''); }</script>
<style>` + css + `</style>
</head>
<body>
{{iconSprite}}
<header class="topbar" id="topbar">
  <a class="logo" href="/browse">{{icon "folder"}}<span>File Browser</span><span class="ver">v{{appVersion}}</span></a>
  <nav class="tabs">
  <a href="/browse" title="Browse" {{if eq .ActiveTab "browse"}}class="active"{{end}}>{{icon "folder"}}<span>Browse</span></a>
  <a href="/recent" title="Recent" {{if eq .ActiveTab "recent"}}class="active"{{end}}>{{icon "clock"}}<span>Recent</span></a>
  <a href="/favorites" title="Favorites" {{if eq .ActiveTab "favorites"}}class="active"{{end}}>{{icon "star"}}<span>Favorites</span></a>
  <a href="/playlists" title="Playlists" {{if eq .ActiveTab "playlists"}}class="active"{{end}}>{{icon "music"}}<span>Playlists</span></a>
  <a href="/stats" title="Stats" {{if eq .ActiveTab "stats"}}class="active"{{end}}>{{icon "bar-chart"}}<span>Stats</span></a>
  </nav>
  <div id="search-bar" class="header-search-wrap">
    <div class="header-search" id="header-search">
      <span class="search-ico">{{icon "search"}}</span>
      <input id="search-q" type="text" placeholder="Search files…" autocomplete="off"
             oninput="onSearchInput()" onfocus="onSearchFocus()">
      <div id="search-panel" class="search-panel" style="display:none">
      <div class="search-filters">
        <button class="sf-chip active" data-track="search-filter-all" onclick="setSearchType(this,'all')">All</button>
        <button class="sf-chip" data-track="search-filter-video" onclick="setSearchType(this,'video')">Video</button>
        <button class="sf-chip" data-track="search-filter-audio" onclick="setSearchType(this,'audio')">Audio</button>
        <button class="sf-chip" data-track="search-filter-photo" onclick="setSearchType(this,'photo')">Photo</button>
      </div>
      <div id="search-results-list"></div>
      <div id="search-status" style="display:none;padding:12px;color:var(--muted);font-size:13px;text-align:center"></div>
      </div>
    </div>
  </div>
  <button id="search-toggle" class="icon-btn" onclick="toggleMobileSearch()" title="Search" aria-label="Search">{{icon "search"}}</button>
  <button id="theme-toggle" class="icon-btn" onclick="toggleTheme()" title="Toggle light/dark theme" aria-label="Toggle light/dark theme"><span class="when-dark">{{icon "sun"}}</span><span class="when-light">{{icon "moon"}}</span></button>
  <div class="more-wrap">
    <button id="more-btn" class="icon-btn{{if not (or (eq .ActiveTab "browse") (eq .ActiveTab "recent") (eq .ActiveTab "favorites") (eq .ActiveTab "playlists") (eq .ActiveTab "stats"))}} active{{end}}" onclick="toggleMoreMenu(event)" title="More" aria-label="More" aria-haspopup="true">{{icon "more"}}</button>
    <div id="more-menu" class="more-menu" onclick="event.stopPropagation()">
      {{if .IsAdmin}}
      <a href="/users" {{if eq .ActiveTab "users"}}class="active"{{end}}>{{icon "users"}}Users</a>
      <a href="/trash" {{if eq .ActiveTab "trash"}}class="active"{{end}}>{{icon "trash"}}Trash</a>
      <a href="/duplicates" {{if eq .ActiveTab "duplicates"}}class="active"{{end}}>{{icon "copy"}}Duplicates</a>
      <a href="/torrents" {{if eq .ActiveTab "torrents"}}class="active"{{end}}>{{icon "download"}}Torrents</a>
      <a href="/usage" {{if eq .ActiveTab "usage"}}class="active"{{end}}>{{icon "bar-chart"}}Usage</a>
      <hr class="more-sep">
      {{end}}
      <a href="/settings" {{if eq .ActiveTab "settings"}}class="active"{{end}}>{{icon "settings"}}Settings</a>
      <form action="/logout" method="post"><button type="submit">{{icon "log-out"}}Logout</button></form>
    </div>
  </div>
</header>
<nav id="tabbar" class="tabbar">
  <a href="/browse" title="Browse" {{if eq .ActiveTab "browse"}}class="active"{{end}}>{{icon "folder"}}<span>Browse</span></a>
  <a href="/recent" title="Recent" {{if eq .ActiveTab "recent"}}class="active"{{end}}>{{icon "clock"}}<span>Recent</span></a>
  <a href="/favorites" title="Favorites" {{if eq .ActiveTab "favorites"}}class="active"{{end}}>{{icon "star"}}<span>Favorites</span></a>
  <a href="/playlists" title="Playlists" {{if eq .ActiveTab "playlists"}}class="active"{{end}}>{{icon "music"}}<span>Playlists</span></a>
  <a href="/stats" title="Stats" {{if eq .ActiveTab "stats"}}class="active"{{end}}>{{icon "bar-chart"}}<span>Stats</span></a>
</nav>
<main>
{{template "content" .}}
</main>
<div id="preview-modal" class="modal-overlay" onclick="if(event.target===this)closePreview()">
  <div class="modal-box">
    <div class="modal-header">
      <span class="modal-title" id="modal-title"></span>
      <span class="modal-close" onclick="closePreview()">&times;</span>
    </div>
    <div class="modal-body" id="modal-body">
      <div id="modal-zoom-wrap" style="display:none;overflow:hidden;position:relative;cursor:grab;touch-action:none">
        <img id="modal-img" src="" alt="" draggable="false" style="position:absolute;top:0;left:0;transform-origin:0 0;user-select:none;-webkit-user-select:none;-webkit-user-drag:none;pointer-events:none">
        <div id="modal-exif-panel" style="display:none;position:absolute;top:10px;right:10px;max-width:260px;background:color-mix(in srgb, var(--surface) 94%, transparent);border:1px solid var(--line);border-radius:8px;padding:12px 14px;font-size:12px;line-height:1.6;color:var(--body);z-index:5"
             onclick="event.stopPropagation()" ontouchstart="event.stopPropagation()" ontouchmove="event.stopPropagation()" ontouchend="event.stopPropagation()" onwheel="event.stopPropagation()" onmousedown="event.stopPropagation()" ondblclick="event.stopPropagation()"></div>
      </div>
      <video id="modal-video" controls style="display:none"></video>
      <audio id="modal-audio" controls style="display:none;width:90vw;max-width:600px"></audio>
      <iframe id="modal-pdf" src="" style="display:none"></iframe>
      <pre id="modal-text" style="display:none"></pre>
    </div>
    <div id="modal-pdf-controls" class="modal-bar" style="display:none;justify-content:center;align-items:center;gap:12px;padding:10px;flex-shrink:0">
      <button id="modal-pdf-md-btn" class="btn btn-edit btn-sm" onclick="copyPDFMarkdown()">{{icon "copy"}} Copy as Markdown</button>
    </div>
    <div id="modal-iz-hint" class="modal-bar modal-hint" style="display:none;font-size:11px;text-align:center;flex-shrink:0;"><span class="iz-hint-mouse">Scroll to zoom &middot; drag to pan &middot; double-click to zoom&thinsp;/&thinsp;fit</span><span class="iz-hint-touch">Pinch to zoom &middot; swipe for next&thinsp;/&thinsp;prev &middot; double-tap to zoom&thinsp;/&thinsp;fit</span></div>
    <div id="modal-photo-controls" class="modal-bar" style="display:none;justify-content:center;align-items:center;gap:12px;flex-shrink:0">
      <button id="modal-slideshow-btn" class="btn btn-edit btn-sm" onclick="toggleSlideshow()">{{icon "slideshow"}} Slideshow</button>
      <button id="modal-exif-btn" class="btn btn-edit btn-sm" onclick="toggleExifPanel()">{{icon "info"}} Info</button>
    </div>
    <div id="modal-media-controls" class="modal-bar" style="display:none;justify-content:center;align-items:center;gap:12px;padding:10px;flex-shrink:0">
      <button id="modal-seek-back" class="btn btn-edit btn-sm" onclick="seekActiveMedia(-15)" aria-label="Back 15 seconds">{{icon "skip-back"}} 15s</button>
      <button id="modal-seek-fwd" class="btn btn-edit btn-sm" onclick="seekActiveMedia(15)" aria-label="Forward 15 seconds">15s {{icon "skip-forward"}}</button>
      <div id="modal-speed-wrap" class="pl-speed-wrap" style="display:none">
        <span class="pl-speed-icon" title="Playback speed">{{icon "gauge"}}</span>
        <input type="range" class="pl-speed" id="modal-speed" value="1" min="0.7" max="1.3" step="0.01">
        <span class="pl-speed-label" id="modal-speed-label" onclick="modalSetSpeed(1, true)" title="Reset to normal speed"></span>
      </div>
      <span id="modal-vr-wrap" style="display:none;align-items:center;gap:6px">
        <select id="modal-vr-layout" title="Video layout in VR" style="background:var(--surface);color:var(--body);border:1px solid var(--line);border-radius:6px;padding:3px 6px;font-size:13px"></select>
        <button class="btn btn-primary btn-sm" onclick="vrEnter()" title="Watch in the headset (WebXR)">{{icon "headset"}} VR</button>
      </span>
      <span id="modal-resume-badge" style="color:var(--muted);font-size:12px;margin-left:8px"></span>
    </div>
  </div>
  <button id="modal-nav-prev" data-track="photo-prev" class="modal-nav-btn modal-nav-prev" style="display:none" onclick="event.stopPropagation();modalNavPhoto(-1)" aria-label="Previous photo">{{icon "chevron-left"}}</button>
  <button id="modal-nav-next" data-track="photo-next" class="modal-nav-btn modal-nav-next" style="display:none" onclick="event.stopPropagation();modalNavPhoto(1)" aria-label="Next photo">{{icon "chevron-right"}}</button>
</div>
<script src="https://cdn.jsdelivr.net/npm/hls.js@1.4"></script>
<script>
// Close every dropdown except keep (the More and sort/view menus, the
// extension filter and the sidebar path picker), so only one is open.
function closeMenus(keep) {
  document.querySelectorAll('.more-menu.open').forEach(function(m) { if (m !== keep) m.classList.remove('open'); });
  if (typeof hideExtMenu === 'function' && keep !== document.getElementById('ext-menu')) hideExtMenu();
  if (typeof hidePathMenu === 'function' && keep !== document.getElementById('sidebar-paths')) hidePathMenu();
}
function toggleMoreMenu(e) {
  e.stopPropagation();
  var m = document.getElementById('more-menu');
  closeMenus(m);
  m.classList.toggle('open');
}
document.addEventListener('click', function() {
  document.querySelectorAll('.more-menu.open').forEach(function(m) { m.classList.remove('open'); });
});
document.addEventListener('keydown', function(e) {
  if (e.key === 'Escape') document.querySelectorAll('.more-menu.open').forEach(function(m) { m.classList.remove('open'); });
});
// Phone: the search box lives in a row that opens below the top bar.
function toggleMobileSearch() {
  var h = document.getElementById('topbar');
  var open = h.classList.toggle('search-open');
  if (open) document.getElementById('search-q').focus();
}
var _fo = false; try { _fo = !!localStorage.getItem('fb_force_original'); } catch(e) {}
var MOBILE = !_fo && /Mobi|Android|iPhone|iPad|iPod/i.test(navigator.userAgent);
// Some MSE event bindings (e.g. the 'waiting' listener) have no natural
// throttle and can fire in a tight loop while a stream is stalled/buffering
// (observed during a slow speed-restart re-encode) — cap how often this
// actually sends so a stall can't exhaust the page's outstanding-request
// budget and starve the real media fetch itself.
var _plLogLast = 0, _plLogDropped = 0;
function plLog(msg) {
  var now = Date.now();
  if (now - _plLogLast < 100) { _plLogDropped++; return; }
  _plLogLast = now;
  if (_plLogDropped > 0) { msg += ' (+' + _plLogDropped + ' suppressed)'; _plLogDropped = 0; }
  try { navigator.sendBeacon('/api/client-log', '[pl] ' + msg + ' vis=' + document.visibilityState + ' @' + location.pathname); } catch(e) {}
}
document.addEventListener('DOMContentLoaded', function() {
  plLog('env mobile=' + MOBILE + ' forceOriginal=' + _fo + ' mse=' + (typeof plMseOk === 'function' ? plMseOk() : 'n/a') + ' ua=' + navigator.userAgent.slice(0, 90));
  // The nav scrolls horizontally on mobile; keep the active tab in view.
  var act = document.querySelector('nav a.active');
  var nav = act && act.parentElement;
  if (act && nav && nav.scrollWidth > nav.clientWidth) {
    nav.scrollLeft = act.offsetLeft - nav.clientWidth / 2 + act.clientWidth / 2;
  }
});
var DEFAULT_VOL = 1; if (!window.matchMedia('(pointer: coarse)').matches) { try { var _dv = parseFloat(localStorage.getItem('fb_default_volume')); if (!isNaN(_dv)) DEFAULT_VOL = Math.max(0, Math.min(1, _dv)); } catch(e) {} }
// Unlike volume, speed has no OS-level equivalent on touch devices, so it's
// not gated behind the coarse-pointer check.
var PL_SPEED_MIN = 0.7, PL_SPEED_MAX = 1.3, PL_SPEED_STEP = 0.01;
// The CURRENT track's speed. Speed is remembered per track on the server
// (video_positions.speed); a track with none plays at 1x, so this is reset
// whenever a new track starts. (It used to be one global localStorage value.)
var DEFAULT_SPEED = 1;
// Retired keys: the old global speed, and the R2/R3 A/B toggle (R3 is now
// always used server-side).
try { localStorage.removeItem('fb_default_speed'); localStorage.removeItem('fb_stretch_engine'); } catch(e) {}
// Remember (or, at 1x, forget) a track's speed. Called on slider release /
// reset only, never per drag step.
function saveTrackSpeed(path, rate) {
  if (!path) return;
  fetch('/video/speed', {
    method: 'POST',
    headers: {'Content-Type': 'application/json'},
    body: JSON.stringify({path: path, speed: rate})
  });
}
function hlsParams() {
  try {
    var ls = localStorage;
    return '&crf=' + (ls.getItem('fb_transcode_crf') || '23') +
      '&preset=' + (ls.getItem('fb_transcode_preset') || 'fast') +
      '&max_width=' + (ls.getItem('fb_transcode_max_width') || '1280') +
      '&video_kbps=' + (ls.getItem('fb_transcode_video_kbps') || '3000') +
      '&audio_kbps=' + (ls.getItem('fb_transcode_audio_kbps') || '128') +
      '&segment_sec=' + (ls.getItem('fb_transcode_segment_sec') || '6') +
      '&audio_hls=' + (ls.getItem('fb_audio_hls_enabled') === '0' ? '0' : '1') +
      '&audio_hls_threshold=' + (ls.getItem('fb_audio_hls_threshold_kbps') || '320');
  } catch(e) { return ''; }
}
var modal = document.getElementById('preview-modal');
// Sort order is remembered per folder on the server (folder_sort); folders
// never set use the default ("opened"). It used to be one global
// localStorage value carried into every folder via ?sort=.
try { localStorage.removeItem('fb_sort'); } catch(e) {}
function setSort(s) {
  var params = new URLSearchParams(window.location.search);
  var dir = params.get('dir') || '';
  var go = function() {
    // No ?sort= after saving: the server now applies the folder's own order.
    params.delete('sort');
    params.set('dir', dir);
    window.location = '/browse?' + params.toString();
  };
  if (!dir) { go(); return; }
  fetch('/browse/sort', {
    method: 'POST',
    headers: {'Content-Type': 'application/json'},
    body: JSON.stringify({dir: dir, sort: s})
  }).then(go, go);
}
function browseDir(el) {
  window.location = '/browse?dir=' + encodeURIComponent(el.dataset.dir);
}
// onReady(videoEl) is called once the player is ready for seeking:
// for hls.js that's after MANIFEST_PARSED; for others after loadedmetadata.
function attachVideo(videoEl, hlsUrl, directUrl, onReady) {
  if (videoEl.hlsInstance) { videoEl.hlsInstance.destroy(); videoEl.hlsInstance = null; }
  if (typeof Hls !== 'undefined' && Hls.isSupported()) {
    var hls = new Hls();
    hls.on(Hls.Events.ERROR, function(event, data) {
      if (data.fatal) {
        hls.destroy(); videoEl.hlsInstance = null;
        videoEl.src = directUrl; videoEl.load();
        if (onReady) videoEl.addEventListener('loadedmetadata', function() { onReady(videoEl); }, {once: true});
      }
    });
    if (onReady) hls.on(Hls.Events.MANIFEST_PARSED, function() { onReady(videoEl); });
    hls.loadSource(hlsUrl);
    hls.attachMedia(videoEl);
    videoEl.hlsInstance = hls;
  } else if (videoEl.canPlayType('application/vnd.apple.mpegurl')) {
    videoEl.src = hlsUrl; videoEl.load();
    if (onReady) videoEl.addEventListener('loadedmetadata', function() { onReady(videoEl); }, {once: true});
  } else {
    videoEl.src = directUrl; videoEl.load();
    if (onReady) videoEl.addEventListener('loadedmetadata', function() { onReady(videoEl); }, {once: true});
  }
}
// Stall watchdog for the preview modal's video. After a long pause the
// browser can drop its connection to the file (or the server's transcode
// for an HLS stream), and play() then just sits there. If playback hasn't
// actually moved a few seconds after play / a stall, reload the source at
// the same position. _fbSrc ({hls, direct}) is set by openPreview.
var VIDEO_STALL_MS = 4000, VIDEO_STALL_AFTER_LONG_PAUSE_MS = 1500, VIDEO_LONG_PAUSE_MS = 5 * 60000;
function videoReconnect(v, why) {
  var src = v._fbSrc;
  if (!src || !v.dataset.resumePath) return;
  var now = Date.now();
  v._fbReconnects = (v._fbReconnects || []).filter(function(t) { return now - t < 60000; });
  if (v._fbReconnects.length >= 3) { plLog('video reconnect gave up (3 in 60s) why=' + why); return; }
  v._fbReconnects.push(now);
  var pos = v.currentTime, path = v.dataset.resumePath;
  plLog('video reconnect why=' + why + ' t=' + pos.toFixed(1) + ' rs=' + v.readyState + ' net=' + v.networkState + ' hls=' + !!v.hlsInstance);
  if (v._fbOnReconnect) v._fbOnReconnect(true);
  var resume = function() {
    if (v.dataset.resumePath !== path) return;
    v.currentTime = pos;
    var p = v.play(); if (p && p.catch) p.catch(function(e) { plLog('video reconnect play rejected: ' + e.name); });
    v.addEventListener('playing', function() { if (v._fbOnReconnect) v._fbOnReconnect(false); }, {once: true});
  };
  if (v.hlsInstance && src.hls) {
    attachVideo(v, src.hls, src.direct, resume);
  } else {
    v.src = src.direct; v.load();
    v.addEventListener('loadedmetadata', resume, {once: true});
  }
}
function guardVideoStall(v) {
  if (v._fbGuarded) return;
  v._fbGuarded = true;
  var timer = null, pausedAt = 0;
  var arm = function(ms, why) {
    clearTimeout(timer);
    var t0 = v.currentTime;
    timer = setTimeout(function() {
      if (v.paused || !v.dataset.resumePath) return;
      if (Math.abs(v.currentTime - t0) < 0.1) videoReconnect(v, why);
    }, ms);
  };
  v.addEventListener('play', function() {
    var long = pausedAt && Date.now() - pausedAt > VIDEO_LONG_PAUSE_MS;
    if (pausedAt) plLog('video play after ' + Math.round((Date.now() - pausedAt) / 1000) + 's pause rs=' + v.readyState + ' net=' + v.networkState);
    pausedAt = 0;
    arm(long ? VIDEO_STALL_AFTER_LONG_PAUSE_MS : VIDEO_STALL_MS, long ? 'long-pause' : 'play');
  });
  v.addEventListener('pause', function() { pausedAt = Date.now(); clearTimeout(timer); });
  v.addEventListener('waiting', function() { if (!v.paused) arm(VIDEO_STALL_MS, 'waiting'); });
  v.addEventListener('playing', function() { clearTimeout(timer); });
  v.addEventListener('emptied', function() { clearTimeout(timer); pausedAt = 0; });
  ['waiting','stalled','error','playing','pause','play'].forEach(function(ev) {
    v.addEventListener(ev, function() {
      if (!v.dataset.resumePath) return;
      plLog('video ' + ev + ' t=' + (v.currentTime || 0).toFixed(1) + ' rs=' + v.readyState + ' net=' + v.networkState + (v.error ? ' err=' + v.error.code : ''));
    });
  });
  document.addEventListener('visibilitychange', function() {
    if (v.dataset.resumePath) plLog('video visibility t=' + (v.currentTime || 0).toFixed(1) + ' paused=' + v.paused);
  });
}
function seekActiveMedia(secs) {
  var v = document.getElementById('modal-video');
  if (v && v.style.display !== 'none') { v.currentTime = Math.max(0, v.currentTime + secs); return; }
  var a = document.getElementById('modal-audio');
  if (a && a.style.display !== 'none') { a.currentTime = Math.max(0, a.currentTime + secs); }
}
// Shared by the player pages' #pl-speed and the preview modal's #modal-speed.
// Bipolar control: fill the band between the center (1x / normal speed)
// and wherever the thumb sits, rather than volume's fill-from-left, so
// it's visually obvious at a glance which direction and how far. Computed
// generally rather than assumed-50% so it stays correct if the range is
// ever widened to something not centered on 1x.
function renderSpeedSlider(input, label, rate) {
  input.value = rate;
  var pct = (rate - PL_SPEED_MIN) / (PL_SPEED_MAX - PL_SPEED_MIN) * 100;
  var centerPct = (1 - PL_SPEED_MIN) / (PL_SPEED_MAX - PL_SPEED_MIN) * 100;
  var lo = Math.min(centerPct, pct), hi = Math.max(centerPct, pct);
  input.style.background = 'linear-gradient(to right,var(--line) 0%,var(--line) ' + lo + '%,var(--accent) ' + lo + '%,var(--accent) ' + hi + '%,var(--line) ' + hi + '%,var(--line) 100%)';
  var pctDelta = Math.round((rate - 1) * 100);
  var pctText = pctDelta === 0 ? 'normal' : (pctDelta > 0 ? '+' : '') + pctDelta + '%';
  input.title = 'Speed: ' + pctText;
  if (label) label.textContent = rate.toFixed(2) + '×';
}
// Preview-modal audio speed (desktop only — mobile audio hands off to
// /folder/play, which has its own slider). Per-track like the player pages;
// the saved speed arrives with the resume-position fetch. Plain element
// playbackRate: no MSE/server-stretch path here.
var _modalSpeedTimer = null, _modalPendingRate = null;
function _modalSpeedRender() {
  var input = document.getElementById('modal-speed');
  if (!input) return;
  var rate = _modalPendingRate !== null ? _modalPendingRate :
    Math.round(Math.round(DEFAULT_SPEED / PL_SPEED_STEP) * PL_SPEED_STEP * 100) / 100;
  renderSpeedSlider(input, document.getElementById('modal-speed-label'), rate);
}
// commit: also remember it for the track (slider release / label reset).
function modalSetSpeed(rate, commit) {
  if (_modalSpeedTimer) { clearTimeout(_modalSpeedTimer); _modalSpeedTimer = null; }
  _modalPendingRate = null;
  DEFAULT_SPEED = rate;
  var a = document.getElementById('modal-audio');
  if (a) { a.defaultPlaybackRate = rate; a.playbackRate = rate; }
  _modalSpeedRender();
  if (commit && a) saveTrackSpeed(a.dataset.resumePath, rate);
}
document.addEventListener('DOMContentLoaded', function() {
  var input = document.getElementById('modal-speed');
  if (!input) return;
  // Throttled like the player pages: every playbackRate assignment re-seeds
  // the pitch-preserving stretcher, so per-step drag updates crackle.
  input.addEventListener('input', function() {
    var v = parseFloat(input.value);
    if (Math.abs(v - 1) < 0.015) { v = 1; input.value = 1; }
    _modalPendingRate = v;
    if (!_modalSpeedTimer) _modalSpeedTimer = setTimeout(function() { _modalSpeedTimer = null; if (_modalPendingRate !== null) modalSetSpeed(_modalPendingRate); }, 200);
    _modalSpeedRender();
  });
  input.addEventListener('change', function() { modalSetSpeed(parseFloat(input.value), true); });
});
function fmtTime(s) {
  s = Math.floor(s); var m = Math.floor(s / 60); s = s % 60;
  return m + ':' + (s < 10 ? '0' : '') + s;
}
// Register an OS-level media session. On Android this keeps Chrome from freezing
// the page during the silent gap between tracks (which otherwise stops playback
// a few seconds into the next track when the screen is off), and provides
// lock-screen / notification controls.
function setMediaSession(title, handlers) {
  if (!('mediaSession' in navigator)) return;
  try {
    navigator.mediaSession.metadata = new MediaMetadata({ title: title || '', album: 'filebrowser' });
    var ms = navigator.mediaSession;
    // Lock-screen / notification presses are counted for /usage.
    function tracked(action, h) {
      return h ? function(d) { if (window.fbTrack) fbTrack('lockscreen:' + action); return h(d); } : null;
    }
    ms.setActionHandler('play',          tracked('play',          handlers.play));
    ms.setActionHandler('pause',         tracked('pause',         handlers.pause));
    ms.setActionHandler('previoustrack', tracked('previoustrack', handlers.prev));
    ms.setActionHandler('nexttrack',     tracked('nexttrack',     handlers.next));
    ms.setActionHandler('seekbackward',  tracked('seekbackward',  handlers.seekbackward));
    ms.setActionHandler('seekforward',   tracked('seekforward',   handlers.seekforward));
  } catch (e) {}
}
// Bind the 'play' event to set playbackState='playing'. We deliberately do NOT
// bind 'pause' here — programmatic pauses during track teardown would immediately
// override the 'playing' state we set in plAdvance/attachMediaResume, causing
// Chrome to freeze the backgrounded page between tracks. 'paused' is set only
// from the explicit user-pause action handler in setMediaSession.
function bindMediaSessionState(media) {
  if (!('mediaSession' in navigator) || media._msBound) return;
  media._msBound = true;
  media.addEventListener('play', function(){ navigator.mediaSession.playbackState = 'playing'; });
}
function clearMediaSession() {
  if (!('mediaSession' in navigator)) return;
  try { navigator.mediaSession.metadata = null; navigator.mediaSession.playbackState = 'none'; } catch (e) {}
}
var _posTracker = {}; // path → last saved position
function _playDelta(path, pos) {
  var last = _posTracker[path];
  _posTracker[path] = pos;
  if (last == null) return 0;
  var d = Math.round(pos - last);
  return (d > 0 && d <= 30) ? d : 0;
}
// duration (seconds, optional) lets the server drop the resume point of a
// short audio track; omitted/unknown keeps the position as before.
function saveVideoPos(path, time, completed, duration) {
  var delta = _playDelta(path, time);
  if (completed) delete _posTracker[path];
  fetch('/video/position', {
    method: 'POST',
    headers: {'Content-Type': 'application/json'},
    body: JSON.stringify({path: path, position: time, completed: !!completed, delta_sec: delta,
                          duration: (duration && isFinite(duration)) ? duration : 0})
  });
}
// onInfo(d), optional: gets the raw /video/position response (e.g. speed).
function attachMediaResume(mediaEl, path, badge, countWord, onEnded, onInfo) {
  mediaEl.dataset.resumePath = path;
  mediaEl._lastSave = 0;
  fetch('/video/position?path=' + encodeURIComponent(path))
    .then(function(r) { return r.json(); })
    .then(function(d) {
      if (mediaEl.dataset.resumePath !== path) return;
      if (onInfo) onInfo(d);
      var countBadge = function() {
        badge.textContent = d.watch_count > 0
          ? countWord.charAt(0).toUpperCase() + countWord.slice(1) + ' ' + d.watch_count + '×' : '';
      };
      if (d.position > 1) {
        // Decided once the duration is known: a short audio track (below
        // resume_min_sec) starts from the top even if an old resume point
        // was saved for it.
        var doSeek = function() {
          if (mediaEl.dataset.resumePath !== path) return;
          var dur = mediaEl.duration;
          if (d.resume_min_sec > 0 && isFinite(dur) && dur > 0 && dur < d.resume_min_sec) { countBadge(); return; }
          mediaEl.currentTime = d.position;
          badge.textContent = 'Resumed from ' + fmtTime(d.position);
          if (d.watch_count > 0) badge.textContent += ' · ' + countWord + ' ' + d.watch_count + '×';
        };
        if (mediaEl.readyState >= 1) doSeek();
        else mediaEl.addEventListener('loadedmetadata', doSeek, {once: true});
      } else {
        countBadge();
      }
    });
  mediaEl.addEventListener('timeupdate', function onTU() {
    if (mediaEl.dataset.resumePath !== path) { mediaEl.removeEventListener('timeupdate', onTU); return; }
    var now = Date.now();
    if (now - (mediaEl._lastSave || 0) > 5000 && mediaEl.currentTime > 1) {
      mediaEl._lastSave = now;
      saveVideoPos(path, mediaEl.currentTime, false, mediaEl.duration);
    }
  });
  mediaEl.addEventListener('ended', function() {
    if ('mediaSession' in navigator) navigator.mediaSession.playbackState = 'playing';
    saveVideoPos(path, 0, true, mediaEl.duration);
    mediaEl.currentTime = 0;
    badge.textContent = '';
    if (onEnded) onEnded();
  }, {once: true});
}
function dirNextMedia(path) {
  if (!window.dirMediaFiles) return null;
  for (var i = 0; i < window.dirMediaFiles.length - 1; i++) {
    if (window.dirMediaFiles[i].path === path) return window.dirMediaFiles[i + 1];
  }
  return null;
}
function dirNextMediaLooping(path) {
  return dirNextMedia(path) || (_folderLoop && window.dirMediaFiles && window.dirMediaFiles.length > 0 ? window.dirMediaFiles[0] : null);
}
// Both wrap around: past the last photo goes to the first and vice versa,
// so the nav buttons are always usable instead of disappearing at the ends.
function photoNext(path) {
  var arr = window.dirPhotoFiles;
  if (!arr || arr.length === 0) return null;
  for (var i = 0; i < arr.length; i++) {
    if (arr[i].path === path) return arr[(i + 1) % arr.length];
  }
  return null;
}
function photoPrev(path) {
  var arr = window.dirPhotoFiles;
  if (!arr || arr.length === 0) return null;
  for (var i = 0; i < arr.length; i++) {
    if (arr[i].path === path) return arr[(i - 1 + arr.length) % arr.length];
  }
  return null;
}
function modalNavPhoto(dir) {
  var img = document.getElementById('modal-img');
  var nxt = dir > 0 ? photoNext(img.dataset.navPath) : photoPrev(img.dataset.navPath);
  if (nxt) openPreview({dataset: nxt}, false);
}
var slideshowTimer = null;
function stopSlideshow() {
  if (!slideshowTimer) return;
  clearInterval(slideshowTimer);
  slideshowTimer = null;
  var btn = document.getElementById('modal-slideshow-btn');
  if (btn) { btn.innerHTML = ic('slideshow') + ' Slideshow'; btn.classList.remove('btn-edit'); }
}
function toggleSlideshow() {
  if (slideshowTimer) { stopSlideshow(); return; }
  slideshowTimer = setInterval(function() { modalNavPhoto(1); }, 4000);
  var btn = document.getElementById('modal-slideshow-btn');
  btn.innerHTML = ic('pause') + ' Slideshow';
  btn.classList.add('btn-edit');
}
function toggleExifPanel() {
  var panel = document.getElementById('modal-exif-panel');
  var img = document.getElementById('modal-img');
  var path = img.dataset.navPath;
  if (panel.style.display !== 'none') { panel.style.display = 'none'; return; }
  if (panel.dataset.loadedFor === path) { panel.style.display = 'block'; return; }
  panel.innerHTML = 'Loading&hellip;';
  panel.style.display = 'block';
  fetch('/api/photo/exif?path=' + encodeURIComponent(path)).then(function(r) {
    if (!r.ok) throw new Error('exif fetch failed');
    return r.json();
  }).then(function(d) {
    if (img.dataset.navPath !== path) return; // user navigated away while this was in flight
    var rows = [];
    if (d.Width && d.Height) rows.push(d.Width + ' &times; ' + d.Height);
    if (d.Make || d.Model) rows.push([d.Make, d.Model].filter(Boolean).join(' '));
    if (d.DateTaken) rows.push(d.DateTaken);
    if (d.HasGPS) {
      var lat = d.GPSLat.toFixed(5), lon = d.GPSLon.toFixed(5);
      rows.push('<a href="https://www.openstreetmap.org/?mlat=' + lat + '&mlon=' + lon + '&zoom=14" target="_blank" rel="noopener" style="color:var(--accent)">' + lat + ', ' + lon + '</a>');
    }
    if (d.SizeBytes) {
      var sz = d.SizeBytes >= 1e6 ? (d.SizeBytes / 1e6).toFixed(1) + ' MB' : (d.SizeBytes / 1e3).toFixed(0) + ' KB';
      rows.push(sz + ' &middot; ' + d.ModTime);
    }
    panel.innerHTML = rows.length ? rows.join('<br>') : 'No metadata found.';
    panel.dataset.loadedFor = path;
  }).catch(function() {
    if (img.dataset.navPath === path) panel.innerHTML = 'Could not load info.';
  });
}
// ---- Image zoom/pan ----
var iz = {scale:1, fitScale:1, tx:0, ty:0, dragging:false, lx:0, ly:0, lastT:null, tapT:0, tapX:0, tapY:0,
          swiping:false, swX:0, swY:0, swLX:0, swLY:0, swT:0};
function izApply() {
  document.getElementById('modal-img').style.transform = 'translate('+iz.tx+'px,'+iz.ty+'px) scale('+iz.scale+')';
}
function izFit() {
  var wrap = document.getElementById('modal-zoom-wrap');
  var img  = document.getElementById('modal-img');
  iz.scale = iz.fitScale;
  iz.tx = (wrap.clientWidth  - img.naturalWidth  * iz.scale) / 2;
  iz.ty = (wrap.clientHeight - img.naturalHeight * iz.scale) / 2;
  izApply();
}
function izZoomAt(cx, cy, factor) {
  var ns = Math.min(Math.max(iz.scale * factor, iz.fitScale * 0.9), 8);
  iz.tx = cx - (cx - iz.tx) * ns / iz.scale;
  iz.ty = cy - (cy - iz.ty) * ns / iz.scale;
  iz.scale = ns;
  izApply();
}
// Double-click / double-tap: toggle between fit and 100% (actual pixels),
// bringing the clicked point to the middle of the viewport (clamped so the
// image edge never pulls inside it).
function izTapZoom(cx, cy) {
  var wrap = document.getElementById('modal-zoom-wrap');
  var img  = document.getElementById('modal-img');
  if (Math.abs(iz.scale - iz.fitScale) >= 0.01) { izFit(); return; }
  // If fit already shows actual pixels (small image), zoom to 2x instead.
  var ns = iz.fitScale >= 0.99 ? 2 : 1;
  var px = (cx - iz.tx) / iz.scale, py = (cy - iz.ty) / iz.scale;
  var W = wrap.clientWidth, H = wrap.clientHeight;
  var sw = img.naturalWidth * ns, sh = img.naturalHeight * ns;
  iz.scale = ns;
  iz.tx = sw > W ? Math.min(0, Math.max(W - sw, W / 2 - px * ns)) : (W - sw) / 2;
  iz.ty = sh > H ? Math.min(0, Math.max(H - sh, H / 2 - py * ns)) : (H - sh) / 2;
  izApply();
}
function izInit(wrap, img) {
  iz.scale = 1; iz.tx = 0; iz.ty = 0; iz.dragging = false; iz.lastT = null;
  var doFit = function() {
    // defer one frame so the wrap has been painted and clientWidth/Height are real
    requestAnimationFrame(function() {
      iz.fitScale = Math.min(wrap.clientWidth / img.naturalWidth, wrap.clientHeight / img.naturalHeight);
      iz.fitScale = Math.min(iz.fitScale, 1);
      izFit();
    });
  };
  if (img.complete && img.naturalWidth) doFit();
  else img.addEventListener('load', doFit, {once:true});
  if (!wrap._izBound) {
    wrap._izBound = true;
    wrap.addEventListener('wheel', function(e) {
      e.preventDefault();
      var r = wrap.getBoundingClientRect();
      izZoomAt(e.clientX - r.left, e.clientY - r.top, e.deltaY < 0 ? 1.12 : 1/1.12);
    }, {passive:false});
    wrap.addEventListener('mousedown', function(e) {
      iz.dragging = true; iz.lx = e.clientX; iz.ly = e.clientY;
      wrap.classList.add('iz-grabbing');
    });
    // Chromium can still start a native image drag from a mousedown over the
    // (pointer-events:none) img, hijacking the gesture: dragstart fires,
    // then the browser sends dragend instead of mouseup, so our own drag
    // state never resets. Block it outright — panning is handled entirely
    // by our own mousemove/mouseup above.
    wrap.addEventListener('dragstart', function(e) { e.preventDefault(); });
    wrap.addEventListener('dblclick', function(e) {
      var r = wrap.getBoundingClientRect();
      izTapZoom(e.clientX - r.left, e.clientY - r.top);
    });
    wrap.addEventListener('touchstart', function(e) {
      e.preventDefault();
      // dblclick never fires on touch (preventDefault above), so detect
      // double-tap by hand: two single-finger starts close in time and space.
      if (e.touches.length === 1) {
        var t = e.touches[0], now = Date.now();
        if (iz.tapT && now - iz.tapT < 350 && Math.hypot(t.clientX - iz.tapX, t.clientY - iz.tapY) < 40) {
          iz.tapT = 0;
          var r = wrap.getBoundingClientRect();
          izTapZoom(t.clientX - r.left, t.clientY - r.top);
        } else { iz.tapT = now; iz.tapX = t.clientX; iz.tapY = t.clientY; }
        // At fit scale a single finger swipes between photos (checked after
        // the tap logic above, so a double-tap that just zoomed in won't arm).
        iz.swiping = Math.abs(iz.scale - iz.fitScale) < 0.01;
        iz.swX = iz.swLX = t.clientX; iz.swY = iz.swLY = t.clientY; iz.swT = now;
      } else { iz.tapT = 0; iz.swiping = false; }
      iz.lastT = Array.from(e.touches).map(function(t){return {clientX:t.clientX,clientY:t.clientY};});
    }, {passive:false});
    wrap.addEventListener('touchend', function(e) {
      iz.lastT = Array.from(e.touches).map(function(t){return {clientX:t.clientX,clientY:t.clientY};});
      if (!iz.swiping || e.touches.length) return;
      var dx = iz.swLX - iz.swX, dy = iz.swLY - iz.swY, dt = Date.now() - iz.swT;
      iz.swiping = false;
      // Fast, mostly-horizontal flick → prev/next; anything else springs back.
      if (Math.abs(dx) > 70 && Math.abs(dx) > 2 * Math.abs(dy) && dt < 600) {
        iz.tapT = 0;
        if (window.fbTrack) fbTrack(dx < 0 ? 'swipe:photo-next' : 'swipe:photo-prev');
        modalNavPhoto(dx < 0 ? 1 : -1);
      } else if (dx || dy) izFit();
    });
    wrap.addEventListener('touchmove', function(e) {
      e.preventDefault();
      var r = wrap.getBoundingClientRect(), lt = iz.lastT;
      if (e.touches.length === 2 && lt && lt.length === 2) {
        var d1 = Math.hypot(e.touches[0].clientX - e.touches[1].clientX, e.touches[0].clientY - e.touches[1].clientY);
        var d2 = Math.hypot(lt[0].clientX - lt[1].clientX, lt[0].clientY - lt[1].clientY);
        var mx = (e.touches[0].clientX + e.touches[1].clientX) / 2 - r.left;
        var my = (e.touches[0].clientY + e.touches[1].clientY) / 2 - r.top;
        if (d2 > 0) izZoomAt(mx, my, d1 / d2);
        iz.tx += mx - ((lt[0].clientX + lt[1].clientX) / 2 - r.left);
        iz.ty += my - ((lt[0].clientY + lt[1].clientY) / 2 - r.top);
        izApply();
      } else if (e.touches.length === 1 && lt && lt.length === 1) {
        if (iz.swiping) {
          // Carousel-style feedback: follow the finger horizontally only.
          iz.tx += e.touches[0].clientX - lt[0].clientX;
          iz.swLX = e.touches[0].clientX; iz.swLY = e.touches[0].clientY;
        } else {
          iz.tx += e.touches[0].clientX - lt[0].clientX;
          iz.ty += e.touches[0].clientY - lt[0].clientY;
        }
        izApply();
      }
      iz.lastT = Array.from(e.touches).map(function(t){return {clientX:t.clientX,clientY:t.clientY};});
    }, {passive:false});
  }
}
document.addEventListener('mousemove', function(e) {
  if (!iz.dragging) return;
  iz.tx += e.clientX - iz.lx; iz.ty += e.clientY - iz.ly;
  iz.lx = e.clientX; iz.ly = e.clientY;
  izApply();
});
document.addEventListener('mouseup', function() {
  if (!iz.dragging) return;
  iz.dragging = false;
  var w = document.getElementById('modal-zoom-wrap');
  if (w) w.classList.remove('iz-grabbing');
});
// Rotation / viewport resize: recompute the fit; re-fit only if not zoomed in.
window.addEventListener('resize', function() {
  var wrap = document.getElementById('modal-zoom-wrap');
  var img  = document.getElementById('modal-img');
  if (!wrap || wrap.style.display === 'none' || !img.naturalWidth) return;
  var atFit = Math.abs(iz.scale - iz.fitScale) < 0.01;
  iz.fitScale = Math.min(wrap.clientWidth / img.naturalWidth, wrap.clientHeight / img.naturalHeight, 1);
  if (atFit) izFit();
});
// ---- End image zoom ----

// recordOpen pings the server the moment a file is opened, driving the
// browse listing's "last opened" sort. Fire-and-forget: nothing here needs
// the response, and a dropped ping just means the file falls back to being
// ranked by modified-date next to other never-opened files.
function recordOpen(path) {
  try {
    fetch('/open', {method: 'POST', headers: {'Content-Type': 'application/json'}, body: JSON.stringify({path: path})});
  } catch(e) {}
}
function openPreview(el, autoplay) {
  var path = el.dataset.path;
  recordOpen(path);
  var name = el.dataset.name;
  var type = el.dataset.type;
  var fileUrl = '/file?path=' + encodeURIComponent(path);
  document.getElementById('modal-title').textContent = (type === 'video' || type === 'audio') ? trackName(name) : name;
  document.getElementById('modal-title').title = name;
  var wrap  = document.getElementById('modal-zoom-wrap');
  var img   = document.getElementById('modal-img');
  var video = document.getElementById('modal-video');
  var audio = document.getElementById('modal-audio');
  var pdf   = document.getElementById('modal-pdf');
  var txt   = document.getElementById('modal-text');
  var ctrl  = document.getElementById('modal-media-controls');
  var hint  = document.getElementById('modal-iz-hint');
  var badge = document.getElementById('modal-resume-badge');
  var seekBack = document.getElementById('modal-seek-back');
  var seekFwd  = document.getElementById('modal-seek-fwd');
  wrap.style.display = video.style.display = audio.style.display = pdf.style.display = txt.style.display = 'none';
  vrHide();
  ctrl.style.display = hint.style.display = 'none';
  document.getElementById('modal-speed-wrap').style.display = 'none';
  document.getElementById('modal-pdf-controls').style.display = 'none';
  // Not stopped here: openPreview re-enters itself for photo->photo nav
  // (modalNavPhoto, including the slideshow timer's own ticks), so clearing
  // the timer on every call would kill it after a single advance. It's only
  // stopped in closePreview and when a non-photo type takes over the modal.
  document.getElementById('modal-photo-controls').style.display = 'none';
  badge.textContent = '';
  img.src = ''; pdf.src = '';
  document.getElementById('modal-body').style.overflow = '';
  document.getElementById('modal-nav-prev').style.display = document.getElementById('modal-nav-next').style.display = 'none';
  if (video.dataset.resumePath){ if (video.hlsInstance) { video.hlsInstance.destroy(); video.hlsInstance = null; } video.src = ''; video.dataset.resumePath = ''; }
  if (audio.dataset.resumePath) { if (audio.hlsInstance) { audio.hlsInstance.destroy(); audio.hlsInstance = null; } audio.pause(); audio.src = ''; audio.dataset.resumePath = ''; }
  if (type !== 'photo') stopSlideshow();
  if (type === 'photo') {
    // Give the wrap an explicit viewport size: the image is position:absolute
    // so it contributes no intrinsic size, and a flex container would collapse.
    document.getElementById('modal-body').style.overflow = 'hidden';
    img.src = fileUrl;
    img.dataset.navPath = path;
    // Each photo needs its own fetch; hide any panel left open from the last one.
    var exifPanel = document.getElementById('modal-exif-panel');
    exifPanel.style.display = 'none';
    exifPanel.dataset.loadedFor = '';
    document.getElementById('modal-nav-prev').style.display = '';
    document.getElementById('modal-nav-next').style.display = '';
    modal.querySelector('.modal-box').classList.add('modal-photo');
    // The .modal-photo box has a definite height, so the flex body has one too
    // and the wrap can simply fill it — no viewport arithmetic.
    wrap.style.width = '100%';
    wrap.style.height = '100%';
    wrap.style.display = 'block';
    hint.style.display = 'block';
    izInit(wrap, img);
    document.getElementById('modal-photo-controls').style.display = 'flex';
  } else if (type === 'video') {
    modal.querySelector('.modal-box').classList.add('modal-wide');
    seekBack.style.display = ''; seekFwd.style.display = '';
    var _nv = dirNextMediaLooping(path);
    var _vext = path.slice(path.lastIndexOf('.')).toLowerCase();
    var _forceHLS = {'.wmv':1,'.avi':1,'.mkv':1,'.flv':1,'.mov':1}[_vext];
    guardVideoStall(video);
    video._fbReconnects = [];
    if (MOBILE || _forceHLS) {
      video._fbSrc = {hls: '/hls/playlist?path=' + encodeURIComponent(path) + hlsParams(), direct: fileUrl};
      attachVideo(video, video._fbSrc.hls, fileUrl,
        autoplay ? function(v) { v.play(); } : null);
    } else {
      video._fbSrc = {hls: null, direct: fileUrl};
      video.preload = 'auto';
      video.src = fileUrl;
      video.load();
      if (autoplay) video.addEventListener('canplay', function() { video.play(); }, {once: true});
    }
    video.volume = DEFAULT_VOL;
    video.style.display = 'block';
    ctrl.style.display = 'flex';
    vrShowFor(path);
    setMediaSession(name, {
      play:  function(){ var p = video.play(); if (p && p.catch) p.catch(function(){}); },
      pause: function(){ video.pause(); if ('mediaSession' in navigator) navigator.mediaSession.playbackState = 'paused'; },
      next:  _nv ? function(){ openPreview({dataset: _nv}, true); } : null,
      seekbackward: function(){ seekActiveMedia(-15); },
      seekforward:  function(){ seekActiveMedia(15); }
    });
    bindMediaSessionState(video);
    attachMediaResume(video, path, badge, 'watched', _nv ? function() { openPreview({dataset: _nv}, true); } : null);
  } else if (type === 'audio') {
    // Mobile: hand off to the folder-play page (gapless MSE engine). The
    // modal's per-track src swap lets Android freeze the tab at track ends.
    if (MOBILE) { location.href = '/folder/play?file=' + encodeURIComponent(path); return; }
    seekBack.style.display = 'none'; seekFwd.style.display = 'none';
    audio.volume = DEFAULT_VOL;
    audio.style.display = 'block';
    ctrl.style.display = 'flex';
    var _na = dirNextMediaLooping(path);
    if (!audio._dbgBound) {
      audio._dbgBound = true;
      ['waiting','stalled','error','playing','pause'].forEach(function(ev) {
        audio.addEventListener(ev, function() {
          plLog('preview el ' + ev + ' t=' + (audio.currentTime || 0).toFixed(1) + ' rs=' + audio.readyState + ' net=' + audio.networkState);
        });
      });
      document.addEventListener('visibilitychange', function() {
        if (audio.dataset.resumePath) plLog('preview visibility t=' + (audio.currentTime || 0).toFixed(1) + ' paused=' + audio.paused);
      });
    }
    plLog('preview audio start next=' + !!_na);
    audio.src = fileUrl;
    audio.load();
    // 1x until the track's remembered speed (if any) arrives via attachMediaResume.
    modalSetSpeed(1, false);
    document.getElementById('modal-speed-wrap').style.display = '';
    if (autoplay) { var p = audio.play(); if (p && p.catch) p.catch(function(e){ plLog('preview play rejected: ' + e.name); }); }
    setMediaSession(name, {
      play:  function(){ var p = audio.play(); if (p && p.catch) p.catch(function(){}); },
      pause: function(){ audio.pause(); if ('mediaSession' in navigator) navigator.mediaSession.playbackState = 'paused'; },
      next:  _na ? function(){ openPreview({dataset: _na}, true); } : null,
      seekbackward: function(){ seekActiveMedia(-15); },
      seekforward:  function(){ seekActiveMedia(15); }
    });
    bindMediaSessionState(audio);
    attachMediaResume(audio, path, badge, 'played', function() {
      plLog('preview ended, advancing=' + !!_na);
      if (_na) openPreview({dataset: _na}, true);
    }, function(d) { if (d.speed) modalSetSpeed(d.speed, false); });
  } else if (type === 'pdf') {
    pdf.src = fileUrl;
    pdf.dataset.mdPath = path;
    pdf.style.display = 'block';
    document.getElementById('modal-pdf-controls').style.display = 'flex';
  } else if (type === 'text') {
    fetch(fileUrl).then(function(r){return r.text();}).then(function(t){
      txt.textContent = t;
      txt.style.display = 'block';
    });
  }
  modal.classList.add('open');
}
function closePreview() {
  stopSlideshow();
  modal.classList.remove('open');
  modal.querySelector('.modal-box').classList.remove('modal-wide');
  modal.querySelector('.modal-box').classList.remove('modal-photo');
  if (_folderLoop) {
    _folderLoop = false;
    var _pbtn = document.getElementById('btn-play-all');
    if (_pbtn) { _pbtn.innerHTML = ic('play') + '<span class="tb-label">Loop</span>'; _pbtn.classList.remove('btn-edit'); _pbtn.classList.add('btn-primary'); }
  }
  var video = document.getElementById('modal-video');
  var audio = document.getElementById('modal-audio');
  if (video.dataset.resumePath && video.currentTime > 1) saveVideoPos(video.dataset.resumePath, video.currentTime, false);
  video.dataset.resumePath = ''; audio.dataset.resumePath = '';
  document.getElementById('modal-resume-badge').textContent = '';
  if (video.hlsInstance) { video.hlsInstance.destroy(); video.hlsInstance = null; }
  video.src = '';
  if (audio.hlsInstance) { audio.hlsInstance.destroy(); audio.hlsInstance = null; }
  audio.pause(); audio.src = ''; audio.style.display = 'none';
  clearMediaSession();
  document.getElementById('modal-media-controls').style.display = 'none';
  // Reset image zoom
  document.getElementById('modal-zoom-wrap').style.display = 'none';
  document.getElementById('modal-img').src = '';
  document.getElementById('modal-iz-hint').style.display = 'none';
  document.getElementById('modal-body').style.overflow = '';
  iz.scale = 1; iz.tx = 0; iz.ty = 0; iz.dragging = false;
}
document.addEventListener('keydown', function(e){
  // Usage counts only keys that act on an open preview.
  var name = {Escape: 'key:Escape close-preview', ArrowLeft: 'key:ArrowLeft photo', ArrowRight: 'key:ArrowRight photo'}[e.key];
  if (name && modal.classList.contains('open') && window.fbTrack) fbTrack(name);
  if(e.key==='Escape') closePreview(); if(e.key==='ArrowLeft') modalNavPhoto(-1); if(e.key==='ArrowRight') modalNavPhoto(1);
});
document.addEventListener('submit', function(e) {
  var action = e.target.getAttribute('action') || '';
  if (action.indexOf('/delete') !== -1) {
    if (!confirm('Remove this? This cannot be undone.')) e.preventDefault();
  }
});
// ---- Search ----
var _searchTimer, _searchType = 'all', _searchOffset = 0, _searchMore = false, _searchLoading = false;
function _anchorSearchPanel() {
  var panel = document.getElementById('search-panel');
  if (!panel || getComputedStyle(panel).position !== 'fixed') return;
  var hdr = document.querySelector('header');
  if (!hdr) return;
  var bottom = hdr.getBoundingClientRect().bottom;
  panel.style.top = bottom + 'px';
  panel.style.maxHeight = (window.innerHeight - bottom - 12) + 'px';
}
function onSearchInput() {
  clearTimeout(_searchTimer);
  _searchTimer = setTimeout(function(){ runSearch(0); }, 300);
  var q = document.getElementById('search-q').value.trim();
  var panel = document.getElementById('search-panel');
  if (panel) { panel.style.display = q.length >= 2 ? '' : 'none'; if (q.length >= 2) _anchorSearchPanel(); }
}
function onSearchFocus() {
  var q = document.getElementById('search-q').value.trim();
  if (q.length >= 2 && !document.getElementById('search-results-list').innerHTML) runSearch(0);
  _anchorSearchPanel();
}
function setSearchType(btn, type) {
  _searchType = type;
  document.querySelectorAll('.sf-chip').forEach(function(c){ c.classList.remove('active'); });
  btn.classList.add('active');
  runSearch(0);
}
function runSearch(offset) {
  var q = document.getElementById('search-q').value.trim();
  var panel = document.getElementById('search-panel');
  if (!panel) return;
  if (q.length < 2) { panel.style.display = 'none'; return; }
  panel.style.display = ''; _anchorSearchPanel();
  if (_searchLoading) return;
  _searchLoading = true;
  var status = document.getElementById('search-status');
  var list = document.getElementById('search-results-list');
  if (offset === 0) { list.innerHTML = ''; status.textContent = 'Searching…'; status.style.display = 'block'; }
  fetch('/search?q=' + encodeURIComponent(q) + '&type=' + _searchType + '&offset=' + offset)
    .then(function(r){ return r.json(); })
    .then(function(results){
      _searchLoading = false;
      status.style.display = 'none';
      if (offset === 0 && (!results || !results.length)) {
        status.textContent = 'No results.'; status.style.display = 'block'; return;
      }
      _searchOffset = offset + (results ? results.length : 0);
      _searchMore = results && results.length === 20;
      if (!results || !results.length) return;
      var html = results.map(function(item){
        var parts = item.dir_path.split('/').filter(Boolean);
        var folderName = parts.length ? parts[parts.length - 1] : item.dir_path;
        var thumb = (item.sample_type === 'video' || item.sample_type === 'photo')
          ? '<img src="/thumbnail?path=' + encodeURIComponent(item.sample_path) + '" loading="lazy" onerror="this.style.display=\'none\'">'
          : '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="28" height="28" fill="none" stroke="currentColor" style="color:var(--kind-folder)" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/></svg>';
        var matchLabel = item.match_count + (item.match_count === 1 ? ' match' : ' matches');
        var inline = item.match_count <= 3 && item.files && item.files.length;
        // Files within a folder are already returned grouped by type (video,
        // audio, photo, pdf, archive) then filename — see fileTypeRankExpr —
        // so a mixed folder's nested list keeps same-type files together
        // instead of interleaving them alphabetically.
        var chevron = !inline
          ? '<button class="sr-expand" data-dir="' + escAttr(item.dir_path) + '" data-count="' + item.match_count + '" onclick="toggleSearchFiles(event,this)" title="Show matching files">' + ic('chevron-right') + '</button>'
          : '';
        var filesHtml = inline ? item.files.map(renderSearchFile).join('') : '';
        return '<div class="search-result-group">' +
          '<div class="search-result" data-dir="' + escAttr(item.dir_path) + '" onclick="openSearchResult(this)">' +
            '<div class="search-result-thumb">' + thumb + '</div>' +
            '<div style="min-width:0;flex:1">' +
              '<div class="search-result-name">' + escHtml(folderName) + '</div>' +
              '<div class="search-result-dir">' + escHtml(matchLabel) + ' · ' + escHtml('/' + parts.slice(0, -1).join('/')) + '</div>' +
            '</div>' + chevron +
          '</div>' +
          '<div class="sr-files">' + filesHtml + '</div>' +
        '</div>';
      }).join('');
      list.insertAdjacentHTML('beforeend', html);
    }).catch(function(){ _searchLoading = false; status.textContent = 'Search failed.'; status.style.display = 'block'; });
}
document.addEventListener('scroll', function() {
  var panel = document.getElementById('search-panel');
  if (!panel || panel.style.display === 'none') return;
  if (!_searchMore || _searchLoading) return;
  if (panel.scrollTop + panel.clientHeight >= panel.scrollHeight - 60) {
    runSearch(_searchOffset);
  }
}, true);
function openSearchResult(el) {
  // intentionally doesn't preserve sort — search jumps to a fresh folder
  var panel = document.getElementById('search-panel');
  if (panel) panel.style.display = 'none';
  document.getElementById('search-q').value = '';
  window.location = '/browse?dir=' + encodeURIComponent(el.dataset.dir);
}
var SR_KIND_ICON = {video:'film', audio:'music', photo:'image', text:'file-text'};
function renderSearchFile(f) {
  return '<div class="sr-file" data-path="' + escAttr(f.path) + '" data-type="' + escAttr(f.type) + '" onclick="openSearchFile(event,this)">' +
    '<span class="sr-kind ' + escAttr(f.type) + '">' + ic(SR_KIND_ICON[f.type] || 'file-text') + '</span>' +
    '<span class="sr-file-name" title="' + escAttr(f.name) + '">' + escHtml(f.type === 'video' || f.type === 'audio' ? trackName(f.name) : f.name) + '</span></div>';
}
function openSearchFile(e, el) {
  e.stopPropagation();
  var panel = document.getElementById('search-panel');
  if (panel) panel.style.display = 'none';
  document.getElementById('search-q').value = '';
  var p = el.dataset.path;
  if (el.dataset.type === 'audio') {
    window.location = '/folder/play?file=' + encodeURIComponent(p);
  } else if (el.dataset.type === 'archive') {
    // Archives (zip/rar) are browsed as virtual directories (their own path,
    // not the parent) — same as clicking one in the normal Browse view.
    window.location = '/browse?dir=' + encodeURIComponent(p);
  } else if (el.dataset.type === 'video' || el.dataset.type === 'photo') {
    // Land in the containing folder AND open the file's own preview
    // (playing, for video) rather than leaving the user to find it again.
    window.location = '/browse?dir=' + encodeURIComponent(p.slice(0, p.lastIndexOf('/'))) + '&open=' + encodeURIComponent(p);
  } else {
    window.location = '/browse?dir=' + encodeURIComponent(p.slice(0, p.lastIndexOf('/')));
  }
}
function toggleSearchFiles(e, btn) {
  e.stopPropagation();
  var group = btn.closest('.search-result-group');
  var wrap = group ? group.querySelector('.sr-files') : null;
  if (!wrap) return;
  if (wrap.innerHTML && wrap.style.display !== 'none') { wrap.style.display = 'none'; btn.innerHTML = ic('chevron-right'); return; }
  if (wrap.innerHTML) { wrap.style.display = ''; btn.innerHTML = ic('chevron-down'); return; }
  btn.innerHTML = '&#8943;';
  var q = document.getElementById('search-q').value.trim();
  var count = parseInt(btn.dataset.count || '0', 10);
  fetch('/search/files?q=' + encodeURIComponent(q) + '&type=' + _searchType + '&dir=' + encodeURIComponent(btn.dataset.dir))
    .then(function(r){ return r.json(); })
    .then(function(files){
      var html = files.map(renderSearchFile).join('');
      if (count > files.length) {
        html += '<div class="sr-more" data-dir="' + escAttr(btn.dataset.dir) + '" onclick="openSearchResult(this)">+ ' + (count - files.length) + ' more — open folder</div>';
      }
      wrap.innerHTML = html;
      wrap.style.display = '';
      btn.innerHTML = ic('chevron-down');
    })
    .catch(function(){ btn.innerHTML = ic('chevron-right'); });
}
function escHtml(s) {
  return String(s).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;');
}
function escAttr(s) {
  return String(s).replace(/&/g,'&amp;').replace(/"/g,'&quot;').replace(/'/g,'&#39;');
}
document.addEventListener('click', function(e) {
  var hs = document.getElementById('header-search');
  if (hs && !hs.contains(e.target)) {
    var p = document.getElementById('search-panel');
    if (p) p.style.display = 'none';
  }
});
document.addEventListener('keydown', function(e) {
  if (e.key === 'Escape') {
    var p = document.getElementById('search-panel');
    if (p && p.style.display !== 'none') {
      if (window.fbTrack) fbTrack('key:Escape close-search');
      p.style.display = 'none'; e.stopPropagation();
    }
  }
});
</script>
` + vrJS + usageJS + `
</body>
</html>`
