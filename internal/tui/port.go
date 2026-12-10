package tui

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/mynameis-nigel/ssh-moonminer/internal/sim"
	"github.com/mynameis-nigel/ssh-moonminer/internal/tui/theme"
)

// portService is one row of the Port tab's services list. Its binding is the
// same hotkey the star chart has always accepted, so muscle memory carries
// over, and activating the row is exactly pressing that key.
type portService struct {
	id      string
	binding key.Binding
	title   string
	desc    string
	enabled bool
}

func (s portService) Title() string       { return s.title }
func (s portService) Description() string { return s.desc }
func (s portService) FilterValue() string { return s.title }

func (g *Game) portServices() []portService {
	st := &g.snap.State
	docked := st.IsDocked()
	ascii := st.Settings.ASCIISafe
	credit := theme.Glyph("credit", ascii) + " "
	fuel, tank := sim.FuelAmount(st, g.content), sim.TankSize(st, g.content)
	refuel, repair := sim.RefuelCost(st, g.content), sim.RepairCost(st, g.content)
	hullPct := sim.HullPct(st, g.content)

	sale := st.CargoValue + st.BountyVouchers
	sellDesc := "hold empty"
	if sale > 0 {
		sellDesc = fmt.Sprintf("%s%s for %.0f u", credit, commas(sale), st.CargoUnits)
		if st.CargoUnits <= 0 {
			sellDesc = fmt.Sprintf("%s%s in bounty vouchers", credit, commas(sale))
		}
	}
	refuelDesc := fmt.Sprintf("tank full · %.0f/%.0f", fuel, tank)
	if refuel > 0 {
		refuelDesc = fmt.Sprintf("%.0f/%.0f · %s%s to fill", fuel, tank, credit, commas(refuel))
	}
	repairDesc := "hull intact"
	if hullPct < 100 {
		repairDesc = fmt.Sprintf("%.0f%% · %s%s", hullPct, credit, commas(repair))
	}
	rating := "uncertified"
	if st.JumpClass >= 0 {
		rating = "class " + sim.GradeLetter(st.JumpClass)
	}
	certifyDesc := rating + " · fully certified"
	if next := sim.NextRating(st, g.content); next != nil {
		certifyDesc = fmt.Sprintf("%s · next %s for %s%s", rating, next.Name, credit, commas(next.Price))
	}

	services := []portService{
		{"svc:sell", keys.Sell, "Sell cargo", sellDesc, docked && sale > 0},
		{"svc:refuel", keys.Refuel, "Refuel", refuelDesc, docked && refuel > 0 && st.Credits >= g.content.Port.RefuelPerPoint},
		{"svc:repair", keys.Repair, "Repair hull", repairDesc, docked && hullPct < 100 && st.Credits >= repair},
		{"svc:certify", keys.Certify, "Certify jump rating", certifyDesc, docked},
		{"svc:ferry", keys.Ferry, "Hauler ferry", "move a hangar ship to this system", docked},
	}
	if sim.InsuranceEligible(st, g.content) {
		services = append(services, portService{"svc:insurance", keys.Insurance, "Insurance advance",
			fmt.Sprintf("%s%s to get flying again", credit, commas(g.content.Port.InsuranceCredits)), docked})
	}
	return services
}

func (g *Game) keyPort(k string) []tea.Cmd {
	services := g.portServices()
	n := len(services)
	g.portSel = clampInt(g.portSel, 0, n-1)
	switch {
	case is(k, keys.PortBack):
		g.scr = scrChart
		return nil
	case is(k, keys.Up):
		g.portSel = (g.portSel - 1 + n) % n
		return nil
	case is(k, keys.Down):
		g.portSel = (g.portSel + 1) % n
		return nil
	case is(k, keys.PortUse):
		return g.activatePortService(services[g.portSel])
	}
	for i, s := range services {
		if is(k, s.binding) {
			g.portSel = i
			return g.activatePortService(s)
		}
	}
	return nil
}

// activatePortService runs a service through the star chart's handler, which
// owns the docked gating, the sim calls and their error flashes.
func (g *Game) activatePortService(s portService) []tea.Cmd {
	keysFor := s.binding.Keys()
	if len(keysFor) == 0 {
		return nil
	}
	scr := g.scr
	cmds := g.keyChart(keysFor[0])
	if g.scr == scrChart {
		g.scr = scr
	}
	return cmds
}

func (g *Game) renderPort() string {
	st := &g.snap.State
	docked := st.IsDocked()
	leftW, rightW := chartPaneWidths(g.contentWidth())
	panelH := g.bodyHeight()
	innerH := panelH - 2
	accent := theme.Accent(theme.HueCyan)
	services := g.portServices()
	g.portSel = clampInt(g.portSel, 0, len(services)-1)

	listBody := g.renderServiceList(services, leftW-2, innerH)
	for i := range services {
		row := i * 2
		if row+1 < innerH {
			g.addHit(1, panelBodyY(row), leftW-2, 2, "port:"+services[i].id, i)
		}
	}
	title := "PORT SERVICES"
	if system := g.content.SystemByID(st.SystemID); system != nil {
		title += " — " + system.Name
	}
	if !docked {
		title = "PORT SERVICES — OFFLINE"
	}
	detail := g.renderServiceDetail(services[g.portSel], rightW-4, innerH)
	body := lipgloss.JoinHorizontal(lipgloss.Top,
		theme.Panel(title, leftW, panelH, listBody, accent),
		theme.Panel(strings.ToUpper(services[g.portSel].title), rightW, panelH, padLines(detail, 1), accent),
	)
	bindings := []key.Binding{keys.Up, keys.PortUse, keys.Tabs, keys.PortBack, keys.Help}
	return body + "\n" + g.renderKeybar("", bindings...)
}

