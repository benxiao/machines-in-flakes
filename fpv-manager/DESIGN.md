# FPV Manager design

Warm and editorial: cream paper, serif titles, one coral accent. Follows the
device's light/dark setting. Adapted from the Claude analysis in
[awesome-design-md](https://github.com/VoltAgent/awesome-design-md), changed for
a dense personal app that is also used on a phone outdoors.

## Colour

Colours are roles in `palette` (`theme.go`), each with a light and a dark value.
Templates use `var(--role)`, never a hex value; `theme_test.go` enforces this and
checks text contrast (at least 4.5:1) in both themes.

| Role | Use |
|---|---|
| `bg` | Page, top and bottom bars, inputs, tiles inside a card |
| `surface` | Cards, table headers, row hover |
| `surface-2`, `surface-3` | Chips, bar tracks, photo placeholders; hover on those |
| `line`, `line-soft`, `line-input` | Card borders; dividers inside a card; inputs and secondary buttons |
| `ink`, `body`, `muted` | Titles and key values; text; labels and metadata |
| `faint` | Placeholder icons only, never text |
| `primary`, `on-primary` | The main action on a page, and its label |
| `accent` | Links, active tab, selected chips |
| `ok`, `warn`, `bad`, `info`, `shelved` | Status, as text or a 15% tint behind it. `info` = flights and installed parts |
| `*-fill`, `rain` | Bars and charts only; too light for text |

- One `btn-primary` per page. Everything else is `btn-secondary`, `btn-cancel` or `btn-danger`.
- Coral is never a status; red (`bad`) is never decoration.
- For a tint use `color-mix(in srgb, var(--role) 15%, transparent)`.
- Weather hours use `ok-fill`, `warn-fill` and `bad-fill`, always with the window in words beside them.
- A colour chosen in Go must be `template.CSS`, or html/template silently drops it.
- The photo viewer and `letterbox` (behind video) are black in both themes.

## Type

Fonts are served by the app from `static/fonts` (bump `fontVersion` if one changes).

- **EB Garamond 400** (`--serif`): page titles (34px, 29px on phones), drone names
  on cards, the logo. Never bold, always lining numerals.
- **Inter 400-700** (`--sans`): everything else. Body 14px, section headings (`h3`)
  15px/600, labels 12-13px. Tables use tabular numerals.

## Shape and spacing

- Radius: 12px cards and tables, 8px buttons and inputs, pill for badges and chips.
- Depth comes from surface colour and borders. The only shadow is a faint one on
  drone card hover.
- Stay compact: 14-24px between things, 32-40px between sections.

## Phones (640px and below)

- Bottom bar for the main groups, sticky sub-tabs at the top.
- Buttons are at least 44px tall, small ones 36px (drone cards keep theirs compact).
- Tables that don't fit hide columns with `hide-mobile`, or are a list instead
  (the flight log: one list of links whose grid rearranges on phones). The page
  itself never scrolls sideways.
- Picking several things (drones) uses tap chips (`.chipset` / `.tchip`, in the
  base CSS), never a multi-select that needs Ctrl/Cmd.
- Icon buttons are at least 40x40px. Destructive ones ask first and live away
  from small thumbnails (a photo is deleted from the large view).
- Batteries turn from a table into one card each (`.bat-wrap`).

## Lists and links

- The drone list leads with drones flown in the last 60 days (or else the one
  flown last) as wide cards with their last session and `+ Flight`; everything
  else is a compact tile, and `+ Flight` is on the drone's page.
- Anything you open is a real link (`<a>`), never a row with `onclick`, so it
  works from the keyboard and opens in a new tab. In a table, give the name
  cell `<a class="row-link">`: it stretches over the row, and steppers, pack
  chips and photos stay above it. `row_links_test.go` enforces this.
- Short lists of names and filters are `.linkchips`, not tables.
- Figures that leave out quick flights say so.
