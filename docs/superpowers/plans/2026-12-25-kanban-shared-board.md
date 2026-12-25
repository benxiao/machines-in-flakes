# Kanban shared board Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Turn the kanban app into a shared work board for the user and Claude: assignee, type, swimlanes, Claude's API access with session stamps, Markdown with photos, recurring cards, and the shared warm look.

**Architecture:** Extract the card/comment/move logic from `kanban/main.go` into a store layer (`store.go`) that both the web handlers and a new JSON API (`api.go`) call, so recurrence and stamps behave the same from both. Schema changes are additive migrations (`schema.go`). `kanban-mcp` stops opening the database and becomes a thin client of the JSON API, packaged in the flake for wotan.

**Tech Stack:** Go 1.22, net/http ServeMux patterns, html/template, pgx/v5 + PostgreSQL 16, goldmark (new), mcp-go (kanban-mcp), Nix flake (`makeGoService`, `buildGoModule`).

**Spec:** `docs/superpowers/specs/2026-12-25-kanban-shared-board-design.md`

## Global Constraints

- Work in a git worktree on branch `kanban-shared-board` (`git worktree add ../mif-kanban -b kanban-shared-board`); the main checkout is shared with other sessions. Commit by path: `git commit -m "kanban: ..." -- <paths>`. End every commit message with the two attribution lines from the session (Co-Authored-By / Claude-Session).
- Commit messages are prefixed by component: `kanban:`, `kanban-mcp:`, `flake:`.
- Versions live only in `flake.nix` (`makeGoService { pname = "kanban"; version = ... }`): 0.1.0 → 0.2.0 (Task 3), 0.3.0 (Task 4), 0.4.0 (Task 6), 0.5.0 (Task 7).
- New Go deps change `vendorHash`: set `vendorHash = "";`, run the build, copy the `got:` hash. Never `null`. kanban stops sharing fpv-manager's hash once goldmark is added (Task 6).
- Schema changes: additive, idempotent, in the existing `DO $$ BEGIN ... EXCEPTION WHEN duplicate_column THEN NULL; END $$;` style. Existing rows keep working.
- No hardcoded colours in templates: every colour is `var(--role)` from `palette` in `theme.go` (same roles and values as `fpv-manager/theme.go`).
- Adding a card needs only a title: defaults assignee = the single human (web) or as given (API), kind = `task`, lane = the lane it was added in, no due date.
- Markdown never renders raw HTML.
- Tests never touch the live DB. DB tests run only when `KANBAN_TEST_DSN` is set and contains `dbname=kanban_test`; otherwise `t.Skip`.
- Throwaway Postgres for DB tests and manual checks (scratchpad path `$S`):
  `initdb -A trust -D $S/pg && pg_ctl -D $S/pg -o "-p 5499 -h 127.0.0.1 -k $S/pg" -l $S/pg.log start && createdb -h 127.0.0.1 -p 5499 kanban_test`;
  `export KANBAN_TEST_DSN="host=127.0.0.1 port=5499 dbname=kanban_test user=$USER sslmode=disable"`. Postgres binaries via `nix shell nixpkgs#postgresql_16`.
- Deploying (merge to main, `nixos-rebuild switch` on athena, `claude mcp add`) is the user's call: stop at each **Release checkpoint** and ask.

## Review Focus

1. Clearing a card's due date (today `UPDATE ... due_date=NULL WHERE id=$2` passes one argument and silently fails) → the date clears. Test in Task 2.
2. A recurring card dragged Done → BackLog → Done again → no second copy. Test in Task 7.
3. A working directory with spaces or a single quote → the copied resume command is still one safe shell command. Test in Task 4.
4. Markdown containing `<script>`, an `onerror` image, or a `javascript:` link; an uploaded SVG → nothing executes; only jpeg/png/gif/webp are served inline. Tests in Task 6.
5. Deleting a lane that holds cards → the cards move to "No lane" and stay visible. Test in Task 3.

---

### Task 1: Schema migration and test harness

**Files:**
- Create: `kanban/schema.go` (move `schema` const out of `main.go`, add migrations), `kanban/testdb_test.go`, `kanban/schema_test.go`
- Modify: `kanban/main.go` (remove `schema`; `initSchema` stays and runs `schema` then `seed`)

