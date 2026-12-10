package tui

import (
	"fmt"
	"math"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mynameis-nigel/ssh-moonminer/internal/sim"
	"github.com/mynameis-nigel/ssh-moonminer/internal/tui/theme"
)

// The Cockpit is how every phase of a run is drawn: the ship's systems on
// the left, the scene in the centre (the optical viewport or the tactical
// scope), and the threat on the right, over one action banner. Below
// cockpitWideMin columns the threat folds into strips under the systems.

const cockpitWideMin = 110

var (
	cockpitNarrowSpec = []FlexSpec{{Min: 34, Weight: 2}, {Min: 46, Weight: 3}}
	cockpitWideSpec   = []FlexSpec{{Min: 32, Weight: 2}, {Min: 46, Weight: 5}, {Min: 32, Weight: 2}}
)

type cockpitLayout struct {
	left, center, right int // right == 0 when the threat folds into the left column
	panelH              int // body rows above the action banner
}

func cockpitColumns(frameW int) (left, center, right int) {
	if frameW >= cockpitWideMin {
		w := mustAllocateFlex(frameW, cockpitWideSpec)
		return w[0], w[1], w[2]
	}
	w := mustAllocateFlex(frameW, cockpitNarrowSpec)
	return w[0], w[1], 0
}

func (g *Game) cockpitLayout() cockpitLayout {
	l := cockpitLayout{panelH: max(3, g.bodyHeight()-1)}
	l.left, l.center, l.right = cockpitColumns(g.contentWidth())
	return l
}

// box draws a rounded panel exactly w×h: title on the top border in accent,
// an optional meta label at its right end, and body lines inside one column
// of padding. Lines past the panel's height are dropped.
func box(title, meta string, w, h int, body []string, accent string) []string {
	if w < 6 || h < 2 {
		return blankLines(w, h)
	}
	line := lipgloss.NewStyle().Foreground(lipgloss.Color(theme.HexLine))
	head := lipgloss.NewStyle().Foreground(lipgloss.Color(accent)).Bold(true).Render(title)
	tail := ""
	if meta != "" {
		tail = " " + theme.DimStyle.Render(meta) + " "
	}
	// "╭─ " + head + " " + fill + tail + "─╮"
	fill := w - 6 - lipgloss.Width(head) - lipgloss.Width(tail)
	if fill < 1 && tail != "" {
		tail, fill = "", w-6-lipgloss.Width(head)
	}
	if fill < 1 {
		head = ansi.Truncate(head, max(0, w-7), "")
		fill = max(0, w-6-lipgloss.Width(head))
	}
	out := make([]string, 0, h)
	out = append(out, line.Render("╭─ ")+head+line.Render(" "+strings.Repeat("─", fill))+tail+line.Render("─╮"))
	inner := w - 4
	for i := 0; i < h-2; i++ {
		s := ""
		if i < len(body) {
			s = body[i]
		}
		out = append(out, line.Render("│ ")+padCell(s, inner)+line.Render(" │"))
	}
	return append(out, line.Render("╰"+strings.Repeat("─", w-2)+"╯"))
}

// padCell clips or pads a styled line to exactly w cells.
func padCell(s string, w int) string {
	if w <= 0 {
		return ""
	}
	if lipgloss.Width(s) > w {
		s = ansi.Truncate(s, w, "")
	}
	return s + strings.Repeat(" ", max(0, w-lipgloss.Width(s)))
}

func clipLine(s string, w int) string {
	if lipgloss.Width(s) > w {
		return ansi.Truncate(s, max(0, w), "")
	}
	return s
}

func blankLines(w, h int) []string {
	out := make([]string, max(0, h))
	for i := range out {
		out[i] = strings.Repeat(" ", max(0, w))
	}
	return out
}

// spread puts left and right at the two ends of a w-cell line.
func spread(left, right string, w int) string {
	gap := w - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		return clipLine(left+" "+right, w)
	}
	return left + strings.Repeat(" ", gap) + right
}

