# filebrowser Design Refresh Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Compact top bar with 5 tabs + More menu (bottom tab bar on phone), one inline line-icon set replacing emoji/symbols, a clearer player, and a one-row file toolbar.

**Architecture:** An inline SVG sprite in the base template, used via a Go template func `icon` and a JS helper `ic`. Header/nav markup and CSS in `templates_theme.go` are rewritten; browse toolbar markup in `templates_browse.go`; player transport in `templates_player.go` + the three player page templates. A Playwright check script drives a throwaway instance and asserts the layout rules.

**Tech Stack:** Go `html/template`, vanilla JS/CSS, Playwright (nix-store chromium/node) for checks.

**Spec:** `docs/superpowers/specs/2026-12-13-filebrowser-design-refresh-design.md`

## Global Constraints

- No features removed; colours/theme variables unchanged; no new dependencies, fonts or network assets.
- Icons: 24×24 viewBox, `fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"` (Feather/Lucide style), rendered via `<use href="#i-NAME"/>`.
- Mobile breakpoint: the existing `@media (max-width:640px)`.
- Keep existing element ids that JS uses (`pl-play-btn`, `pl-shuffle-btn`, `pl-repeat-btn`, `pl-sleep-btn`, `pl-speed`, `pl-speed-label`, `btn-list`, `btn-grid`, `theme-toggle`, `search-q`, `search-panel`, `sel-bar`, …) and existing `data-track` names.
- Work in worktree `/home/rxiao/mif-filebrowser-design`, branch `filebrowser-design`; commit with explicit pathspec; prefix `filebrowser:`; trailer `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
- Version bump 1.40.0 → **1.41.0** (minor: visible UI change, no breaking API).
- Throwaway Postgres + sample media for every live check, server run **with** `FB_FFMPEG=/run/current-system/sw/bin/ffmpeg`; never the prod DB.

## Review Focus

1. Phone background audio (`/folder/play`): icon `innerHTML` swaps must not break the play/pause toggle or media-session handlers. Checked by design-check (play button toggles icon) + manual play in Task 3.
2. The selection bar (`#sel-bar`, fixed bottom) hidden behind the new bottom tab bar on the phone. Expected: sits above it. design-check asserts no overlap.
3. Search on the phone: the collapsed search must still open the results panel and accept typing. design-check types and sees the panel.
4. Non-admins: More menu shows only Settings and Logout. Pinned by `TestNavMenuForRole`.
5. Light theme: icons use `currentColor`, so they follow the theme. design-check screenshots both themes; reviewed by eye.

---

### Task 1: Icon sprite, helpers, layout check harness

**Files:**
- Create: `filebrowser/icons.go` (sprite const `iconSprite`, `iconNames`, `func iconHTML(name string) template.HTML`)
- Create: `filebrowser/icons_test.go`
- Create: `filebrowser/verify/design-check.mjs`
- Modify: `filebrowser/templates_engine.go` (funcMap `"icon": iconHTML`), `filebrowser/templates_theme.go` (emit `iconSprite` right after `<body>`; add `function ic(n)` to the base script; `.i` CSS: `width:1em;height:1em;vertical-align:-0.125em;flex-shrink:0`)

**Interfaces:**
- Produces: `{{icon "play"}}` → `<svg class="i" aria-hidden="true"><use href="#i-play"/></svg>`; JS `ic('play')` → same string; unknown name panics in Go (caught by test) / returns '' in JS.
- Icon names (all must exist): `play pause skip-back skip-forward shuffle repeat repeat-1 moon sun bookmark gauge volume upload folder folder-plus filter clock calendar sort list grid search more chevron-down chevron-left chevron-right star trash download edit move info copy x music bar-chart log-out settings users film image file-text slideshow headset`.

