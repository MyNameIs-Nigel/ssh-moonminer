package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/charmbracelet/x/ansi"

	"github.com/mynameis-nigel/ssh-moonminer/internal/sim"
)

func TestCockpitBoxIsExactlyItsSize(t *testing.T) {
	for _, meta := range []string{"", "RANGE 3.9 km"} {
		for _, w := range []int{12, 34, 46, 65} {
			rows := box("SYSTEMS", meta, w, 5, []string{"a line far longer than the narrowest box can hold"}, "#ffffff")
			if len(rows) != 5 {
				t.Fatalf("box(w=%d) has %d rows, want 5", w, len(rows))
			}
			for i, l := range rows {
				if ansi.StringWidth(l) != w {
					t.Fatalf("box w=%d meta=%q row %d is %d wide: %q", w, meta, i, ansi.StringWidth(l), ansi.Strip(l))
				}
			}
		}
	}
}

func TestActionBannerTintsEveryCellAndReportsHits(t *testing.T) {
	segs := []bannerSeg{{text: keycap("X", 0) + " DROP CARGO", id: "btn:a"}, {text: "REFUSE", id: "btn:b"}}
	line, hits := actionBanner(segs, 40, "#2a0c12")
	if ansi.StringWidth(line) != 40 {
		t.Fatalf("banner is %d wide, want 40", ansi.StringWidth(line))
	}
	if strings.Count(line, "\x1b[48;2;42;12;18m") < 2 {
		t.Fatalf("banner tint is not re-applied after styled segments: %q", line)
	}
	plain := ansi.Strip(line)
	for _, h := range hits {
		got := plain[h.x:]
		if h.id == "btn:b" && !strings.HasPrefix(got, "REFUSE") {
			t.Fatalf("hit %s at %d points at %q", h.id, h.x, got)
		}
	}
}

func TestRunJournalRecordsPressurePointsAndHazards(t *testing.T) {
	g := newResponsiveTestGame(t, 100, 30)
	_, run, _ := startResponsiveTestRun(t, g)
	run.PressurePoints = []sim.PressurePoint{{Position: 0}, {Position: 1}}
	prev := g.snap.State
	prev.Run = cloneRun(run)
	g.observeSnap(nil, &g.snap.State)

	run.TickCount = 4 * 37
	run.PressurePoints[0].Status = sim.PressurePointHit
	run.PressurePoints[1].Status = sim.PressurePointActive
	run.ActiveEvent = &sim.RunEvent{Kind: sim.EventReactorSurge, Remaining: 5}
	g.observeSnap(&prev, &g.snap.State)

	got := ansi.Strip(strings.Join(g.journalLines(run, 10, 60), "\n"))
	for _, want := range []string{"00:37 + Fracture", "00:37 ◉ Pressure point", "00:37 ! Reactor surge", "00:00 ▸ Locked"} {
		if !strings.Contains(got, want) {
			t.Fatalf("journal missing %q:\n%s", want, got)
		}
	}
}

func cloneRun(r *sim.ActiveRun) *sim.ActiveRun {
	c := *r
	c.PressurePoints = append([]sim.PressurePoint(nil), r.PressurePoints...)
	return &c
}

func TestCockpitASCIISafeAvoidsBlockArt(t *testing.T) {
	g := newResponsiveTestGame(t, 120, 32)
	_, run, _ := startResponsiveTestRun(t, g)
	run.SkillCheck = &sim.SkillCheck{Window: 3}
	run.PressurePoints = []sim.PressurePoint{{Position: 2, Status: sim.PressurePointActive}}
	g.snap.State.Settings.ASCIISafe = true
	out := ansi.Strip(g.View().Content)
	for _, r := range []string{"▀", "▄", "█", "▌", "◉", "⠁"} {
		if strings.Contains(out, r) {
			t.Fatalf("ASCII-safe cockpit drew %q:\n%s", r, out)
		}
	}
}

func TestLowColourClientsGetASteppedRock(t *testing.T) {
	g := newResponsiveTestGame(t, 100, 30)
	_, run, ast := startResponsiveTestRun(t, g)
	g.Update(tea.ColorProfileMsg{Profile: colorprofile.ANSI256})
	c, _, _, _ := g.renderOptical(run, ast, 40, 16, 1)
	allowed := map[string]bool{viewportBG: true, "": true}
	for _, col := range append(asteroidRamp256, veinColour256...) {
		allowed[col] = true
	}
	for i, cell := range c.cells {
		if cell.r == "▀" || cell.r == "▄" {
			if !allowed[cell.st.fg] || !allowed[cell.st.bg] {
				t.Fatalf("cell %d uses blended colour fg=%s bg=%s on a 256-colour client", i, cell.st.fg, cell.st.bg)
			}
		}
	}
}
