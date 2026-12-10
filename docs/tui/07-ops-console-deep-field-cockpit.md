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

## Cockpit runs

Drilling, tribute, escape and combat share one layout: the tabs give way to a
run strip (mode chip, target, credits, live cargo, run clock), three columns
and an action banner above the keybar.

| Width | Columns (min / weight) |
| --- | --- |
| 80–109 | SYSTEMS 34 / 2, scene 46 / 3; THREAT and EVENTS fold into strips under SYSTEMS |
| 110–144 | SYSTEMS 32 / 2, scene 46 / 5, THREAT + EVENTS 32 / 2 |

- **Systems**: shield, hull, fuel, hold and rock left as gauges, two rows each
  when the height allows, one row otherwise. Gauges use eighth blocks, a Lip
  Gloss `Blend1D` ramp per reading, and turn amber then red as hull or fuel
  runs low. Below them, HAUL: the cut's value against the rock's, fracture
  pips, belt collapse, fuel vein and EMP notes.
- **Optical viewport**: the locked asteroid, lit from one side in half-block
  pixels with craters and an ore vein tinted by rarity. Its shape comes from
  the run's asteroid, and it shrinks as ore comes out and recedes during the
  escape burn. Pressure points sit on its face: dormant `·`, hit `+`, missed
  `x`, and the live one `◉` with an `E 1.9s` callout. A power outage darkens
  it; hazards show as a strip across the top.
- **Threat**: braille range rings with the pirate's blip on its fixed bearing,
  the bearing, and the fuzzed ETA as a band on a track (never one exact time).
  Blackout shows static; a jammer hides the blip.
- **Events**: a journal the TUI keeps by comparing snapshots (pressure points,
  hazards, hails, hull hits, a full hold). Display only.
- **Tactical scope** (combat): range arcs from the ship, the firing band, the
  pirate placed from the sim's bearing and range inside a reticle that
  tightens with the firing solution. YOU (hull, shield, heat, missiles,
  autocannon) and AT STAKE on the left; TARGET (hull, odds) and the combat log
  on the right.
- **Action banner**: one tinted strip with the actions that matter now, such as
  `◉ PRESSURE POINT ACTIVE · E FRACTURE · timer · Q BAIL`, tribute's
  `X DROP CARGO · R REFUSE / RUN · F FIGHT`, or the escape vector. Each action
  is clickable.

**Motion.** A 10 Hz `animMsg` loop runs only while a run is on screen and
reduced motion is off; it stops itself when the run ends. Gauges ease to new
readings on `harmonica` springs, the radar sweeps and the pressure point
pulses. Without the loop (reduced motion, tests, captures) every gauge shows
its exact reading. The sim's tick and the 1 Hz clock are unchanged.

## Layers and hit-testing

Modal overlays (help, tweaks, pickers, confirmations) and toasts are Lip Gloss
`Layer`s stacked over the frame by a `Compositor` (`layers.go`), rather than
spliced into lines by hand. A modal fades the frame beneath it, with SGR faint
re-applied after every reset so nested styles keep the fade.

Mouse targets go through the same model. `hitbox.Registry` keeps its API
(`Add`, `At`, `All`, `Clear`), but every box becomes an undrawn layer stacked
in registration order, and `At` is `Compositor.Hit`: the topmost box wins, as
before. Hitboxes stay in frame coordinates; `Game.hitAt` still converts from
terminal coordinates.
