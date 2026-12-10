package theme

import (
	"image/color"
	"math"
	"strings"

	"charm.land/lipgloss/v2"
)

// eighths are the left-aligned partial blocks, one to seven eighths wide.
var eighths = []string{"▏", "▎", "▍", "▌", "▋", "▊", "▉"}

// Gauge draws a width-cell bar filled to pct (0..100) at eighth-cell
// resolution. The fill shades along a Lip Gloss Blend1D ramp through stops
// (hex colours, dark to bright); the unfilled track is a dark band. ASCII-safe
// gauges use # and - and round to whole cells.
func Gauge(pct float64, width int, ascii bool, stops ...string) string {
	if width < 1 {
		return ""
	}
	pct = clampPct(pct)
	if len(stops) == 0 {
		stops = []string{brightC}
	}
	if ascii {
		filled := int(math.Round(float64(width) * pct / 100))
		fill := lipgloss.NewStyle().Foreground(lipgloss.Color(stops[len(stops)-1]))
		track := lipgloss.NewStyle().Foreground(lipgloss.Color(emptyC))
		return fill.Render(strings.Repeat("#", filled)) + track.Render(strings.Repeat("-", width-filled))
	}
	ramp := GaugeRamp(width, stops...)
	units := int(math.Round(float64(width*8) * pct / 100))
	track := lipgloss.Color(emptyC)
	var b strings.Builder
	for i := 0; i < width; i++ {
		st := lipgloss.NewStyle().Foreground(ramp[i]).Background(track)
		switch n := units - i*8; {
		case n >= 8:
			b.WriteString(st.Render("█"))
		case n > 0:
			b.WriteString(st.Render(eighths[n-1]))
		default:
			b.WriteString(lipgloss.NewStyle().Background(track).Render(" "))
		}
	}
	return b.String()
}

// GaugeRamp blends stops into n colours with Lip Gloss's perceptual Blend1D.
func GaugeRamp(n int, stops ...string) []color.Color {
	if n < 1 {
		return nil
	}
	cs := make([]color.Color, len(stops))
	for i, s := range stops {
		cs[i] = lipgloss.Color(s)
	}
	if len(cs) == 1 {
		out := make([]color.Color, n)
		for i := range out {
			out[i] = cs[0]
		}
		return out
	}
	return lipgloss.Blend1D(n, cs...)
}

// Gauge colour ramps, dark to bright, shared by the cockpit.
var (
	RampShield = []string{"#1a6f99", cyanC}
	RampHull   = []string{greenDimC, greenC}
	RampFuel   = []string{"#5b7a99", whiteC}
	RampHold   = []string{goldDimC, goldC}
	RampRock   = []string{violetDimC, violetC}
	RampHeat   = []string{greenDimC, amberC, redC}
	RampWarn   = []string{amberDimC, amberC}
	RampDanger = []string{darkRedC, redC}
	RampTimer  = []string{redC, amberC, goldC}
)

// LevelRamp keeps a healthy ramp until pct drops to warn, then turns amber,
// and red at danger: hull and fuel read their state from colour first.
func LevelRamp(pct float64, healthy []string) []string {
	switch {
	case pct <= 20:
		return RampDanger
	case pct <= 45:
		return RampWarn
	}
	return healthy
}
