package tui

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mynameis-nigel/ssh-moonminer/internal/content"
	"github.com/mynameis-nigel/ssh-moonminer/internal/sim"
	"github.com/mynameis-nigel/ssh-moonminer/internal/tui/theme"
)

// The Deep Field star chart has two levels: the stars (systems joined by
// jump lanes) and one system's rings (its destinations, drawn as orbits
// whose size follows each destination's travel fuel). The chart opens on the
// rings of the selected destination's system; Esc zooms out to the stars.

type chartLevel int

const (
	chartRings chartLevel = iota
	chartStars
)

// chartSystemIdx is the index in content.Systems of the system the rings
// level shows: the selected destination's.
func (g *Game) chartSystemIdx() int {
	if w := g.content.WorldByIndex(g.worldSel); w != nil {
		for i, s := range g.content.Systems {
			if s.ID == w.SystemID {
				return i
			}
		}
	}
	return 0
}

// systemWorlds lists a system's destination indices, innermost orbit first.
func (g *Game) systemWorlds(systemID string) []int {
	var out []int
	for i, w := range g.content.Worlds {
		if w.SystemID == systemID {
			out = append(out, i)
		}
	}
	sort.SliceStable(out, func(a, b int) bool {
		return g.content.Worlds[out[a]].TravelFuel < g.content.Worlds[out[b]].TravelFuel
	})
	return out
}

// selectSystem moves the rings level to system i, keeping the selection if
// it is already there and otherwise picking the innermost destination.
func (g *Game) selectSystem(i int) {
	n := len(g.content.Systems)
	if n == 0 {
		return
	}
	i = (i%n + n) % n
	sys := g.content.Systems[i]
	if w := g.content.WorldByIndex(g.worldSel); w != nil && w.SystemID == sys.ID {
		return
	}
	if worlds := g.systemWorlds(sys.ID); len(worlds) > 0 {
		g.worldSel = worlds[0] // innermost: the cheapest trip
	}
}

// ringRowOffset is how many rows from the star's row orbit k of n puts its
// label: -1, +1, -3, +3, ... so inner orbits label nearest the star.
func ringRowOffset(k, n int) int {
	if n <= 1 {
		return 0
	}
	off := 2*(k/2) + 1
	if k%2 == 0 {
		return -off
	}
	return off
}

// visualRings orders a system's destinations as their labels read on the
// map, top to bottom, which is the order ↑/↓ step through.
func (g *Game) visualRings(systemID string) []int {
	worlds := g.systemWorlds(systemID)
	order := make([]int, len(worlds))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool {
		return ringRowOffset(order[a], len(worlds)) < ringRowOffset(order[b], len(worlds))
	})
	out := make([]int, len(worlds))
	for i, k := range order {
		out[i] = worlds[k]
	}
	return out
}

// stepRing moves the selection up or down the map's ring labels.
func (g *Game) stepRing(delta int) {
	worlds := g.visualRings(g.content.Systems[g.chartSystemIdx()].ID)
	if len(worlds) == 0 {
		return
	}
	at := 0
	for i, idx := range worlds {
		if idx == g.worldSel {
			at = i
		}
	}
	g.worldSel = worlds[((at+delta)%len(worlds)+len(worlds))%len(worlds)]
}

// keyChartLevel handles the chart's navigation keys. It reports whether k
// was consumed, leaving services and quitting to keyChart.
func (g *Game) keyChartLevel(k string) bool {
	n := len(g.content.Systems)
	if g.chartLevel == chartStars {
		switch {
		case is(k, keys.ChartPrev):
			g.starSel = (g.starSel - 1 + n) % n
		case is(k, keys.ChartNext):
			g.starSel = (g.starSel + 1) % n
		case is(k, keys.ChartZoom):
			g.selectSystem(g.starSel)
			g.chartLevel = chartRings
		default:
			return false
		}
		return true
	}
	switch {
	case is(k, keys.Up):
		g.stepRing(-1)
	case is(k, keys.Down):
		g.stepRing(1)
	case is(k, keys.ChartLeft):
		g.selectSystem(g.chartSystemIdx() - 1)
	case is(k, keys.ChartRight):
		g.selectSystem(g.chartSystemIdx() + 1)
	case is(k, keys.ChartOut):
		g.starSel = g.chartSystemIdx()
		g.chartLevel = chartStars
	default:
		return false
	}
	return true
}

