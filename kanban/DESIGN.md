# Kanban design

Same look as fpv-manager and filebrowser: cream paper, serif titles, one coral
accent, following the device's light/dark setting. The palette, fonts and the
rules for using them are fpv-manager's (`fpv-manager/DESIGN.md`); `theme.go`
is a copy of its palette, and `theme_test.go` checks that templates use only
palette roles and that text keeps 4.5:1 contrast.

## Board

- Rows are **lanes** (categories: Balance bot, FPV, Home, ...); columns run
  across. Every cell is a drop target and has a "+ add" that takes just a title.
- A "No lane" row at the bottom holds cards without a lane. It shows only when
  it has cards, or when the board has no lanes at all.
- Lanes collapse with the arrow (remembered per browser in localStorage);
  hovering a lane shows move up/down and delete. Deleting a lane moves its
  cards to "No lane".
- The board scrolls sideways inside its own box; the page never does. On phones
  each column is 78% of the screen wide, and each cell is labelled with its
  column name.

## Card chips

| Chip | Colour |
|---|---|
| bug | `bad`, 15% tint |
| feature | `info`, 15% tint |
| task | outline, `muted` |
| label | a dot in the label's own colour, text in `body` (label colours are user data, so they never colour text) |
| repeat (↻ Nd) | `surface-2` |
| assignee | initials on `surface-3`; agents show "AI" in `accent` |
| due | `muted`; overdue in `bad` with the word "Overdue" |

## Card page

Fields (type, assignee, column, lane, due, label) save as soon as they change.
"Created" is read-only: who added the card is a record, not an owner field.
On phones the fields sit two to a row.

## Editor

Descriptions and comments are Markdown (goldmark, GitHub flavour, line breaks
kept, raw HTML never rendered). The toolbar has Bold, Size (Normal, Large,
Larger, Largest = plain, `###`, `##`, `#`), List, Link and Photo; Ctrl/Cmd+B
bolds. Photos from the button, paste or drop upload as card attachments and go
in as `![name](/attachments/N)`. On the new-card page photos wait until the card
exists. Only jpeg/png/gif/webp attachments are shown inline; everything else
downloads.

## Repeating cards

A card with "Repeat every N days" that moves into a column named Done (from any
other column) leaves a copy in the board's first column, same lane, assignee,
label and text, due N days after the day it was done (Melbourne date). Each
card spawns at most one copy, so dragging it out of Done and back does nothing
more; the copy repeats in turn when it is done.

## Claude

Claude works through `kanban-mcp` and the JSON API. Its cards and comments show
an "AI" tag, and the card page shows the latest session that touched it, with a
copyable `cd <folder> && claude --resume <id>`. Blocked is where Claude puts a
card when it needs the user, with a comment saying what it needs.

## Finished cards: Done, Cancelled, archive

A column named Done or Cancelled (also "Canceled") is a finished state: its
cards are never overdue, don't count as open in Claude's summary, and its cells
show the newest 5 cards with the rest behind "Show N older". Cancelling a
repeating card makes no copy (that is how a chore is stopped); moving it to
Done does. Each board gets a Cancelled column right after Done, once; if the
user deletes it, it stays deleted.

A card records when it moved into Done or Cancelled (kept when it moves between
the two, cleared when it moves out). A week later it leaves the board and the
API's board listing and appears on the board's archive page (the "Archived (N)"
button); its own page still works, and moving it back to another column puts
it back on the board. Cards that were already in Done when this shipped started
their week at the upgrade.