**Interfaces:**
- Produces: tables/columns below; `func newTestApp(t *testing.T) *App` (fresh schema per test: `DROP SCHEMA public CASCADE; CREATE SCHEMA public;` then `initSchema`; refuses DSNs without `dbname=kanban_test`); `func (a *App) seed(ctx context.Context) error`.
- New schema:
  - `lanes(id SERIAL PK, board_id INT NOT NULL REFERENCES boards(id) ON DELETE CASCADE, name TEXT NOT NULL, position INT NOT NULL DEFAULT 0, created_at TIMESTAMPTZ NOT NULL DEFAULT NOW())`
  - `cards`: `assignee_id INT REFERENCES users(id) ON DELETE SET NULL`, `kind TEXT NOT NULL DEFAULT 'task' CHECK (kind IN ('bug','feature','task'))`, `lane_id INT REFERENCES lanes(id) ON DELETE SET NULL`, `repeat_days INT CHECK (repeat_days IS NULL OR repeat_days > 0)`, `repeat_from INT REFERENCES cards(id) ON DELETE SET NULL`, `session_id TEXT NOT NULL DEFAULT ''`, `session_cwd TEXT NOT NULL DEFAULT ''`, `session_url TEXT NOT NULL DEFAULT ''`
  - `comments`: `session_id`, `session_cwd`, `session_url` (same definitions)
- `seed` (idempotent): user `Claude` kind `agent` if no agent named Claude; if exactly one human exists, set `assignee_id` to them on cards where it is NULL **only on the first run** (guard with a `kanban_meta(key TEXT PK, value TEXT)` row `assignee_backfill=done`); lanes `Balance bot, Arm bot, FPV, Athena, Home` (positions 1000..5000) on the default board if it has no lanes.
- Default board: `func (a *App) defaultBoardID(ctx context.Context) (int, error)` — board named `$KANBAN_DEFAULT_BOARD` if set, else the oldest board; error if none. `App` gains `defaultBoard string` read in `main()`.

- [ ] **Step 1: Write failing tests** in `schema_test.go`:
  `TestSchemaIdempotent` (run `initSchema` twice, no error); `TestSeedCreatesClaudeAndLanes` (one board "Ran", one human: after seed, exactly one agent user named Claude, lanes named `[Balance bot Arm bot FPV Athena Home]` in order); `TestSeedBackfillsAssigneeOnce` (existing card gets the human as assignee; then set it NULL, re-run seed, still NULL); `TestDefaultBoard` (env unset → oldest; `KANBAN_DEFAULT_BOARD=Second` → that one).
- [ ] **Step 2:** `cd kanban && go test ./...` with `KANBAN_TEST_DSN` set → FAIL (undefined `newTestApp`/`seed`).
- [ ] **Step 3:** Implement `schema.go`, `seed`, `defaultBoardID`, `newTestApp`.
- [ ] **Step 4:** `go test ./...` → PASS; without `KANBAN_TEST_DSN` → tests SKIP, build OK.
- [ ] **Step 5:** Commit `kanban: schema for lanes, assignee, type, repeat, session stamps`.

### Task 2: Store layer shared by web and API

**Files:**
- Create: `kanban/store.go`, `kanban/store_test.go`
- Modify: `kanban/main.go` (handlers `handleCardCreate`, `handleMove`, `handleCommentCreate`, `handleCardFieldUpdate`, `handleCardView`, `handleBoardView` call the store; `Card` gains `AssigneeID *int, AssigneeName string, Kind string, LaneID *int, LaneName string, RepeatDays *int, SessionID, SessionCwd, SessionURL string`; `Comment` gains the three session fields)

