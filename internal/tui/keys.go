package tui

import (
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mynameis-nigel/ssh-moonminer/internal/tui/theme"
)

// keyStr lets handlers that receive a key's string form (including the
// strings synthesized by mouse hitboxes) match against key.Bindings.
type keyStr string

func (k keyStr) String() string { return string(k) }

// is reports whether k triggers any of the bindings.
func is(k string, b ...key.Binding) bool { return key.Matches(keyStr(k), b...) }

func bind(keys []string, helpKey, desc string) key.Binding {
	return key.NewBinding(key.WithKeys(keys...), key.WithHelp(helpKey, desc))
}

// keyMap is the single source of truth for every screen's bindings: the
// handlers match against these and the keybar renders their help text, so a
// key and its label cannot drift apart.
var keys = struct {
	Help key.Binding

	// Star chart / port
	Up, Down, Fly, ReturnBelt, Refuel, Repair, Sell, Shipyard, Log, Insurance, Certify, Ferry, Tweaks, Quit key.Binding

	// Belt
	BeltPrev, BeltNext, Lock, Scan, BeltView, Dock key.Binding

	// Mining run
	Fracture, Bail, Depart key.Binding
	Drop, Refuse, Fight    key.Binding
	Fire, Missile, Escape  key.Binding

	// Shipyard
	YardBack, YardTab, YardBackTab, YardLeft, YardRight, YardActivate, YardRemove key.Binding

	// Ship's log
	LogBack key.Binding

	// Ops Console tabs and the port
	Tabs, PortUse, PortBack key.Binding

	// Star chart levels
	ChartPrev, ChartNext, ChartZoom, ChartLeft, ChartRight, ChartOut key.Binding

	// Scrolling views
	PageUp, PageDown, Top, Bottom key.Binding

	// Run summary
	Continue, SummaryDock, Respawn key.Binding
}{
	Help: bind([]string{"?"}, "?", "help"),

	Up:         bind([]string{"up", "w"}, "↑/↓", "select"),
	Down:       bind([]string{"down", "s"}, "↓", "down"),
	Fly:        bind([]string{"enter", "space", " "}, "enter", "launch"),
	ReturnBelt: bind([]string{"enter", "space", " "}, "enter", "return to belt"),
	Refuel:     bind([]string{"f"}, "f", "refuel"),
	Repair:     bind([]string{"r"}, "r", "repair"),
	Sell:       bind([]string{"c"}, "c", "sell"),
	Shipyard:   bind([]string{"e"}, "e", "yard"),
	Log:        bind([]string{"x"}, "x", "log"),
	Insurance:  bind([]string{"i"}, "i", "insure"),
	Certify:    bind([]string{"j"}, "j", "certify"),
	Ferry:      bind([]string{"h"}, "h", "ferry"),
	Tweaks:     bind([]string{"z"}, "z", "tweaks"),
	Quit:       bind([]string{"q"}, "q", "quit"),

	BeltPrev: bind([]string{"up", "w", "left", "a"}, "wasd", "select"),
	BeltNext: bind([]string{"down", "s", "right", "d"}, "", ""),
	Lock:     bind([]string{"enter", "space", " "}, "enter", "lock"),
	Scan:     bind([]string{"e"}, "e", "scan"),
	BeltView: bind([]string{"v"}, "v", "view"),
	Dock:     bind([]string{"q"}, "q", "dock"),

	Fracture: bind([]string{"e", "space", " "}, "e/space", "fracture"),
	Bail:     bind([]string{"q"}, "q", "bail"),
	Depart:   bind([]string{"q"}, "q", "depart"),
	Drop:     bind([]string{"x"}, "x", "drop cargo"),
	Refuse:   bind([]string{"r", "esc"}, "r", "refuse / run"),
	Fight:    bind([]string{"f"}, "f", "fight"),
	Fire:     bind([]string{"f"}, "f", "pulse"),
	Missile:  bind([]string{"g"}, "g", "missile"),
	Escape:   bind([]string{"q"}, "q", "bail"),

	YardBack:     bind([]string{"esc", "q"}, "esc/q", "chart"),
	YardTab:      bind([]string{"tab"}, "tab", "pane"),
	YardBackTab:  bind([]string{"shift+tab"}, "shift+tab", "hangar"),
	YardLeft:     bind([]string{"left", "a"}, "wasd", "select/pane"),
	YardRight:    bind([]string{"right", "d"}, "", ""),
	YardActivate: bind([]string{"enter", "space", " "}, "enter", "buy/pick"),
	YardRemove:   bind([]string{"x", "backspace", "delete"}, "x", "remove"),

	LogBack: bind([]string{"esc", "q", "x"}, "esc", "chart"),

	Tabs:     bind([]string{"1", "2", "3", "4"}, "1-4", "tabs"),
	PortUse:  bind([]string{"enter", "space", " "}, "enter", "use"),
	PortBack: bind([]string{"esc", "q"}, "esc", "chart"),

	ChartPrev:  bind([]string{"left", "a", "up", "w"}, "←/→", "star"),
	ChartNext:  bind([]string{"right", "d", "down", "s"}, "", ""),
	ChartZoom:  bind([]string{"enter", "space", " "}, "enter", "rings"),
	ChartLeft:  bind([]string{"left", "a"}, "←/→", "star"),
	ChartRight: bind([]string{"right", "d"}, "", ""),
	ChartOut:   bind([]string{"esc", "backspace"}, "esc", "stars"),

	PageUp:   bind([]string{"pgup", "b"}, "pgup", "page up"),
	PageDown: bind([]string{"pgdown", "f", "space", " "}, "pgdn", "page"),
	Top:      bind([]string{"home", "g"}, "home", "top"),
	Bottom:   bind([]string{"end", "G"}, "end", "bottom"),

	Continue:    bind([]string{"enter", "e"}, "enter", "return to belt"),
	SummaryDock: bind([]string{"q"}, "q", "dock at port"),
	Respawn:     bind([]string{"enter", "e", "q"}, "enter", "respawn at dock"),
}

