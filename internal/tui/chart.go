package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/mynameis-nigel/ssh-moonminer/internal/sim"
	"github.com/mynameis-nigel/ssh-moonminer/internal/tui/theme"
)

func (g *Game) keyChart(k string) []tea.Cmd {
	st := g.snap.State
	if g.keyChartLevel(k) {
		return nil
	}
	// Belt-and-suspenders for a pilot who reaches the chart while still out at
	// a belt: every port service is IsDocked()-gated, so the chart would be a
	// dead end. Enter becomes RETURN TO BELT — deliberately a pure screen
	// change, never sim.Dock, because docking rearms jammer/EMP/missiles and
	// restores shields, and restoring someone's position must not hand them a
	// service they did not fly back to buy.
	// See docs/framework/05-reconnect-and-location-restore.md.
	if !st.IsDocked() {
		switch {
		case is(k, keys.ReturnBelt):
			g.scr = scrBelt
			g.rockSel = 0
			return nil
		case is(k, keys.Refuel, keys.Repair, keys.Sell, keys.Insurance, keys.Shipyard, keys.Certify, keys.Ferry):
			g.setFlash("STILL IN BELT — RETURN TO BELT, THEN [Q] DOCK")
			return nil
		}
	}
	switch {
	case is(k, keys.Certify):
		g.overlay = ovCertify
	case is(k, keys.Ferry):
		g.ferrySel = 0
		g.overlay = ovFerry
	case is(k, keys.Fly):
		if w := g.content.WorldByIndex(g.worldSel); w != nil && w.SystemID != st.SystemID {
			g.openJumpConfirm()
			return nil
		}
		if g.openPermitPrompt() {
			return nil
		}
		snap, err := g.sess.Depart(g.now, g.worldSel)
		if err == nil {
			g.scr = scrBelt
			g.rockSel = 0
		}
		return g.refreshSnap(snap, err)
	case is(k, keys.Refuel):
		snap, err := g.sess.Refuel(g.now)
		return g.refreshSnap(snap, err)
	case is(k, keys.Repair):
		snap, err := g.sess.Repair(g.now)
		return g.refreshSnap(snap, err)
	case is(k, keys.Sell):
		snap, err := g.sess.SellCargo(g.now)
		return g.refreshSnap(snap, err)
	case is(k, keys.Shipyard):
		g.scr = scrShipyard
		g.shipyardPane = 0
	case is(k, keys.Log):
		g.scr = scrLog
	case is(k, keys.Insurance):
		if sim.InsuranceEligible(&st, g.content) {
			snap, err := g.sess.Insurance(g.now)
			return g.refreshSnap(snap, err)
		}
	case is(k, keys.Tweaks):
		if g.overlay == ovTweaks {
			g.overlay = ovNone
		} else {
			g.tweaksSel = 0
			g.overlay = ovTweaks
		}
	case is(k, keys.Quit):
		return g.requestQuit()
	}
	return nil
}

func (g *Game) renderScreen() string {
	switch g.scr {
	case scrChart:
		return g.renderChart()
	case scrPort:
		return g.renderPort()
	case scrShipyard:
		return g.renderShipyard()
	case scrBelt:
		return g.renderBelt()
	case scrMining:
		return g.renderMining()
	case scrSummary:
		return g.renderSummary()
	case scrLog:
		return g.renderLog()
	}
	return ""
}

func (g *Game) renderChart() string {
	st := &g.snap.State
	mapW, cardW := chartPaneWidths(g.contentWidth())
	panelH := g.bodyHeight()
	innerW, innerH := mapW-2, panelH-2
	cardInner := cardW - 3 // border both sides plus a one-column left pad
	accent := theme.Accent(theme.HueCyan)

	var mapBody, mapTitle, cardTitle string
	var card []string
	var bar string
	if g.chartLevel == chartStars {
		mapTitle = "STAR CHART — STARS"
		mapBody = g.renderStarMap(innerW, innerH)
		card = g.renderSystemCard(cardInner, innerH)
		cardTitle = "SYSTEM"
		g.addHit(mapW+2, panelBodyY(0), cardInner, 1, fmt.Sprintf("system:%d", g.starSel), g.starSel)
		bar = g.renderKeybar("", keys.ChartPrev, keys.ChartZoom, keys.Tabs, keys.Tweaks, keys.Help, keys.Quit)
	} else {
		sys := g.content.Systems[g.chartSystemIdx()]
		mapTitle = "STAR CHART — " + sys.Name
		mapBody = g.renderRingMap(sys.ID, innerW, innerH)
		var titleRows, actionRow int
		var actionID string
		card, titleRows, actionRow, actionID = g.renderWorldCard(cardInner, innerH)
		cardTitle = "BRIEFING"
		g.addHit(mapW+2, panelBodyY(0), cardInner, titleRows, fmt.Sprintf("world:%d", g.worldSel), g.worldSel)
		if actionRow >= 0 && actionID != "" {
			g.addHit(mapW+2, panelBodyY(actionRow), cardInner, 1, actionID, nil)
		}
		launch := keys.Fly
		if !st.IsDocked() {
			launch = keys.ReturnBelt
		}
		bar = g.renderKeybar("", ringHelp, keys.ChartLeft, launch, keys.ChartOut, keys.Tabs, keys.Help, keys.Quit)
	}
	body := lipgloss.JoinHorizontal(lipgloss.Top,
		theme.Panel(mapTitle, mapW, panelH, mapBody, accent),
		theme.Panel(cardTitle, cardW, panelH, padLines(strings.Join(card, "\n"), 1), accent),
	)
	return body + "\n" + bar
}

