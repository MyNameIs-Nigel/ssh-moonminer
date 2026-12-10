package tui

import (
	"fmt"

	"github.com/mynameis-nigel/ssh-moonminer/internal/sim"
	"github.com/mynameis-nigel/ssh-moonminer/internal/tui/theme"
)

// The cockpit's EVENTS panel is a journal the TUI keeps by comparing each
// run snapshot with the one before: pressure points lit, hit and missed,
// hazards, contact, hull hits and phase changes. It is display state only
// and never feeds back into the sim.

const journalCap = 24

type journalKind int

const (
	jInfo journalKind = iota
	jGood
	jWarn
	jBad
	jGold
)

type journalEntry struct {
	at   float64 // seconds since lock
	kind journalKind
	text string
}

type runJournal struct {
	startedAt  int64
	asteroidID int
	entries    []journalEntry // oldest first
}

func (j *runJournal) add(at float64, kind journalKind, text string) {
	j.entries = append(j.entries, journalEntry{at, kind, text})
	if len(j.entries) > journalCap {
		j.entries = j.entries[len(j.entries)-journalCap:]
	}
}

// runSeconds is the run's elapsed sim time.
func (g *Game) runSeconds(run *sim.ActiveRun) float64 {
	hz := g.content.Mining.TickHz
	if hz < 1 {
		hz = 4
	}
	return float64(run.TickCount) / float64(hz)
}

// observeSnap records what changed between two snapshots of the same run.
func (g *Game) observeSnap(prev, next *sim.State) {
	run := next.Run
	if run == nil {
		return
	}
	j := &g.journal
	if j.startedAt != run.StartedAt || j.asteroidID != run.AsteroidID || len(j.entries) == 0 {
		*j = runJournal{startedAt: run.StartedAt, asteroidID: run.AsteroidID}
		j.add(0, jInfo, "Locked "+g.asteroidName(next, run))
		j.add(0, jInfo, "Drill engaged")
		if prev == nil || prev.Run == nil || prev.Run.StartedAt != run.StartedAt {
			prev = nil
		}
	}
	if prev == nil || prev.Run == nil {
		return
	}
	old := prev.Run
	t := g.runSeconds(run)
	for i, pt := range run.PressurePoints {
		was := sim.PressurePointDormant
		if i < len(old.PressurePoints) {
			was = old.PressurePoints[i].Status
		}
		if pt.Status == was {
			continue
		}
		switch pt.Status {
		case sim.PressurePointActive:
			j.add(t, jGold, "Pressure point")
		case sim.PressurePointHit:
			j.add(t, jGood, "Fracture")
		case sim.PressurePointMissed:
			j.add(t, jBad, "Missed fracture")
		}
	}
	if ev := run.ActiveEvent; ev != nil && (old.ActiveEvent == nil || old.ActiveEvent.Kind != ev.Kind) {
		j.add(t, jWarn, eventTitle(ev.Kind))
	}
	if run.EMPActive && !old.EMPActive {
		j.add(t, jInfo, "EMP deployed")
	}
	if run.Phase != old.Phase {
		switch run.Phase {
		case sim.PhaseTribute:
			j.add(t, jBad, "Hailed: "+g.pirateName(run))
		case sim.PhaseCombat:
			j.add(t, jBad, "Engaged: "+g.pirateName(run))
		case sim.PhaseEscaping:
			j.add(t, jInfo, "Escape burn")
		}
	}
	if run.TributePaid && !old.TributePaid {
		j.add(t, jWarn, "Paid tribute")
	}
	ph, nh := sim.ActiveShip(prev), sim.ActiveShip(next)
	if ph != nil && nh != nil && nh.Hull < ph.Hull {
		j.add(t, jBad, fmt.Sprintf("Took %d hull", ph.Hull-nh.Hull))
	}
	if sim.RunCargoFull(next, g.content, run) && !sim.RunCargoFull(prev, g.content, old) {
		j.add(t, jWarn, "Hold full")
	}
}

// journalLines renders the newest n entries, newest first.
func (g *Game) journalLines(run *sim.ActiveRun, n, w int) []string {
	entries := g.journal.entries
	if g.journal.startedAt != run.StartedAt || g.journal.asteroidID != run.AsteroidID || len(entries) == 0 {
		entries = []journalEntry{{0, jInfo, "Locked " + g.asteroidName(&g.snap.State, run)}}
	}
	ascii := g.snap.State.Settings.ASCIISafe
	var out []string
	for i := len(entries) - 1; i >= 0 && len(out) < n; i-- {
		e := entries[i]
		glyph, style := "▸", theme.TxtStyle
		switch e.kind {
		case jGood:
			glyph, style = "+", theme.Green
		case jWarn:
			glyph, style = "!", theme.Amber
		case jBad:
			glyph, style = "!", theme.Red
		case jGold:
			glyph, style = "◉", theme.Gold
		}
		if ascii && (glyph == "▸" || glyph == "◉") {
			glyph = map[string]string{"▸": ">", "◉": "*"}[glyph]
		}
		stamp := theme.DimStyle.Render(fmt.Sprintf("%02d:%02d", int(e.at)/60, int(e.at)%60))
		out = append(out, clipLine(stamp+" "+style.Render(glyph+" "+e.text), w))
	}
	return out
}

func (g *Game) asteroidName(st *sim.State, run *sim.ActiveRun) string {
	if ast, _ := sim.FindAsteroid(st, run.AsteroidID); ast != nil {
		return ast.Name
	}
	return "target"
}

func (g *Game) pirateName(run *sim.ActiveRun) string {
	if run.Combat != nil && run.Combat.PirateName != "" {
		return run.Combat.PirateName
	}
	if p := g.content.PirateByID(run.PirateID); p != nil {
		return p.Name
	}
	return "pirate"
}

func eventTitle(k sim.EventKind) string {
	switch k {
	case sim.EventPowerOutage:
		return "Power outage"
	case sim.EventRadarBlackout:
		return "Radar blackout"
	case sim.EventLifeSupportFailure:
		return "Life support alarm"
	case sim.EventCargoShift:
		return "Cargo shift"
	case sim.EventReactorSurge:
		return "Reactor surge"
	}
	return string(k)
}
