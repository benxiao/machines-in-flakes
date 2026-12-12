# filebrowser Usage Tracking Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Count every button/control press in filebrowser per page, per day, per device type, and show the counts on an admin-only Usage page.

**Architecture:** One shared client script (in the base template) derives a stable name for each pressed control, batches counts, and beacons them to `POST /api/usage`. The server sanitises and upserts into a daily counter table `ui_usage`. `GET /usage` aggregates 7/30/90-day counts per page. On page load the script also reports the controls present (count 0), so never-pressed controls still appear.

**Tech Stack:** Go 1.x `net/http`, pgx v5 / PostgreSQL 16, `html/template`, vanilla JS (no deps).

**Spec:** `docs/superpowers/specs/2026-12-13-filebrowser-usage-tracking-design.md`

## Global Constraints

- No per-user data in `ui_usage`; day granularity only; no file or folder names stored.
- Device is exactly `phone` or `desktop` (phone = `matchMedia('(pointer: coarse)')` or `innerWidth < 700`).
- Flush every ~10 s and on `pagehide` / `visibilitychange`→hidden, via `navigator.sendBeacon`.
- Rows older than 365 days are deleted (daily).
- Usage page is admin-only (`isAdmin(r)`, else 403) and linked in the admin nav.
- Version bump 1.39.2 → **1.40.0** in `flake.nix` (only place the version lives).
- `flake.nix` has the user's unrelated uncommitted edits: stage the version bump with a `git diff -U3` hunk + `git apply --cached`, never `git add flake.nix`.
- Commit prefix `filebrowser:`; end each message with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
- Never verify against the live prod DB with handlers that write; use a throwaway Postgres (Task 5).

## Review Focus

1. File/folder names leaking into control names (file-row `onclick` divs, links with `?path=`). Expected: never stored. Pinned by `TestUsageControlNameRules` (Task 3 JS rules mirrored by the server-side filter in Task 1: names containing `/` are rejected).
2. A huge or malformed beacon body (bad JSON, 10k entries, negative counts). Expected: 400 or silently capped; never a 500 or an unbounded insert. Pinned by `TestParseUsageBatch` (Task 1).
3. Path pages with ids (`/playlists/12`, `/users/3`) fragmenting into one page per id. Expected: `/playlists/:id`. Pinned by `TestUsagePageKey` (Task 1).
4. The inventory report re-sent on every page load inflating nothing but hammering the DB. Expected: count 0 upserts, sent at most once per page per device per day (localStorage guard). Checked in Task 5 live verification.
5. A non-admin hitting `/usage`. Expected: 403. Checked in Task 5.

---

### Task 1: Server: table, sanitising and ingest endpoint

**Files:**
- Create: `filebrowser/usage.go`
- Create: `filebrowser/usage_test.go`
- Modify: `filebrowser/schema.go` (add table to `schema`)
- Modify: `filebrowser/routes.go` (register route)
- Modify: `filebrowser/main.go` (retention goroutine)

**Interfaces:**
- Produces:
  - Table `ui_usage(day DATE NOT NULL, page TEXT NOT NULL, control TEXT NOT NULL, device TEXT NOT NULL, count BIGINT NOT NULL DEFAULT 0, PRIMARY KEY(day, page, control, device))`
  - `type usageBatch struct { Page string; Device string; Counts map[string]int }` (JSON: `page`, `device`, `counts`)
  - `func usagePageKey(path string) string`
  - `func cleanUsageControl(s string) (string, bool)`
  - `func parseUsageBatch(body []byte) (usageBatch, error)` returns a sanitised batch
  - `func (a *App) handleUsagePost(w http.ResponseWriter, r *http.Request)` on `POST /api/usage`

- [ ] **Step 1: Write failing tests in `usage_test.go`**

