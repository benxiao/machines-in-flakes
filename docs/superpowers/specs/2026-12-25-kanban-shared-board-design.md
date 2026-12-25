# Kanban: a shared work board for the user and Claude

Date: 2026-12-25. Service: `kanban/` (athena, port 10092, Postgres db `kanban`), MCP server `kanban-mcp/`.

## Intent

The user's main to-do list, shared with Claude. A nicer to-do list first, a tracker second:
"a really simple Jira without the additional bullshit".

- The user adds tickets whenever something comes up (bugs, features, chores, ideas).
- A session usually starts with the two of us looking at the board and choosing what to work on.
  While working, new ideas and problems turn up and become tickets at once (by either of us), so
  nothing lives only in a chat that ends.
- Work goes both ways. The user assigns cards to Claude; Claude assigns tasks to the user with a
  deadline (the user forgets tasks given in chat and wants to be reminded: see the memory rule
  "every task I give the user goes on the kanban").
- When Claude is stuck or needs something (a measurement, a decision, a photo), the card goes to
  **Blocked** with a comment saying exactly what is needed.
- Cards and comments must be easy to read on a phone: formatting and photos.
- Shape it further by using it: start small, fix and add as we find needs.

## Goals

1. **Assignee** on every card: a user (human, or the agent "Claude").
2. **Type** on every card: `bug`, `feature`, `task`.
3. **Swimlanes** = categories (e.g. Balance bot, Arm bot, FPV, Athena, Home): horizontal rows
   across the columns of a board. Lanes replace epics for now.
4. **Claude's work is traceable**: every card Claude creates and every comment Claude writes is
   stamped with the working directory and the Claude Code session ID (and the claude.ai session
   URL when there is one). The card shows the latest stamp with a copy button for
   `cd <dir> && claude --resume <session-id>`.
5. **Claude can use the board from any machine**: a small JSON API over HTTP, and `kanban-mcp`
   talks to that API (today it opens the database socket, which only exists on athena).
6. **Rich text**: descriptions and comments are Markdown, edited with a small toolbar (bold,
   heading sizes, list, link, photo). Pasting or dropping a photo uploads it and inserts it in
   place. Cards show the rendered result; an Edit button switches to the text.
7. **Recurring cards** (e.g. "water the plants every 3 days"): when such a card is moved to Done,
   a new copy appears, due N days after the day it was done.
8. **Same look as filebrowser / fpv-manager / stl-review**: the shared warm palette (coral primary
   `#b4583d` / `#cc785c`), Inter (and EB Garamond for page titles as in fpv-manager), following
   the device's light/dark setting. Palette roles in a `theme.go` as in fpv-manager, with its
   tests (no hardcoded colours in templates, contrast >= 4.5:1).

## Non-goals (for now)

- Epics / parent tickets (lanes cover grouping; revisit if a lane gets crowded).
- Fixed-calendar recurrence ("every Monday"); only "N days after done".
- Notifications, email, push.
- Claude waking up on its own to work cards; Claude picks up work in a conversation.
- A session-start hook that prints the board into every Claude session (noise in unrelated
  sessions). Claude reads the board on request through an MCP tool.
- Login / permissions. The app stays as today: no auth, LAN + tailnet only.

## Anti-goals (would make it a failure even if it works)

- Adding a ticket takes more than a title and Enter. Every new field has a default
  (assignee = the person adding it, type = task, lane = the lane it was added in, no due date).
- Jira overhead: workflows, required fields, story points, sprints, permission schemes.
- Losing existing cards, comments or attachments in the migration.
- Unsafe rendering: Markdown from anyone must not be able to inject HTML/script.

## Constraints

- Go service built by `makeGoService` in `flake.nix`, version set there (ldflags). New Go
  dependencies change `vendorHash` (kanban currently shares fpv-manager's hash; once kanban's
  deps differ it needs its own: set `vendorHash = ""`, rebuild, copy the `got:` hash).
- Deploying needs `nixos-rebuild switch` on athena, which the user runs.
- Schema changes are additive migrations in the existing `DO $$ ... $$` style; existing data keeps
  working (cards without assignee/type/lane get defaults).
- Uploads stay in `KANBAN_UPLOAD_DIR` (`/var/lib/kanban/uploads`) through the existing attachment
  table.
- Testing must not touch the live database: use a throwaway Postgres (the recipe used for
  stl-review/filebrowser: `initdb -A trust`, TCP on 127.0.0.1, `KANBAN_DB_DSN` pointing at it).
- `kanban-mcp` must keep building with `CGO_ENABLED=0`.

## Approaches considered (editor)

