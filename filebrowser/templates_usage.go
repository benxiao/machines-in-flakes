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

// usageJS counts presses of every control on every page and beacons the
// counts to POST /api/usage (see usage.go). Controls are named by
// fbControlName; file and folder names must never end up in a name, so
// links are named by their path only and other clickable elements by the
// function their onclick calls, never by their text.
const usageJS = `<script>
(function() {
  var SEL = 'button, a[href], [role=button], input[type=checkbox], input[type=radio], select, [onclick]';
  var KW = {'if':1, 'return':1, 'function':1, 'var':1, 'let':1, 'const':1, 'typeof':1, 'new':1, 'void':1, 'while':1, 'for':1, 'switch':1};
  function clean(s) { return (s || '').replace(/\s+/g, ' ').trim(); }
  function onclickName(el) {
    var src = el.getAttribute('onclick') || '';
    var re = /([A-Za-z_$][\w$.]*)\s*\(/g, m;
    while ((m = re.exec(src))) {
      if (KW[m[1]] || m[1].indexOf('event.') === 0) continue;
      return m[1] + '()';
    }
    return null;
  }
  window.fbControlName = function(target) {
    var el = target && target.closest ? target.closest(SEL) : null;
    // Containers whose onclick only stops propagation are not controls:
    // keep looking further up.
    while (el && el.tagName !== 'A' && el.tagName !== 'BUTTON' && !el.matches('input, select, [role=button], [data-track]') && !onclickName(el)) {
      el = el.parentElement ? el.parentElement.closest(SEL) : null;
    }
    if (!el) return null;
    var t = el.getAttribute('data-track');
    if (t) return t;
    var tag = el.tagName;
    if (tag === 'A') {
      var href = el.getAttribute('href') || '';
      if (href.charAt(0) === '#' || href.indexOf('javascript:') === 0) return onclickName(el) || el.id || 'link';
      try {
        var u = new URL(href, location.href);
        // Other sites' paths can hold release or file names: never record them.
        return u.origin === location.origin ? 'link:' + u.pathname : 'link:external';
      } catch (e) { return 'link'; }
    }
    if (tag === 'BUTTON' || tag === 'INPUT' || tag === 'SELECT' || el.getAttribute('role') === 'button') {
      var text = (tag === 'BUTTON' || tag === 'A') ? clean(el.textContent).slice(0, 60) : '';
      return clean(el.getAttribute('aria-label')) || clean(el.getAttribute('title')) || text ||
             el.id || onclickName(el) || tag.toLowerCase();
    }
    return onclickName(el);
  };
  function device() {
    return (window.matchMedia && matchMedia('(pointer: coarse)').matches) || innerWidth < 700 ? 'phone' : 'desktop';
  }
  function send(counts) {
    var body = JSON.stringify({page: location.pathname, device: device(), counts: counts});
    try { if (navigator.sendBeacon('/api/usage', body)) return; } catch (e) {}
    fetch('/api/usage', {method: 'POST', body: body, keepalive: true}).catch(function() {});
  }
  var pending = {}, npend = 0;
  window.fbTrack = function(name) {
    if (!name) return;
    pending[name] = (pending[name] || 0) + 1;
    npend++;
  };
  function flush() {
    if (!npend) return;
    var c = pending;
    pending = {}; npend = 0;
    send(c);
  }
  setInterval(flush, 10000);
  addEventListener('pagehide', flush);
  document.addEventListener('visibilitychange', function() { if (document.visibilityState === 'hidden') flush(); });
  // Dropdowns count on change, not on the click that opens them.
  document.addEventListener('click', function(e) {
    if (e.target && e.target.closest && e.target.closest('select')) return;
    fbTrack(fbControlName(e.target));
  }, true);
  document.addEventListener('change', function(e) {
    if (e.target && e.target.tagName === 'SELECT') fbTrack(fbControlName(e.target));
  }, true);
  // Inventory: report every control on the page at count 0, once per page,
  // device and day, so controls nobody presses still show on /usage.
  setTimeout(function() {
    var d = new Date();
    var day = d.getFullYear() + '-' + (d.getMonth() + 1) + '-' + d.getDate();
    var key = 'fbUsageInv:' + location.pathname + ':' + device() + ':' + day;
    try { if (localStorage.getItem(key)) return; } catch (e) { return; }
    var inv = {}, n = 0;
    document.querySelectorAll(SEL).forEach(function(el) {
      var name = fbControlName(el);
      if (name && !(name in inv)) { inv[name] = 0; n++; }
    });
    if (!n) return;
    send(inv);
    try { localStorage.setItem(key, '1'); } catch (e) {}
  }, 2000);
})();
</script>`
