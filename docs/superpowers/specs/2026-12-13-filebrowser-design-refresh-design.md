# filebrowser: design refresh — design

Date: 2026-12-13 · Size: project (approved by the user as stated; short form)

## Intent

Make filebrowser calmer and easier to use, especially on the phone, from a
review of every page on desktop and Pixel-9 screenshots. Polish only: no
feature is removed. Decisions about cutting features wait for the usage
data (v1.40.0).

## Approved scope

1. **One compact top bar + nav.** Name, a search box that expands when
   tapped, theme toggle. Five main tabs: Browse, Recent, Favorites,
   Playlists, Stats. Everything else (Users, Trash, Duplicates, Torrents,
   Usage — admin; Settings, Logout — everyone) under a "More" menu. On the
   phone the five tabs become a bottom tab bar within thumb reach.
2. **One icon set.** A single line-icon style (Feather/Lucide-style 24px,
   stroke 2, round caps — the style the app's existing SVGs already use)
   replaces emoji and symbol glyphs across the app.
3. **Player rework.** Proper icons; the speed label reads as a rate
   ("1.00×", "1.05×") instead of "±" / "normal" / "+5%"; shuffle, repeat
   and sleep have a clearly visible active state. The header play stats
   ("▶ 0m ∞ 0m | ♫ 0m ∞♫ 0m") move off the header; the Stats page already
   shows these totals.
4. **File toolbar.** Upload and New Folder stay as the main actions; sort
   (Opened/Date/Name) and view (List/Grid) go into one menu; the toolbar
   fits on a single row on the phone.

Dropped during planning: **grid thumbnails** — they already exist; the
review screenshots lacked them only because the test server ran without
`FB_FFMPEG` (production sets it).

## Non-goals / anti-goals

- No removed features, no colour/theme change, no new dependencies or
  icon fonts/CDNs (everything inline, works offline).
- Must not break: background audio on the phone, keyboard shortcuts,
  selection bar, VR player, usage tracking (control names may change —
  v1.40.0 is not deployed yet, so no data is lost).

## Approaches (icons)

- **Inline SVG sprite (chosen):** one hidden `<svg>` of `<symbol>`s in the
  base template; `{{icon "name"}}` in templates and `ic('name')` in JS emit
  `<svg class="i"><use href="#i-name"/></svg>`. Small, cacheable with the
  page, recolours via `currentColor`.
- Icon font or external library: rejected (dependency/offline, and the
  flake build has no network).
- Paste full SVG at every use: rejected (the browse grid already repeats
  long SVG strings; DRY).

## Left to the builder

Exact icon paths (Feather/Lucide style), spacing, the More-menu and sort
menu markup, breakpoints (reuse the existing 640px mobile breakpoint).
