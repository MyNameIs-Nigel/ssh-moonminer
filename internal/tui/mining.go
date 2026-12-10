package tui

import (
	"fmt"
	"math"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mynameis-nigel/ssh-moonminer/internal/sim"
	"github.com/mynameis-nigel/ssh-moonminer/internal/tui/theme"
)

func (g *Game) keyMining(m tea.KeyPressMsg) []tea.Cmd {
	k := m.String()
	run := g.snap.State.Run
	if run == nil {
		return nil
	}
	switch run.Phase {
	case sim.PhaseMining:
		switch {
		case is(k, keys.Bail):
			snap, err := g.sess.BailOrDepart(g.now)
			return g.refreshSnap(snap, err)
		}
		if isSkillCheckKey(k) {
			if run.SkillCheck == nil {
				return nil
			}
			snap, err := g.sess.AttemptSkillCheck(g.now)
			return g.refreshSnap(snap, err)
		}
	case sim.PhaseTribute:
		switch {
		case is(k, keys.Drop):
			snap, err := g.sess.AcceptTribute(g.now)
			return g.refreshSnap(snap, err)
		case is(k, keys.Refuse):
			snap, err := g.sess.RefuseTribute(g.now)
			return g.refreshSnap(snap, err)
		case is(k, keys.Fight):
			if !sim.HasWeapon(&g.snap.State) {
				return nil
			}
			snap, err := g.sess.FightPirates(g.now)
			return g.refreshSnap(snap, err)
		}
	case sim.PhaseEscaping:
		// No menu actions are accepted while fleeing — the ship either
		// escapes or dies.
	case sim.PhaseCombat:
		return g.keyCombat(m)
	}
	return nil
}

// Bubble Tea identifies physical space-bar presses as "space". Keep the
// literal-space form too because the shipyard mouse hitbox synthesizes it.
func isSkillCheckKey(k string) bool { return is(k, keys.Fracture) }

func (g *Game) renderMining() string {
	st := g.snap.State
	run := st.Run
	if run == nil {
		return g.renderBelt()
	}
	ast, _ := sim.FindAsteroid(&st, run.AsteroidID)
	switch run.Phase {
	case sim.PhaseTribute:
		return g.renderTribute(&st, run, ast)
	case sim.PhaseEscaping:
		return g.renderEscape(&st, run, ast)
	case sim.PhaseCombat:
		return g.renderCombat(&st, run)
	default:
		return g.renderDrilling(&st, run, ast)
	}
}

// eventBadge names the hazard in play, for the top of the viewport.
func (g *Game) eventBadge(run *sim.ActiveRun) (string, string) {
	if run.ActiveEvent == nil {
		return "", ""
	}
	switch run.ActiveEvent.Kind {
	case sim.EventPowerOutage:
		return "POWER OUTAGE — SYSTEMS DARK", theme.HexDim
	case sim.EventRadarBlackout:
		return "RADAR BLACKOUT — SIGNAL LOST", theme.HexRed
	case sim.EventLifeSupportFailure:
		if run.LifeSupportBreached {
			return "LIFE SUPPORT FAILURE — LEAVE NOW", theme.HexRed
		}
		return fmt.Sprintf("LIFE SUPPORT ALARM — %.0fs", run.ActiveEvent.Remaining), theme.HexAmber
	case sim.EventCargoShift:
		return "CARGO SHIFT — ESCAPE SLOWER", theme.HexAmber
	case sim.EventReactorSurge:
		return "REACTOR SURGE — FUEL BURN SPIKING", theme.HexAmber
	}
	return "", ""
}