// mapCell places system i on a map w×h cells, leaving room for its label.
func (g *Game) mapCell(i, w, h int) (int, int) {
	systems := g.content.Systems
	auto := true
	for _, s := range systems {
		if s.MapX != 0 || s.MapY != 0 {
			auto = false
		}
	}
	fx, fy := systems[i].MapX, systems[i].MapY
	if auto {
		fx = float64(i+1) / float64(len(systems)+1)
		fy = 0.3 + 0.4*float64(i%2)
	}
	x := 3 + int(math.Round(fx*float64(max(0, w-7))))
	y := 1 + int(math.Round(fy*float64(max(0, h-5))))
	return x, y
}

func pixelOf(x, y int) (float64, float64) { return float64(x*2 + 1), float64(y*4 + 2) }

func (g *Game) starfield(cv *canvas, seed int) {
	if g.snap.State.Settings.HighContrast {
		return
	}
	for y := 0; y < cv.h; y++ {
		for x := 0; x < cv.w; x++ {
			switch h := cellHash(x, y, seed) % 1000; {
			case h < 6:
				cv.setSoft(x, y, pick(cv.ascii, "+", "✦"), cellStyle{fg: "#2f4b70"})
			case h < 30:
				cv.setSoft(x, y, pick(cv.ascii, ".", "·"), cellStyle{fg: "#1a2e4a"})
			}
		}
	}
}

func pick(ascii bool, a, u string) string {
	if ascii {
		return a
	}
	return u
}

// systemStatus is the short map label under a system and the colour for it.
func (g *Game) systemStatus(sys content.System) (string, string) {
	st := &g.snap.State
	if sys.ID == st.SystemID {
		return pick(st.Settings.ASCIISafe, "^ YOU", "▲ YOU"), theme.HexGreen
	}
	reason := sim.JumpLockReason(st, g.content, sys.ID)
	switch {
	case reason == "":
		return "JUMP READY", theme.HexViolet
	case strings.HasPrefix(reason, "NEED JUMP RATING CLASS "):
		return "NEEDS CLASS " + strings.TrimPrefix(reason, "NEED JUMP RATING CLASS "), theme.HexRedDim
	case strings.HasPrefix(reason, "NO CHARTED ROUTE"):
		return "NO ROUTE", theme.HexRedDim
	default:
		return "LOCKED", theme.HexRedDim
	}
}

// renderStarMap draws every system and its jump lanes.
func (g *Game) renderStarMap(w, h int) string {
	st := &g.snap.State
	ascii := st.Settings.ASCIISafe
	cv := newCanvas(w, h, ascii)
	g.starfield(cv, 7)
	systems := g.content.Systems
	for i, sys := range systems {
		ax, ay := pixelOf(g.mapCell(i, w, h))
		for _, link := range sys.Links {
			j := -1
			for k := range systems {
				if systems[k].ID == link {
					j = k
				}
			}
			if j <= i {
				continue // draw each lane once
			}
			bx, by := pixelOf(g.mapCell(j, w, h))
			lane, dash := cellStyle{fg: theme.HexCyan}, 0
			_, ci := g.systemStatus(sys)
			_, cj := g.systemStatus(systems[j])
			if ci == theme.HexRedDim || cj == theme.HexRedDim {
				lane, dash = cellStyle{fg: theme.HexCyanDim}, 2
			}
			cv.line(ax, ay, bx, by, lane, dash)
		}
	}
	for i, sys := range systems {
		x, y := g.mapCell(i, w, h)
		status, statusC := g.systemStatus(sys)
		glyph, glyphC := pick(ascii, "o", "●"), theme.HexBright
		switch {
		case sys.ID == st.SystemID:
			glyph, glyphC = pick(ascii, "@", "◉"), theme.HexCyan
		case statusC == theme.HexRedDim:
			glyph, glyphC = pick(ascii, "o", "○"), theme.HexDim
		}
		cv.set(x, y, glyph, cellStyle{fg: glyphC, bold: true})
		nameC := theme.HexText
		if i == g.starSel {
			gold := cellStyle{fg: theme.HexGold, bold: true}
			cv.text(x-2, y, "[ ", gold)
			cv.text(x+1, y, " ]", gold)
			nameC = theme.HexGold
		}
		nx := clampInt(x-ansi.StringWidth(sys.Name)/2, 0, max(0, w-ansi.StringWidth(sys.Name)))
		cv.text(nx, y+1, sys.Name, cellStyle{fg: nameC, bold: i == g.starSel})
		sx := clampInt(x-ansi.StringWidth(status)/2, 0, max(0, w-ansi.StringWidth(status)))
		cv.text(sx, y+2, status, cellStyle{fg: statusC})
		labelW := max(ansi.StringWidth(sys.Name), ansi.StringWidth(status))
		lx := min(nx, sx)
		g.addHit(1+lx, panelBodyY(y), max(labelW, 5), 3, fmt.Sprintf("system:%d", i), i)
	}
	return cv.String()
}