// joinColumns places equal-height column blocks side by side.
func joinColumns(cols ...[]string) []string {
	h := 0
	for _, c := range cols {
		h = max(h, len(c))
	}
	out := make([]string, h)
	for i := range out {
		var b strings.Builder
		for _, c := range cols {
			if i < len(c) {
				b.WriteString(c[i])
			}
		}
		out[i] = b.String()
	}
	return out
}

// stack concatenates panel blocks and pads to exactly h rows of width w.
func stack(w, h int, blocks ...[]string) []string {
	var out []string
	for _, b := range blocks {
		out = append(out, b...)
	}
	if len(out) > h {
		out = out[:h]
	}
	for len(out) < h {
		out = append(out, strings.Repeat(" ", w))
	}
	return out
}

// gauge is one reading in a systems panel.
type gauge struct {
	key   string // spring key; empty = not eased
	label string
	value string // styled value text, right-aligned
	pct   float64
	ramp  []string
}

func (g *Game) gaugeBar(gs gauge, w int) string {
	pct := gs.pct
	if gs.key != "" {
		pct = g.eased(gs.key, pct)
	}
	return theme.Gauge(pct, w, g.snap.State.Settings.ASCIISafe, gs.ramp...)
}

// gaugeRows renders readings two rows each (label and value, then a full
// bar) when tall, or one row each (label, bar, value) otherwise.
func (g *Game) gaugeRows(gs []gauge, w int, tall, spaced bool) []string {
	var out []string
	labelW := 0
	valueW := 0
	for _, x := range gs {
		labelW = max(labelW, lipgloss.Width(x.label))
		valueW = max(valueW, lipgloss.Width(x.value))
	}
	for i, x := range gs {
		if tall {
			if spaced && i > 0 {
				out = append(out, "")
			}
			out = append(out, spread(theme.DimStyle.Render(x.label), x.value, w), g.gaugeBar(x, w))
			continue
		}
		barW := max(4, w-labelW-valueW-2)
		label := theme.DimStyle.Render(x.label) + strings.Repeat(" ", labelW-lipgloss.Width(x.label))
		value := strings.Repeat(" ", max(0, valueW-lipgloss.Width(x.value))) + x.value
		out = append(out, clipLine(label+" "+g.gaugeBar(x, barW)+" "+value, w))
	}
	return out
}

// gaugeHeight is how many rows gaugeRows will use.
func gaugeHeight(n int, tall, spaced bool) int {
	switch {
	case tall && spaced:
		return max(0, 3*n-1)
	case tall:
		return 2 * n
	}
	return n
}

// fitGauges picks the roomiest gauge style that fits in rows.
func fitGauges(n, rows int) (tall, spaced bool) {
	switch {
	case rows >= gaugeHeight(n, true, true):
		return true, true
	case rows >= gaugeHeight(n, true, false):
		return true, false
	}
	return false, false
}

