package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mynameis-nigel/ssh-moonminer/internal/sim"
)

func TestChartZoomsBetweenStarsAndRings(t *testing.T) {
	g := newChartGame(t, 108, 32)
	if g.chartLevel != chartRings {
		t.Fatal("chart should open on the current system's rings")
	}
	g.keyChart("esc")
	if g.chartLevel != chartStars || g.starSel != 0 {
		t.Fatalf("esc should zoom out to the stars on SOL: level=%d star=%d", g.chartLevel, g.starSel)
	}
	g.keyChart("right")
	g.keyChart("right")
	if g.starSel != 2 {
		t.Fatalf("→ twice selected star %d, want 2", g.starSel)
	}
	g.keyChart("left")
	g.keyChart("enter")
	if g.chartLevel != chartRings {
		t.Fatal("enter should zoom into the selected star's rings")
	}
	if w := g.content.WorldByIndex(g.worldSel); w.SystemID != "eridani" {
		t.Fatalf("rings opened on %s, want eridani", w.SystemID)
	}
	if out := ansi.Strip(g.View().Content); !strings.Contains(out, "STAR CHART — ERIDANI DRIFT") {
		t.Fatalf("rings title missing:\n%s", out)
	}
}

func TestStarsAndRingsAreClickable(t *testing.T) {
	g := newChartGame(t, 108, 32)
	g.chartLevel = chartStars
	g.View()
	clickHit(t, g, "system:2")
	if g.starSel != 2 || g.chartLevel != chartStars {
		t.Fatalf("single click should select star 2: star=%d level=%d", g.starSel, g.chartLevel)
	}
	clickHit(t, g, "system:2") // same tick: a double click
	if g.chartLevel != chartRings || g.content.WorldByIndex(g.worldSel).SystemID != "kepler" {
		t.Fatal("double click should open Kepler's rings")
	}
	g.View()
	clickHit(t, g, "world:"+itoa(g.systemWorlds("kepler")[1]))
	if g.worldSel != g.systemWorlds("kepler")[1] {
		t.Fatal("clicking a ring label should select it")
	}
}

func TestBriefingActionFollowsTheRoute(t *testing.T) {
	cases := []struct {
		name  string
		setup func(*Game)
		want  string
		ok    bool
	}{
		{"ready", func(g *Game) { g.worldSel = 1 }, "launch", true},
		{"permit", func(g *Game) { g.worldSel = 0 }, "buy nav permit", true},
		{"ship class", func(g *Game) { g.worldSel = 3 }, "NEED FIGHTER-CLASS SHIP", false},
		{"remote locked", func(g *Game) { g.selectSystem(1) }, "NEED JUMP RATING CLASS E", false},
		{"remote ready", func(g *Game) { g.snap.State.JumpClass = 0; g.selectSystem(1) }, "jump to ERIDANI DRIFT", true},
		{"hold full", func(g *Game) {
			g.worldSel = 1
			g.snap.State.CargoUnits = sim.CargoCapacityUnits(&g.snap.State, g.content)
		}, "HOLD FULL", false},
		{"no fuel", func(g *Game) {
			g.worldSel = 1
			g.snap.State.Ships[g.snap.State.ActiveShipID].BaseFuel = 0
		}, "NOT ENOUGH FUEL", false},
		{"in belt", func(g *Game) { g.snap.State.WorldIdx = 1; g.worldSel = 1 }, "return to belt", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := newChartGame(t, 108, 32)
			tc.setup(g)
			text, ok, _ := g.worldAction(g.worldSel)
			if ok != tc.ok || !strings.Contains(ansi.Strip(text), tc.want) {
				t.Fatalf("action = %q ok=%v, want %q ok=%v", ansi.Strip(text), ok, tc.want, tc.ok)
			}
			out := ansi.Strip(g.View().Content)
			if !strings.Contains(out, tc.want) {
				t.Fatalf("briefing card does not show %q:\n%s", tc.want, out)
			}
		})
	}
}

func TestLaunchButtonDepartsLikeEnter(t *testing.T) {
	g := newChartGame(t, 108, 32)
	st := sim.New(g.content, 42, 1000)
	g.now = 1000
	attachTestSession(t, g, st)
	g.worldSel = 1
	b := chartControl(t, g, "launch", "btn:launch")
	g.updateClick(tea.MouseClickMsg{X: b.X, Y: b.Y})
	if g.scr != scrBelt || g.snap.State.WorldIdx != 1 {
		t.Fatalf("launch click did not depart: scr=%d world=%d", g.scr, g.snap.State.WorldIdx)
	}
}

