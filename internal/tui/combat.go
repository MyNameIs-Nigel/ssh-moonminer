package tui

import (
	"fmt"
	"math"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/mynameis-nigel/ssh-moonminer/internal/sim"
	"github.com/mynameis-nigel/ssh-moonminer/internal/tui/theme"
)

// combatIntroDoneMsg fires once, ~2s after the COMBAT MODE interstitial
// opens, unless it's dismissed sooner by a keypress.
type combatIntroDoneMsg struct{}

const combatIntroHold = 2 * time.Second

func combatIntroCmd() tea.Cmd {
	return tea.Tick(combatIntroHold, func(time.Time) tea.Msg { return combatIntroDoneMsg{} })
}

// syncCombatEntry checks the just-refreshed snapshot for a fresh transition
// into PhaseCombat and, if found, arms the COMBAT MODE interstitial. Call
// after every place g.snap is assigned from a live sim snapshot (the
// snapMsg handler and refreshSnap) so both server-driven and player-driven
// entries (Fight, Refuse, an immediate attack arriving) trigger it exactly
// once per engagement.
func (g *Game) syncCombatEntry() []tea.Cmd {
	run := g.snap.State.Run
	inCombat := run != nil && run.Phase == sim.PhaseCombat
	if !inCombat {
		g.combatEntered = false
		return nil
	}
	if g.combatEntered {
		return nil
	}
	g.combatEntered = true
	if g.snap.State.Settings.ReducedMotion {
		return nil
	}
	g.combatIntroActive = true
	return []tea.Cmd{combatIntroCmd()}
}

const (
	combatBg  = "#3a2208" // theme's hueColors(HueAmber) background
	combatFg  = "#ffae3f" // theme's amberC
	combatDim = "#a66a1a" // theme's amberDimC
)

// renderCombatIntro draws the "COMBAT MODE ENGAGED" flood card inside the
// shared frame shell — the death screen's renderDeathFinal pattern in amber
// instead of red, held for combatIntroHold before the tactical scope takes
// over.
func (g *Game) renderCombatIntro() string {
	layout := g.frameLayout()
	bgStyle := lipgloss.NewStyle().Background(lipgloss.Color(combatBg))
	titleStyle := bgStyle.Foreground(lipgloss.Color(combatFg)).Bold(true)
	subStyle := bgStyle.Foreground(lipgloss.Color(combatDim))

	msg := titleStyle.Render("⚠ COMBAT MODE ENGAGED ⚠")
	if run := g.snap.State.Run; run != nil && run.Combat != nil {
		st := g.snap.State
		sub := fmt.Sprintf("%s — BOUNTY %s %d", run.Combat.PirateName,
			theme.Glyph("credit", st.Settings.ASCIISafe), run.Combat.Bounty)
		msg += "\n" + subStyle.Render(sub)
	}

	chrome := strings.Join([]string{
		bgStyle.Render(strings.Repeat(" ", layout.Width)),
		bgStyle.Render(strings.Repeat(" ", layout.Width)),
		bgStyle.Render(strings.Repeat(" ", layout.Width)),
	}, "\n")

	body := lipgloss.Place(layout.Width, layout.BodyH, lipgloss.Center, lipgloss.Center, msg,
		lipgloss.WithWhitespaceStyle(bgStyle))

	hint := subStyle.Render("brace for impact")
	keybar := lipgloss.Place(layout.Width, keybarH, lipgloss.Center, lipgloss.Bottom, hint,
		lipgloss.WithWhitespaceStyle(bgStyle))

	return chrome + "\n" + body + "\n" + keybar
}

func (g *Game) keyCombat(m tea.KeyPressMsg) []tea.Cmd {
	k := m.String()
	run := g.snap.State.Run
	if run == nil || run.Phase != sim.PhaseCombat {
		return nil
	}
	switch {
	case is(k, keys.Fire):
		if !sim.HasPulseLaser(&g.snap.State) {
			return nil
		}
		snap, err := g.sess.FireWeapons(g.now)
		return g.refreshSnap(snap, err)
	case is(k, keys.Missile):
		if !sim.HasMissileLauncher(&g.snap.State) {
			return nil
		}
		snap, err := g.sess.FireMissile(g.now)
		return g.refreshSnap(snap, err)
	case is(k, keys.Escape):
		snap, err := g.sess.CombatEscape(g.now)
		return g.refreshSnap(snap, err)
	}
	return nil
}

// tacticalBG tints the scope so combat reads apart from the optical view.
const tacticalBG = "#0b0a16"

