package tui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mynameis-nigel/ssh-moonminer/internal/sim"
	"github.com/mynameis-nigel/ssh-moonminer/internal/tui/theme"
)

// The Ops Console: the docked menu screens share a tab bar in the chrome and
// a status bar of vitals in the keybar's top row. Runs (belt, mining,
// summary) keep the cockpit HUD instead.

type menuTab struct {
	scr   screen
	key   string
	label string
}

var menuTabs = []menuTab{
	{scrChart, "1", "STAR CHART"},
	{scrPort, "2", "PORT"},
	{scrShipyard, "3", "SHIPYARD"},
	{scrLog, "4", "LOG"},
}

// isMenuScreen reports whether s is one of the tabbed Ops Console screens.
func isMenuScreen(s screen) bool {
	for _, t := range menuTabs {
		if t.scr == s {
			return true
		}
	}
	return false
}

// switchTab moves to the tab bound to k ("1"–"4"). It reports whether k
// named a tab. The shipyard needs the ship docked; the port opens either way
// and explains itself when offline.
func (g *Game) switchTab(k string) bool {
	for _, t := range menuTabs {
		if t.key != k {
			continue
		}
		if t.scr == g.scr {
			return true
		}
		if t.scr == scrShipyard && !g.snap.State.IsDocked() {
			g.setFlash("STILL IN BELT — RETURN TO BELT, THEN [Q] DOCK")
			return true
		}
		g.openScreen(t.scr)
		return true
	}
	return false
}

// openScreen enters a menu screen with its selection reset.
func (g *Game) openScreen(s screen) {
	switch s {
	case scrShipyard:
		g.shipyardPane = shipyardPaneHangar
	case scrPort:
		g.portSel = 0
	case scrLog:
		g.logScroll = 0
	}
	g.scr = s
}

// renderTabs draws the three-row Ops Console header: boxed tabs on the left,
// the game title above and the pilot and balance beside them on the right.
func (g *Game) renderTabs() string {
	st := &g.snap.State
	ascii := st.Settings.ASCIISafe
	width := g.contentWidth()
	tl, tr, side, h, joinL, joinR, tee := "╭", "╮", "│", "─", "┘", "└", "┴"
	if ascii {
		tl, tr, side, h, joinL, joinR, tee = "+", "+", "|", "-", "+", "+", "+"
	}
	var top, mid, bot strings.Builder
	top.WriteString(" ")
	mid.WriteString(" ")
	bot.WriteString(theme.LineStyle.Render(h))
	x := 1
	for i, t := range menuTabs {
		label := t.key + " " + t.label
		w := lipgloss.Width(label) + 4
		on := t.scr == g.scr
		border := theme.LineStyle
		text := theme.DimStyle.Render(label)
		if on {
			border = theme.AccentStyle
			text = theme.White.Bold(true).Render(label)
		}
		top.WriteString(border.Render(tl + strings.Repeat(h, w-2) + tr))
		mid.WriteString(border.Render(side) + " " + text + " " + border.Render(side))
		if on {
			bot.WriteString(border.Render(joinL) + strings.Repeat(" ", w-2) + border.Render(joinR))
		} else {
			bot.WriteString(theme.LineStyle.Render(tee + strings.Repeat(h, w-2) + tee))
		}
		g.addHit(x, 0, w, chromeH, fmt.Sprintf("tab:%d", i), i)
		x += w
		if i < len(menuTabs)-1 {
			top.WriteString(" ")
			mid.WriteString(" ")
			bot.WriteString(theme.LineStyle.Render(h))
			x++
		}
	}
	used := x
	bot.WriteString(theme.LineStyle.Render(strings.Repeat(h, max(0, width-used))))

	title := theme.Cyan.Bold(true).Render("MOON MINER")
	if g.id.IsGuest() {
		title = theme.Gold.Render("GUEST · NOT SAVED")
	}
	credits := theme.Gold.Bold(true).Render(theme.Glyph("credit", ascii) + " " + commas(st.Credits))
	room := width - used - 2
	pilot := "PILOT: " + strings.ToUpper(g.id.Label())
	avail := room - lipgloss.Width(credits) - 2
	if avail < lipgloss.Width(pilot) {
		pilot = strings.ToUpper(g.id.Label())
	}
	if avail < lipgloss.Width(pilot) {
		pilot = ansi.Truncate(pilot, max(0, avail), "…")
	}
	right := credits
	if pilot != "" {
		right = theme.Violet.Render(pilot) + "  " + credits
	}
	pad := func(b *strings.Builder, s string) string {
		line := b.String()
		gap := width - lipgloss.Width(line) - lipgloss.Width(s) - 1
		if gap < 1 {
			return line
		}
		return line + strings.Repeat(" ", gap) + s
	}
	return pad(&top, title) + "\n" + pad(&mid, right) + "\n" + bot.String()
}