// systemGauges are the ship readings shown in every mining phase.
func (g *Game) systemGauges(st *sim.State, run *sim.ActiveRun, ast *sim.Asteroid) []gauge {
	var out []gauge
	if hp, maxHP, damaged := sim.ShieldStatus(st, g.content); maxHP > 0 {
		value := theme.Cyan.Render(fmt.Sprintf("%.0f / %.0f", hp, maxHP))
		if damaged {
			value = theme.Red.Render("DAMAGED")
		}
		out = append(out, gauge{key: "shield", label: "SHIELD", value: value, pct: hp / maxHP * 100, ramp: theme.RampShield})
	}
	hullPct := sim.HullPct(st, g.content)
	hull := 0
	if inst := sim.ActiveShip(st); inst != nil {
		hull = inst.Hull
	}
	out = append(out, gauge{key: "hull", label: "HULL", pct: hullPct,
		value: theme.HullStyle(hullPct).Render(fmt.Sprintf("%d / %d", hull, sim.MaxHull(st, g.content))),
		ramp:  theme.LevelRamp(hullPct, theme.RampHull)})
	fuel, tank := sim.FuelAmount(st, g.content), sim.TankSize(st, g.content)
	fuelPct := 0.0
	if tank > 0 {
		fuelPct = fuel / tank * 100
	}
	out = append(out, gauge{key: "fuel", label: "FUEL", pct: fuelPct,
		value: theme.FuelStyle(fuelPct).Render(fmt.Sprintf("%.0f / %.0f", fuel, tank)),
		ramp:  theme.LevelRamp(fuelPct, theme.RampFuel)})
	held, capacity := st.CargoUnits+sim.RunHeldUnits(run), sim.CargoCapacityUnits(st, g.content)
	holdPct := 0.0
	if capacity > 0 {
		holdPct = held / capacity * 100
	}
	holdValue := theme.Gold.Render(fmt.Sprintf("%s / %s", commas(int(held)), commas(int(capacity))))
	if sim.RunCargoFull(st, g.content, run) {
		holdValue = theme.Amber.Bold(true).Render("FULL")
	}
	out = append(out, gauge{key: "hold", label: "HOLD", pct: holdPct, value: holdValue, ramp: theme.RampHold})
	rockPct := 0.0
	if ast != nil && ast.Volume > 0 {
		rockPct = clampF(100*(1-sim.RunExtractedUnits(run)/float64(ast.Volume)), 0, 100)
	}
	out = append(out, gauge{key: "rock", label: "ROCK LEFT", pct: rockPct,
		value: theme.Violet.Render(fmt.Sprintf("%.0f%%", rockPct)), ramp: theme.RampRock})
	return out
}

// bannerSeg is one part of the action banner; segments with an id are
// clickable.
type bannerSeg struct {
	text string
	id   string
}

type bannerHit struct {
	x, w int
	id   string
}

// actionBanner draws the full-width strip above the keybar on a tinted
// background, with segments separated by two spaces.
func actionBanner(segs []bannerSeg, w int, bg string) (string, []bannerHit) {
	var b strings.Builder
	var hits []bannerHit
	x := 1
	b.WriteString(" ")
	for i, s := range segs {
		if s.text == "" {
			continue
		}
		if i > 0 && x > 1 {
			b.WriteString("  ")
			x += 2
		}
		sw := lipgloss.Width(s.text)
		if x+sw > w {
			break
		}
		if s.id != "" {
			hits = append(hits, bannerHit{x: x, w: sw, id: s.id})
		}
		b.WriteString(s.text)
		x += sw
	}
	return tintBG(padCell(b.String(), w), bg), hits
}

// tintBG lays a background colour under an already-styled line: every SGR
// reset inside it re-applies the tint, so styled segments keep their
// foregrounds and the strip stays solid from end to end.
func tintBG(s, hex string) string {
	p := parseHex(hex)
	return underSGR(s, fmt.Sprintf("\x1b[48;2;%d;%d;%dm", p[0], p[1], p[2]))
}

// underSGR applies an SGR attribute to a whole styled line, re-applying it
// after every reset inside so nested styles cannot switch it off.
func underSGR(s, on string) string {
	s = strings.ReplaceAll(s, "\x1b[0m", "\x1b[0m"+on)
	s = strings.ReplaceAll(s, "\x1b[m", "\x1b[m"+on)
	return on + s + "\x1b[m"
}

// keycap is a solid key chip like " E " in the banner.
func keycap(k string, hue theme.Hue) string {
	return theme.ModeChip(k, hue)
}

