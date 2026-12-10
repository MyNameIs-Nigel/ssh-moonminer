package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// floatLayer is a block drawn over the frame at frame coordinates: a modal
// overlay or a toast.
type floatLayer struct {
	id      string
	content string
	x, y    int
}

// composeFrame stacks floating layers over the frame with a Lip Gloss
// Compositor, in order (later on top). dim fades the frame underneath, as
// behind a modal. The result is clipped and padded to the frame size.
func (g *Game) composeFrame(base string, dim bool, floats ...floatLayer) string {
	layout := g.frameLayout()
	lines := normalizeFrameLines(strings.Split(base, "\n"), layout.Width, layout.Height)
	for i, line := range lines {
		if pad := layout.Width - lipgloss.Width(line); pad > 0 {
			line += strings.Repeat(" ", pad)
		}
		if dim {
			line = underSGR(line, "\x1b[2m")
		}
		lines[i] = line
	}
	layers := []*lipgloss.Layer{lipgloss.NewLayer(strings.Join(lines, "\n")).ID("frame")}
	for i, f := range floats {
		if f.content == "" {
			continue
		}
		layers = append(layers, lipgloss.NewLayer(f.content).ID(f.id).X(max(0, f.x)).Y(max(0, f.y)).Z(i+1))
	}
	out := lipgloss.NewCompositor(layers...).Render()
	return strings.Join(normalizeFrameLines(strings.Split(out, "\n"), layout.Width, layout.Height), "\n")
}