// opticalPanel draws the centre viewport around the rock. scale < 1 shows it
// receding during the escape burn.
func (g *Game) opticalPanel(run *sim.ActiveRun, ast *sim.Asteroid, title, accent string, w, h int, scale float64) ([]string, bool) {
	meta := ""
	if ast != nil {
		meta = fmt.Sprintf("RANGE %.1f km", ast.Distance)
	}
	c, _, _, active := g.renderOptical(run, ast, w-2, h-2, scale)
	if badge, col := g.eventBadge(run); badge != "" {
		badge = " " + badge + " "
		c.text(max(0, (c.w-lipgloss.Width(badge))/2), 1, badge, cellStyle{fg: theme.HexBG, bg: col, bold: true})
	}
	line := lipgloss.NewStyle().Foreground(lipgloss.Color(theme.HexLine))
	frame := box(title, meta, w, h, nil, accent)
	rows := strings.Split(c.String(), "\n")
	for i, r := range rows {
		if i+1 < len(frame)-1 {
			frame[i+1] = line.Render("│") + r + line.Render("│")
		}
	}
	return frame, active
}

// haulLines summarise the cargo at stake and anything unusual about the site.
func (g *Game) haulLines(st *sim.State, run *sim.ActiveRun, ast *sim.Asteroid, w int) []string {
	ascii := st.Settings.ASCIISafe
	credit := theme.Glyph("credit", ascii)
	value := 0
	if ast != nil {
		value = ast.Value
	}
	lines := []string{theme.Gold.Bold(true).Render(credit+" "+commas(run.CargoValue)) +
		theme.DimStyle.Render(" of "+credit+" "+commas(value)+" in rock")}
	if n := len(run.PressurePoints); n > 0 {
		hits := 0
		var pips strings.Builder
		for _, pt := range run.PressurePoints {
			switch pt.Status {
			case sim.PressurePointHit:
				hits++
				pips.WriteString(theme.Green.Render("+"))
			case sim.PressurePointMissed:
				pips.WriteString(theme.Red.Render("x"))
			case sim.PressurePointActive:
				pips.WriteString(theme.Gold.Render(map[bool]string{true: "*", false: "◉"}[ascii]))
			default:
				pips.WriteString(theme.DimStyle.Render("·"))
			}
		}
		lines = append(lines, spread(theme.DimStyle.Render("FRACTURES ")+pips.String(), theme.TxtStyle.Render(fmt.Sprintf("%d / %d", hits, n)), w))
	}
	if wd := g.content.WorldByIndex(st.WorldIdx); wd != nil && wd.InstabilityPerSecond > 0 {
		lines = append(lines, theme.Red.Render(fmt.Sprintf("BELT %.0f%% · COLLAPSE %.0fs", run.BeltStability*100, run.BeltStability/wd.InstabilityPerSecond)))
	}
	if sim.FuelMinerRecoveryMul(st, g.content) > 0 {
		if run.FuelAsteroid {
			lines = append(lines, theme.Green.Render("FUEL VEIN — DRILL BURN RECOVERED"))
		} else {
			lines = append(lines, theme.DimStyle.Render("fuel scan: no vein"))
		}
	}
	if run.EMPActive {
		lines = append(lines, theme.Cyan.Render(fmt.Sprintf("EMP — PIRATES STALLED %.0fs", run.EMPRemaining)))
	}
	return lines
}

// systemsColumn is the left column for the mining phases: SYSTEMS gauges and
// HAUL, plus, when the layout is narrow, the THREAT strip and EVENTS.
func (g *Game) systemsColumn(st *sim.State, run *sim.ActiveRun, ast *sim.Asteroid, l cockpitLayout, haulTitle string, haul []string) []string {
	w := l.left
	iw := w - 4
	gs := g.systemGauges(st, run, ast)
	haulH := len(haul) + 2
	threatH := 0
	if l.right == 0 {
		threatH = 4
	}
	room := l.panelH - haulH - threatH - 2
	if l.right == 0 {
		room -= 3 // keep at least one event visible
	}
	tall, spaced := fitGauges(len(gs), room)
	sysH := gaugeHeight(len(gs), tall, spaced) + 2
	sys := box("SYSTEMS", "", w, sysH, g.gaugeRows(gs, iw, tall, spaced), theme.HexCyan)
	if l.right > 0 {
		return stack(w, l.panelH, sys, box(haulTitle, "UNSOLD", w, max(haulH, l.panelH-sysH), haul, theme.HexCyan))
	}
	haulBox := box(haulTitle, "UNSOLD", w, haulH, haul, theme.HexCyan)
	threat := box("THREAT", "", w, threatH, g.threatLines(run, iw), theme.HexRed)
	eventsH := l.panelH - sysH - haulH - threatH
	if eventsH < 3 {
		return stack(w, l.panelH, sys, threat, haulBox)
	}
	events := box("EVENTS", "", w, eventsH, g.journalLines(run, eventsH-2, iw), theme.HexCyan)
	return stack(w, l.panelH, sys, threat, haulBox, events)
}

