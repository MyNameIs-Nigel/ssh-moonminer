package tui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mynameis-nigel/ssh-moonminer/internal/sim"
	"github.com/mynameis-nigel/ssh-moonminer/internal/tui/theme"
)

func (g *Game) keyLog(k string) []tea.Cmd {
	page := max(1, g.bodyHeight()-3)
	switch {
	case is(k, keys.LogBack):
		g.scr = scrChart
	case is(k, keys.Up):
		g.logScroll = max(0, g.logScroll-1)
	case is(k, keys.Down):
		g.logScroll++
	case is(k, keys.PageUp):
		g.logScroll = max(0, g.logScroll-page)
	case is(k, keys.PageDown):
		g.logScroll += page
	case is(k, keys.Top):
		g.logScroll = 0
	case is(k, keys.Bottom):
		g.logScroll = 1 << 30
	}
	return nil
}

func (g *Game) renderLog() string {
	st := g.snap.State
	accent := theme.Accent(theme.HueCyan)
	panelH := g.bodyHeight()
	panelW := g.contentWidth()
	panelBodyH := panelH - 2
	innerW := panelW - 5
	lines := g.logLines(&st, innerW)
	// bubbles/viewport windows and clamps the log; the offset lives on the
	// Game so the log keeps its place across renders.
	vp := viewport.New(viewport.WithWidth(innerW), viewport.WithHeight(panelBodyH))
	vp.SetContentLines(lines)
	vp.SetYOffset(g.logScroll)
	g.logScroll = vp.YOffset()
	body := lipgloss.JoinHorizontal(lipgloss.Top, padLines(vp.View(), 1), " ", scrollbar(vp.TotalLineCount(), panelBodyH, vp.YOffset(), st.Settings.ASCIISafe))
	title := "SHIP'S LOG"
	if vp.TotalLineCount() > panelBodyH {
		title += fmt.Sprintf(" — %.0f%%", vp.ScrollPercent()*100)
	}
	return theme.Panel(title, panelW, panelH, body, accent) + "\n" + g.renderKeybar("", scrollHelp, keys.PageDown, keys.Tabs, keys.LogBack)
}

func (g *Game) logLines(st *sim.State, innerW int) []string {
	stats := []string{
		fmt.Sprintf("RUNS: %s (departed %s / bailed %s / tribute %s / underfire %s / lost %s)",
			theme.Bright.Render(fmt.Sprintf("%d", st.Stats.RunsTotal)),
			theme.Green.Render(fmt.Sprintf("%d", st.Stats.RunsDeparted)),
			theme.Amber.Render(fmt.Sprintf("%d", st.Stats.RunsBailed)),
			theme.Amber.Render(fmt.Sprintf("%d", st.Stats.RunsTributePaid)),
			theme.Red.Render(fmt.Sprintf("%d", st.Stats.RunsEscapedUnderFire)),
			theme.Red.Render(fmt.Sprintf("%d", st.Stats.ShipsLost))),
		fmt.Sprintf("EARNED: %s  SOLD: %s  SPENT: %s  LEGENDARIES: %s",
			theme.Gold.Render(fmt.Sprintf("%d", st.Stats.CreditsEarned)),
			theme.Green.Render(fmt.Sprintf("%d", st.Stats.CargoValueSold)),
			theme.Red.Render(fmt.Sprintf("%d", st.Stats.CreditsSpent)),
			theme.Violet.Render(fmt.Sprintf("%d", st.Stats.LegendariesMined))),
	}
	lines := []string{
		theme.Cyan.Render("SERVICE RECORD"),
		strings.Join(stats, "\n"),
		"",
		theme.Bright.Render("RECENT RUNS"),
	}
	for _, r := range st.RunLog {
		lines = append(lines, g.formatRunLogRecord(st, r, innerW)...)
	}
	return lines
}

func (g *Game) formatRunLogRecord(st *sim.State, r sim.RunRecord, innerW int) []string {
	outcome := strings.ToUpper(r.Outcome)
	amount := r.CargoValueRecovered
	sign := "+"
	if r.CargoValueSold > 0 {
		amount = r.CargoValueSold
		sign = "$"
	} else if r.Outcome == string(sim.OutcomeShipLost) {
		amount = r.CargoValueLost
		sign = "-"
	}
	if st.Settings.WrapLongText {
		plain := fmt.Sprintf("%s %s %s %s%d", r.World, r.Asteroid, outcome, sign, amount)
		wrapped := wrapChartText(plain, innerW)
		out := make([]string, len(wrapped))
		for i, line := range wrapped {
			out[i] = g.styleRunLogPlainLine(line, r, outcome, sign, amount)
		}
		if r.CargoValueJettisoned > 0 {
			out = append(out, theme.Amber.Render(fmt.Sprintf("  TRIBUTE — dropped %d, retained %d", r.CargoValueJettisoned, r.CargoValueRecovered)))
		}
		return out
	}
	line := fmt.Sprintf("%s %s %s %s%d",
		theme.DimStyle.Render(r.World), theme.TxtStyle.Render(r.Asteroid),
		theme.OutcomeStyle(r.Outcome).Render(outcome), sign, amount)
	out := []string{ansi.Truncate(line, innerW, "…")}
	if r.CargoValueJettisoned > 0 {
		out = append(out, theme.Amber.Render(fmt.Sprintf("  TRIBUTE — dropped %d, retained %d", r.CargoValueJettisoned, r.CargoValueRecovered)))
	}
	return out
}

func (g *Game) styleRunLogPlainLine(plain string, r sim.RunRecord, outcome, sign string, amount int) string {
	worldPrefix := r.World + " "
	if strings.HasPrefix(plain, worldPrefix) {
		rest := strings.TrimPrefix(plain, worldPrefix)
		return theme.DimStyle.Render(r.World) + " " + g.styleRunLogRest(rest, r, outcome, sign, amount)
	}
	return g.styleRunLogRest(plain, r, outcome, sign, amount)
}

func (g *Game) styleRunLogRest(rest string, r sim.RunRecord, outcome, sign string, amount int) string {
	tail := fmt.Sprintf("%s %s%d", outcome, sign, amount)
	if idx := strings.LastIndex(rest, tail); idx >= 0 {
		asteroid := strings.TrimSpace(rest[:idx])
		return theme.TxtStyle.Render(asteroid) + " " +
			theme.OutcomeStyle(r.Outcome).Render(outcome) + " " +
			fmt.Sprintf("%s%d", sign, amount)
	}
	return theme.TxtStyle.Render(rest)
}

var onboardPages = []string{
	theme.TxtStyle.Render("Welcome, pilot. Mine the belts, bank credits, upgrade your ship."),
	theme.TxtStyle.Render("Chart → Belt → Mine → Escape → Summary. You must leave manually."),
	theme.TxtStyle.Render("Q bails early with what you hold; Q departs once the rock is empty."),
	theme.TxtStyle.Render("Pirates may demand tribute or attack — fleeing takes time, and"),
	theme.TxtStyle.Render("hull loss can destroy your ship. Ships are lives — mine wisely."),
}
