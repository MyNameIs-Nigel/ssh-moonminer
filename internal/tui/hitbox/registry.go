// Package hitbox maps mouse positions to the controls drawn in a frame.
//
// Each registered Box becomes a Lip Gloss layer, stacked in registration
// order, and lookups use lipgloss.Compositor.Hit: the same layer model the
// TUI draws its overlays with. The hit layers are never rendered.
package hitbox

import (
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
)

// Box is a clickable region.
type Box struct {
	X, Y, W, H int
	ID         string
	Data       any
}

// Registry tracks interactive regions for the current frame.
type Registry struct {
	boxes []Box
	comp  *lipgloss.Compositor // built on the first lookup after a change
}

// New creates an empty registry.
func New() *Registry { return &Registry{} }

// Add registers a box (later boxes win on overlap).
func (r *Registry) Add(b Box) {
	if b.W < 1 || b.H < 1 {
		return
	}
	r.boxes = append(r.boxes, b)
	r.comp = nil
}

// At returns the topmost box at x,y.
func (r *Registry) At(x, y int) (Box, bool) {
	if len(r.boxes) == 0 {
		return Box{}, false
	}
	if r.comp == nil {
		layers := make([]*lipgloss.Layer, len(r.boxes))
		for i, b := range r.boxes {
			row := strings.Repeat(" ", b.W)
			layers[i] = lipgloss.NewLayer(strings.TrimSuffix(strings.Repeat(row+"\n", b.H), "\n")).
				X(b.X).Y(b.Y).Z(i).ID(strconv.Itoa(i))
		}
		r.comp = lipgloss.NewCompositor(layers...)
	}
	hit := r.comp.Hit(x, y)
	if hit.Empty() {
		return Box{}, false
	}
	i, err := strconv.Atoi(hit.ID())
	if err != nil || i < 0 || i >= len(r.boxes) {
		return Box{}, false
	}
	return r.boxes[i], true
}

// Clear resets for next frame.
func (r *Registry) Clear() {
	r.boxes = r.boxes[:0]
	r.comp = nil
}

// All returns the registered boxes in registration order.
func (r *Registry) All() []Box { return append([]Box(nil), r.boxes...) }
