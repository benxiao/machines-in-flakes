# fpv-manager v0.20.0 UI plan

**Spec:** `docs/superpowers/specs/2026-12-22-fpv-manager-ui-design.md`.
Executed inline in one session. Each task: test first, then code, then commit.

- [x] 1. Weather: `WeatherPage.NextBetter` set by `pickNext`; `betterHours = 3`.
- [x] 2. Log: `filterByDrone`, `logDrones`, `yearStats` in `loglist.go`;
      chips and side column in `logListTmpl`.
- [x] 3. Drones: `groupDrones` always leads with a flown drone; last session on
      the wide card; `+ Flight` on the drone page (`back=drone` returns there);
      `shortDate` for history.
- [x] 4. Row links (`.row-link` stretched over the row) in batteries, parts,
      props, places, settings; phone battery cards; settings chips; stats.
      Test: no template row navigates with `onclick`.
- [x] 5. Verify on the database copy: every page, both devices, both themes,
      no sideways scroll; click through filter, links, steppers, + Flight.
      Update `DESIGN.md`, version 0.20.0.

**Review focus:** drones with only quick flights; a filter for an unknown
drone; January with no sessions yet; nothing flown recently or ever; steppers,
photos and packs inside a linked row.