// threatColumn is the right column in the wide layout: radar and events.
func (g *Game) threatColumn(run *sim.ActiveRun, l cockpitLayout) []string {
	w := l.right
	iw := w - 4
	threatH := clampInt(l.panelH*11/20, 8, l.panelH-4)
	radarH := threatH - 2 - 3
	body := g.radar(run, iw, radarH)
	body = append(body, "")
	body = append(body, g.threatLines(run, iw)...)
	threat := box("THREAT", "", w, threatH, body, theme.HexRed)
	eventsH := l.panelH - threatH
	events := box("EVENTS", "", w, eventsH, g.journalLines(run, eventsH-2, iw), theme.HexCyan)
	return stack(w, l.panelH, threat, events)
}

func (g *Game) renderDrilling(st *sim.State, run *sim.ActiveRun, ast *sim.Asteroid) string {
	l := g.cockpitLayout()
	depleted := sim.RunDepleted(st, g.content, ast, run)
	cargoFull := sim.RunCargoFull(st, g.content, run)
	fuelDry := sim.FuelAmount(st, g.content) <= 0

	left := g.systemsColumn(st, run, ast, l, "HAUL", g.haulLines(st, run, ast, l.left-4))
	optical, active := g.opticalPanel(run, ast, "OPTICAL", theme.HexCyan, l.center, l.panelH, 1)
	cols := [][]string{left, optical}
	if l.right > 0 {
		cols = append(cols, g.threatColumn(run, l))
	}
	rows := joinColumns(cols...)

	w := g.contentWidth()
	ascii := st.Settings.ASCIISafe
	var segs []bannerSeg
	bg := "#2a1a06"
	bar := keybar{keys: []key.Binding{keys.Bail}}
	switch {
	case run.SkillCheck != nil:
		sc := run.SkillCheck
		left := math.Max(0, sc.Window-sc.Elapsed)
		pct := 0.0
		if sc.Window > 0 {
			pct = clampF(100*left/sc.Window, 0, 100)
		}
		head := theme.Gold.Bold(true).Render(theme.Glyph("target", ascii) + " PRESSURE POINT ACTIVE")
		if g.pulse() {
			head = theme.White.Bold(true).Render(theme.Glyph("target", ascii) + " PRESSURE POINT ACTIVE")
		}
		barW := clampInt(w-62, 6, 30)
		segs = []bannerSeg{
			{text: head, id: "btn:skillcheck"},
			{text: keycap("E", theme.HueGold) + theme.TxtStyle.Render(" FRACTURE"), id: "btn:skillcheck"},
			{text: theme.Gauge(pct, barW, ascii, theme.RampTimer...) + " " + theme.Gold.Render(fmt.Sprintf("%.1fs", left))},
		}
		bar.keys = []key.Binding{keys.Fracture, keys.Bail}
		bg = "#3a2a08"
	case depleted:
		segs = []bannerSeg{{text: theme.Green.Bold(true).Render("ROCK EMPTY")},
			{text: theme.TxtStyle.Render("everything aboard is yours if you get home")}}
		bar.keys = []key.Binding{keys.Depart}
		bg = "#0c2a16"
	case fuelDry:
		segs = []bannerSeg{{text: theme.Red.Bold(true).Render("TANKS DRY")},
			{text: theme.TxtStyle.Render("drill paused — decide now")}}
		bar.status = theme.Red.Render("▼ TANKS DRY")
		bg = "#2a0c12"
	case cargoFull:
		segs = []bannerSeg{{text: theme.Amber.Bold(true).Render("HOLD FULL")},
			{text: theme.TxtStyle.Render("bail with the current load")}}
		bar.status = theme.Amber.Render("HOLD FULL")
	default:
		segs = []bannerSeg{{text: theme.Amber.Bold(true).Render("DRILLING")},
			{text: theme.DimStyle.Render("cargo is kept only if you escape")}}
	}
	action := keycap("Q", theme.HueAmber) + theme.Amber.Bold(true).Render(" BAIL")
	if depleted {
		action = keycap("Q", theme.HueGreen) + theme.Green.Bold(true).Render(" DEPART")
	}
	segs = append(segs, bannerSeg{text: action, id: "btn:bail"})
	banner, hits := actionBanner(rightAlignLast(segs, w), w, bg)
	if active {
		g.addHit(l.left, bodyLineY(0), l.center, l.panelH, "btn:skillcheck", nil)
	}
	return g.runFrame(rows, banner, hits, bar)
}