- [ ] **Step 1: Write failing tests.** `TestIconSpriteHasAllNames`: every name in `iconNames` has `<symbol id="i-NAME"` in `iconSprite`. `TestIconUsesExist`: regex every `{{icon "X"}}` and `ic('X')` across all `templates_*.go` sources (read the files with `os.ReadFile`), and assert X is in `iconNames`. `design-check.mjs`: logs in to a throwaway instance (`FB_BASE`, admin/adminpw), creates the sample root if missing, and runs these checks on desktop 1400×900 and Pixel-9 412×915:
  - **(a) no horizontal overflow on any nav page:** `scrollWidth - clientWidth <= 0`.
  - **(b) chrome height before main content:** `<main>` top ≤ 72px on desktop, ≤ 120px on the phone.
  - **(c) phone bottom tab bar:** `#tabbar` is visible with 5 links.
  - **(d) desktop:** `#tabbar` hidden, and 5 links in `nav .tabs`.
  - **(e) no emoji/pictograph in the visible text** of browse, folder-play, recent and stats: `/\p{Extended_Pictographic}/u` on `innerText`, ignoring file names in `.grid-name` and the track list.
  - **(f) browse toolbar is one row on the phone:** every child of `.toolbar` has the same `offsetTop`.
  - **(g) speed label** matches `/^\d\.\d\d×$/`.
  - **(h) `#sel-bar` is clear of the tab bar:** after ticking a row, the sel-bar's bottom ≤ the tab bar's top.
  - **(i) phone search works:** tap `#search-toggle`, type "a", and `#search-panel` becomes visible.
  - **(j) theme:** screenshots of both themes go to `$SC/shots2/`.

  It prints PASS/FAIL per check and exits 1 on any FAIL.

- [ ] **Step 2: Run** `go test ./...` → FAIL (undefined `iconSprite`). Run `design-check.mjs` against the current build → FAILs on b, c, d, e, f, g, i (record which ones).
- [ ] **Step 3: Implement** `icons.go`: one `<svg xmlns="http://www.w3.org/2000/svg" style="display:none">` holding a `<symbol id="i-NAME" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` per name, with Feather/Lucide paths. Add the funcMap entry, the sprite injection and `ic()`.
- [ ] **Step 4: Run** `go test ./...` → PASS.
- [ ] **Step 5: Commit** `filebrowser: inline line-icon sprite and layout check script`.

### Task 2: Compact top bar, 5 tabs + More menu, phone tab bar

**Files:** Modify `filebrowser/templates_theme.go` (header/search/nav markup + CSS + header play-stats JS removed), `filebrowser/templates_browse.go` (`#sel-bar` bottom offset on phone), `filebrowser/usage_test.go` or new `filebrowser/nav_test.go`.

**Interfaces:** Consumes `icon`. Produces `nav .tabs` (5 links: Browse, Recent, Favorites, Playlists, Stats with icons folder/clock/star/music/bar-chart), `#more-btn` + `#more-menu` (admin: Users, Trash, Duplicates, Torrents, Usage; everyone: Settings, Logout form), `#tabbar` (phone only, same 5 links, icon above label), `#search-toggle` (phone: icon button that expands `#search-q`).

- [ ] **Step 1: Write failing test** `TestNavMenuForRole`. Render the `stats` page into an `httptest.Recorder` (call `initTemplates()` first; minimal `StatsPage{ActiveTab:"stats", IsAdmin:…}`).
  - Admin: the body contains `id="more-menu"` with links to `/users`, `/trash`, `/duplicates`, `/torrents`, `/usage` and `/settings`, and `id="tabbar"` with exactly 5 `href=` entries.
  - Non-admin: none of the five admin links, but `/settings` and the logout form are present.
  - Also: the body no longer contains `id="play-stats"`.
- [ ] **Step 2: Run** → FAIL.
- [ ] **Step 3: Implement.**
  - **Desktop, one bar:** logo | tabs | search (flex, max ~360px, expands on focus) | theme toggle (`moon`/`sun` icon) | More (`more` icon).
  - **Phone, compact bar:** logo, `#search-toggle`, theme toggle, More. Tapping `#search-toggle` reveals a full-width search row below the bar. Add a fixed `#tabbar`, set `body { padding-bottom: tabbar height + env(safe-area-inset-bottom) }`, and on the phone set `#sel-bar { bottom: tabbar height }`.
  - **More menu:** opens on click and closes on outside click or Escape; reuse the pattern of the existing `ext-menu`.
  - **Play stats:** remove `#play-stats` and `loadPlayStats`. Keep the `/play/stats` route.
- [ ] **Step 4: Run** `go test ./...` → PASS; design-check (a)(b)(c)(d)(h)(i) PASS.
- [ ] **Step 5: Commit** `filebrowser: compact top bar, More menu and phone tab bar`.

### Task 3: Player rework

**Files:** Modify `filebrowser/templates_player.go` (transport HTML, `plModeBtns`, `_plSleepUpdate`, play button innerHTML), `filebrowser/templates_theme.go` (`renderSpeedSlider` label text, `.pl-mode-btn.active` styles), `filebrowser/templates_favorites.go`, `filebrowser/templates_playlist.go` (the `±` speed icon → `{{icon "gauge"}}`).