// renderServiceList draws the services with bubbles/list's default delegate,
// restyled to the theme. Disabled services render dim but stay selectable so
// the detail pane can say why they are unavailable.
func (g *Game) renderServiceList(services []portService, w, h int) string {
	items := make([]list.Item, len(services))
	for i, s := range services {
		label := s.binding.Help().Key
		s.title = fmt.Sprintf("%-2s %s", strings.ToUpper(label), s.title)
		s.desc = "   " + s.desc
		items[i] = s
	}
	d := list.NewDefaultDelegate()
	d.SetSpacing(0)
	border := lipgloss.NormalBorder()
	if g.snap.State.Settings.ASCIISafe {
		border = lipgloss.ASCIIBorder()
	}
	accent := lipgloss.Color(theme.Accent(theme.HueCyan))
	d.Styles.NormalTitle = theme.TxtStyle.Padding(0, 0, 0, 2)
	d.Styles.NormalDesc = theme.DimStyle.Padding(0, 0, 0, 2)
	d.Styles.SelectedTitle = theme.White.Bold(true).Border(border, false, false, false, true).
		BorderForeground(accent).Padding(0, 0, 0, 1)
	d.Styles.SelectedDesc = theme.Bright.Border(border, false, false, false, true).
		BorderForeground(accent).Padding(0, 0, 0, 1)
	d.Styles.DimmedTitle = theme.DimStyle.Padding(0, 0, 0, 2)
	d.Styles.DimmedDesc = theme.DimStyle.Faint(true).Padding(0, 0, 0, 2)
	l := list.New(items, disabledAwareDelegate{d, services}, w, h)
	l.SetShowTitle(false)
	l.SetShowStatusBar(false)
	l.SetShowHelp(false)
	l.SetShowPagination(false)
	l.SetShowFilter(false)
	l.SetFilteringEnabled(false)
	l.Select(g.portSel)
	return l.View()
}

// disabledAwareDelegate renders unavailable services with the delegate's
// dimmed styles while keeping the selected row's accent border.
type disabledAwareDelegate struct {
	list.DefaultDelegate
	services []portService
}

func (d disabledAwareDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	if index < len(d.services) && !d.services[index].enabled && index != m.Index() {
		dd := d.DefaultDelegate
		dd.Styles.NormalTitle = dd.Styles.DimmedTitle
		dd.Styles.NormalDesc = dd.Styles.DimmedDesc
		dd.Render(w, m, index, item)
		return
	}
	d.DefaultDelegate.Render(w, m, index, item)
}

// renderServiceDetail explains the selected service: what it costs, what it
// will change, and why it is unavailable when it is.
func (g *Game) renderServiceDetail(s portService, w, h int) string {
	st := &g.snap.State
	ascii := st.Settings.ASCIISafe
	credit := theme.Glyph("credit", ascii) + " "
	var lines []string
	if !st.IsDocked() {
		lines = append(lines, theme.Red.Render("OFFLINE — the ship is out at the belt."),
			theme.DimStyle.Render("Return to the belt and dock to use the port."), "")
	}
	gauge := func(label string, bar string, value string) {
		lines = append(lines, label, bar+" "+value, "")
	}
	switch s.id {
	case "svc:sell":
		lines = append(lines, g.renderSaleTable(w)...)
	case "svc:refuel":
		fuel, tank := sim.FuelAmount(st, g.content), sim.TankSize(st, g.content)
		pct := fuel / tank * 100
		gauge("FUEL", theme.FuelBar(pct, max(4, w-12)), theme.FuelStyle(pct).Render(fmt.Sprintf("%.0f/%.0f", fuel, tank)))
		lines = append(lines,
			fmt.Sprintf("Price  %s per point", theme.Gold.Render(credit+commas(g.content.Port.RefuelPerPoint))),
			fmt.Sprintf("To fill %s", theme.Gold.Render(credit+commas(sim.RefuelCost(st, g.content)))))
		if st.Credits < sim.RefuelCost(st, g.content) {
			lines = append(lines, theme.Amber.Render("Refuel buys as many whole points as you can afford."))
		}
	case "svc:repair":
		pct := sim.HullPct(st, g.content)
		gauge("HULL", theme.HullBar(pct, max(4, w-12)),
			theme.HullStyle(pct).Render(fmt.Sprintf("%d/%d", sim.ActiveShip(st).Hull, sim.MaxHull(st, g.content))))
		lines = append(lines, fmt.Sprintf("Cost  %s", theme.Gold.Render(credit+commas(sim.RepairCost(st, g.content)))), "",
			g.renderDockShieldService(st))
		if st.Credits < sim.RepairCost(st, g.content) && pct < 100 {
			lines = append(lines, theme.Red.Render("Not enough credits for a full repair."))
		}
	case "svc:certify":
		lines = append(lines, g.renderCertifySummary(w)...)
	case "svc:ferry":
		lines = append(lines,
			"A hauler carries one of your hangar ships to this",
			"system, so you can fly it here without jumping.",
			"", theme.DimStyle.Render("Enter opens the ferry manifest."))
	case "svc:insurance":
		lines = append(lines,
			"You are short of the fuel and credits to fly.",
			fmt.Sprintf("The insurer advances %s once,", theme.Gold.Render(credit+commas(g.content.Port.InsuranceCredits))),
			"so a bad run never ends the game.")
	}
	if s.enabled {
		lines = append(lines, "", theme.Bright.Bold(true).Render("ENTER")+theme.TxtStyle.Render(" "+strings.ToLower(s.title)))
	}
	return strings.Join(truncateColumnLines(lines, w), "\n")
}