// ringGeometry is a destination's orbit, its marker and its label.
type ringGeometry struct {
	idx    int
	rx, ry float64 // pixels
	mx, my int     // marker cell; the label sits on row my
}

// ringLayout fits a system's orbits into a w×h map. The star sits left of
// centre; the largest orbit leaves a label column on its right. Each label
// takes its own row, inner orbits nearest the star's row, and each marker
// sits where its orbit crosses that row, so labels never collide.
func (g *Game) ringLayout(systemID string, w, h int) (cx, cy, labelX int, rings []ringGeometry) {
	worlds := g.systemWorlds(systemID)
	labelRoom := 12
	if w >= 60 {
		labelRoom = 26
	}
	cx = clampInt(w*30/100, 4, max(4, w-labelRoom-8))
	cy = h / 2
	// The outer orbit may run a little off the map's left edge; its right
	// side, where the markers sit, always stays clear of the labels.
	maxCells := max(6, min(cx*3/2, w-cx-labelRoom-3))
	labelX = cx + maxCells + 3
	if len(worlds) == 0 {
		return cx, cy, labelX, nil
	}
	pcx, pcy := pixelOf(cx, cy)
	rMin, rMax := 9.0, float64(maxCells*2)
	flat := math.Min(0.7, (float64(h*2)-6)/rMax)
	minF := float64(g.content.Worlds[worlds[0]].TravelFuel)
	maxF := float64(g.content.Worlds[worlds[len(worlds)-1]].TravelFuel)
	for k, idx := range worlds {
		t := 0.5
		if f := float64(g.content.Worlds[idx].TravelFuel); maxF > minF {
			t = (f - minF) / (maxF - minF)
		} else if len(worlds) > 1 {
			t = float64(k) / float64(len(worlds)-1)
		}
		rx := rMin + t*(rMax-rMin)
		ry := rx * flat
		row := clampInt(cy+ringRowOffset(k, len(worlds)), 0, h-1)
		dy := (float64(row*4+2) - pcy) / ry
		dy = math.Max(-0.92, math.Min(0.92, dy))
		px := pcx + rx*math.Sqrt(1-dy*dy)
		rings = append(rings, ringGeometry{idx: idx, rx: rx, ry: ry, mx: int(px) >> 1, my: row})
	}
	return cx, cy, labelX, rings
}

// worldLocked reports whether a destination can't be launched to from here.
func (g *Game) worldLocked(idx int) bool {
	st := &g.snap.State
	w := g.content.WorldByIndex(idx)
	if w == nil {
		return true
	}
	if w.SystemID != st.SystemID {
		return sim.JumpLockReason(st, g.content, w.SystemID) != ""
	}
	return sim.RouteLockReason(st, g.content, idx) != ""
}

