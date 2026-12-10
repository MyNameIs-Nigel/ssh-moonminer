package theme_test

import (
	"strings"
	"testing"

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
