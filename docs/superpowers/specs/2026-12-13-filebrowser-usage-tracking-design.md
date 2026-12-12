# filebrowser: button usage tracking — design

Date: 2026-12-13 · Size: small change (short design)

## Intent

Count how often each button/control in filebrowser is used, so we can decide
what to improve, simplify or remove. Sole user is rxiao across several devices;
one combined set of counts is enough (no per-user split).

## Goals

- Every button press on every page is counted, with no per-button upkeep.
- Counts split by device type (phone vs desktop) — a control can matter on one
  and not the other.
- Keyboard shortcuts and swipe gestures in the player are counted too, so
  "button unused" can be told apart from "people use the shortcut instead".
- An admin-only **Usage** page shows the counts; Claude can also query the
  table directly.

## Non-goals / anti-goals

- No per-user tracking; no individual click log, timestamps finer than a day,
  or file/path names in what is recorded.
- Must not slow the UI or add visible requests on each click.
- No third-party analytics; data stays in the local PostgreSQL.

## Approaches considered

- **A. Client-side auto-capture (chosen).** One delegated listener on every
  page names each control from `data-track`, else `aria-label`/`title`, else
  visible text, else `id`. Covers client-only controls (play/pause, toggles,
  panels). Downside: renaming a label starts a new row; shown as-is on the page.
- B. Server-side route counting — no page changes, but blind to client-only
  controls, so it would report the player as unused. Rejected.
- C. Hand-tagged ids on every button — rename-proof, but ~125 edits now and
  every new button silently missing if forgotten. Rejected; used only as an
  override (`data-track`) where an auto name is ambiguous (e.g. several "×").

## Design

- **Capture:** shared script in the common theme template. Listens (capture
  phase) for clicks on `button`, `a`, `[role=button]`, `input[type=checkbox|radio]`,
  `select` changes, plus explicit `track('name')` calls added at the player's
  keyboard-shortcut and swipe handlers. Key = page (route, e.g. `browse`,
  `player`) + control name (trimmed, max 60 chars) + device (`phone` if
  coarse-pointer/narrow viewport, else `desktop`). File/folder links in
  listings are collapsed to one name (e.g. `file-link`, `folder-link`) so
  file names are never stored.
- **Inventory:** once per page per device per day, the script also reports
  every control present on the page with count 0, so controls that are
  never pressed still appear on the Usage page (added during planning).
- **Send:** counts batched in memory; flushed every ~10 s and on
  `pagehide`/`visibilitychange` via `navigator.sendBeacon` to
  `POST /api/usage` (JSON, size-capped, names sanitised server-side).
- **Store:** `ui_usage(day date, page text, control text, device text,
  count int, PRIMARY KEY(day, page, control, device))`, upserted
  (`count = count + excluded.count`). Rows older than 365 days deleted daily.
- **View:** `GET /usage`, admin only, linked from the admin nav. Per page, a
  table of controls with counts for last 7 / 30 / 90 days, phone/desktop split,
  last-used date; sorted by 30-day count, so never/rarely used sink to the
  bottom.
- Version bump: minor (new feature) in `flake.nix`.

## Left to the builder

Exact naming heuristics and which ambiguous controls get `data-track`;
Usage page styling (match existing Stats page); test coverage for the
name sanitiser and upsert handler.
