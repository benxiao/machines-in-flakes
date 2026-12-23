# fpv-manager v0.20.0: UI improvements

Approved 2026-12-22. Based on a review of every page (desktop 1400px, phone
412px) and the page_usage counts since 6 December: log, weather, session and
drones are the pages in use.

**Why:** the look works; pages hide the useful answer, waste space or break on
a phone. **Not changing:** colours, fonts, navigation, database schema.

1. **Weather:** headline stays the soonest good window; add "Better: Monday,
   8am to 5pm" when a later day of the same rating is at least 3 hours longer.
2. **Log:** drone filter chips (`/log?drone=8`, so a filter can be linked and
   Back works); on wide screens a side column with this year's sessions,
   minutes and most-flown drones. Quick flights stay hidden unless enabled in
   Settings, also in those figures.
3. **Drones:** recently flown drones get a wide card with photo, last session
   and "+ Flight". The rest is a tighter grid without "+ Flight", which moves
   to the drone's own page. If nothing was flown recently, the last flown
   drone leads.
4. **Batteries on phones:** one card per battery, tappable packs in a row.
5. **Stats:** no sideways scroll; app usage folded away.
6. **Settings:** short lists as chips, two columns on desktop.
7. **Everywhere:** list rows are real links; drone history says "13 Sep".

**Approaches:** filter in the browser (instant, but not linkable) or on the
server (chosen: linkable, testable). Phone batteries as separate markup or the
same table restyled (chosen: one copy to maintain).

**Constraints:** `DESIGN.md` rules (palette roles only, 44px buttons, no
sideways page scroll), light and dark. Tested against a copy of the database.
