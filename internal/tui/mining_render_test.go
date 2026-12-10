package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/mynameis-nigel/ssh-moonminer/internal/sim"
	"github.com/mynameis-nigel/ssh-moonminer/internal/tui/theme"
)

func TestMiningCargoFullKeepsActualAsteroidResourceMeter(t *testing.T) {
	g := newChartGame(t, 100, 24)
	st := &g.snap.State
	if err := sim.Depart(st, g.content, 1); err != nil {
		t.Fatal(err)
	}
	ast := st.Belt[0]
	ast.Volume = 2400
	ast.Scanned = true
	st.Belt[0] = ast
	st.Run = &sim.ActiveRun{
		AsteroidID: ast.ID,
		Phase:      sim.PhaseMining,
		// The skiff's 1400-unit hold is full, but 1000 units (42%) are
		// still inside the asteroid.
		ExtractedUnits: 1400,
		HeldUnits:      1400,
		MinedUnits:     1400,
	}

	out := ansi.Strip(g.renderDrilling(st, st.Run, &ast))
	if !strings.Contains(out, "42%") {
		t.Fatalf("resource meter hid the remaining asteroid ore:\n%s", out)
	}
	if !strings.Contains(out, "HOLD FULL") || strings.Contains(out, "DEPART") {
		t.Fatalf("full-hold action should require bail, not departure:\n%s", out)
	}
}

func TestMiningChromeAlwaysShowsLiveCargo(t *testing.T) {
	g := newChartGame(t, 80, 24)
	g.snap.State.CargoUnits = 123
	g.snap.State.Run = &sim.ActiveRun{HeldUnits: 77, MinedUnits: 77}
	g.scr = scrMining
	out := ansi.Strip(g.renderChrome())
	if !strings.Contains(out, "CARGO 200/1400") {
		t.Fatalf("shared nav did not show combined cargo: %q", out)
	}
}

func TestPressurePointAsteroidRendersAllStates(t *testing.T) {
	g := newChartGame(t, 100, 24)
	run := &sim.ActiveRun{
		AsteroidSprite: 1,
		SkillCheck:     &sim.SkillCheck{PressurePoint: 0, Window: 2},
		PressurePoints: []sim.PressurePoint{
			{Position: 0, Status: sim.PressurePointActive},
			{Position: 1, Status: sim.PressurePointHit},
			{Position: 2, Status: sim.PressurePointMissed},
		},
	}
	c, _, _, active := g.renderOptical(run, nil, 44, 17, 1)
	plain := ansi.Strip(c.String())
	for _, want := range []string{"◉", "+", "x", "E 2.0s"} {
		if !active || !strings.Contains(plain, want) {
			t.Fatalf("asteroid did not render %q (active=%v):\n%s", want, active, plain)
		}
	}
}

func TestCockpitPlacesSystemsSceneAndThreat(t *testing.T) {
	for _, width := range []int{80, 100, 144} {
		g := newResponsiveTestGame(t, width, 30)
		startResponsiveTestRun(t, g)
		g.snap.State.Run.SkillCheck = &sim.SkillCheck{Window: 3}
		plain := ansi.Strip(g.View().Content)
		left, center, right := cockpitColumns(g.contentWidth())
		col := func(text string) int {
			for _, line := range strings.Split(plain, "\n") {
				if i := strings.Index(line, text); i >= 0 {
					return ansi.StringWidth(line[:i]) - g.contentX()
				}
			}
			t.Fatalf("%d cols: %q missing:\n%s", width, text, plain)
			return -1
		}
		if x := col("SYSTEMS"); x >= left {
			t.Fatalf("%d cols: SYSTEMS at %d, want inside the left column (%d)", width, x, left)
		}
		if x := col("OPTICAL"); x < left || x >= left+center {
			t.Fatalf("%d cols: OPTICAL at %d, want in the centre column [%d,%d)", width, x, left, left+center)
		}
		threat := col("THREAT")
		if right == 0 && threat >= left {
			t.Fatalf("%d cols: narrow THREAT strip at %d, want it folded into the left column", width, threat)
		}
		if right > 0 && threat < left+center {
			t.Fatalf("%d cols: THREAT at %d, want the right column from %d", width, threat, left+center)
		}
		if !strings.Contains(plain, "PRESSURE POINT ACTIVE") || !strings.Contains(plain, "BAIL") {
			t.Fatalf("%d cols: banner lost its actions:\n%s", width, plain)
		}
	}
}

func TestGaugeUsesEighthBlocksAndASCIIFallback(t *testing.T) {
	out := ansi.Strip(theme.Gauge(50, 5, false, theme.RampHull...))
	if out != "██▌  " {
		t.Fatalf("Gauge(50%%, 5) = %q, want two and a half cells", out)
	}
	out = ansi.Strip(theme.Gauge(60, 5, true, theme.RampHull...))
	if out != "###--" {
		t.Fatalf("ASCII Gauge(60%%, 5) = %q", out)
	}
}

func TestEasedGaugesSnapWithoutAnimation(t *testing.T) {
	g := newResponsiveTestGame(t, 100, 30)
	startResponsiveTestRun(t, g)
	g.scr = scrMining
	if v := g.eased("hull", 40); v != 40 {
		t.Fatalf("eased without a running loop = %v, want the exact reading", v)
	}
	g.ensureAnim()
	g.eased("hull", 100)
	g.eased("hull", 20)
	g.stepAnim(animMsg{generation: g.anim.generation})
	if v := g.eased("hull", 20); v >= 100 || v <= 20 {
		t.Fatalf("one animation frame should move the gauge toward 20 from 100, got %v", v)
	}
}

func TestReducedMotionNeverStartsTheAnimationLoop(t *testing.T) {
	g := newResponsiveTestGame(t, 100, 30)
	startResponsiveTestRun(t, g)
	g.scr = scrMining
	g.snap.State.Settings.ReducedMotion = true
	if cmd := g.ensureAnim(); cmd != nil || g.anim.running {
		t.Fatal("reduced motion started the 10 Hz loop")
	}
	g.snap.State.Settings.ReducedMotion = false
	if cmd := g.ensureAnim(); cmd == nil || !g.anim.running {
		t.Fatal("a run on screen should start the 10 Hz loop")
	}
	if cmd := g.ensureAnim(); cmd != nil {
		t.Fatal("a second loop started while one was running")
	}
	g.snap.State.Run = nil
	if cmd := g.stepAnim(animMsg{generation: g.anim.generation}); cmd != nil || g.anim.running {
		t.Fatal("the loop kept running after the run ended")
	}
}