// rightAlignLast pushes the final banner segment to the right edge by
// padding the one before it.
func rightAlignLast(segs []bannerSeg, w int) []bannerSeg {
	if len(segs) < 2 {
		return segs
	}
	used := 1
	for _, s := range segs {
		used += lipgloss.Width(s.text) + 2
	}
	if gap := w - used; gap > 0 {
		i := len(segs) - 2
		segs[i].text += strings.Repeat(" ", gap)
	}
	return segs
}

func (g *Game) renderTribute(st *sim.State, run *sim.ActiveRun, ast *sim.Asteroid) string {
	l := g.cockpitLayout()
	ascii := st.Settings.ASCIISafe
	credit := theme.Glyph("credit", ascii)
	pirateName := g.pirateName(run)
	totalCargo := st.CargoValue + run.CargoValue
	demand := min(totalCargo, int(float64(totalCargo)*g.content.Mining.TributeDemandPct))
	remaining := math.Max(0, g.content.Mining.TributeDecisionSeconds-run.TributeSecondsElapsed)
	armed := sim.HasWeapon(st)
	odds := int(math.Round(sim.EstimateOddsForRun(st, g.content, run) * 100))

	haul := []string{
		theme.Gold.Bold(true).Render(credit+" "+commas(totalCargo)) + theme.DimStyle.Render(" aboard"),
		theme.DimStyle.Render("keep ") + theme.Gold.Render(credit+" "+commas(totalCargo-demand)) + theme.DimStyle.Render(" if you pay"),
	}
	left := g.systemsColumn(st, run, ast, l, "AT STAKE", haul)

	iw := l.center - 4
	msg := []string{
		theme.Red.Bold(true).Render(pirateName),
		"",
	}
	msg = append(msg, wrapStyled(fmt.Sprintf(`"Drop %s %s from all cargo aboard or we open your hull."`, credit, commas(demand)), iw, theme.TxtStyle)...)
	msg = append(msg, "",
		spread(theme.DimStyle.Render("DEMAND"), theme.Red.Render(credit+" "+commas(demand)), iw),
		spread(theme.DimStyle.Render("YOU KEEP"), theme.Gold.Render(credit+" "+commas(totalCargo-demand)), iw))
	if p := g.content.PirateByID(run.PirateID); p != nil {
		msg = append(msg, spread(theme.DimStyle.Render("BOUNTY"), theme.Green.Render(credit+" "+commas(p.Bounty)), iw))
		if armed {
			msg = append(msg, spread(theme.DimStyle.Render("EST. ODDS"), theme.Amber.Render(fmt.Sprintf("%d%%", odds)), iw))
		}
	}
	timePct := 0.0
	if g.content.Mining.TributeDecisionSeconds > 0 {
		timePct = 100 * remaining / g.content.Mining.TributeDecisionSeconds
	}
	msg = append(msg, "", spread(theme.DimStyle.Render("DECIDE"), theme.Amber.Render(fmt.Sprintf("%.0fs", remaining)), iw),
		theme.Gauge(timePct, iw, ascii, theme.RampTimer...))
	center := box("TRANSMISSION", "", l.center, l.panelH, msg, theme.HexRed)
	cols := [][]string{left, center}
	if l.right > 0 {
		cols = append(cols, g.threatColumn(run, l))
	}

	segs := []bannerSeg{
		{text: keycap("X", theme.HueAmber) + theme.Amber.Bold(true).Render(" DROP CARGO"), id: "btn:tribute:accept"},
		{text: keycap("R", theme.HueRed) + theme.Red.Bold(true).Render(" REFUSE / RUN"), id: "btn:tribute:refuse"},
	}
	bar := keybar{keys: []key.Binding{keys.Drop, keys.Refuse}}
	if armed {
		segs = append(segs, bannerSeg{text: keycap("F", theme.HueRed) + theme.Red.Bold(true).Render(fmt.Sprintf(" FIGHT %d%%", odds)), id: "btn:tribute:fight"})
		bar.keys = append(bar.keys, keys.Fight)
	}
	banner, hits := actionBanner(segs, g.contentWidth(), "#2a0c12")
	return g.runFrame(joinColumns(cols...), banner, hits, bar)
}