**Interfaces:** Consumes `icon`/`ic`.

- [ ] **Step 1: Failing check.** design-check (g) is already failing. Add (k): on `/folder/play`, `#pl-play-btn` contains `use[href="#i-play"]`; after a click it contains `#i-pause`.
- [ ] **Step 2: Implement.**
  - **Transport buttons:** shuffle, skip-back, play/pause, skip-forward, repeat or repeat-1, moon, bookmark, all through `ic()`.
  - **Active state:** add `.active` with the accent background `rgba(188,96,255,.18)`, the accent colour `#bc60ff` and a 2px accent dot under the button.
  - **Sleep timer:** while active it shows the remaining minutes as small text next to the moon icon. Keep the existing title text.
  - **Speed label:** `renderSpeedSlider` sets the label to `rate.toFixed(2) + '×'`. The tooltip still reads 'Speed: +5%'.
- [ ] **Step 3: Run** `go test ./...`. Then design-check (e)(g)(k) PASS. Also play the sample mp3 on the phone profile: playback starts and the media-session handlers still fire (`page.evaluate(() => navigator.mediaSession.playbackState)` reads 'playing').
- [ ] **Step 4: Commit** `filebrowser: player — line icons, rate label, visible mode states`.

### Task 4: One-row file toolbar with a sort/view menu

**Files:** Modify `filebrowser/templates_browse.go` (toolbar markup + `setSort`/`setView` callers unchanged), `filebrowser/templates_theme.go` (CSS).

- [ ] **Step 1: Failing check:** design-check (f).
- [ ] **Step 2: Implement.**
  - **Toolbar `.toolbar`:** Upload (`upload` icon + "Upload"), New Folder (`folder-plus` + "New folder"), Loop (when shown), Filter (`filter`), then one `#view-menu-btn` (`sort` icon plus the current sort label).
  - **View menu:** opens a menu with two groups, Sort (Opened / Date / Name, with a check on the current one) and View (List / Grid). The items call the existing `setSort()` / `setView()`.
  - **Phone:** the buttons show only their icons; the labels stay as `aria-label`/`title`.
  - **Tracking names:** give the menu items `data-track` names `sort-opened`, `sort-date`, `sort-name`, `view-list` and `view-grid` (the usage-tracking convention).
- [ ] **Step 3: Run** design-check (a)(f) PASS, then `go test ./...`.
- [ ] **Step 4: Commit** `filebrowser: one-row toolbar with sort/view menu`.

### Task 5: Emoji/symbol sweep, guard test, version, final check

**Files:** Modify the remaining `templates_*.go` files that hold emoji or symbol glyphs (file action menus, preview modal, recent, favorites, playlists, stats, torrents, settings, duplicates, trash, VR), `filebrowser/icons_test.go`, and `flake.nix` (version).

- [ ] **Step 1: Write the failing guard** `TestTemplatesNoEmoji`. Scan every `templates_*.go` source for:
  - any rune in U+1F000–U+1FAFF or U+2600–U+27BF;
  - any HTML entity `&#(\d+);` whose value is in those ranges;
  - the entities `&#9654; &#9664; &#9646; &#9776; &#8859; &#8679; &#177; &#8734; &#9835; &#9790;`.

  Allowed: `&times;` / `×` for close and as the rate suffix, `&#8249;`/`&#8250;` only until replaced, and the `★` fav-star only if replaced by `{{icon "star"}}`. Make the allowlist explicit in the test. Run it and expect a list of offending lines.
- [ ] **Step 2: Replace each offender** with `{{icon …}}` (templates) or `ic(…)` (JS strings). Keep the visible text labels next to the icons in menus ("Delete", "Download", …).
- [ ] **Step 3: Run** `go test ./...` → PASS, then the full design-check → all PASS. Screenshot every page in both profiles to `$SC/shots2/` and look at each one; fix anything that looks broken.
- [ ] **Step 4: Bump the version** `version = "1.40.0"` → `"1.41.0"` in `flake.nix`. In the worktree, check that `nix eval .#nixosConfigurations.athena.config.systemd.services.filebrowser.serviceConfig.ExecStart` shows 1.41.0 and that `nix build` of `systemd.units."filebrowser.service".unit` succeeds.
- [ ] **Step 5: Commit** `filebrowser: v1.41.0 — design refresh` (pathspec: the touched templates, test files, flake.nix).
