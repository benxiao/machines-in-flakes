# File Browser design

Warm and quiet, in the same family as fpv-manager: cream paper in light mode,
warm charcoal in dark, one coral accent. Built for a phone first (nearly all
use is on one), and for watching and listening, so dark mode matters most.

## Theme

- Follows the device's light/dark setting. The toggle in the top bar overrides
  it; toggling back to what the device wants returns to following the device
  (`themeScript` in `theme.go`, stored as `fb_theme`).
- Colours are roles in `palette` (`theme.go`). Templates use `var(--role)`,
  never a hex value; `theme_test.go` enforces this and checks text contrast (at
  least 4.5:1) in both themes. The VR headset HUD is a canvas and is exempt.

| Role | Use |
|---|---|
| `bg`, `surface`, `surface-2`, `surface-3` | Page; panels, menus, cards; hover; active |
| `line`, `line-soft`, `line-input` | Borders; dividers; inputs |
| `ink`, `body`, `muted`, `faint` | Titles; text; metadata; placeholder icons only |
| `primary`, `on-primary` | The one main action on a screen (Play) |
| `accent` | Links, the active tab, player controls, progress |
| `ok`, `warn`, `bad` | Status; `bad` also for delete |
| `star` | Favourites |
| `kind-folder`, `kind-video`, `kind-audio`, `kind-photo`, `kind-text`, `kind-archive` | What a file is: icons, badges and the Stats split. Never for actions |
| `letterbox`, `scrim`, `on-scrim` | Behind video; dark tints over photos and the text on them |

- For a tint use `color-mix(in srgb, var(--role) 15%, transparent)`.
- One `btn-primary` per screen. Upload and New folder are ordinary buttons.

## Type

- Inter (`--sans`) for everything, served from `static/fonts` (bump
  `fontVersion` if a font changes). EB Garamond (`--serif`) for page titles.
- Paths and folder names use the sans font, not monospace.

## Browse

- A folder that is mostly music opens as a track list (`tracks.go`): cover,
  name, one Play button, then subfolders and numbered tracks with full names.
- A folder of folders without covers opens as a folder list; with covers it
  keeps the grid.
- Each kind of folder remembers its own view (`fb_view_audio`, `fb_view`).
- On phones Upload and New folder live in the sort menu, not the toolbar.
- A folder that is mostly video uses the media grid: 16:9 tiles with names
  on two lines; on phones, rows with the thumbnail beside a three-line name.
  Recently added uses the same grid.
- Video and audio names drop their extension wherever they're shown.

## Recent, playlists, torrents

- Continue watching is a list: thumbnail with a progress bar, full name, time
  left. The player reports a file's length with each position save
  (`video_positions.duration_sec`); before that is known it says "12 min in".
- The playlist list is one link per playlist. Deleting a playlist is on its
  own page and asks first. Removing a track is a quiet x that turns red.
- Tabs (Search / Plugins) are a segmented control, not two buttons.
- Form controls (checkboxes, sliders) take the accent via `accent-color`.

## Player

- Play/pause is the one filled coral button (56px); previous and next are plain
  44px icons; shuffle, repeat, sleep and bookmark are quiet toggles that turn
  accent with a dot when on.
- What is playing is the largest text in the player and wraps to two lines.
- Track names drop their extension (`stem` in Go, `trackName` in JS; keep the
  two in step). Page titles (`h2`) use the serif.

## Search, viewer, folder player

- Search results: folder name, then "24 matches · parent path"; matching files
  underneath with a small kind icon (no type pills), media names without
  extension. The filter chips stay pinned while the list scrolls; the active
  chip is ink-filled. On desktop the panel is a fixed 560px, right-aligned to
  the search box (long paths truncate instead of widening it).
- "Find in this folder" sits between the breadcrumb and the toolbar (its own
  full-width row on phones) and hides non-matching rows as you type. It works
  on the rows already on the page, not the search index, and combines with
  Filter. "3 of 344" appears under it only while it has text.
- The photo and video viewer sits on `letterbox` black in both themes, with
  `on-scrim` text and ghost buttons; round 48px prev/next. Text, PDF and audio
  previews keep the normal surface.
- The folder player opens with "‹ Back to folder", the folder name as the page
  title, "N tracks · in Parent", and the album cover when the folder has one.
- Paths in Settings tables are body-coloured, turning accent on hover.