// ringHelp is a display-only binding: ↑/↓ step through a system's rings.
var ringHelp = bind([]string{"up", "down"}, "↑/↓", "ring")

// scroll is a display-only binding for screens whose ↑/↓ scroll.
var scrollHelp = bind([]string{"up", "down"}, "↑/↓", "scroll")

// helpView renders bindings with bubbles/help in the theme's keybar style.
func helpView(bindings ...key.Binding) string {
	h := help.New()
	h.ShortSeparator = " • "
	h.Styles.ShortKey = theme.Bright.Bold(true)
	h.Styles.ShortDesc = theme.TxtStyle
	h.Styles.ShortSeparator = theme.DimStyle
	var shown []key.Binding
	for _, b := range bindings {
		if b.Help().Key != "" {
			shown = append(shown, b)
		}
	}
	return h.ShortHelpView(shown)
}

// keybarLine renders a status message (already styled, may be empty)
// followed by the help for bindings, truncated to width.
func keybarLine(status string, width int, bindings ...key.Binding) string {
	out := helpView(bindings...)
	if status != "" {
		if out != "" {
			out = status + theme.DimStyle.Render(" • ") + out
		} else {
			out = status
		}
	}
	if lipgloss.Width(out) > width {
		out = ansi.Truncate(out, width, "…")
	}
	return out
}

// scrollbar draws a one-column track with a thumb sized to the visible share
// of total lines, or blank space when everything fits.
func scrollbar(total, visible, offset int, ascii bool) string {
	rows := make([]string, visible)
	track, thumb := "│", "┃"
	if ascii {
		track, thumb = "|", "#"
	}
	if total <= visible || visible <= 0 {
		for i := range rows {
			rows[i] = " "
		}
		return strings.Join(rows, "\n")
	}
	size := max(1, visible*visible/total)
	maxOff := total - visible
	start := (visible - size) * offset / maxOff
	for i := range rows {
		if i >= start && i < start+size {
			rows[i] = theme.Bright.Render(thumb)
		} else {
			rows[i] = theme.LineStyle.Render(track)
		}
	}
	return strings.Join(rows, "\n")
}

// keybar is a screen's keybar content: an optional styled status message and
// the bindings to advertise.
type keybar struct {
	status string
	keys   []key.Binding
}