// renderRingMap draws one system's star and its destinations' orbits.
func (g *Game) renderRingMap(systemID string, w, h int) string {
	st := &g.snap.State
	ascii := st.Settings.ASCIISafe
	cv := newCanvas(w, h, ascii)
	g.starfield(cv, 11)
	cx, cy, labelX, rings := g.ringLayout(systemID, w, h)

	// The star: a soft glow painted as cell backgrounds, brightest at the core.
	if !st.Settings.HighContrast {
		for y := cy - 2; y <= cy+2; y++ {
			for x := cx - 5; x <= cx+5; x++ {
				d := math.Hypot(float64(x-cx), float64(y-cy)*2.1)
				if t := math.Exp(-d / 1.5); t > 0.08 {
					cv.fillBG(x, y, mixHex(theme.HexBG, "#ff9a3c", t*0.8))
				}
			}
		}
	}
	cv.set(cx, cy, pick(ascii, "*", "●"), cellStyle{fg: "#fff3c4", bold: true})

	pcx, pcy := pixelOf(cx, cy)
	for _, r := range rings {
		st := cellStyle{fg: theme.HexCyanDim}
		dash := 0
		if g.worldLocked(r.idx) {
			st, dash = cellStyle{fg: theme.HexRedDim}, 4
		}
		if r.idx == g.worldSel {
			st = cellStyle{fg: theme.HexGold}
		}
		cv.ellipse(pcx, pcy, r.rx, r.ry, st, dash)
	}
	for _, r := range rings {
		wd := g.content.Worlds[r.idx]
		sel := r.idx == g.worldSel
		locked := g.worldLocked(r.idx)
		here := !g.snap.State.IsDocked() && g.snap.State.WorldIdx == r.idx
		glyph, glyphC := pick(ascii, "o", "●"), theme.HexCyan
		switch {
		case here:
			glyph, glyphC = pick(ascii, "^", "▲"), theme.HexGreen
		case sel:
			glyph, glyphC = pick(ascii, "@", "◉"), theme.HexGold
		case locked:
			glyph, glyphC = pick(ascii, "o", "○"), theme.HexRedDim
		}
		leaderC := theme.HexLine
		if sel {
			leaderC = theme.HexGoldDim
		}
		for x := r.mx + 1; x < labelX-1; x++ {
			cv.set(x, r.my, pick(ascii, "-", "─"), cellStyle{fg: leaderC})
		}
		cv.set(r.mx, r.my, glyph, cellStyle{fg: glyphC, bold: true})
		nameC := theme.HexWhite
		if sel {
			nameC = theme.HexGold
		} else if locked {
			nameC = theme.HexDim
		}
		end := cv.text(labelX, r.my, wd.Name, cellStyle{fg: nameC, bold: true})
		if w-labelX >= 22 {
			end = cv.text(end+1, r.my, wd.Sub, cellStyle{fg: theme.HexDim})
		}
		id := fmt.Sprintf("world:%d", r.idx)
		g.addHit(1+r.mx, panelBodyY(r.my), max(1, min(end, w)-r.mx), 1, id, r.idx)
	}
	return cv.String()
}

// pirateColor grades a destination's pirate label from calm to lethal.
func pirateColor(label string) lipgloss.Style {
	switch strings.ToUpper(label) {
	case "NONE", "LOW":
		return theme.Green
	case "MED", "MEDIUM", "MODERATE":
		return theme.Amber
	default:
		return theme.Red
	}
}

func cardRow(label, value string) string {
	return theme.DimStyle.Render(fmt.Sprintf("%-8s", label)) + " " + value
}

// cardRowWrap is cardRow for plain values that may need several lines; the
// continuation lines align under the value.
func cardRowWrap(label, value string, style lipgloss.Style, w int) []string {
	parts := wrapChartText(value, max(4, w-9))
	if len(parts) == 0 {
		parts = []string{""}
	}
	out := []string{cardRow(label, style.Render(parts[0]))}
	for _, p := range parts[1:] {
		out = append(out, strings.Repeat(" ", 9)+style.Render(p))
	}
	return out
}

func cardTitle(name, pill string, w int) string {
	gap := w - lipgloss.Width(name) - lipgloss.Width(pill)
	if pill == "" || gap < 1 {
		return name
	}
	return name + strings.Repeat(" ", gap) + pill
}