func TestRingLabelsNeverShareARowAndStayOnTheMap(t *testing.T) {
	g := newChartGame(t, 80, 24)
	for _, vp := range []testViewport{{80, 24}, {108, 32}, {144, 48}} {
		g.width, g.height = vp.w, vp.h
		mapW, _ := chartPaneWidths(g.contentWidth())
		w, h := mapW-2, g.bodyHeight()-2
		for _, sys := range g.content.Systems {
			cx, cy, labelX, rings := g.ringLayout(sys.ID, w, h)
			if cx < 0 || cx >= w || cy < 0 || cy >= h || labelX >= w {
				t.Fatalf("%s %s: star (%d,%d) or labels at %d fall off a %dx%d map", vp, sys.ID, cx, cy, labelX, w, h)
			}
			rows := map[int]bool{}
			for _, r := range rings {
				if rows[r.my] {
					t.Fatalf("%s %s: two ring labels on row %d", vp, sys.ID, r.my)
				}
				rows[r.my] = true
				if r.mx <= cx || r.mx >= labelX {
					t.Fatalf("%s %s: marker x=%d outside star %d..labels %d", vp, sys.ID, r.mx, cx, labelX)
				}
			}
		}
	}
}

func TestStepRingFollowsLabelsTopToBottom(t *testing.T) {
	g := newChartGame(t, 108, 32)
	order := g.visualRings("sol")
	g.worldSel = order[0]
	for i := 1; i < len(order); i++ {
		g.stepRing(1)
		if g.worldSel != order[i] {
			t.Fatalf("step %d selected %d, want %d", i, g.worldSel, order[i])
		}
	}
	_, _, _, rings := g.ringLayout("sol", 106, 25)
	rowOf := map[int]int{}
	for _, r := range rings {
		rowOf[r.idx] = r.my
	}
	for i := 1; i < len(order); i++ {
		if rowOf[order[i]] <= rowOf[order[i-1]] {
			t.Fatalf("visual order %v does not read top to bottom: rows %v", order, rowOf)
		}
	}
}

func TestCanvasBrailleSitsUnderOpaqueText(t *testing.T) {
	cv := newCanvas(6, 2, false)
	cv.line(0, 1, 11, 1, cellStyle{fg: "#ffffff"}, 0)
	cv.text(1, 0, "A B", cellStyle{fg: "#000000"})
	row := strings.Split(ansi.Strip(cv.String()), "\n")[0]
	if row != "⠒A B⠒⠒" {
		t.Fatalf("row = %q, want braille around opaque text", row)
	}
	cv = newCanvas(2, 1, false)
	cv.dot(0, 0, cellStyle{})
	cv.dot(1, 3, cellStyle{})
	if got := ansi.Strip(cv.String()); got != "⢁ " {
		t.Fatalf("dots (0,0)+(1,3) = %q, want ⢁", got)
	}
	cv = newCanvas(3, 1, true)
	cv.dot(2, 1, cellStyle{})
	if got := ansi.Strip(cv.String()); got != " . " {
		t.Fatalf("ASCII braille = %q", got)
	}
}

func TestCanvasKeepsWideGlyphsAligned(t *testing.T) {
	cv := newCanvas(6, 1, false)
	cv.text(0, 0, "北川x", cellStyle{})
	if got := ansi.Strip(cv.String()); got != "北川x " || ansi.StringWidth(got) != 6 {
		t.Fatalf("wide text = %q", got)
	}
}

func TestMixHex(t *testing.T) {
	if got := mixHex("#000000", "#ffffff", 0.5); got != "#808080" {
		t.Fatalf("mid grey = %s", got)
	}
	if got := mixHex("#04101f", "#ff9a3c", 0); got != "#04101f" {
		t.Fatalf("t=0 = %s", got)
	}
}

func TestASCIISafeChartUsesNoBraille(t *testing.T) {
	for _, level := range []chartLevel{chartRings, chartStars} {
		g := newChartGame(t, 108, 32)
		g.snap.State.Settings.ASCIISafe = true
		g.chartLevel = level
		for _, r := range ansi.Strip(g.View().Content) {
			if r >= 0x2800 && r <= 0x28ff {
				t.Fatalf("level %d rendered braille %q in ASCII-safe mode", level, r)
			}
		}
	}
}