1. **Markdown + toolbar, rendered on the card (chosen by the user).** Stored as plain Markdown,
   which Claude writes naturally; rendered server-side by a Go Markdown library with raw HTML
   disabled; hard line breaks on, so existing plain-text descriptions render as they read today.
   Font size = heading levels. Cost: while editing you see `**bold**`, not bold.
2. Edit-in-place (contenteditable) storing sanitised HTML: nicest typing on a phone, but HTML
   storage needs a sanitiser and Claude's comments become HTML. Rejected for now; switching later
   keeps existing text (Markdown converts to HTML).
3. A full editor library (TipTap/Quill): a JS bundle and build step for bold and photos. Rejected.

## Decisions already made

- Lanes replace epics. Lanes belong to a board, ordered; a card has at most one lane; cards with
  none show in a "No lane" row at the bottom (hidden when empty).
- Blocked column = "stuck"; the convention is a comment saying what is needed, addressed to the
  user (no extra field).
- Recurrence: a card has an optional `repeat_days`. Moving it to the board's Done column creates a
  copy (title, description, type, lane, assignee, label, repeat) in the board's first column, due
  `done date + repeat_days`. The finished card stays in Done. Moving the copy back out of Done
  creates nothing.
- The agent user is "Claude" (kind `agent`), created by the migration if missing.
- Session stamps are stored per comment and on the card for its creation; the card view shows the
  most recent stamp (card or comment).
- Claude's to-do file (`memory/project_todo.md`) moves onto the board after this ships (one list,
  not two), as a separate step with the user.

## Existing data and how it migrates (checked on athena 2026-12-25)

The live database holds: 1 user ("Ran Xiao", human), 1 board ("Ran") with columns BackLog,
Refined, In Progress, Review, Done, Blocked, 1 label ("Drone"), 1 card. So:

- **`created_by` becomes a real creator stamp**, set by the system (web = the user, API = Claude),
  no longer editable. The new `assignee_id` is the editable "whose card is this". The existing
  card gets assignee = Ran Xiao. *(my call)*
- **The user is the only human.** Web actions (new cards, comments) are attributed to the single
  human user; no "who am I" picker. If a second human is ever added, add a picker then.
  *(my call)*
- **Agent user "Claude"** (kind `agent`) is created by the migration; none exists today. *(my call)*
- **One main board.** The API and MCP default to the board named in `KANBAN_DEFAULT_BOARD`
  (default: the only/first board, "Ran"), so Claude adding a ticket is title + lane. *(my call)*
- **Initial lanes** on that board, seeded by the migration if the board has none: Balance bot,
  Arm bot, FPV, Athena, Home. The user renames/adds in the UI. *(my call)*
- **Done and Blocked are found by column name** (case-insensitive "done", "blocked"). Recurrence,
  the "not Done" filter and the summary use them; if a board lacks one, those features are off for
  that board. New boards get the same six columns as "Ran". *(my call)*
- **Labels stay as they are** (free tags, copied on recurrence); the one "Drone" label is left for
  the user to keep or delete. *(my call)*
- **`kanban-mcp` is packaged in the flake** like `fpv-manager-mcp` (own vendorHash) and installed
  on wotan. Registering it in Claude Code (`claude mcp add`) changes the user's config, so it is
  done with the user's OK at deploy. *(my call; asks at deploy)*
- **Stamps assume plain `claude`.** Local-model sessions (`qwen4-code`, `inkling-code`) are out of
  scope for v1: they use a separate config dir and sandbox, so their resume command differs.
  *(my call)*

## API (what Claude needs; shape left to the builder)

JSON over HTTP on the same port, under `/api/v1/`: list boards; read a board (lanes, columns,
cards with assignee/type/due/overdue); read a card with comments and attachments; create a card;
update card fields (incl. moving column/lane, assignee, type, due, repeat); add a comment;
upload an attachment (returns a URL usable in Markdown). Requests that create or comment accept
optional `session_id`, `cwd`, `session_url`, recorded with that card/comment. Plus a summary
endpoint for the start of a session: cards assigned to Claude that are not Done, Blocked cards
with a newer user comment than Claude's last one, and the user's overdue cards.

`kanban-mcp` switches from the database to this API (`KANBAN_URL`, default
`http://athena:10092`), keeps its existing tools, adds `board_summary`, and passes stamps through.
It is registered in Claude Code on wotan (`claude mcp add`), so any session can use it.

## Left to the builder

- Exact table/column names, route names, JSON field names.
- Board layout details (lane header style, collapse, drag-and-drop between lanes and columns
  reusing the existing move code), toolbar look, image size limits.
- Which Markdown library (goldmark is the obvious one) and its options, within "no raw HTML".
- How the session ID reaches the MCP tool (a parameter Claude fills in is fine).
- Order of work; a sensible split is: look + lanes + assignee/type -> API + MCP + stamps ->
  editor + photos -> recurring, each a release the user can deploy and try.