// renderSystemCard briefs the system selected on the stars level.
func (g *Game) renderSystemCard(w, h int) []string {
	st := &g.snap.State
	sys := g.content.Systems[clampInt(g.starSel, 0, len(g.content.Systems)-1)]
	pill := ""
	if sys.Hostile {
		pill = theme.ModeChip("HOSTILE", theme.HueRed)
	}
	lines := []string{cardTitle(theme.White.Bold(true).Render(sys.Name), pill, w)}
	for _, l := range wrapChartText(sys.Signature, w) {
		lines = append(lines, theme.TxtStyle.Italic(true).Render(l))
	}
	for _, l := range wrapChartText(sys.Pressure, w) {
		lines = append(lines, theme.DimStyle.Render(l))
	}
	lines = append(lines, "")
	you := "uncertified"
	if st.JumpClass >= 0 {
		you = "class " + sim.GradeLetter(st.JumpClass)
	}
	rating := "open to every pilot"
	if sys.RequiredRating >= 0 {
		rating = fmt.Sprintf("needs class %s · you %s", sim.GradeLetter(sys.RequiredRating), you)
	}
	ratingStyle := theme.Red
	if st.JumpClass >= sys.RequiredRating {
		ratingStyle = theme.Green
	}
	lines = append(lines, cardRowWrap("RATING", rating, ratingStyle, w)...)
	var lanes []string
	for _, id := range sys.Links {
		if s := g.content.SystemByID(id); s != nil {
			lanes = append(lanes, s.Name)
		}
	}
	lines = append(lines, cardRowWrap("LANES", strings.Join(lanes, " · "), theme.TxtStyle, w)...)
	_, statusC := g.systemStatus(sys)
	var status string
	if sys.ID == st.SystemID {
		status = "you are docked here"
		if !st.IsDocked() {
			status = "you are out at a belt here"
		}
	} else {
		if reason := sim.JumpLockReason(st, g.content, sys.ID); reason != "" {
			status = reason
		} else {
			status = "one jump from here"
		}
	}
	lines = append(lines, cardRowWrap("STATUS", status, lipgloss.NewStyle().Foreground(lipgloss.Color(statusC)), w)...)
	lines = append(lines, "")
	lines = append(lines, theme.DimStyle.Render("RINGS"))
	for _, idx := range g.systemWorlds(sys.ID) {
		wd := g.content.Worlds[idx]
		lines = append(lines, fmt.Sprintf("%s %-10s %s", theme.Cyan.Render(pick(st.Settings.ASCIISafe, "o", "●")),
			wd.Name, pirateColor(wd.PirateLabel).Render(wd.PirateLabel)))
	}
	return truncateColumnLines(lines, w)
}

// worldAction is the rings card's call to action for a destination: its
// text, whether Enter acts on it, and the hit id clicking it sends.
func (g *Game) worldAction(idx int) (string, bool, string) {
	st := &g.snap.State
	w := g.content.WorldByIndex(idx)
	enter := theme.Bright.Bold(true).Render("ENTER") + " "
	if w == nil {
		return "", false, ""
	}
	if !st.IsDocked() {
		if st.WorldIdx == idx {
			return enter + theme.TxtStyle.Render("return to belt"), true, "btn:return-belt"
		}
		return theme.Red.Render("IN BELT — dock before launching"), false, ""
	}
	if w.SystemID != st.SystemID {
		sys := g.content.SystemByID(w.SystemID)
		if reason := sim.JumpLockReason(st, g.content, w.SystemID); reason != "" {
			return theme.Red.Render(reason), false, ""
		}
		return enter + theme.Violet.Render("jump to "+sys.Name), true, "btn:launch"
	}
	if sim.RemainingCargoCapacity(st, g.content) <= 0 {
		return theme.Red.Render("HOLD FULL — SELL AT PORT"), false, ""
	}
	if reason := sim.RouteLockReason(st, g.content, idx); reason != "" {
		if strings.HasPrefix(reason, "BUY NAV PERMIT") {
			return enter + theme.Amber.Render(strings.ToLower(reason)), true, "btn:launch"
		}
		return theme.Red.Render(reason), false, ""
	}
	if !sim.CanDepart(st, g.content, idx) {
		return theme.Red.Render("NOT ENOUGH FUEL — REFUEL AT PORT"), false, ""
	}
	return enter + theme.Green.Bold(true).Render("launch"), true, "btn:launch"
}