// renderCombatScope draws the tactical scope: range arcs around the ship,
// the firing band, and the pirate plotted from the sim's Bearing and Range,
// boxed by a reticle that closes as the firing solution builds.
func (g *Game) renderCombatScope(cs *sim.CombatState, w, h int) string {
	if w < 1 || h < 1 {
		return ""
	}
	ascii := g.snap.State.Settings.ASCIISafe
	c := newCanvas(w, h, ascii)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c.fillBG(x, y, tacticalBG)
		}
	}
	cc := g.content.Combat
	arcCenter := clampF(cc.ArcCenter, 0, 1)
	arcHalf := cc.ArcHalfWidth
	if arcHalf <= 0 {
		arcHalf = 0.18
	}
	ax, ay := clampInt(int(arcCenter*float64(w-1)), 0, w-1), h-1
	px, py := float64(ax*2+1), float64(ay*4+2)
	rowOf := func(r float64) int { return clampInt(int((1-r)*float64(h-2)), 0, h-2) }
	arc := cellStyle{fg: "#4a2030"}
	by := rowOf(cs.Range)
	for _, r := range []float64{0.25, 0.5, 0.75, 1} {
		d := float64(ay-rowOf(r)) * 4
		c.ellipse(px, py, d, d, arc, 3)
		label := fmt.Sprintf("%.0f", 120+r*680)
		if r == 1 {
			label += " m"
		}
		if y := rowOf(r); y < ay-1 && (y < by-1 || y > by+2) {
			c.text(ax+1, y, label, cellStyle{fg: "#6a3a4a"})
		}
	}
	band := cellStyle{fg: "#5a3a10"}
	for _, edge := range []float64{arcCenter - arcHalf, arcCenter + arcHalf} {
		x := clampF(edge, 0, 1) * float64(w-1)
		c.line(x*2+1, 0, x*2+1, py-4, band, 2)
	}

	bx := clampInt(int(cs.Bearing*float64(w-1)), 1, max(1, w-2))
	ship, tri := "▄█▄", "▲ you"
	if ascii {
		ship, tri = "<#>", "^ you"
	}
	hot := cellStyle{fg: theme.HexRed, bold: true}
	c.text(bx-1, by, ship, hot)
	if bx+3+len(cs.PirateName) < w {
		c.text(bx+3, by, cs.PirateName, cellStyle{fg: theme.HexRed})
	} else if bx-3-len(cs.PirateName) >= 0 {
		c.text(bx-3-len(cs.PirateName), by, cs.PirateName, cellStyle{fg: theme.HexRed})
	}
	if sim.HasPulseLaser(&g.snap.State) {
		gap := 2 + int(math.Round((1-clampF(cs.Solution, 0, 1))*3))
		ret := cellStyle{fg: theme.HexGold}
		if cs.LockRemaining > 0 {
			ret = cellStyle{fg: theme.HexDim}
		}
		corners := [4]string{"┌", "┐", "└", "┘"}
		if ascii {
			corners = [4]string{"+", "+", "+", "+"}
		}
		c.set(bx-gap, by-1, corners[0], ret)
		c.set(bx+gap, by-1, corners[1], ret)
		c.set(bx-gap, by+1, corners[2], ret)
		c.set(bx+gap, by+1, corners[3], ret)
		sol := fmt.Sprintf("SOLUTION %.0f%%", cs.Solution*100)
		c.text(clampInt(bx-len(sol)/2, 0, max(0, w-len(sol))), min(h-2, by+2), sol, cellStyle{fg: ret.fg, bold: true})
	}
	c.text(clampInt(ax-2, 0, max(0, w-5)), ay, tri, cellStyle{fg: theme.HexCyan, bold: true})
	return c.String()
}