// runFrame assembles the body rows and banner and registers banner hits.
func (g *Game) runFrame(rows []string, banner string, hits []bannerHit, bar keybar) string {
	l := g.cockpitLayout()
	rows = stack(g.contentWidth(), l.panelH, rows)
	for _, h := range hits {
		g.addHit(h.x, bodyLineY(l.panelH), h.w, 1, h.id, nil)
	}
	return g.renderBottomKeybar(strings.Join(append(rows, banner), "\n"), bar.status, bar.keys...)
}

// radar draws the threat scope: range rings around the ship, a slow sweep
// while animating, and the pirate's blip on its fixed bearing.
func (g *Game) radar(run *sim.ActiveRun, w, h int) []string {
	st := &g.snap.State
	c := newCanvas(w, h, st.Settings.ASCIISafe)
	cx, cy := float64(w), float64(h)*2 // braille pixels: 2 per column, 4 per row
	rx, ry := float64(w)-2, float64(h)*2-2
	ring := cellStyle{fg: theme.HexCyanDim}
	for i := 1; i <= 3; i++ {
		f := float64(i) / 3
		c.ellipse(cx, cy, rx*f, ry*f, ring, 3)
	}
	blackout := run.ActiveEvent != nil && run.ActiveEvent.Kind == sim.EventRadarBlackout
	if blackout {
		seed := g.anim.frame
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				if cellHash(x, y, seed)%5 == 0 {
					c.set(x, y, "░", cellStyle{fg: theme.HexRedDim})
				}
			}
		}
		msg := "SIGNAL LOST"
		c.text(w/2-len(msg)/2, h/2, msg, cellStyle{fg: theme.HexRed, bold: true})
		return strings.Split(c.String(), "\n")
	}
	if g.anim.running {
		a := float64(g.anim.frame) * 0.35
		c.line(cx, cy, cx+rx*math.Cos(a), cy+ry*math.Sin(a), cellStyle{fg: "#1f5f7f"}, 0)
	}
	ship := "▲"
	if c.ascii {
		ship = "^"
	}
	c.set(w/2, h/2, ship, cellStyle{fg: theme.HexCyan, bold: true})
	if run.JammerRemaining <= 0 {
		d := clampF(run.PirateDistance, 0, 100) / 100
		if run.Phase != sim.PhaseMining {
			d = 0.3
		}
		a := run.PirateBearing*2*math.Pi - math.Pi/2
		bx := int((cx + rx*d*math.Cos(a)) / 2)
		by := int((cy + ry*d*math.Sin(a)) / 4)
		blip := "●"
		if c.ascii {
			blip = "@"
		}
		c.set(bx, by, blip, cellStyle{fg: theme.HexRed, bold: true})
	}
	return strings.Split(c.String(), "\n")
}

// threatLines are the text readings under (or instead of) the radar.
func (g *Game) threatLines(run *sim.ActiveRun, w int) []string {
	bearing := theme.Red.Render(fmt.Sprintf("bearing %03.0f°", math.Mod(run.PirateBearing*360, 360)))
	switch {
	case run.ActiveEvent != nil && run.ActiveEvent.Kind == sim.EventRadarBlackout:
		return []string{spread(theme.DimStyle.Render("CONTACT"), theme.Red.Render("lost"), w),
			spread(theme.DimStyle.Render("ETA"), theme.Red.Render("no estimate"), w)}
	case run.JammerRemaining > 0:
		return []string{spread(theme.DimStyle.Render("CONTACT"), theme.Cyan.Render("jammed"), w),
			spread(theme.DimStyle.Render("JAMMER"), theme.Cyan.Render(fmt.Sprintf("%.0fs left", run.JammerRemaining)), w)}
	case run.Phase != sim.PhaseMining:
		return []string{spread(theme.DimStyle.Render("CONTACT"), bearing, w),
			spread(theme.DimStyle.Render("RANGE"), theme.Red.Bold(true).Render("alongside"), w)}
	}
	eta := theme.Amber.Render(fmt.Sprintf("~%.0f–%.0f s", run.PirateETAMin, run.PirateETAMax))
	if run.EMPActive {
		eta = theme.Cyan.Render(fmt.Sprintf("EMP ~%.0fs", run.EMPRemaining))
	}
	label := "PIRATE ETA"
	barW := w - lipgloss.Width(label) - lipgloss.Width(eta) - 2
	lines := []string{spread(theme.DimStyle.Render("CONTACT"), bearing, w)}
	if barW >= 6 {
		lines = append(lines, theme.DimStyle.Render(label)+" "+etaBar(run, barW, g.snap.State.Settings.ASCIISafe)+" "+eta)
	} else {
		lines = append(lines, spread(theme.DimStyle.Render(label), eta, w))
	}
	return lines
}