// renderWorldCard briefs the destination selected on the rings level.
func (g *Game) renderWorldCard(w, h int) (lines []string, titleRows, actionRow int, actionID string) {
	st := &g.snap.State
	wd := g.content.WorldByIndex(g.worldSel)
	if wd == nil {
		return nil, 0, -1, ""
	}
	action, ok, id := g.worldAction(g.worldSel)
	pill := theme.ModeChip("READY", theme.HueGreen)
	switch {
	case !st.IsDocked() && st.WorldIdx == g.worldSel:
		pill = theme.ModeChip("HERE", theme.HueGreen)
	case wd.SystemID != st.SystemID && ok:
		pill = theme.ModeChip("JUMP", theme.HueViolet)
	case !ok || g.worldLocked(g.worldSel):
		pill = theme.ModeChip("LOCKED", theme.HueRed)
	}
	name := theme.White.Bold(true)
	pillW := lipgloss.Width(pill) + 1
	switch {
	case lipgloss.Width(wd.Name+" "+wd.Sub)+pillW <= w:
		lines = append(lines, cardTitle(name.Render(wd.Name)+" "+theme.DimStyle.Render(wd.Sub), pill, w))
	case lipgloss.Width(wd.Name)+pillW <= w:
		lines = append(lines, cardTitle(name.Render(wd.Name), pill, w), theme.DimStyle.Render(wd.Sub))
	default:
		lines = append(lines, pill)
		for _, l := range wrapChartText(wd.Name, w) {
			lines = append(lines, name.Render(l))
		}
		lines = append(lines, theme.DimStyle.Render(wd.Sub))
	}
	titleRows = len(lines)
	desc := wrapChartText(wd.Desc, w)
	if limit := max(3, h-titleRows-11); len(desc) > limit {
		desc = desc[:limit]
	}
	for _, l := range desc {
		lines = append(lines, theme.DimStyle.Render(l))
	}
	lines = append(lines, "",
		cardRow("RING", theme.TxtStyle.Render(wd.Ring)),
		cardRow("RARITY", theme.Violet.Render(wd.RarityLabel)),
		cardRow("PIRATES", pirateColor(wd.PirateLabel).Render(wd.PirateLabel)), "")

	fuel, tank := sim.FuelAmount(st, g.content), sim.TankSize(st, g.content)
	out := float64(wd.TravelFuel)
	lines = append(lines, cardRow("FUEL", fmt.Sprintf("out %.0f · tank %.0f/%.0f", out, fuel, tank)))
	barW := max(4, w-9)
	lines = append(lines, strings.Repeat(" ", 9)+fuelPlanBar(fuel, out, tank, barW, st.Settings.ASCIISafe))
	switch left := fuel - out; {
	case wd.SystemID != st.SystemID:
		lines = append(lines, strings.Repeat(" ", 9)+theme.DimStyle.Render("jump first; fuel after the jump"))
	case left < 0:
		lines = append(lines, strings.Repeat(" ", 9)+theme.Red.Render(fmt.Sprintf("%.0f short of the trip out", -left)))
	default:
		lines = append(lines, strings.Repeat(" ", 9)+theme.DimStyle.Render(fmt.Sprintf("%.0f left for drilling", left)))
	}
	for i := len(st.RunLog) - 1; i >= 0; i-- {
		r := st.RunLog[i]
		if r.DestinationID == wd.ID {
			lines = append(lines, cardRow("LAST RUN", fmt.Sprintf("%s %s", r.Asteroid,
				theme.OutcomeStyle(r.Outcome).Render(strings.ToUpper(r.Outcome)))))
			break
		}
	}
	lines = truncateColumnLines(lines, w)
	actionRow = -1
	if action != "" {
		lines = bottomAlignPanelLines(lines, []string{ansi.Truncate(action, w, "…")}, h)
		actionRow = len(lines) - 1
		if !ok {
			id = ""
		}
	}
	return lines, titleRows, actionRow, id
}

// fuelPlanBar shows the tank: the trip out in amber, the rest in green, and
// any shortfall in red.
func fuelPlanBar(fuel, out, tank float64, w int, ascii bool) string {
	if tank <= 0 || w <= 0 {
		return ""
	}
	full, empty := "█", "░"
	if ascii {
		full, empty = "#", "."
	}
	cells := func(v float64) int { return clampInt(int(math.Round(v/tank*float64(w))), 0, w) }
	have := cells(fuel)
	trip := min(cells(out), have)
	if out > 0 && trip == 0 && have > 0 {
		trip = 1
	}
	var b strings.Builder
	b.WriteString(theme.Amber.Render(strings.Repeat(full, trip)))
	b.WriteString(theme.Green.Render(strings.Repeat(full, have-trip)))
	if short := cells(out) - have; short > 0 {
		b.WriteString(theme.Red.Render(strings.Repeat(empty, min(short, w-have))))
		have += min(short, w-have)
	}
	b.WriteString(theme.LineStyle.Render(strings.Repeat(empty, w-have)))
	return b.String()
}
