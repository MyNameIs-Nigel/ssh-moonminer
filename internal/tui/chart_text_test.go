package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mynameis-nigel/ssh-moonminer/internal/content"
	"github.com/mynameis-nigel/ssh-moonminer/internal/identity"
	"github.com/mynameis-nigel/ssh-moonminer/internal/sim"
	"github.com/mynameis-nigel/ssh-moonminer/internal/tui/hitbox"
)

func newChartGame(t *testing.T, width, height int) *Game {
	t.Helper()
	c, err := content.Load("")
	if err != nil {
		t.Fatal(err)
	}
	return &Game{
		content: c,
		width:   width,
		height:  height,
		scr:     scrChart,
		hits:    hitbox.New(),
		snap:    sim.Snapshot{State: *sim.New(c, 42, 1000)},
		id:      identity.SessionIdentity{Kind: identity.Keyed, Slot: "test"},
	}
}

func TestWrapChartTextPreservesWords(t *testing.T) {
	lines := wrapChartText("Bigger rocks pay more but attract pirates.", 14)
	want := []string{"Bigger rocks", "pay more but", "attract", "pirates."}
	if strings.Join(lines, "|") != strings.Join(want, "|") {
		t.Fatalf("wrap = %#v, want %#v", lines, want)
	}
}

func TestStarMapMarksOnlyTheCurrentSystem(t *testing.T) {
	g := newChartGame(t, 80, 24)
	g.chartLevel = chartStars
	out := ansi.Strip(g.View().Content)
	if strings.Count(out, "▲ YOU") != 1 {
		t.Fatalf("star map should mark exactly one current system:\n%s", out)
	}
	if label, _ := g.systemStatus(*g.content.SystemByID("sol")); label != "▲ YOU" {
		t.Fatalf("SOL status = %q", label)
	}
	g.snap.State.SystemID = "eridani"
	if label, _ := g.systemStatus(*g.content.SystemByID("eridani")); label != "▲ YOU" {
		t.Fatalf("current-system marker did not move: %q", label)
	}
	if label, _ := g.systemStatus(*g.content.SystemByID("sol")); label == "▲ YOU" {
		t.Fatal("SOL still marked current after moving")
	}
}

func TestStarMapShowsWhyRemoteSystemsAreLocked(t *testing.T) {
	g := newChartGame(t, 108, 32)
	g.chartLevel = chartStars
	g.snap.State.JumpClass = 0
	g.snap.State.SystemID = "eridani"
	g.snap.State.Ships[g.snap.State.ActiveShipID].SystemID = "eridani"
	out := ansi.Strip(g.View().Content)
	for _, want := range []string{"JUMP READY", "NEEDS CLASS D", "NO ROUTE"} {
		if !strings.Contains(out, want) {
			t.Fatalf("star map missing system status %q:\n%s", want, out)
		}
	}
}

func TestPirateRadarShowsJammerCountdownBeforeETA(t *testing.T) {
	g := newChartGame(t, 80, 24)
	run := &sim.ActiveRun{JammerRemaining: 7.6, PirateETAMin: 4, PirateETAMax: 8}
	out := ansi.Strip(strings.Join(g.threatLines(run, 30), "\n"))
	if !strings.Contains(out, "8s left") || strings.Contains(out, "PIRATE ETA") {
		t.Fatalf("jammed radar should hide ETA behind its countdown:\n%s", out)
	}
	run.JammerRemaining = 0
	out = ansi.Strip(strings.Join(g.threatLines(run, 30), "\n"))
	if !strings.Contains(out, "PIRATE ETA") || !strings.Contains(out, "~4–8 s") {
		t.Fatalf("radar should reveal ETA after jammer expiry:\n%s", out)
	}
}

func TestWideCockpitCentersAndOffsetsHitboxes(t *testing.T) {
	g := newChartGame(t, 180, 24)
	rendered := g.View().Content
	if g.contentWidth() != maxFrameW || g.contentX() != 18 {
		t.Fatalf("wide content layout = %d at x=%d, want %d at x=18", g.contentWidth(), g.contentX(), maxFrameW)
	}
	if _, ok := g.hitAt(1, panelBodyY(1)); ok {
		t.Fatal("gutter click should not resolve to a frame hitbox")
	}
	termX, termY, ok := textPosition(rendered, "CERES")
	if !ok {
		t.Fatal("Ceres not visible")
	}
	if b, ok := g.hitAt(termX, termY); !ok || b.ID != "world:0" {
		t.Fatalf("offset world hitbox missing at terminal (%d,%d): %#v", termX, termY, b)
	}
	if b, ok := g.hits.At(termX-g.contentX(), termY-g.contentY()); !ok || b.ID != "world:0" {
		t.Fatalf("frame-local world hitbox missing: %#v", b)
	}
}

func TestKeybarShowsSteadyActiveShipMarker(t *testing.T) {
	g := newChartGame(t, 80, 24)
	g.tickCount = 0
	first := ansi.Strip(g.renderKeybar("Q QUIT"))
	g.tickCount = 1
	second := ansi.Strip(g.renderKeybar("Q QUIT"))
	if first != second || !strings.HasSuffix(first, "■") {
		t.Fatalf("miner keybar should end in a steady square: %q -> %q", first, second)
	}
	g.snap.State.ActiveShipID = "warden"
	if got := ansi.Strip(g.renderKeybar("Q QUIT")); !strings.HasSuffix(got, "▲") {
		t.Fatalf("fighter keybar should end in triangle: %q", got)
	}
	g.snap.State.ActiveShipID = "mule"
	if got := ansi.Strip(g.renderKeybar("Q QUIT")); !strings.HasSuffix(got, "█") {
		t.Fatalf("freighter keybar should end in block: %q", got)
	}
}

func TestPermitPromptOpensWhenTryingLockedDestination(t *testing.T) {
	g := newChartGame(t, 80, 24)
	g.worldSel = 0 // Ceres is a navigation-permit gate for a fresh pilot.
	if !g.openPermitPrompt() || g.overlay != ovPermit {
		t.Fatal("locked route should open a permit confirmation")
	}
	out := ansi.Strip(g.renderPermitOverlay())
	for _, want := range []string{"PERMIT GATE", "ROUTE PERMIT REQUIRED", "NAVIGATION PERMIT", "BUY PERMIT"} {
		if !strings.Contains(out, want) {
			t.Fatalf("permit prompt missing %q:\n%s", want, out)
		}
	}
}

func TestWheelUpMovesSelectionUp(t *testing.T) {
	g := newChartGame(t, 80, 24)
	g.worldSel = 0
	// Y is the pointer row, deliberately set low/high to prove it has no
	// bearing on direction. The wheel button is the source of truth.
	// Rings read top to bottom IO, VESTA, CERES, TITAN on the map.
	g.updateWheel(tea.MouseWheelMsg{Button: tea.MouseWheelUp, Y: 23})
	if g.worldSel != 1 {
		t.Fatalf("wheel up selected %d, want 1 (VESTA)", g.worldSel)
	}
	g.updateWheel(tea.MouseWheelMsg{Button: tea.MouseWheelDown, Y: 1})
	if g.worldSel != 0 {
		t.Fatalf("wheel down selected %d, want 0 (CERES)", g.worldSel)
	}
	g.updateWheel(tea.MouseWheelMsg{})
	if g.worldSel != 0 {
		t.Fatalf("zero wheel delta selected %d, want 0", g.worldSel)
	}
}