// etaBar shows the fuzzed arrival window on a 0..scale track: never a single
// exact time, only the range the sim publishes.
func etaBar(run *sim.ActiveRun, w int, ascii bool) string {
	scale := math.Max(60, run.PirateETAMax*1.25)
	lo := clampInt(int(run.PirateETAMin/scale*float64(w)), 0, w-1)
	hi := clampInt(int(math.Ceil(run.PirateETAMax/scale*float64(w))), lo+1, w)
	track, band := "─", "█"
	if ascii {
		track, band = "-", "#"
	}
	return theme.DimStyle.Render(strings.Repeat(track, lo)) +
		theme.Amber.Render(strings.Repeat(band, hi-lo)) +
		theme.DimStyle.Render(strings.Repeat(track, w-hi))
}

// renderRunChrome replaces the shared HUD while a run is on screen: a mode
// chip, the target, and the run clock, with live cargo always visible.
func (g *Game) renderRunChrome() string {
	st := &g.snap.State
	run := st.Run
	w := g.contentWidth()
	mode, hue := "MINING", theme.HueAmber
	switch run.Phase {
	case sim.PhaseTribute:
		mode, hue = "HAILED", theme.HueRed
	case sim.PhaseEscaping:
		mode, hue = "ESCAPE", theme.HueCyan
		if run.UnderAttack {
			mode, hue = "UNDER FIRE", theme.HueRed
		}
	case sim.PhaseCombat:
		mode, hue = "COMBAT", theme.HueRed
	}
	left := theme.ModeChip(mode, hue)
	if ast, _ := sim.FindAsteroid(st, run.AsteroidID); ast != nil {
		tier := theme.TierStyle(ast.Tier, false)
		left += " " + theme.Bright.Render(ast.Name) + " " +
			tier.Render(g.content.Tiers.Glyphs[ast.Tier]+" "+g.content.Tiers.Labels[ast.Tier])
	}
	world := ""
	if wd := g.content.WorldByIndex(st.WorldIdx); wd != nil {
		world = theme.DimStyle.Render(" · " + wd.Name)
	}
	t := g.runSeconds(run)
	clock := theme.TxtStyle.Render(fmt.Sprintf("T+%02d:%02d", int(t)/60, int(t)%60))
	credits := theme.Gold.Render(fmt.Sprintf("%s %s", theme.Glyph("credit", st.Settings.ASCIISafe), commas(st.Credits)))
	cargo := theme.Gold.Render(fmt.Sprintf("CARGO %.0f/%.0f", st.CargoUnits+sim.RunHeldUnits(run), sim.CargoCapacityUnits(st, g.content)))
	right := credits + theme.DimStyle.Render(" · ") + cargo + theme.DimStyle.Render(" · ") + clock + " "
	if lipgloss.Width(left+world)+lipgloss.Width(right)+2 <= w {
		left += world
	}
	if lipgloss.Width(left)+lipgloss.Width(right)+2 > w {
		right = cargo + theme.DimStyle.Render(" · ") + clock + " "
	}
	rule := lipgloss.NewStyle().Foreground(lipgloss.Color(g.screenAccent())).Faint(true).Render(strings.Repeat("─", w))
	return rule + "\n" + spread(left, right, w) + "\n" + rule
}
