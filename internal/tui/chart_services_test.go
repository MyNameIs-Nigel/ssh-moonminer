package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mynameis-nigel/ssh-moonminer/internal/sim"
	"github.com/mynameis-nigel/ssh-moonminer/internal/tui/hitbox"
)

// Find controls through their rendered label, not the renderer's coordinates.
func chartControl(t *testing.T, g *Game, label, id string) hitbox.Box {
	t.Helper()
	for y, line := range strings.Split(g.View().Content, "\n") {
		plain := ansi.Strip(line)
		if i := strings.Index(plain, label); i >= 0 {
			x := ansi.StringWidth(plain[:i])
			b, ok := g.hitAt(x, y)
			if !ok || b.ID != id {
				t.Fatalf("%q has wrong hit at %d,%d: %+v", label, x, y, b)
			}
			return b
		}
	}
	t.Fatalf("control %q missing", label)
	return hitbox.Box{}
}

// selectPortService points the port at the service with id.
func selectPortService(t *testing.T, g *Game, id string) {
	t.Helper()
	for i, s := range g.portServices() {
		if s.id == id {
			g.portSel = i
			return
		}
	}
	t.Fatalf("port has no %s service", id)
}

func TestPortServiceDetails(t *testing.T) {
	for _, poor := range []bool{false, true} {
		g := newChartGame(t, 80, 24)
		g.scr = scrPort
		st := &g.snap.State
		st.Credits = 0
		st.Ships[st.ActiveShipID].BaseFuel = 0
		st.Ships[st.ActiveShipID].Hull = sim.MaxHull(st, g.content) / 2
		if !poor {
			st.Credits = 100000
			st.CargoUnits = 3
			st.CargoValue = 1234567
			st.BountyVouchers = 7654321
		}
		selectPortService(t, g, "svc:refuel")
		if out := ansi.Strip(g.View().Content); !strings.Contains(out, fmt.Sprintf("0/%.0f", sim.TankSize(st, g.content))) {
			t.Fatalf("refuel detail missing the tank reading:\n%s", out)
		}
		selectPortService(t, g, "svc:repair")
		if out := ansi.Strip(g.View().Content); !strings.Contains(out, fmt.Sprintf("%d/%d", st.Ships[st.ActiveShipID].Hull, sim.MaxHull(st, g.content))) {
			t.Fatalf("repair detail missing the hull reading:\n%s", out)
		}
		hasInsurance := false
		for _, s := range g.portServices() {
			hasInsurance = hasInsurance || s.id == "svc:insurance"
		}
		if poor != hasInsurance {
			t.Fatalf("insurance offered=%v for poor=%v", hasInsurance, poor)
		}
		if !poor {
			selectPortService(t, g, "svc:sell")
			out := ansi.Strip(g.View().Content)
			for _, want := range []string{"1,234,567", "7,654,321", "Balance after"} {
				if !strings.Contains(out, want) {
					t.Fatalf("sale manifest missing %q:\n%s", want, out)
				}
			}
		}
	}
}

func TestChartNavigationClicksAndKeys(t *testing.T) {
	for _, tc := range []struct {
		key, tab string
		screen   screen
	}{
		{"e", "3 SHIPYARD", scrShipyard},
		{"x", "4 LOG", scrLog},
	} {
		for _, mouse := range []bool{false, true} {
			g := newChartGame(t, 108, 32)
			if mouse {
				b := chartControl(t, g, tc.tab, fmt.Sprintf("tab:%d", int(tc.tab[0]-'1')))
				g.updateClick(tea.MouseClickMsg{X: b.X + 1, Y: b.Y + 1})
			} else {
				g.keyChart(tc.key)
			}
			if g.scr != tc.screen {
				t.Fatalf("%s mouse=%v: screen %d, want %d", tc.key, mouse, g.scr, tc.screen)
			}
		}
	}
	for _, tc := range []struct {
		key, id string
		overlay overlay
	}{
		{"j", "svc:certify", ovCertify},
		{"h", "svc:ferry", ovFerry},
	} {
		g := newChartGame(t, 108, 32)
		g.keyChart(tc.key)
		if g.overlay != tc.overlay {
			t.Fatalf("chart %s: overlay %d, want %d", tc.key, g.overlay, tc.overlay)
		}
		g = newChartGame(t, 108, 32)
		g.scr = scrPort
		g.View()
		clickHit(t, g, "port:"+tc.id)
		if g.scr != scrPort || g.overlay != tc.overlay {
			t.Fatalf("port click %s: scr=%d overlay=%d", tc.id, g.scr, g.overlay)
		}
	}
}

// clickHit clicks the middle of the hitbox with id from the last render.
func clickHit(t *testing.T, g *Game, id string) {
	t.Helper()
	for _, b := range g.hits.All() {
		if b.ID == id {
			g.updateClick(tea.MouseClickMsg{X: g.contentX() + b.X + b.W/2, Y: g.contentY() + b.Y})
			return
		}
	}
	t.Fatalf("no hitbox %s", id)
}

func TestOfflinePortRejectsServicesAndChartReturnsToBelt(t *testing.T) {
	g := newChartGame(t, 80, 24)
	g.snap.State.WorldIdx = 1
	g.worldSel = 1
	g.scr = scrPort
	for _, s := range g.portServices() {
		g.flash = flash{}
		g.View()
		clickHit(t, g, "port:"+s.id)
		if g.scr != scrPort || g.overlay != ovNone || g.flash.text == "" {
			t.Fatalf("offline %s was not rejected: scr=%d overlay=%d flash=%q", s.id, g.scr, g.overlay, g.flash.text)
		}
	}
	g.flash = flash{}
	g.switchTab("1")
	b := chartControl(t, g, "return to belt", "btn:return-belt")
	g.updateClick(tea.MouseClickMsg{X: b.X, Y: b.Y})
	if g.scr != scrBelt || g.snap.State.IsDocked() {
		t.Fatal("return should restore belt screen without docking")
	}
}