```go
func TestUsagePageKey(t *testing.T) {
	cases := map[string]string{
		"/browse": "/browse", "/playlists/12": "/playlists/:id",
		"/users/3": "/users/:id", "/folder/play?file=x": "/folder/play",
		"": "/", "/a/" + strings.Repeat("x", 200): "/a/" + strings.Repeat("x", 77), // capped at 80 runes
	}
	for in, want := range cases { if got := usagePageKey(in); got != want { t.Errorf("%q: got %q want %q", in, got, want) } }
}

func TestCleanUsageControl(t *testing.T) {
	ok := map[string]string{"  Play\n  next ": "Play next", "Delete 3 files": "Delete # files",
		strings.Repeat("a", 100): strings.Repeat("a", 60)}
	for in, want := range ok { got, good := cleanUsageControl(in); if !good || got != want { t.Errorf("%q: got %q,%v", in, got, good) } }
	for _, bad := range []string{"", "   ", "/home/rxiao/x.mp4", "a\x1b[31m/b"} {
		if _, good := cleanUsageControl(bad); good { t.Errorf("%q should be rejected", bad) }
	}
}

func TestParseUsageBatch(t *testing.T) {
	b, err := parseUsageBatch([]byte(`{"page":"/playlists/4","device":"phone","counts":{"Play":3,"x":-2,"big":5000,"/etc/p":1}}`))
	// err nil; b.Page "/playlists/:id"; b.Counts == {"Play":3,"x":0,"big":1000}  (negatives→0, cap 1000, path names dropped)
	_, err = parseUsageBatch([]byte(`{"device":"tablet","counts":{}}`)) // err != nil (bad device)
	_, err = parseUsageBatch([]byte(`not json`))                         // err != nil
	// 500 distinct keys → only the first 200 (sorted by name) kept
}
```

- [ ] **Step 2: Run** `cd filebrowser && go test -run 'Usage' ./...`. Expected: FAIL (undefined functions).

- [ ] **Step 3: Implement in `usage.go`.**
  - `usagePageKey`: strip query, replace path segments of all digits with `:id`, empty becomes `/`, cap at 80 runes.
  - `cleanUsageControl`: drop control chars, collapse whitespace, trim, replace digit runs with `#`, cap at 60 runes. Reject empty strings and anything containing `/`.
  - `parseUsageBatch`: device must be `phone` or `desktop`. Clamp counts to 0..1000 and keep at most 200 keys, sorted. Keys that clean to the same name are merged by summing.
  - `handleUsagePost`: read at most 32 KiB through `io.LimitReader` and return 400 on a parse error. Send one `pgx.Batch` of `INSERT INTO ui_usage (day,page,control,device,count) VALUES (CURRENT_DATE,$1,$2,$3,$4) ON CONFLICT (day,page,control,device) DO UPDATE SET count = ui_usage.count + EXCLUDED.count`, then return 204.
  - Add the `CREATE TABLE IF NOT EXISTS ui_usage …` to the `schema` const.
  - Register `mux.HandleFunc("POST /api/usage", a.handleUsagePost)` next to `/api/client-log`.
  - In `main.go`, add a goroutine that runs `DELETE FROM ui_usage WHERE day < CURRENT_DATE - 365` at startup, then every 24 h (same style as the session purge).

- [ ] **Step 4: Run** `go test ./... && go vet ./...`. Expected: PASS, no vet output.

- [ ] **Step 5: Commit** `filebrowser: record button usage counts (POST /api/usage)`, with `git add -- filebrowser/usage.go filebrowser/usage_test.go filebrowser/schema.go filebrowser/routes.go filebrowser/main.go`.

### Task 2: Server: admin Usage page

**Files:**
- Create: `filebrowser/templates_usage.go` (`usageTmpl`; Task 3 adds `usageJS` here too)
- Modify: `filebrowser/usage.go`, `filebrowser/usage_test.go`, `filebrowser/types.go`, `filebrowser/templates_engine.go` (`add("usage", usageTmpl)`), `filebrowser/templates_theme.go` (nav link), `filebrowser/routes.go`

**Interfaces:**
- Consumes: the `ui_usage` table from Task 1.
- Produces:
  - `type UsageRow struct { Page, Control string; D7, D30, D90, Phone30, Desktop30 int64; LastUsed string /* YYYY-MM-DD, "" if never */ }`
  - `type UsageGroup struct { Page string; Rows []UsageRow; Total30 int64 }`
  - `type UsagePage struct { ActiveTab string; IsAdmin bool; Groups []UsageGroup }`
  - `func groupUsageRows(rows []UsageRow) []UsageGroup`
  - `func (a *App) handleUsagePage(w, r)` on `GET /usage`

- [ ] **Step 1: Write failing test** `TestGroupUsageRows`. Input rows `/browse` (D30 5), `/browse` (D30 0), `/stats` (D30 9). Expected: 2 groups ordered by Total30 descending (`/stats` first, then `/browse`). Rows keep their input order, and `/browse` has Total30 5. The existing `TestInitTemplatesParses` must still pass with `usage` added.

