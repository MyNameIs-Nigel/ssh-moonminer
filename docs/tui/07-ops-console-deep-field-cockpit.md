# TUI 07 — Ops Console, Deep Field chart, Cockpit runs

> Supersedes the chart layout in [02](02-star-chart-and-run-summary.md) and the
> chart row of the allocation table in [06](06-responsive-menu-overhaul.md).
> The 80×24–144×48 frame contract, chrome height (3) and keybar height (2) in
> 06 are unchanged.

## Goal

Use what Bubble Tea, Bubbles and Lip Gloss v2 offer instead of hand-built
strings, and give each part of the game the presentation that suits it:

| Mode | Screens | Look |
| --- | --- | --- |
| Ops Console | star chart, port, shipyard, ship's log | tab bar, status bar of vitals, `bubbles/list`, `table`, `viewport` |
| Deep Field | star chart | full-bleed map: stars joined by lanes, then one system's rings |
| Cockpit | belt, mining, combat, summary | full-screen instrument panels; no tabs |

One navy palette (`theme`) and one keymap (`internal/tui/keys.go`) tie them together.

## Keymap

Every binding is a `key.Binding` in `keys.go`. Handlers match with
`key.Matches` (via `is`) and keybars render the same bindings through
`bubbles/help`, so a key and its label cannot drift apart. Dynamic warnings
(HOLD FULL, TANKS DRY, ESCAPE BURN RUNNING) are a styled status prefix ahead
of the help.

## Ops Console chrome

- **Tab bar** (chrome rows 0–2): `1 STAR CHART`, `2 PORT`, `3 SHIPYARD`,
  `4 LOG`, clickable (`tab:N`), with the pilot and balance on the right. Guests
  see `GUEST · NOT SAVED` in place of the title. The shipyard tab needs the ship
  docked; the port opens anywhere and explains itself when offline.
- **Status bar** (keybar row 0): a DOCKED / IN BELT badge with the system or
  belt, then fuel, hull, shield and hold chips.
- **Toasts**: error flashes float above the keybar's right end for two seconds
  instead of replacing the key help.
- `tea.View.BackgroundColor` / `ForegroundColor` paint the theme ground, and
  Bubble Tea restores the terminal's colours on exit.

## Port

Services are a `bubbles/list` (sell, refuel, repair, certify, ferry, and
insurance when eligible) with live costs; unavailable services are dimmed but
selectable so the detail pane can say why. Enter, a click, or the service's
old hotkey runs it through the star chart's handler, so docking rules and sim
errors are unchanged. Selling shows a `bubbles/table` manifest by origin
system, the total and the balance after.

## Deep Field star chart

The chart opens on the **rings** of the selected destination's system.

| Key | Rings | Stars |
| --- | --- | --- |
| ↑/↓ (W/S) | previous / next ring as labelled top to bottom | previous / next star |
| ←/→ (A/D) | previous / next system's rings | previous / next star |
| Enter | launch, jump confirm, permit prompt or return to belt | open that star's rings |
| Esc | zoom out to the stars | — |

Clicks select; a double click activates. The card titles are clickable as the
selected star or destination.

- **Stars**: each system sits at `map_x`, `map_y` (fractions 0..1, validated)
  from `data/worlds.toml`; with every system at 0,0 the chart lays them along a
  diagonal. Lanes come from `links`: solid when open, dashed when either end is
  locked. Labels say `▲ YOU`, `JUMP READY`, `NEEDS CLASS X` or `NO ROUTE`.
- **Rings**: each destination's orbit radius follows its `travel_fuel`, so no
  layout is authored. Locked orbits are dashed. Labels sit in a column right of
  the largest orbit, one row each, alternating around the star's row; each
  marker sits where its orbit crosses its label's row.
- **Briefing card**: name, status pill (READY / LOCKED / JUMP / HERE),
  description, ring, rarity, pirates, a fuel plan (trip out in amber, the rest
  for drilling in green; the trip back is free), the last run there, and the
  call to action, which is clickable.
- Pane split: map 44 min / weight 3, card 36 min / weight 1 (the port's list
  and detail share it): 44/36 at 80 columns, 92/52 at 144.

Drawing uses a small cell canvas (`canvas.go`) with a braille layer at 2×4
dots per cell under opaque text; starfield dots yield to braille. ASCII-safe
mode draws braille as `.` and uses ASCII glyphs; high contrast drops the
starfield and the star's glow.
