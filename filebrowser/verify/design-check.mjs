/**
 * Layout checks for the design refresh, run against a THROWAWAY instance
 * (never the prod DB: it logs in and adds a root path).
 *
 *   FB_BASE=http://127.0.0.1:18094 FB_MEDIA=<sample media dir> SHOTS=<dir> \
 *   CHROMIUM_PATH=<nix-store chromium> node design-check.mjs
 *
 * FB_MEDIA needs Music/Album One/*.mp3 and a few files; login admin/adminpw.
 */
import { chromium } from './node_modules/playwright/index.mjs';
import fs from 'fs';

const B = process.env.FB_BASE || 'http://127.0.0.1:18094';
const M = process.env.FB_MEDIA;
const SHOTS = process.env.SHOTS || '/tmp/fb-design-shots';
fs.mkdirSync(SHOTS, { recursive: true });
const enc = encodeURIComponent;
const track = fs.readdirSync(`${M}/Music/Album One`).filter(f => f.endsWith('.mp3')).sort()[0];
const PAGES = {
  browse: `/browse?dir=${enc(M)}`, music: `/browse?dir=${enc(M + '/Music/Album One')}`,
  play: `/folder/play?file=${enc(M + '/Music/Album One/' + track)}`,
  recent: '/recent', stats: '/stats', favorites: '/favorites', playlists: '/playlists',
  settings: '/settings', usage: '/usage', users: '/users', torrents: '/torrents',
};

let fails = 0;
const check = (tag, name, ok, detail = '') => {
  if (!ok) fails++;
  console.log(`${ok ? 'PASS' : 'FAIL'} [${tag}] ${name}${detail ? ' — ' + detail : ''}`);
};