**Interfaces:**
- Consumes: Task 1 schema, `defaultBoardID`.
- Produces:
  - `type Stamp struct{ SessionID, Cwd, URL string }`
  - `type NewCard struct{ ColumnID int; LaneID *int; Title, Description, Kind string; AssigneeID, CreatedByID, LabelID *int; Due *time.Time; RepeatDays *int; Stamp Stamp }`
  - `func (a *App) createCard(ctx context.Context, nc NewCard) (int, error)` — appends at the bottom of its column/lane; empty `Kind` → `task`; bad kind → `errBadValue`; empty title → `errBadValue`.
  - `func (a *App) moveCard(ctx context.Context, cardID, columnID int, laneID *int, beforeID int) error` — existing reorder algorithm, now also sets `lane_id`; `beforeID` 0 = end. (Task 7 adds recurrence here.)
  - `func (a *App) addComment(ctx context.Context, cardID int, userID *int, body string, st Stamp) (int, error)` — empty body → `errBadValue`.
  - `func (a *App) updateCardField(ctx context.Context, cardID int, field, value string) error` — fields `title, description, due_date, label_id, assignee_id, kind, lane_id`; empty value clears nullable fields; unknown field → `errBadField`; unparsable → `errBadValue`. `created_by` is no longer editable.
  - `func (a *App) humanUserID(ctx context.Context) (*int, error)` (the single human, nil if 0 or >1) and `func (a *App) agentUserID(ctx context.Context) (int, error)` (Claude).
  - `func (a *App) boardData(ctx context.Context, boardID int) (BoardViewPage, error)` with `BoardViewPage{Board Board; Columns []Column; Lanes []LaneRow}`, `LaneRow{Lane Lane; Cells []Cell}` (one `Cell` per column, in column order), `Cell{ColumnID int; Cards []Card}`, `Lane{ID int; Name string; Position int}`; a trailing `LaneRow` with `Lane.ID == 0`, name "No lane", only if it has cards. Until Task 3 replaces the board template, `boardData` also fills `Columns[i].Cards` (all lanes merged, by position) so the old template keeps working.
  - `func (a *App) cardData(ctx context.Context, cardID int) (CardViewPage, error)` (adds `Lanes []Lane`, latest `Stamp` from card or newest stamped comment as `LatestStamp Stamp`).
  - `var errBadField, errBadValue = errors.New("unknown field"), errors.New("bad value")`
- Web attribution: web-created cards `created_by` = `humanUserID`, default assignee = same; web comments by `humanUserID` (drop the anonymous/user picker).

- [ ] **Step 1: Write failing tests** in `store_test.go`: `TestCreateCardDefaults` (kind `task`, appended last); `TestCreateCardRejectsBadKind`; `TestMoveCardSetsLaneAndOrder` (move into another column+lane before a given card → positions in order, `lane_id` set); `TestClearDueDate` (set `2026-12-31`, then `""` → `due_date IS NULL`); `TestUpdateUnknownField` (`errBadField`); `TestBoardDataLanes` (two lanes, one laneless card → 3 rows, last is "No lane"; with no laneless cards → 2 rows); `TestCardDataLatestStamp` (comment stamped after card → its stamp wins).
- [ ] **Step 2:** `go test ./...` → FAIL.
- [ ] **Step 3:** Implement `store.go`; rewire the handlers.
- [ ] **Step 4:** `go test ./...` → PASS; `go vet ./...` clean.
- [ ] **Step 5:** Commit `kanban: store layer; web uses it; fix clearing due date`.

### Task 3: Warm look, lanes on the board, assignee and type (release 0.2.0)

**Files:**
- Create: `kanban/theme.go` (palette copied from `fpv-manager/theme.go`, `paletteCSS`, `handleFont`), `kanban/theme_test.go` (adapt `TestPaletteContrast`, `TestTemplatesUseOnlyPaletteColours`, `TestFontsServed`), `kanban/static/fonts/` (copy `inter.woff2`, `eb-garamond.woff2` and both LICENSE files from `fpv-manager/static/fonts/`), `kanban/templates.go` (move `css`, all `*Tmpl`, `initTemplates`, `render` out of `main.go`), `kanban/lanes.go` (lane handlers), `kanban/lanes_test.go`, `kanban/DESIGN.md`
- Modify: `kanban/main.go` (routes), `flake.nix` (kanban `version = "0.2.0"`)

**Interfaces:**
- Consumes: Task 2 `boardData`, `cardData`, `updateCardField`, `moveCard`.
- Produces routes: `GET /static/fonts/{name}`; `POST /boards/{id}/lanes` (form `name`), `POST /lanes/{id}/rename` (form `name`), `POST /lanes/{id}/delete`, `POST /lanes/{id}/move` (form `dir=up|down`); `POST /api/move` JSON gains `lane_id` (0 = no lane).
- Look: Inter body, EB Garamond page titles, `--role` colours only; follows device light/dark. Type chip colours: bug `bad`, feature `info`, task `muted`; overdue due date `bad`; assignee shown as initials chip (agent users marked with a small "AI" tag).
- Board: rows = lanes (header with name, card count, collapse toggle remembered in localStorage), columns across; drag-and-drop between any cell; "+ add" per cell creates a card in that column+lane. Phone (412 px wide): the board scrolls sideways inside its own container; the page itself does not overflow.
- Card view: assignee, type, lane selects (inline save via `updateCardField`); "Created by" shown read-only.