// renderCombat draws the combat cockpit for ActiveRun.Phase == PhaseCombat:
// the ship on the left, the tactical scope in the centre, the target and
// its log on the right. Autocannons fire on their own; Pulse Lasers use F
// and Missile Launchers G. Weaponless ships can only run.
func (g *Game) renderCombat(st *sim.State, run *sim.ActiveRun) string {
	cs := run.Combat
	if cs == nil {
		return g.renderBelt()
	}
	l := g.cockpitLayout()
	ascii := st.Settings.ASCIISafe
	credit := theme.Glyph("credit", ascii)
	pulseArmed := sim.HasPulseLaser(st)
	missileFitted := sim.HasMissileLauncher(st)
	missileAmmo := sim.MissileAmmo(st)
	missileCapacity := sim.MissileCapacityFor(st, g.content, st.ActiveShipID)
	autocannonDPS := sim.AutocannonDamagePerSecond(st, g.content)

	// YOU: the ship's gauges, then weapons.
	gs := g.systemGauges(st, run, nil)
	gs = gs[:len(gs)-3] // shield and hull; fuel, hold and rock are not the fight
	heatCap := sim.HeatCapacity(st, g.content)
	if pulseArmed && heatCap > 0 {
		heatPct := clampF(100*cs.Heat/heatCap, 0, 100)
		value := theme.GaugeStyle(heatPct, true).Render(fmt.Sprintf("%.0f%%", heatPct))
		if cs.LockRemaining > 0 {
			value = theme.Red.Bold(true).Render(fmt.Sprintf("LOCKED %.1fs", cs.LockRemaining))
		}
		gs = append(gs, gauge{key: "heat", label: "HEAT", value: value, pct: heatPct, ramp: theme.RampHeat})
	}
	iw := l.left - 4
	var weapons []string
	if missileFitted {
		pips := strings.Repeat("▮", missileAmmo) + strings.Repeat("▯", max(0, missileCapacity-missileAmmo))
		if ascii {
			pips = strings.Repeat("#", missileAmmo) + strings.Repeat("-", max(0, missileCapacity-missileAmmo))
		}
		status := theme.Green.Render("ready")
		switch {
		case missileAmmo == 0:
			status = theme.DimStyle.Render("reload at dock")
		case cs.MissileCooldown > 0:
			status = theme.Amber.Render(fmt.Sprintf("cooldown %.1fs", cs.MissileCooldown))
		}
		weapons = append(weapons, spread(theme.DimStyle.Render("MISSILES ")+theme.Red.Render(pips), status, iw))
	}
	if autocannonDPS > 0 {
		weapons = append(weapons, spread(theme.DimStyle.Render("AUTOCANNON"), theme.Amber.Render(fmt.Sprintf("%.1f dps", autocannonDPS)), iw))
	}
	if !pulseArmed && !missileFitted && autocannonDPS <= 0 {
		weapons = append(weapons, theme.Amber.Render("no weapons fitted — run"))
	}

	// TARGET: the pirate's hull and the odds.
	pirateHullPct := 0.0
	if cs.PirateMaxHull > 0 {
		pirateHullPct = clampF(100*cs.PirateHull/cs.PirateMaxHull, 0, 100)
	}
	target := []gauge{
		{key: "pirate", label: "HULL", pct: pirateHullPct, ramp: theme.RampDanger,
			value: theme.Red.Render(fmt.Sprintf("%.0f / %.0f", cs.PirateHull, cs.PirateMaxHull))},
		{label: "EST. ODDS", pct: float64(cs.OddsPct), ramp: theme.RampTimer,
			value: theme.Amber.Render(fmt.Sprintf("%d%%", cs.OddsPct))},
	}
	stake := []string{
		theme.Gold.Bold(true).Render(credit+" "+commas(st.CargoValue+run.CargoValue)) + theme.DimStyle.Render(" lost if the hull goes"),
		theme.Green.Bold(true).Render(credit+" "+commas(cs.Bounty)) + theme.DimStyle.Render(" bounty on a kill"),
	}

	logLines := func(n, w int) []string {
		var out []string
		for i := 0; i < len(cs.Log) && len(out) < n; i++ {
			out = append(out, clipLine(theme.TxtStyle.Render(cs.Log[i]), w))
		}
		if len(out) == 0 {
			out = g.journalLines(run, n, w)
		}
		return out
	}

	var left, right []string
	if l.right > 0 {
		youRows := l.panelH - 6
		tall, spaced := fitGauges(len(gs), youRows-len(weapons)-3)
		you := g.gaugeRows(gs, iw, tall, spaced)
		you = append(append(you, ""), weapons...)
		youH := min(len(you)+2, l.panelH-len(stake)-2)
		left = stack(l.left, l.panelH,
			box("YOU", g.shipModelName(st), l.left, youH, you, theme.HexCyan),
			box("AT STAKE", "", l.left, l.panelH-youH, stake, theme.HexGold))
		riw := l.right - 4
		tTall, _ := fitGauges(2, l.panelH/2-3)
		tb := append([]string{spread(theme.Red.Bold(true).Render(cs.PirateName), theme.DimStyle.Render(fmt.Sprintf("~%.0f m", 120+cs.Range*680)), riw)},
			g.gaugeRows(target, riw, tTall, false)...)
		tH := len(tb) + 2
		right = stack(l.right, l.panelH,
			box("TARGET", "", l.right, tH, tb, theme.HexRed),
			box("EVENTS", "", l.right, l.panelH-tH, logLines(l.panelH-tH-2, riw), theme.HexCyan))
	} else {
		you := append(g.gaugeRows(gs, iw, false, false), weapons...)
		youH := len(you) + 2
		tb := append([]string{theme.Red.Bold(true).Render(cs.PirateName)}, g.gaugeRows(target, iw, false, false)...)
		tH := len(tb) + 2
		blocks := [][]string{box("YOU", "", l.left, youH, you, theme.HexCyan), box("TARGET", "", l.left, tH, tb, theme.HexRed)}
		if rest := l.panelH - youH - tH; rest >= 3 {
			blocks = append(blocks, box("LOG", "", l.left, rest, logLines(rest-2, iw), theme.HexCyan))
		}
		left = stack(l.left, l.panelH, blocks...)
	}

	line := lipgloss.NewStyle().Foreground(lipgloss.Color(theme.HexLine))
	scope := box("TACTICAL SCOPE", fmt.Sprintf("RANGE ~%.0f m", 120+cs.Range*680), l.center, l.panelH, nil, theme.HexRed)
	for i, r := range strings.Split(g.renderCombatScope(cs, l.center-2, l.panelH-2), "\n") {
		if i+1 < len(scope)-1 {
			scope[i+1] = line.Render("│") + r + line.Render("│")
		}
	}
	cols := [][]string{left, scope}
	if l.right > 0 {
		cols = append(cols, right)
	}

	// Banner: fire, missile, escape.
	var segs []bannerSeg
	bar := keybar{}
	if pulseArmed {
		text := keycap("F", theme.HueRed) + theme.TxtStyle.Bold(true).Render(" FIRE ") +
			theme.Gauge(cs.Solution*100, 10, ascii, theme.RampTimer...) + theme.Gold.Render(fmt.Sprintf(" %.0f%%", cs.Solution*100))
		if cs.LockRemaining > 0 {
			text = theme.DimStyle.Render(fmt.Sprintf("[F] FIRE — LOCKED %.1fs", cs.LockRemaining))
		}
		segs = append(segs, bannerSeg{text: text, id: "btn:combat:fire"})
		bar.keys = append(bar.keys, keys.Fire)
	}
	if missileFitted {
		seg := bannerSeg{text: theme.DimStyle.Render("[G] MISSILE — RELOAD AT DOCK")}
		switch {
		case missileAmmo > 0 && cs.MissileCooldown > 0:
			seg.text = theme.DimStyle.Render(fmt.Sprintf("[G] MISSILE — COOLDOWN %.1fs", cs.MissileCooldown))
		case missileAmmo > 0:
			seg = bannerSeg{text: keycap("G", theme.HueGold) + theme.TxtStyle.Bold(true).Render(" MISSILE ") + theme.DimStyle.Render(fmt.Sprintf("%d left", missileAmmo)), id: "btn:combat:missile"}
		}
		segs = append(segs, seg)
		bar.keys = append(bar.keys, keys.Missile)
	}
	depleted := false
	if ast, _ := sim.FindAsteroid(st, run.AsteroidID); ast != nil {
		depleted = sim.RunDepleted(st, g.content, ast, run)
	}
	if cs.EscapeStarted {
		pct := 0.0
		if run.EscapeSecondsRequired > 0 {
			pct = clampF(run.EscapeSecondsElapsed/run.EscapeSecondsRequired*100, 0, 100)
		}
		remaining := math.Max(0, run.EscapeSecondsRequired-run.EscapeSecondsElapsed)
		segs = append(segs, bannerSeg{text: theme.Cyan.Bold(true).Render("ESCAPE BURN ") +
			theme.Gauge(pct, 10, ascii, theme.RampShield...) + theme.Cyan.Render(fmt.Sprintf(" %.0fs", remaining))})
		bar.status = theme.Amber.Render("ESCAPE BURN RUNNING")
	} else {
		label := " BAIL"
		if depleted {
			label = " DEPART"
		}
		segs = append(segs, bannerSeg{text: keycap("Q", theme.HueCyan) + theme.Cyan.Bold(true).Render(label), id: "btn:combat:escape"})
		bar.keys = append(bar.keys, keys.Escape)
	}
	if pulseArmed && heatCap > 0 && l.right == 0 && cs.LockRemaining <= 0 {
		segs = append(segs, bannerSeg{text: theme.DimStyle.Render(fmt.Sprintf("heat %.0f%%", clampF(100*cs.Heat/heatCap, 0, 100)))})
	}
	banner, hits := actionBanner(segs, g.contentWidth(), "#2a0c12")
	return g.runFrame(joinColumns(cols...), banner, hits, bar)
}

// shipModelName is the active ship's model name for panel labels.
func (g *Game) shipModelName(st *sim.State) string {
	if m := g.content.ShipByID(st.ActiveShipID); m != nil {
		return strings.ToUpper(m.Name)
	}
	return ""
}
