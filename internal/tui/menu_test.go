package tui

import (
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mynameis-nigel/ssh-moonminer/internal/game"
	"github.com/mynameis-nigel/ssh-moonminer/internal/sim"
	"github.com/mynameis-nigel/ssh-moonminer/internal/store"
)

// attachTestSession backs g with a real save actor holding st, so service
// keys run through the same session calls as production.
func attachTestSession(t *testing.T, g *Game, st *sim.State) {
	t.Helper()
	ctx := context.Background()
	db, err := store.Open(ctx, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	g.id.Fingerprint = "menu-test"
	if err = db.TouchAccount(ctx, g.id.Fingerprint, "test-key", g.now); err != nil {
		t.Fatal(err)
	}
	if _, _, err = db.LoadOrCreateSave(ctx, g.id.Fingerprint, g.id.Slot, g.now, func() ([]byte, int, error) {
		b, e := st.Encode()
		return b, st.Version, e
	}); err != nil {
		t.Fatal(err)
	}
	mgr := game.NewManager(db, g.content, slog.Default(), time.Hour, game.PolicyTakeover)
	attached, err := mgr.Attach(ctx, g.id, "test-key", g.now, nil)
	if err != nil {
		t.Fatal(err)
	}
	g.sess = attached.Session
	t.Cleanup(g.sess.Detach)
	g.snap.State = *st
}

func TestNumberKeysSwitchMenuTabs(t *testing.T) {
	g := newChartGame(t, 108, 32)
	for _, tc := range []struct {
		key  string
		want screen
	}{{"2", scrPort}, {"3", scrShipyard}, {"4", scrLog}, {"1", scrChart}} {
		g.updateKey(tea.KeyPressMsg{Code: rune(tc.key[0]), Text: tc.key})
		if g.scr != tc.want {
			t.Fatalf("key %s: screen = %d, want %d", tc.key, g.scr, tc.want)
		}
	}
}

func TestShipyardTabNeedsDockButPortExplainsItself(t *testing.T) {
	g := newChartGame(t, 108, 32)
	g.snap.State.WorldIdx = 1
	g.switchTab("3")
	if g.scr != scrChart || g.flash.text == "" {
		t.Fatalf("shipyard tab opened in the belt: scr=%d flash=%q", g.scr, g.flash.text)
	}
	g.flash = flash{}
	g.switchTab("2")
	if g.scr != scrPort {
		t.Fatalf("port tab should open offline, scr=%d", g.scr)
	}
	out := ansi.Strip(g.View().Content)
	if !strings.Contains(out, "PORT SERVICES — OFFLINE") || !strings.Contains(out, "IN BELT") {
		t.Fatalf("offline port did not explain itself:\n%s", out)
	}
}

func TestTabsAreClickable(t *testing.T) {
	for _, vp := range []testViewport{{80, 24}, {108, 32}, {144, 48}} {
		t.Run(vp.String(), func(t *testing.T) {
			g := newChartGame(t, vp.w, vp.h)
			for i, tab := range menuTabs {
				label := tab.key + " " + tab.label
				b := chartControl(t, g, label, fmt.Sprintf("tab:%d", i))
				g.updateClick(tea.MouseClickMsg{X: b.X + 1, Y: b.Y + 1})
				if g.scr != tab.scr {
					t.Fatalf("clicking %q left screen %d", label, g.scr)
				}
			}
		})
	}
}

func TestPortServicesSettleByKeyEnterAndClick(t *testing.T) {
	for _, mode := range []string{"hotkey", "enter", "click"} {
		t.Run(mode, func(t *testing.T) {
			g := newChartGame(t, 108, 32)
			g.now = 1000
			st := sim.New(g.content, 42, 1000)
			st.Credits = 100000
			st.Ships[st.ActiveShipID].BaseFuel = 0
			st.Ships[st.ActiveShipID].Hull = sim.MaxHull(st, g.content) / 2
			st.CargoUnits = 3
			st.CargoValue = 120
			st.BountyVouchers = 80
			expected := st.Credits - sim.RefuelCost(st, g.content) - sim.RepairCost(st, g.content) + 200
			attachTestSession(t, g, st)
			g.switchTab("2")
			for _, svc := range []struct{ key, id string }{{"f", "svc:refuel"}, {"r", "svc:repair"}, {"c", "svc:sell"}} {
				switch mode {
				case "hotkey":
					g.keyPort(svc.key)
				case "enter":
					for i, s := range g.portServices() {
						if s.id == svc.id {
							g.portSel = i
						}
					}
					g.keyPort("enter")
				case "click":
					g.View()
					var hit bool
					for _, b := range g.hits.All() {
						if b.ID == "port:"+svc.id {
							g.updateClick(tea.MouseClickMsg{X: g.contentX() + b.X + 2, Y: g.contentY() + b.Y})
							hit = true
						}
					}
					if !hit {
						t.Fatalf("no hitbox for %s", svc.id)
					}
				}
				if g.scr != scrPort {
					t.Fatalf("%s %s left the port: scr=%d", mode, svc.id, g.scr)
				}
			}
			got := &g.snap.State
			if got.Credits != expected || got.CargoValue != 0 || got.BountyVouchers != 0 || sim.HullPct(got, g.content) != 100 {
				t.Fatalf("port services did not settle: credits=%d want %d cargo=%d vouchers=%d hull=%v",
					got.Credits, expected, got.CargoValue, got.BountyVouchers, sim.HullPct(got, g.content))
			}
		})
	}
}

func TestPortListsServicesAndSaleManifest(t *testing.T) {
	for _, vp := range []testViewport{{80, 24}, {144, 48}} {
		g := newChartGame(t, vp.w, vp.h)
		st := &g.snap.State
		st.CargoUnits = 84
		st.CargoValue = 12220
		st.CargoOrigins = map[string]int{"sol": 12220}
		st.BountyVouchers = 800
		g.switchTab("2")
		out := ansi.Strip(g.View().Content)
		for _, want := range []string{"Sell cargo", "Refuel", "Repair hull", "Certify jump rating", "Hauler ferry",
			"Bounty vouchers", "13,020", "Balance after"} {
			if !strings.Contains(out, want) {
				t.Fatalf("%s: port missing %q:\n%s", vp, want, out)
			}
		}
		assertPhysicalBounds(t, g.View().Content, vp.w, vp.h)
	}
}

func TestFlashRendersAsToastAboveKeybar(t *testing.T) {
	g := newChartGame(t, 108, 32)
	g.scr = scrPort
	g.setFlash("NOT ENOUGH CREDITS")
	lines := strings.Split(ansi.Strip(g.View().Content), "\n")
	row := -1
	for i, l := range lines {
		if strings.Contains(l, "NOT ENOUGH CREDITS") {
			row = i
		}
	}
	keybarTop := g.contentY() + g.contentHeight() - keybarH
	if row < 0 || row >= keybarTop {
		t.Fatalf("toast row = %d, want above keybar row %d", row, keybarTop)
	}
	if !strings.Contains(lines[keybarTop+1], "select") {
		t.Fatalf("toast replaced the key help: %q", lines[keybarTop+1])
	}
}

func TestStatusBarShowsDockStateAndVitals(t *testing.T) {
	g := newChartGame(t, 80, 24)
	bar := ansi.Strip(g.renderStatusBar(80))
	for _, want := range []string{"DOCKED", "FUEL", "HULL", "HOLD"} {
		if !strings.Contains(bar, want) {
			t.Fatalf("docked status bar missing %q: %q", want, bar)
		}
	}
	g.snap.State.WorldIdx = 1
	if bar = ansi.Strip(g.renderStatusBar(80)); !strings.Contains(bar, "IN BELT") {
		t.Fatalf("belt status bar = %q", bar)
	}
}

func TestShipLogScrollsWithViewportKeys(t *testing.T) {
	g := newChartGame(t, 80, 24)
	for i := range 60 {
		g.snap.State.RunLog = append(g.snap.State.RunLog, sim.RunRecord{World: "CERES", Asteroid: fmt.Sprintf("AST-%02d", i), Outcome: "departed"})
	}
	g.switchTab("4")
	g.View()
	g.keyLog("pgdown")
	g.View()
	if g.logScroll == 0 {
		t.Fatal("pgdown did not scroll the log")
	}
	g.keyLog("end")
	g.View()
	bottom := g.logScroll
	g.keyLog("down")
	g.View()
	if g.logScroll != bottom {
		t.Fatalf("log scrolled past its end: %d > %d", g.logScroll, bottom)
	}
	if out := ansi.Strip(g.View().Content); !strings.Contains(out, "AST-59") || !strings.Contains(out, "100%") {
		t.Fatalf("end did not show the last record:\n%s", out)
	}
	g.keyLog("home")
	g.View()
	if g.logScroll != 0 {
		t.Fatalf("home left offset %d", g.logScroll)
	}
}

func TestCommas(t *testing.T) {
	for in, want := range map[int]string{0: "0", 999: "999", 1000: "1,000", 152890: "152,890", -1234567: "-1,234,567"} {
		if got := commas(in); got != want {
			t.Errorf("commas(%d) = %q, want %q", in, got, want)
		}
	}
}