- [ ] **Step 1: Write failing tests**: theme tests above; `TestDeleteLaneKeepsCards` (lane with 2 cards deleted → both cards still exist with `lane_id NULL` and appear in the "No lane" row of `boardData`); `TestLaneMoveSwapsPosition`.
- [ ] **Step 2:** `go test ./...` → FAIL.
- [ ] **Step 3:** Implement theme, templates, lane handlers, board/card templates; write `DESIGN.md` (palette roles as in fpv-manager's, the lane board layout, chip colours).
- [ ] **Step 4:** `go test ./...` → PASS. Run the built binary against the throwaway DB (`KANBAN_LISTEN=:10192 KANBAN_DB_DSN=$KANBAN_TEST_DSN KANBAN_UPLOAD_DIR=$S/up`), Playwright (chromium from the nix store, `--no-sandbox`, `unset LD_LIBRARY_PATH`) screenshots of board and card at 1300 px and Pixel-7 size in light and dark; assert `document.documentElement.scrollWidth <= innerWidth` on the phone board. Read the screenshots.
- [ ] **Step 5:** Commit `kanban: warm look, swimlanes, assignee and type (0.2.0)` with `-- kanban flake.nix`.
- [ ] **Release checkpoint 0.2.0:** ask the user to review the screenshots and whether to merge + deploy now (they run `sudo nixos-rebuild switch --flake .#athena` on athena).

### Task 4: JSON API, session stamps, resume command (release 0.3.0)

**Files:**
- Create: `kanban/api.go`, `kanban/api_test.go`, `kanban/stamp.go`, `kanban/stamp_test.go`
- Modify: `kanban/main.go` (routes), templates in `kanban/templates.go` (stamp box on card view, "AI" marker on stamped comments), `flake.nix` (0.3.0)

**Interfaces:**
- Consumes: Task 2 store functions, `defaultBoardID`, `agentUserID`, `humanUserID`.
- Produces:
  - `func resumeCommand(cwd, sessionID string) string` → `cd '<cwd>' && claude --resume <id>`; single quotes in `cwd` escaped as `'\''`; empty session → `""`; session IDs not matching `^[A-Za-z0-9_-]+$` → `""`.
  - Routes (JSON in/out, errors as `{"error": "..."}` with 400/404):
    - `GET /api/v1/boards` → `[{id,name}]`
    - `GET /api/v1/boards/{id}` (`default` accepted as id) → `{board:{id,name}, columns:[{id,name}], lanes:[{id,name}], cards:[Card JSON]}`
    - `GET /api/v1/cards/{id}` → Card JSON + `comments:[{id,user,user_kind,body,created_at,session}]` + `attachments:[{id,name,url,mime}]`
    - `POST /api/v1/cards` body `{board_id?, column?, lane?, title, description?, kind?, assignee?, due?, repeat_days?, label?, session_id?, cwd?, session_url?}` → `{id,url}`; `column`/`lane`/`label` accept a name (case-insensitive) or id; `column` defaults to the board's first column; `assignee` accepts `"me"`/`"user"` (the human), `"claude"`, or a user name; unknown names → 400 listing valid names. `created_by` = Claude.
    - `PATCH /api/v1/cards/{id}` body: any of `title, description, kind, assignee, due, lane, label, repeat_days, column` (column → `moveCard` to the end of the target cell) → updated Card JSON.
    - `POST /api/v1/cards/{id}/comments` `{body, session_id?, cwd?, session_url?}` → `{id}`; author = Claude.
    - `POST /api/v1/cards/{id}/attachments` (multipart `file`) → `{id,url,markdown}`.
    - `GET /api/v1/summary` → `{claude_open:[Card], blocked_answered:[Card], user_overdue:[Card]}`: claude_open = assignee Claude and column ≠ done; blocked_answered = column blocked and newest human comment newer than `max(newest Claude comment, card created_at)`; user_overdue = assignee the human, due < today, column ≠ done.
  - Card JSON: `{id,title,description,kind,column,lane,assignee,created_by,due,overdue,repeat_days,label,url,session:{id,cwd,url,resume}}`.
  - `func columnRole(name string) string` → `"done"`, `"blocked"` or `""` (case-insensitive, trimmed); used by summary and Task 7.

- [ ] **Step 1: Write failing tests**: `TestResumeCommandQuoting` (`/home/r/my proj` → `cd '/home/r/my proj' && claude --resume abc-1`; `/tmp/it's` → `cd '/tmp/it'\''s' && claude --resume abc-1`; session `x;rm -rf ~` → `""`); `TestColumnRole`; API tests via `httptest` on `newTestApp`: `TestAPICreateByLaneName` (lane "fpv" resolves to FPV, created_by Claude, stamp stored); `TestAPICreateUnknownLane` (400, error lists lanes); `TestAPIPatchMovesColumn`; `TestAPICommentStamp`; `TestAPISummary` (one card per bucket, plus one Blocked card whose last comment is Claude's → not in blocked_answered).
- [ ] **Step 2:** FAIL. **Step 3:** implement. **Step 4:** PASS; card view shows the stamp with a copy button (check with Playwright on the throwaway instance).
- [ ] **Step 5:** Commit `kanban: JSON API, session stamps, resume command (0.3.0)`.

### Task 5: kanban-mcp over HTTP, packaged for wotan

**Files:**
- Create: `kanban-mcp/client.go`, `kanban-mcp/client_test.go`
- Delete: `kanban-mcp/db.go`
- Modify: `kanban-mcp/tools.go`, `kanban-mcp/main.go` (`KANBAN_URL`, default `http://athena:10092`), `kanban-mcp/go.mod` (drop pgx), `flake.nix` (package `kanban-mcp` with `buildGoModule`, `CGO_ENABLED = 0`, in wotan's `environment.systemPackages`, own `vendorHash`)

**Interfaces:**
- Consumes: Task 4 API.
- Produces MCP tools: `list_boards`, `list_board` (board_id optional = default), `get_card`, `create_card` (title required; optional column, lane, kind, assignee, due, repeat_days, label, description, session_id, cwd, session_url), `update_card` (card_id + any PATCH field), `move_card` (card_id, column, optional lane), `add_comment` (card_id, body, session fields), `list_labels`, `list_users`, `board_summary`. Tool descriptions tell the agent to always pass `session_id` and `cwd` when it knows them.

- [ ] **Step 1: Write failing tests**: `TestCreateCardSendsStamp` (httptest server records the request; tool call with session fields → JSON body contains them); `TestToolErrorSurfaced` (server 400 `{"error":"unknown lane"}` → tool result is an error containing "unknown lane").
- [ ] **Step 2:** `cd kanban-mcp && CGO_ENABLED=0 go test ./...` → FAIL. **Step 3:** implement. **Step 4:** PASS; `nix build .#nixosConfigurations.wotan.config.system.build.toplevel --dry-run` evaluates (first with `vendorHash = ""` to get the hash).
- [ ] **Step 5:** Commit `kanban-mcp: talk to the kanban JSON API; build it for wotan`.
- [ ] **Release checkpoint 0.3.0:** ask the user to merge + deploy athena; then switch wotan (announced flake change, allowed: `sudo -n nixos-rebuild switch --flake .#wotan`) and, with the user's OK, register: `claude mcp add kanban -- kanban-mcp`. Verify `board_summary` from this session against the live board (read-only).

### Task 6: Markdown with toolbar and photos (release 0.4.0)

**Files:**
- Create: `kanban/markdown.go`, `kanban/markdown_test.go`, `kanban/editor.go` (toolbar JS/CSS as template consts)
- Modify: `kanban/go.mod`/`go.sum` (add `github.com/yuin/goldmark`), templates (description and comments rendered; Edit toggles the textarea with toolbar), `handleAttachmentUpload` (JSON response when `Accept: application/json`), `handleAttachmentServe` (inline for safe images), `flake.nix` (0.4.0, kanban gets its own `vendorHash`)

**Interfaces:**
- Produces: `func renderMarkdown(src string) template.HTML` — goldmark with `extension.GFM` and `html.WithHardWraps()`, **without** `html.WithUnsafe()`; `func inlineImageMIME(mime string) bool` → true only for `image/jpeg`, `image/png`, `image/gif`, `image/webp`. Upload JSON: `{id,url,markdown}` with `markdown` = `![<original name>](/attachments/<id>)`.
- Toolbar: Bold, Size (H1/H2/H3), List, Link, Photo; paste or drop of an image on the textarea uploads it and inserts the Markdown at the cursor. On the new-card page the Photo button is hidden (no card id yet); photos are added after creating.

- [ ] **Step 1: Write failing tests**: `TestMarkdownNoRawHTML` (`<script>alert(1)</script>` → output has no `<script`); `TestMarkdownNoJSLinks` (`[x](javascript:alert(1))` → no `javascript:`); `TestMarkdownImgOnerror` (`<img src=x onerror=alert(1)>` → no `onerror`); `TestMarkdownHardWraps` (`a\nb` → contains `<br`); `TestMarkdownAttachmentImage` (`![p](/attachments/3)` → `<img src="/attachments/3"`); `TestInlineImageMIME` (`image/svg+xml` false, `image/png` true); `TestServeSVGAsDownload` (uploaded SVG served with `Content-Disposition: attachment`).
- [ ] **Step 2:** FAIL. **Step 3:** implement. **Step 4:** PASS; Playwright on the throwaway instance: paste an image into a comment, see it render; phone screenshot of a card with a heading, bold text and a photo.
- [ ] **Step 5:** Commit `kanban: Markdown descriptions and comments with toolbar and photos (0.4.0)`.
- [ ] **Release checkpoint 0.4.0.**

### Task 7: Recurring cards (release 0.5.0)

**Files:**
- Create: `kanban/recur.go`, `kanban/recur_test.go`
- Modify: `kanban/store.go` (`moveCard`, `updateCardField` gains `repeat_days`), card view template (a "Repeat every [ ] days" field), `kanban/api.go` (already accepts `repeat_days`), `flake.nix` (0.5.0)

**Interfaces:**
- Consumes: `columnRole`, `moveCard`, `createCard`.
- Produces: `func nextDue(done time.Time, repeatDays int) time.Time` — the calendar date `repeatDays` after `done`'s date in `Australia/Melbourne`, at midnight. In `moveCard`: when the destination column's role is `done`, the source column's role is not `done`, the card has `repeat_days`, and no card has `repeat_from = this card`, create a copy (title, description, kind, lane, assignee, label, repeat_days, `repeat_from = id`, created_by = original's) at the end of the board's first column in the same lane, due `nextDue(now, repeat_days)`. Card view shows "repeats every N days" on cards and the board chip.

- [ ] **Step 1: Write failing tests**: `TestNextDue` (`2026-12-25 23:30` Melbourne + 3 → `2026-12-28`; across the DST change `2027-04-03` + 1 → `2027-04-04`); `TestRepeatSpawnsCopy` (card repeat 3 moved to Done → one new card in BackLog, same lane, due today+3); `TestRepeatNoDuplicateOnRedrag` (Done → BackLog → Done → still exactly one copy); `TestRepeatReorderInsideDone` (moving within Done creates nothing); `TestNonRepeatingMovesNothing`.
- [ ] **Step 2:** FAIL. **Step 3:** implement. **Step 4:** PASS.
- [ ] **Step 5:** Commit `kanban: recurring cards (0.5.0)`.

### Task 8: Docs

**Files:**
- Modify: `CLAUDE.md` (kanban row: lanes/assignee/API; `kanban-mcp` now built by the flake for wotan and talks to `KANBAN_URL`, no database), `kanban/DESIGN.md` (editor, recurrence)

- [ ] **Step 1:** Update both; `nix flake check` evaluates.
- [ ] **Step 2:** Commit `kanban: docs for the shared board` with `-- CLAUDE.md kanban/DESIGN.md`.
- [ ] **Release checkpoint 0.5.0:** ask to merge + deploy. Afterwards (separate, with the user): move `memory/project_todo.md` items onto the board and update `memory/feedback_tasks_to_kanban.md` to use the MCP tools.
