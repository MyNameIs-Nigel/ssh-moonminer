package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/harmonica"
)

// The cockpit animates at 10 Hz, and only while a run is on screen: gauges
// ease to new readings on harmonica springs, the radar sweeps and the
// pressure point pulses. Everything else keeps the 1 Hz clock. Reduced
// motion never starts the loop, so every reading is drawn exactly.
const animFPS = 10

type animMsg struct{ generation int }

type springValue struct {
	pos, vel, target float64
}

type cockpitAnim struct {
	running    bool
	generation int
	frame      int
	spring     harmonica.Spring
	values     map[string]*springValue
}

func animCmd(generation int) tea.Cmd {
	return tea.Tick(time.Second/animFPS, func(time.Time) tea.Msg { return animMsg{generation} })
}

// wantsAnim reports whether the 10 Hz loop should be running.
func (g *Game) wantsAnim() bool {
	return g.scr == scrMining && g.snap.State.Run != nil && !g.snap.State.Settings.ReducedMotion &&
		g.width >= minWidth && g.height >= minHeight
}

// ensureAnim starts the loop when a run comes on screen. It is safe to call
// after every update: at most one loop is ever in flight.
func (g *Game) ensureAnim() tea.Cmd {
	if g.anim.running || !g.wantsAnim() {
		return nil
	}
	g.anim.running = true
	g.anim.generation++
	if g.anim.values == nil {
		g.anim.spring = harmonica.NewSpring(harmonica.FPS(animFPS), 9, 0.9)
	}
	return animCmd(g.anim.generation)
}

// stepAnim advances one frame and reschedules while a run is on screen.
func (g *Game) stepAnim(m animMsg) tea.Cmd {
	if m.generation != g.anim.generation || !g.anim.running {
		return nil
	}
	if !g.wantsAnim() {
		g.anim.running = false
		g.anim.values = nil
		return nil
	}
	g.anim.frame++
	for _, v := range g.anim.values {
		v.pos, v.vel = g.anim.spring.Update(v.pos, v.vel, v.target)
	}
	return animCmd(g.anim.generation)
}

// eased returns the on-screen value of a gauge reading. While the loop runs
// it follows target on a spring; otherwise it is target exactly, so tests,
// captures and reduced motion always see the authoritative number.
func (g *Game) eased(key string, target float64) float64 {
	if !g.anim.running {
		return target
	}
	if g.anim.values == nil {
		g.anim.values = map[string]*springValue{}
	}
	v, ok := g.anim.values[key]
	if !ok {
		v = &springValue{pos: target, target: target}
		g.anim.values[key] = v
	}
	v.target = target
	return v.pos
}

// lowColour reports a client that announced fewer than 24-bit colours.
// Unknown (tests, captures) counts as full colour.
func (g *Game) lowColour() bool {
	return g.colorProfile != colorprofile.Unknown && g.colorProfile < colorprofile.TrueColor
}

// pulse reports the on beat of a blink at about 2.5 Hz when animating, or
// the 1 Hz clock otherwise. Reduced motion never blinks.
func (g *Game) pulse() bool {
	if g.snap.State.Settings.ReducedMotion {
		return false
	}
	if g.anim.running {
		return (g.anim.frame/2)%2 == 0
	}
	return g.tickCount%2 == 0
}