- [ ] **Step 2: Run** `go test -run 'GroupUsage|InitTemplates' ./...`. Expected: FAIL.

- [ ] **Step 3: Implement.**
  - Query:
    `SELECT page, control, SUM(count) FILTER (WHERE day > CURRENT_DATE-7), … -30, … -90, SUM(count) FILTER (WHERE device='phone' AND day > CURRENT_DATE-30), … 'desktop' …, COALESCE(to_char(MAX(day) FILTER (WHERE count>0),'YYYY-MM-DD'),'') FROM ui_usage GROUP BY page, control ORDER BY page, 4 DESC, 5 DESC, control`
    with the sums wrapped in `COALESCE(…,0)`.
  - The handler returns 403 for non-admins.
  - The template copies the Stats page layout (`h2` + `summary` + `.stats-panel` per group). Columns: Control | 7d | 30d | 90d | Phone 30d | Desktop 30d | Last used. A row with D90 = 0 is dimmed (`opacity:.5`); "Last used" shows "never" when empty.
  - Add the admin nav link `{{if .IsAdmin}}<a href="/usage" …>Usage</a>{{end}}` after Torrents.

- [ ] **Step 4: Run** `go test ./... && go vet ./...`. Expected: PASS.

- [ ] **Step 5: Commit** `filebrowser: admin Usage page`.

### Task 3: Client: auto-capture script

**Files:**
- Modify: `filebrowser/templates_usage.go` (add `const usageJS`), `filebrowser/templates_theme.go` (append `` ` + usageJS + ` `` next to `vrJS` before `</body>`)

**Interfaces:**
- Consumes: `POST /api/usage` body `{"page","device","counts":{name:n}}` (Task 1).
- Produces: global `window.fbTrack(name: string)` for Task 4, and `fbControlName(el) -> string|null`.

Naming rules for `fbControlName(el)`. These are the decisions; the body is yours:
1. Find the control with `el.closest('button, a[href], [role=button], input[type=checkbox], input[type=radio], select, [onclick]')`. If none is found, the press isn't counted.
2. `data-track` attribute, if present, wins.
3. `<a>`: `link:` + the href's pathname, without the query (so file and folder links collapse to `link:/browse`, `link:/file`).
4. `button`, `[role=button]`, `input`, `select`: `aria-label`, else `title`, else visible text, else `id`.
5. Any other `[onclick]` element: the first function name in the onclick attribute, with `()` appended (e.g. `openPreview()`), else `id`. **Never** its text or title, because file rows carry file names there.

Behaviour:
- Count clicks with `document.addEventListener('click', …, true)` and dropdown changes with a `change` listener.
- Keep counts in memory. Every 10 s, and on `pagehide` and on `visibilitychange` to hidden, `sendBeacon('/api/usage', JSON)` if anything is pending.
- **Inventory:** on `DOMContentLoaded`, name every matching element in the DOM and send each with count 0. Do this once per (page, device, day), guarded by the localStorage key `fbUsageInv:<pathname>:<device>:<YYYY-MM-DD>`.

- [ ] **Step 1: Write failing JS check.** Create `filebrowser/verify/usage-names.mjs`. It loads `usageJS` extracted from the Go file into a jsdom-free stub: a minimal fake `el` with `closest`, `getAttribute`, `tagName` and `textContent`. It asserts:
  - `<a href="/browse?dir=/x">Foo</a>` gives `link:/browse`
  - `<div onclick="openPreview('/a/b.mp4')">b.mp4</div>` gives `openPreview()`
  - `<button title="Delete">×</button>` gives `Delete`
  - `data-track="close-preview"` gives `close-preview`

  Run it with the nix-store node: `node verify/usage-names.mjs`. Expected: FAIL (script missing).

  Simpler alternative if stubbing gets awkward: run the same four assertions in Task 5's Playwright session instead, using `page.evaluate`, and skip this file. Either is acceptable. State which one you chose in the commit message.

- [ ] **Step 2: Implement `usageJS`** following the rules above.

- [ ] **Step 3: Run the check.** Expected: PASS. Then run `go test ./...` (template still parses).

- [ ] **Step 4: Commit** `filebrowser: auto-capture control presses on every page`.

### Task 4: Shortcuts, swipes, lock-screen controls, ambiguous names

**Files:** Modify `filebrowser/templates_theme.go`, plus whichever `templates_*.go` file holds the ambiguous buttons.

