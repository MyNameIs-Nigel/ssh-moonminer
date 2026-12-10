package theme_test

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"

	"github.com/mynameis-nigel/ssh-moonminer/internal/tui/theme"
)

func TestShipMarkerMatchesShipClass(t *testing.T) {
	for class, want := range map[string]string{
		"miner": "■", "fighter": "▲", "freighter": "█",
	} {
		if got := theme.ShipMarker(class); !strings.Contains(got, want) {
			t.Fatalf("%s ship marker = %q, want %q", class, got, want)
		}
	}
}

func TestGlyphsAreSingleCellAndNotEmoji(t *testing.T) {
	names := []string{"diamond", "diamond_filled", "credit", "fuel", "skull", "drill", "gear",
		"common", "uncommon", "rare", "legendary", "slot_utility", "slot_weapon", "slot_internal", "slot_jumpdrive"}
	emoji := map[string]bool{"⛽": true, "☠": true, "⛏": true, "⚙": true, "⚔": true}
	for _, n := range names {
		g := theme.Glyph(n, false)
		if emoji[g] {
			t.Errorf("glyph %q uses emoji %q, which renders in colour and at varying widths", n, g)
		}
		if w := lipgloss.Width(g); w != 1 {
			t.Errorf("glyph %q (%q) is %d cells wide, want 1", n, g, w)
		}
	}
}