const browser = await chromium.launch({
  executablePath: process.env.CHROMIUM_PATH || 'chromium',
  args: ['--no-sandbox', '--disable-dev-shm-usage', '--autoplay-policy=no-user-gesture-required'],
});
const profiles = [
  ['desktop', { viewport: { width: 1400, height: 900 } }],
  ['phone', { viewport: { width: 412, height: 915 }, deviceScaleFactor: 2, isMobile: true, hasTouch: true }],
];
for (const [tag, opts] of profiles) {
  const ctx = await browser.newContext(opts);
  const p = await ctx.newPage();
  const errs = [];
  p.on('pageerror', e => errs.push(e.message));
  await p.goto(B + '/login');
  await p.fill('input[name=username]', 'admin');
  await p.fill('input[name=password]', 'adminpw');
  await Promise.all([p.waitForNavigation(), p.click('button[type=submit]')]);
  await p.request.post(B + '/paths', { form: { path: M } });
  const phone = tag === 'phone';

  // (a) no horizontal overflow, (b) chrome height, screenshots
  for (const [name, url] of Object.entries(PAGES)) {
    await p.goto(B + url); await p.waitForTimeout(500);
    const ov = await p.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
    check(tag, `(a) no overflow on ${name}`, ov <= 0, `overflow ${ov}px`);
    await p.screenshot({ path: `${SHOTS}/${tag}-${name}.png`, fullPage: true });
  }
  await p.goto(B + PAGES.browse); await p.waitForTimeout(500);
  const mainTop = await p.evaluate(() => document.querySelector('main').getBoundingClientRect().top + scrollY);
  check(tag, '(b) chrome above content', mainTop <= (phone ? 120 : 72), `main top ${Math.round(mainTop)}px`);

  // (c)/(d) tabs
  const nav = await p.evaluate(() => {
    const tb = document.getElementById('tabbar');
    const vis = tb && getComputedStyle(tb).display !== 'none';
    return { tabbar: !!vis, tabbarLinks: tb ? tb.querySelectorAll('a').length : 0,
             topTabs: [...document.querySelectorAll('.tabs a')].filter(a => a.offsetParent).length };
  });
  if (phone) check(tag, '(c) bottom tab bar with 5 tabs', nav.tabbar && nav.tabbarLinks === 5, JSON.stringify(nav));
  else check(tag, '(d) 5 top tabs, no tab bar', !nav.tabbar && nav.topTabs === 5, JSON.stringify(nav));

  // (e) no emoji / pictographs in visible text (sample file names are ASCII)
  for (const name of ['browse', 'music', 'play', 'recent', 'stats']) {
    await p.goto(B + PAGES[name]); await p.waitForTimeout(400);
    const hits = await p.evaluate(() => (document.body.innerText.match(/\p{Extended_Pictographic}/gu) || []).join(' '));
    check(tag, `(e) no emoji on ${name}`, !hits, hits);
  }

  // (f) toolbar on one row (phone)
  if (phone) {
    await p.goto(B + PAGES.browse); await p.waitForTimeout(400);
    const rows = await p.evaluate(() => {
      const tb = document.querySelector('.toolbar');
      if (!tb) return null;
      return [...new Set([...tb.children].filter(c => c.offsetParent).map(c => Math.round(c.getBoundingClientRect().top)))];
    });
    check(tag, '(f) toolbar on one row', rows && rows.length === 1, JSON.stringify(rows));
  }

  // (g) speed label, (k) play button icon toggles
  await p.goto(B + PAGES.play); await p.waitForTimeout(800);
  const label = await p.evaluate(() => (document.getElementById('pl-speed-label') || {}).textContent);
  check(tag, '(g) speed label reads as a rate', /^\d\.\d\d×$/.test(label || ''), JSON.stringify(label));
  const icon0 = await p.evaluate(() => { const u = document.querySelector('#pl-play-btn use'); return u && u.getAttribute('href'); });
  await p.click('#pl-play-btn'); await p.waitForTimeout(1200);
  const st = await p.evaluate(() => {
    const u = document.querySelector('#pl-play-btn use'), a = document.getElementById('pl-audio');
    return { icon: u && u.getAttribute('href'), paused: a ? a.paused : null };
  });
  // Autoplay may have started playback, so either direction is fine as long
  // as the icon flips and matches the audio element's state.
  const valid = ['#i-play', '#i-pause'];
  check(tag, '(k) play button icon toggles', valid.includes(icon0) && valid.includes(st.icon) && icon0 !== st.icon &&
        st.icon === (st.paused ? '#i-play' : '#i-pause'), `${icon0} -> ${st.icon}, paused=${st.paused}`);

  // (l) every transport button fits inside the player card (sleep timer on, the widest state)
  await p.click('#pl-sleep-btn'); await p.waitForTimeout(200);
  const clip = await p.evaluate(() => {
    const box = document.querySelector('.pl-transport-btns').closest('.pl-audio-ui, #pl-audio-ui') || document.querySelector('.pl-transport-btns').parentElement;
    const r = box.getBoundingClientRect();
    return [...document.querySelectorAll('.pl-transport-btns button')].filter(b => { const q = b.getBoundingClientRect(); return q.left < r.left || q.right > r.right; }).map(b => b.id || b.title);
  });
  for (let i = 0; i < 3; i++) await p.click('#pl-sleep-btn'); // 15→30→60→off
  check(tag, '(l) player buttons fit the card', clip.length === 0, clip.join(','));

  if (phone) {
    // (h) selection bar clear of the tab bar
    await p.goto(B + PAGES.music); await p.waitForTimeout(400);
    await p.evaluate(() => window.setView && setView('list'));
    await p.locator('.row-check >> visible=true').first().check();
    await p.waitForTimeout(300);
    const r = await p.evaluate(() => {
      const s = document.getElementById('sel-bar').getBoundingClientRect();
      const t = document.getElementById('tabbar');
      return { sel: s.bottom, tab: t ? t.getBoundingClientRect().top : null };
    });
    check(tag, '(h) selection bar sits on the tab bar', r.tab !== null && Math.abs(r.sel - r.tab) <= 1, JSON.stringify(r));

    // (m) the sort/view menu is fully usable (not clipped by its container)
    await p.goto(B + `/browse?dir=${enc(M + '/Photos/2026 Trip')}`); await p.waitForTimeout(300);
    await p.evaluate(() => setView('grid'));
    await p.click('#view-menu-btn'); await p.waitForTimeout(200);
    const hit = await p.evaluate(() => {
      const g = document.getElementById('btn-grid'), r = g.getBoundingClientRect();
      const el = document.elementFromPoint(r.left + r.width / 2, r.bottom - 3);
      return !!el && g.contains(el);
    });
    check(tag, '(m) sort/view menu not clipped', hit);

    // (i) search works on the phone
    await p.goto(B + PAGES.browse); await p.waitForTimeout(400);
    const toggle = p.locator('#search-toggle');
    if (await toggle.count()) await toggle.click();
    let ok = false;
    try {
      await p.fill('#search-q', 'ar', { timeout: 3000 }); await p.waitForTimeout(900);
      ok = await p.evaluate(() => getComputedStyle(document.getElementById('search-panel')).display !== 'none');
    } catch (e) { /* not visible */ }
    check(tag, '(i) search opens on the phone', ok && (await toggle.count()) > 0);
  }

  // (o) a collapsed sidebar shows the expand chevron after a reload
  await p.goto(B + PAGES.browse); await p.waitForTimeout(300);
  await p.evaluate(() => localStorage.setItem('fb_sidebar', '1'));
  await p.reload(); await p.waitForTimeout(400);
  const sbt = await p.evaluate(() => { const b = document.getElementById('sidebar-toggle'); const u = b && b.querySelector('use'); return { icon: u && u.getAttribute('href'), title: b && b.title }; });
  await p.evaluate(() => localStorage.removeItem('fb_sidebar'));
  check(tag, '(o) collapsed sidebar shows expand chevron', sbt.icon === '#i-chevron-right' && sbt.title === 'Expand sidebar', JSON.stringify(sbt));

  if (!phone) {
    // (p) the search panel stays wide while results are open, even after the input loses focus
    await p.goto(B + PAGES.browse); await p.waitForTimeout(300);
    await p.fill('#search-q', 'ar'); await p.waitForTimeout(900);
    await p.evaluate(() => document.activeElement.blur()); await p.waitForTimeout(400);
    const pw = await p.evaluate(() => document.getElementById('search-panel').getBoundingClientRect().width);
    check(tag, '(p) search panel stays wide', pw >= 430, `${Math.round(pw)}px`);
    // (q) opening one menu closes the other
    await p.goto(B + PAGES.browse); await p.waitForTimeout(300);
    await p.click('#view-menu-btn'); await p.click('#more-btn'); await p.waitForTimeout(150);
    const open = await p.evaluate(() => document.querySelectorAll('.more-menu.open').length);
    check(tag, '(q) only one menu open', open === 1, `${open} open`);
  }

  // (j) both themes
  await p.goto(B + PAGES.browse); await p.waitForTimeout(300);
  await p.click('#theme-toggle'); await p.waitForTimeout(300);
  await p.screenshot({ path: `${SHOTS}/${tag}-browse-theme2.png` });
  await p.click('#theme-toggle');
  check(tag, 'no page errors', errs.length === 0, errs.slice(0, 3).join(' | '));
  await ctx.close();
}
for (const w of [900, 768, 700]) {
  const ctx = await browser.newContext({ viewport: { width: w, height: 900 } });
  const p = await ctx.newPage();
  await p.goto(B + '/login');
  await p.fill('input[name=username]', 'admin'); await p.fill('input[name=password]', 'adminpw');
  await Promise.all([p.waitForNavigation(), p.click('button[type=submit]')]);
  await p.goto(B + PAGES.browse); await p.waitForTimeout(400);
  const r = await p.evaluate(() => ({ ov: document.documentElement.scrollWidth - document.documentElement.clientWidth,
    search: document.getElementById('search-q').getBoundingClientRect().width }));
  check(`${w}px`, '(n) header fits, search usable', r.ov <= 0 && r.search >= 150, JSON.stringify(r));
  await p.screenshot({ path: `${SHOTS}/w${w}-browse.png` });
  await ctx.close();
}
await browser.close();
console.log(fails ? `${fails} check(s) failed` : 'all design checks passed');
process.exit(fails ? 1 : 0);