// renderSaleTable is the sale manifest: cargo value by origin system and any
// bounty vouchers, then the balance after selling.
func (g *Game) renderSaleTable(w int) []string {
	st := &g.snap.State
	credit := theme.Glyph("credit", st.Settings.ASCIISafe) + " "
	var rows []table.Row
	origins := make([]string, 0, len(st.CargoOrigins))
	for id := range st.CargoOrigins {
		origins = append(origins, id)
	}
	sort.Strings(origins)
	for _, id := range origins {
		name := id
		if sys := g.content.SystemByID(id); sys != nil {
			name = sys.Name
		}
		rows = append(rows, table.Row{"Ore · " + name, commas(st.CargoOrigins[id])})
	}
	if len(origins) == 0 && st.CargoValue > 0 {
		rows = append(rows, table.Row{"Ore", commas(st.CargoValue)})
	}
	if st.BountyVouchers > 0 {
		rows = append(rows, table.Row{"Bounty vouchers", commas(st.BountyVouchers)})
	}
	sale := st.CargoValue + st.BountyVouchers
	if len(rows) == 0 {
		return []string{theme.DimStyle.Render("The hold is empty. Mine a belt, then sell here.")}
	}
	valueW := 12
	cols := []table.Column{{Title: "Manifest", Width: max(8, w-valueW-2)}, {Title: "Value " + strings.TrimSpace(credit), Width: valueW}}
	s := table.DefaultStyles()
	s.Header = theme.DimStyle.Bold(true).Padding(0, 1)
	s.Cell = theme.TxtStyle.Padding(0, 1)
	s.Selected = lipgloss.NewStyle()
	t := table.New(table.WithColumns(cols), table.WithRows(rows), table.WithHeight(len(rows)+1),
		table.WithWidth(w), table.WithStyles(s))
	out := strings.Split(t.View(), "\n")
	out = append(out,
		theme.LineStyle.Render(strings.Repeat("─", w)),
		valueRow("Total", theme.Gold.Bold(true).Render(credit+commas(sale)), w),
		valueRow("Balance after",
			theme.DimStyle.Render(commas(st.Credits)+" → ")+theme.Gold.Render(commas(st.Credits+sale)), w))
	return out
}

func (g *Game) renderCertifySummary(w int) []string {
	st := &g.snap.State
	next := sim.NextRating(st, g.content)
	if next == nil {
		return []string{theme.Green.Render("Fully certified — every jump lane is open.")}
	}
	opens := next.Opens
	if sys := g.content.SystemByID(opens); sys != nil {
		opens = sys.Name
	}
	lines := []string{fmt.Sprintf("Next  %s  opens %s", theme.Violet.Bold(true).Render(next.Name), opens), ""}
	for _, q := range sim.RatingRequirements(st, g.content) {
		bad, good := "✕", "✓"
		if st.Settings.ASCIISafe {
			bad, good = "x", "+"
		}
		mark := theme.Red.Render(bad)
		if q.Have >= q.Need {
			mark = theme.Green.Render(good)
		}
		label := mark + " " + q.Label
		progress := theme.DimStyle.Render(fmt.Sprintf("%s / %s", commas(q.Have), commas(q.Need)))
		if lipgloss.Width(label)+lipgloss.Width(progress)+2 > w {
			// Long requirement names keep their progress on the next line.
			lines = append(lines, label, valueRow("", progress, w))
			continue
		}
		lines = append(lines, valueRow(label, progress, w))
	}
	return lines
}

// padLines indents every line by n spaces.
func padLines(s string, n int) string {
	pad := strings.Repeat(" ", n)
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = pad + l
	}
	return strings.Join(lines, "\n")
}

// valueRow puts label at the left and amount flush right in width cells.
func valueRow(label, amount string, width int) string {
	return label + strings.Repeat(" ", max(0, width-lipgloss.Width(label)-lipgloss.Width(amount))) + amount
}