**Interfaces:** Consumes `fbTrack(name)` from Task 3. Always call it guarded: `window.fbTrack && fbTrack('…')`.

- [ ] **Step 1: Add these `fbTrack` calls:**

| Location | Name |
|---|---|
| Photo modal keydown (~`templates_theme.go:1349`): Escape | `key:Escape close-preview` |
| Same handler: ArrowLeft | `key:ArrowLeft photo` |
| Same handler: ArrowRight | `key:ArrowRight photo` |
| Photo swipe (~:1117) | `swipe:photo-next` / `swipe:photo-prev` |
| Search-panel Escape (~:1514) | `key:Escape close-search` |
| Browse Escape (`templates_browse.go:451`) | `key:Escape close-menu` |
| Each media-session action (~:854) | `lockscreen:<action>` (`play`, `pause`, `previoustrack`, `nexttrack`, `seekbackward`, `seekforward`) |

  Keys and the photo viewer only count when they actually do something (e.g. an arrow key while the modal is open). For the media-session actions, wrap each handler: `function(d){ fbTrack('lockscreen:play'); return h(d); }`.

- [ ] **Step 2: Add `data-track` where the auto name is ambiguous.** At minimum: the `×` close spans (`close-preview`, `close-modal-…`) and the search filter chips (`search-filter-all|video|audio|photo`). Then find others: `grep -n 'title=""\|>&times;<\|>×<' templates_*.go`. If two buttons on one page would end up with the same name, give them distinct ones.

- [ ] **Step 3: Run** `go test ./... && go vet ./...`. Expected: PASS.

- [ ] **Step 4: Commit** `filebrowser: count shortcuts, swipes and lock-screen controls`.

### Task 5: Live verification, version bump, push

**Files:** Modify `flake.nix` (version only). Temporary `filebrowser/zz_usage_live_test.go` is deleted before commit.

- [ ] **Step 1: Start a throwaway Postgres** (proven recipe):
  - `nix shell --inputs-from .. nixpkgs#postgresql`
  - `initdb -D $SCRATCH/pg/data -U fbtest --auth=trust`
  - `pg_ctl -D … -o "-c unix_socket_directories='' -c listen_addresses=127.0.0.1 -p 55432" -w start`
  - `createdb -h 127.0.0.1 -p 55432 -U fbtest fbtest`

- [ ] **Step 2: Run the binary against it.**
  - `go build -o $SCRATCH/fb .`
  - Run it with `FB_DB_DSN` (check the env name in `main.go`) pointing at the scratch DB and `FB_LISTEN=127.0.0.1:18094`. The first-user bootstrap creates an admin; also create a non-admin user.

- [ ] **Step 3: Check it with Playwright** (nix-store chromium/node, as in the mobile-verification recipe). Do this as a desktop profile and as a Pixel-9 profile:
  - Load `/browse`, click 3 known controls, open and close the preview, then navigate away.
  - `SELECT page, control, device, count FROM ui_usage ORDER BY 1,2`
  - Expected: the clicked names, with the right device. Inventory rows have count 0, and no row contains `/` or a file name.
  - Reload `/browse`: the inventory is not resent (no new zero rows, no extra requests in the network log).
  - `/usage` as admin returns 200 and shows the groups. As the non-admin it returns 403.
  - `curl -X POST --data 'junk'` returns 400. A 10k-key body leaves ≤200 rows. Neither causes a 500.
  - Run `initSchema` twice and confirm it's idempotent.
  - Stop Postgres and delete the temp files.

- [ ] **Step 4: Bump the version.**
  - Edit `version = "1.39.2"` to `"1.40.0"` in the filebrowser `makeGoService` call.
  - Stage only that hunk with `git diff -U3 flake.nix`, then `git apply --cached`.
  - `git checkout-index -a --prefix=$SCRATCH/staged/` and run `nix eval path:$SCRATCH/staged#nixosConfigurations.athena.config.systemd.services.filebrowser.serviceConfig.ExecStart`. Expected: it evaluates, and the store path contains `1.40.0`.

- [ ] **Step 5: Commit and push.**
  - `filebrowser: v1.40.0 — button usage tracking`
  - `git push origin main`
  - Deploying is the user's step on athena: `git pull && sudo nixos-rebuild switch --flake .#athena`. First check `git log origin/main..HEAD` on athena is empty.
