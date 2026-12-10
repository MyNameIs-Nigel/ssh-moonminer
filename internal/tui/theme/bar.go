package theme

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// RenderBar draws a block gauge.
func RenderBar(pct float64, width int, style lipgloss.Style) string {
	if width < 1 {
		return ""
	}
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	filled := int(float64(width) * pct / 100)
	if filled > width {
		filled = width
	}
	f := style.Render(strings.Repeat("█", filled))
	e := lipgloss.NewStyle().Foreground(lipgloss.Color(emptyC)).Render(strings.Repeat("█", width-filled))
	return f + e
}

// RampBar applies standard color ramp.
func RampBar(pct float64, width int, invert bool) string {
	return RenderBar(pct, width, GaugeStyle(pct, invert))
}

// FuelBar draws a fuel gauge — white when healthy, amber warning, red danger.
func FuelBar(pct float64, width int) string {
	return RenderBar(pct, width, FuelStyle(pct))
}

// HullBar draws a hull gauge — green when healthy, amber/red when damaged.
func HullBar(pct float64, width int) string {
	return RenderBar(pct, width, HullStyle(pct))
}

// HullShieldBar renders the Shield's blue charge over the hull bar. As the
// shield drains, the underlying hull color is revealed instead.
func HullShieldBar(hullPct, shieldPct float64, width int) string {
	if width < 1 {
		return ""
	}
	hullFill := int(float64(width) * clampPct(hullPct) / 100)
	shieldFill := int(float64(width) * clampPct(shieldPct) / 100)
	if shieldFill > width {
		shieldFill = width
	}
	blue := lipgloss.NewStyle().Foreground(lipgloss.Color(brightC))
	empty := lipgloss.NewStyle().Foreground(lipgloss.Color(emptyC))
	var out strings.Builder
	for i := 0; i < width; i++ {
		switch {
		case i < shieldFill:
			out.WriteString(blue.Render("█"))
		case i < hullFill:
			out.WriteString(HullStyle(hullPct).Render("█"))
		default:
			out.WriteString(empty.Render("█"))
		}
	}
	return out.String()
}

func clampPct(pct float64) float64 {
	if pct < 0 {
		return 0
	}
	if pct > 100 {
		return 100
	}
	return pct
}

// DrillBar draws a drill progress gauge — cyan to green as it fills.
func DrillBar(pct float64, width int) string {
	return RenderBar(pct, width, DrillStyle(pct))
}

// Dots renders threat pips.
func Dots(n, of int) string {
	s := ""
	for i := 0; i < of; i++ {
		if i < n {
			c := brightC
			if n >= 4 {
				c = redC
			} else if n >= 3 {
				c = amberC
			}
			s += lipgloss.NewStyle().Foreground(lipgloss.Color(c)).Render("●")
		} else {
			s += DimStyle.Render("○")
		}
	}
	return s
}

// Button renders an interactive button label with hue-based styling.
func Button(key, label, price string, enabled bool, h Hue) string {
	if !enabled {
		return DimStyle.Render("[" + key + "] " + label + "  " + price)
	}
	dim, bright, _ := hueColors(h)
	keyStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(bright)).Bold(true)
	labelStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(dim))
	pricePart := ""
	if price != "" {
		pricePart = "  " + Gold.Render(price)
	}
	return keyStyle.Render("["+key+"]") + " " + labelStyle.Render(label) + pricePart
}

// ShipMarker renders the steady ship marker at the end of each keybar.
// It gives the otherwise-empty end of the command line a useful, at-a-glance
// indication of the pilot's current hull instead of a blinking text cursor.
func ShipMarker(class string) string {
	switch class {
	case "fighter":
		return Bright.Render("▲")
	case "freighter":
		return Bright.Render("█")
	default: // miner and unknown starter hulls
		return Bright.Render("■")
	}
}
