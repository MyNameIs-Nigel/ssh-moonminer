package tui

import "testing"

func TestViewPaintsThemeBackgroundAndForeground(t *testing.T) {
	g := newResponsiveTestGame(t, 108, 32)
	v := g.View()
	if v.BackgroundColor == nil || v.ForegroundColor == nil {
		t.Fatalf("view must paint the terminal background and foreground, got bg=%v fg=%v", v.BackgroundColor, v.ForegroundColor)
	}
}
