package hitbox_test

import (
	"testing"

	"github.com/mynameis-nigel/ssh-moonminer/internal/tui/hitbox"
)

func TestAtOverlap(t *testing.T) {
	r := hitbox.New()
	r.Add(hitbox.Box{X: 0, Y: 0, W: 10, H: 1, ID: "first"})
	r.Add(hitbox.Box{X: 5, Y: 0, W: 10, H: 1, ID: "second"})
	b, ok := r.At(6, 0)
	if !ok || b.ID != "second" {
		t.Fatalf("got %v ok=%v", b.ID, ok)
	}
}

func TestAtEdgesAndClear(t *testing.T) {
	r := hitbox.New()
	r.Add(hitbox.Box{X: 2, Y: 3, W: 4, H: 2, ID: "btn", Data: 7})
	r.Add(hitbox.Box{X: 0, Y: 0, W: 0, H: 1, ID: "empty"})
	for _, p := range [][2]int{{2, 3}, {5, 4}} {
		if b, ok := r.At(p[0], p[1]); !ok || b.ID != "btn" || b.Data != 7 {
			t.Fatalf("At%v = %v %v, want btn with its data", p, b, ok)
		}
	}
	for _, p := range [][2]int{{1, 3}, {6, 3}, {2, 5}, {0, 0}} {
		if b, ok := r.At(p[0], p[1]); ok {
			t.Fatalf("At%v hit %q outside every box", p, b.ID)
		}
	}
	r.Add(hitbox.Box{X: 3, Y: 3, W: 1, H: 1, ID: "later"})
	if b, _ := r.At(3, 3); b.ID != "later" {
		t.Fatalf("a box added after a lookup was not seen: %q", b.ID)
	}
	r.Clear()
	if _, ok := r.At(2, 3); ok || len(r.All()) != 0 {
		t.Fatal("Clear left boxes behind")
	}
}