func (g *Game) renderEscape(st *sim.State, run *sim.ActiveRun, ast *sim.Asteroid) string {
	l := g.cockpitLayout()
	ascii := st.Settings.ASCIISafe
	pct := 0.0
	if run.EscapeSecondsRequired > 0 {
		pct = clampF(run.EscapeSecondsElapsed/run.EscapeSecondsRequired*100, 0, 100)
	}
	remaining := math.Max(0, run.EscapeSecondsRequired-run.EscapeSecondsElapsed)

	left := g.systemsColumn(st, run, ast, l, "HAUL", g.haulLines(st, run, ast, l.left-4))
	title, accent := "ESCAPE BURN", theme.HexCyan
	if run.UnderAttack {
		title, accent = "UNDER FIRE", theme.HexRed
	}
	optical, _ := g.opticalPanel(run, ast, title, accent, l.center, l.panelH, 1-0.6*pct/100)
	cols := [][]string{left, optical}
	if l.right > 0 {
		cols = append(cols, g.threatColumn(run, l))
	}

	w := g.contentWidth()
	head := theme.Cyan.Bold(true).Render("ESCAPE VECTOR")
	bg := "#06202a"
	bar := keybar{status: theme.Cyan.Render("ESCAPING — NO INPUT ACCEPTED")}
	if run.UnderAttack {
		head = theme.Red.Bold(true).Render("UNDER FIRE")
		if g.pulse() {
			head = theme.White.Bold(true).Render("UNDER FIRE")
		}
		bg = "#2a0c12"
		bar.status = theme.Red.Render("UNDER FIRE — HULL FALLING")
	}
	gaugeW := clampInt(w-70, 8, 40)
	segs := []bannerSeg{
		{text: head},
		{text: theme.Gauge(pct, gaugeW, ascii, theme.RampShield...) + " " + theme.Cyan.Render(fmt.Sprintf("%3.0f%% · %.0fs", pct, remaining))},
		{text: theme.DimStyle.Render("no menu actions accepted")},
	}
	if run.UnderAttack {
		segs = append([]bannerSeg{segs[0], {text: theme.Cyan.Render("ESCAPE VECTOR")}}, segs[1:]...)
	}
	banner, hits := actionBanner(segs, w, bg)
	return g.runFrame(joinColumns(cols...), banner, hits, bar)
}

// wrapStyled word-wraps plain text to w cells and styles each line.
func wrapStyled(s string, w int, st lipgloss.Style) []string {
	var out []string
	for _, line := range strings.Split(ansi.Wordwrap(s, max(1, w), ""), "\n") {
		out = append(out, st.Render(line))
	}
	return out
}

func clampF(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
