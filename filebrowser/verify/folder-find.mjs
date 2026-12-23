/**
 * Checks "Find in this folder" in a real browser, with no server or database:
 * the pages come from TestBrowseFolderFind.
 *
 *   mkdir -p /tmp/ff && FB_RENDER_OUT=/tmp/ff go test -count=1 -run FolderFind .
 *   cd verify && FB_RENDER_OUT=/tmp/ff CHROMIUM_PATH=<nix-store chromium> node folder-find.mjs
 */
import { chromium } from './node_modules/playwright/index.mjs';
import fs from 'fs';

const dir = process.env.FB_RENDER_OUT;
const browser = await chromium.launch({
  executablePath: process.env.CHROMIUM_PATH || 'chromium',
  args: ['--no-sandbox', '--disable-dev-shm-usage'],
});
let failed = 0;
function eq(what, got, want) {
  const ok = JSON.stringify(got) === JSON.stringify(want);
  if (!ok) failed++;
  console.log(ok ? 'ok  ' : 'FAIL', what, ok ? '' : `got ${JSON.stringify(got)} want ${JSON.stringify(want)}`);
}
async function open(name, opts) {
  const ctx = await browser.newContext(opts);
  const page = await ctx.newPage();
  page.on('pageerror', e => { failed++; console.log('FAIL page error', e.message); });
  await page.route('http://fb.test/**', r => r.request().resourceType() === 'document'
    ? r.fulfill({ contentType: 'text/html', body: fs.readFileSync(`${dir}/${name}.html`, 'utf8') })
    : r.fulfill({ status: 404, body: '' }));
  await page.goto('http://fb.test/browse?dir=/m');
  return page;
}
const shown = p => p.evaluate(() => {
  const tr = document.getElementById('view-tracks');
  const inTracks = tr && tr.style.display !== 'none';
  const els = inTracks ? [...tr.querySelectorAll('.trk-row')]
    : [...selView().querySelectorAll('.row-check')].map(fileRowEl);
  return els.filter(e => e.offsetParent).map(e => e.dataset.name || (e.dataset.dir || '').split('/').pop() || e.querySelector('.trk-name').textContent).sort();
});
const status = p => p.locator('#folder-find-status').textContent();

const desk = { viewport: { width: 1280, height: 800 } };
let p = await open('mixed', desk);
const all = ['102.txt', 'ABC-102.mp4', 'ABC-103.mp4', 'Cafe\u0301.jpg', 'Other', 'Set 102', 'abc-102 part.stl', 'zip102.zip'];
const hits = ['102.txt', 'ABC-102.mp4', 'Set 102', 'abc-102 part.stl', 'zip102.zip'];
for (const view of ['list', 'grid']) {
  await p.evaluate(v => setView(v), view);
  await p.fill('#folder-find', '');
  eq(view + ': all', await shown(p), all);
  await p.fill('#folder-find', '102');
  eq(view + ': 102', await shown(p), hits);
  eq(view + ': count', await status(p), '5 of 8');
}
await p.screenshot({ path: `${dir}/desktop.png` });
await p.fill('#folder-find', 'PART abc');
eq('words in any order and case', await shown(p), ['abc-102 part.stl']);
await p.fill('#folder-find', 'caf\u00e9');
eq('accents', await shown(p), ['Cafe\u0301.jpg']);
await p.fill('#folder-find', 'nothere');
eq('no matches', [await shown(p), await status(p)], [[], 'No matches in this folder']);

await p.fill('#folder-find', '102');
await p.evaluate(() => toggleFilterKey('.mp4'));
eq('with Filter', await shown(p), ['ABC-102.mp4']);
await p.evaluate(() => toggleFilterKey('.mp4'));

await p.fill('#folder-find', '');
await p.evaluate(() => { setView('list'); });
await p.click('#sel-all');
const picked = () => p.evaluate(() => selChecks(true).map(c => baseName(c.value)).sort());
eq('select all', (await picked()).length, 8);
await p.fill('#folder-find', '102');
eq('hidden rows get unselected', await picked(), hits);
await p.evaluate(() => clearSelection());
await p.click('#sel-all');
eq('select all takes only what shows', await picked(), hits);
await p.focus('#folder-find');
await p.keyboard.press('Escape');
eq('Esc clears', [await shown(p), await p.inputValue('#folder-find'), await p.isVisible('#folder-find-status')], [all, '', false]);
await p.fill('#folder-find', '103');
await p.click('#folder-find-clear');
eq('x clears', [await shown(p), await p.isVisible('#folder-find-clear')], [all, false]);

p = await open('audio', desk);
await p.evaluate(() => setView('tracks'));
await p.fill('#folder-find', 'time');
eq('tracks', [await shown(p), await status(p)], [['02 - Time.mp3'], '1 of 5']);
await p.fill('#folder-find', 'disc');
eq('tracks: folder', await shown(p), ['Disc 2']);

p = await open('mixed', { viewport: { width: 412, height: 915 }, deviceScaleFactor: 2, isMobile: true, hasTouch: true });
await p.fill('#folder-find', '102');
const g = await p.evaluate(() => {
  const b = s => document.querySelector(s).getBoundingClientRect();
  return { over: document.documentElement.scrollWidth - document.documentElement.clientWidth,
    below: b('.folder-find').top >= b('.toolbar').bottom, full: b('.folder-find').width > 370 };
});
eq('phone layout', g, { over: 0, below: true, full: true });
await p.screenshot({ path: `${dir}/phone.png` });

await browser.close();
console.log(failed ? `${failed} FAILED` : 'all passed');
process.exit(failed ? 1 : 0);
