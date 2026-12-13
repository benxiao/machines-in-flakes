/**
 * Checks the usage-tracking naming rules (usageJS in ../templates_usage.go)
 * in a real browser, with no server: the script is pulled out of the Go
 * source and run against a static page.
 *
 *   cd filebrowser/verify && CHROMIUM_PATH=<nix-store chromium> node usage-names.mjs
 */
import { chromium } from './node_modules/playwright/index.mjs';
import fs from 'fs';

const src = fs.readFileSync(new URL('../templates_usage.go', import.meta.url), 'utf8');
const m = src.match(/const usageJS = `([\s\S]*?)`/);
if (!m) { console.error('FAIL: usageJS not found in templates_usage.go'); process.exit(1); }

const html = `<!doctype html><body>
<a id="t1" href="/browse?dir=/x">Foo</a>
<div id="t2" onclick="openPreview('/a/b.mp4')"><span id="t2c">b.mp4</span></div>
<button id="t3" title="Delete">×</button>
<span id="t4" data-track="close-preview" onclick="closePreview()">×</span>
<button id="t5"><b id="t5c">Rename</b></button>
<button id="t6" aria-label="Play" title="Ignored">▶</button>
<div id="t7" title="/home/rxiao/secret.mkv" onclick="if(x)go()">secret.mkv</div>
<p id="t8">plain text</p>
<div id="t10" onclick="event.stopPropagation(); toggleMenu(this)">x</div>
<div id="t11" onclick="event.stopPropagation()"><span id="t11c">x</span></div>
<a id="t12" href="https://tracker.example/torrent/5/Some-Movie-2024/">x</a>
<select id="t9"><option>a</option></select>
${m[1]}
</body>`;

const browser = await chromium.launch({
  executablePath: process.env.CHROMIUM_PATH || 'chromium',
  args: ['--no-sandbox', '--disable-dev-shm-usage'],
});
const page = await browser.newPage();
// Serve from an http origin so relative hrefs resolve (about:blank can't).
await page.route('http://fb.test/**', r => r.fulfill({ contentType: 'text/html', body: html }));
await page.goto('http://fb.test/browse');
const got = await page.evaluate(() => {
  const n = id => window.fbControlName(document.getElementById(id));
  return { t1: n('t1'), t2: n('t2c'), t3: n('t3'), t4: n('t4'), t5: n('t5c'), t6: n('t6'),
           t7: n('t7'), t8: n('t8'), t9: n('t9'), t10: n('t10'), t11: n('t11c'), t12: n('t12'), track: typeof window.fbTrack };
});
await browser.close();

const want = { t1: 'link:/browse', t2: 'openPreview()', t3: 'Delete', t4: 'close-preview',
               t5: 'Rename', t6: 'Play', t7: 'go()', t8: null, t9: 't9', t10: 'toggleMenu()', t11: null, t12: 'link:external', track: 'function' };
let fail = 0;
for (const k of Object.keys(want)) {
  if (got[k] !== want[k]) { fail++; console.log(`FAIL ${k}: got ${JSON.stringify(got[k])} want ${JSON.stringify(want[k])}`); }
}
console.log(fail ? `${fail} failed` : 'all usage-name checks passed');
process.exit(fail ? 1 : 0);