// renderStatusBar is the Ops Console status row: where the ship is, then its
// vitals as chips, right-aligned.
func (g *Game) renderStatusBar(width int) string {
	st := &g.snap.State
	mode := theme.ModeChip("DOCKED", theme.HueGreen)
	where := ""
	if system := g.content.SystemByID(st.SystemID); system != nil {
		where = system.Name
	}
	if !st.IsDocked() {
		mode = theme.ModeChip("IN BELT", theme.HueAmber)
		if w := g.content.WorldByIndex(st.WorldIdx); w != nil {
			where = w.Name
		}
	}
	fuel, tank := sim.FuelAmount(st, g.content), sim.TankSize(st, g.content)
	hullPct := sim.HullPct(st, g.content)
	chips := []string{
		theme.Chip(fmt.Sprintf("FUEL %.0f/%.0f", fuel, tank), theme.FuelStyle(fuel/tank*100)),
		theme.Chip(fmt.Sprintf("HULL %.0f%%", hullPct), theme.HullStyle(hullPct)),
	}
	if hp, maxHP, damaged := sim.ShieldStatus(st, g.content); maxHP > 0 {
		style := theme.Cyan
		if damaged {
			style = theme.Red
		}
		chips = append(chips, theme.Chip(fmt.Sprintf("SHD %.0f/%.0f", hp, maxHP), style))
	}
	cargo := st.CargoUnits + sim.RunHeldUnits(st.Run)
	chips = append(chips, theme.Chip(fmt.Sprintf("HOLD %.0f/%.0f", cargo, sim.CargoCapacityUnits(st, g.content)), theme.Gold))
	right := strings.Join(chips, " ")
	left := mode
	if where != "" {
		left += " " + theme.DimStyle.Render(where)
	}
	gap := width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		left = mode
		gap = width - lipgloss.Width(left) - lipgloss.Width(right)
	}
	if gap < 1 {
		return ansi.Truncate(left+" "+right, width, "")
	}
	return left + strings.Repeat(" ", gap) + right
}

// renderToast floats the live flash message above the keybar's right end.
func (g *Game) renderToast(frame string) string {
	if g.flash.text == "" {
		return frame
	}
	layout := g.frameLayout()
	toast := theme.Toast(g.flash.text, theme.HueRed, layout.Width-2, g.snap.State.Settings.ASCIISafe)
	lines := strings.Split(toast, "\n")
	w, h := overlayBounds(lines)
	// Inside the bottom-right corner of the body, clear of panel borders.
	x0 := max(0, layout.Width-w-2)
	y0 := layout.Height - keybarH - h - 1
	base := normalizeFrameLines(strings.Split(frame, "\n"), layout.Width, layout.Height)
	for i, line := range lines {
		row := y0 + i
		if row < 0 || row >= len(base) {
			continue
		}
		base[row] = overlayLine(base[row], x0, line, layout.Width)
	}
	return strings.Join(base, "\n")
}

// commas formats n with thousands separators.
func commas(n int) string {
	s := fmt.Sprintf("%d", n)
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}