const doubleClickMS = 400

func (g *Game) updateClick(m tea.MouseClickMsg) []tea.Cmd {
	if b, ok := g.hitAt(m.X, m.Y); ok {
		// Buttons fire on single click.
		switch b.ID {
		case "svc:certify":
			return g.keyChart("j")
		case "svc:ferry":
			return g.keyChart("h")
		case "svc:refuel":
			return g.keyChart("f")
		case "svc:repair":
			return g.keyChart("r")
		case "svc:insurance":
			return g.keyChart("i")
		case "svc:sell":
			return g.keyChart("c")
		case "btn:shipyard":
			return g.keyChart("e")
		case "btn:acquire":
			return g.keyShipyard("enter")
		case "btn:shipyard:remove":
			return g.keyShipyard("x")
		case "btn:log":
			return g.keyChart("x")
		case "btn:return-belt", "btn:launch":
			return g.keyChart("enter")
		case "btn:scan":
			return g.keyBelt("e")
		case "btn:lock":
			return g.keyBelt("enter")
		case "btn:bail":
			return g.keyMining(tea.KeyPressMsg{Code: 'q', Text: "q"})
		case "btn:skillcheck":
			return g.keyMining(tea.KeyPressMsg{Code: ' ', Text: " "})
		case "btn:tribute:accept":
			return g.keyMining(tea.KeyPressMsg{Code: 'x', Text: "x"})
		case "btn:tribute:refuse":
			return g.keyMining(tea.KeyPressMsg{Code: 'r', Text: "r"})
		case "btn:tribute:fight":
			return g.keyMining(tea.KeyPressMsg{Code: 'f', Text: "f"})
		case "btn:combat:fire":
			return g.keyMining(tea.KeyPressMsg{Code: 'f', Text: "f"})
		case "btn:combat:missile":
			return g.keyMining(tea.KeyPressMsg{Code: 'g', Text: "g"})
		case "btn:combat:escape":
			return g.keyMining(tea.KeyPressMsg{Code: 'q', Text: "q"})
		case "btn:summary:continue":
			return g.keySummary("enter")
		case "btn:summary:dock":
			return g.keySummary("q")
		}

		switch {
		case strings.HasPrefix(b.ID, "tab:"):
			if idx, ok := b.Data.(int); ok {
				g.switchTab(menuTabs[idx].key)
			}
			return nil
		case strings.HasPrefix(b.ID, "port:"):
			if idx, ok := b.Data.(int); ok {
				services := g.portServices()
				if idx < len(services) {
					g.portSel = idx
					return g.activatePortService(services[idx])
				}
			}
			return nil
		}

		// Lists: single click selects, double click activates.
		now := g.now * 1000
		if b.ID == g.lastClickID && now-g.lastClickAt < doubleClickMS {
			switch {
			case strings.HasPrefix(b.ID, "world:"):
				return g.keyChart("enter")
			case strings.HasPrefix(b.ID, "system:"):
				return g.keyChart("enter")
			case strings.HasPrefix(b.ID, "belt:"):
				return g.keyBelt("enter")
			case strings.HasPrefix(b.ID, "hangar:"):
				return g.keyShipyard("enter")
			case strings.HasPrefix(b.ID, "loadout:"):
				return g.keyShipyard("enter")
			}
		}
		g.lastClickID = b.ID
		g.lastClickAt = now
		switch {
		case strings.HasPrefix(b.ID, "world:"):
			if idx, ok := b.Data.(int); ok {
				g.worldSel = idx
			}
		case strings.HasPrefix(b.ID, "system:"):
			if idx, ok := b.Data.(int); ok {
				g.starSel = idx
			}
		case strings.HasPrefix(b.ID, "belt:"):
			if idx, ok := b.Data.(int); ok {
				g.rockSel = idx
			}
		case strings.HasPrefix(b.ID, "hangar:"):
			if idx, ok := b.Data.(int); ok {
				g.shipyardHangarSel = idx
				g.shipyardPane = shipyardPaneHangar
			}
		case strings.HasPrefix(b.ID, "loadout:"):
			if idx, ok := b.Data.(int); ok {
				g.shipyardRowSel = idx
				g.shipyardPane = shipyardPaneLoadout
			}
		}
	}
	return nil
}

func (g *Game) updateWheel(m tea.MouseWheelMsg) []tea.Cmd {
	if g.overlay != ovNone {
		return nil
	}
	delta := wheelDelta(m)
	if delta == 0 {
		return nil
	}
	switch g.scr {
	case scrChart:
		if delta < 0 {
			return g.keyChart("up")
		}
		return g.keyChart("down")
	case scrShipyard:
		if delta < 0 {
			return g.keyShipyard("up")
		}
		return g.keyShipyard("down")
	case scrBelt:
		if delta < 0 {
			return g.keyBelt("up")
		}
		return g.keyBelt("down")
	case scrLog:
		if delta < 0 {
			return g.keyLog("up")
		}
		return g.keyLog("down")
	case scrPort:
		if delta < 0 {
			return g.keyPort("up")
		}
		return g.keyPort("down")
	}
	return nil
}

// wheelDelta reads the button that the terminal reports for a wheel event.
// MouseWheelMsg.Y is the pointer's row on screen, not the wheel direction.
func wheelDelta(m tea.MouseWheelMsg) int {
	switch m.Button {
	case tea.MouseWheelUp:
		return -1
	case tea.MouseWheelDown:
		return 1
	default:
		return 0
	}
}
