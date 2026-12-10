package tui

import (
	"strings"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
)

// bottomAlignPanelLines reserves the final physical rows of a panel for its
// description or guidance. Keeping those lines at the same baseline lets the
// two chart columns read as a deliberate pair even when the lists above them
// have different lengths.
func bottomAlignPanelLines(top, bottom []string, rows int) []string {
	if rows < 1 {
		return nil
	}
	if len(bottom) > rows {
		bottom = bottom[len(bottom)-rows:]
	}
	if len(top)+len(bottom) > rows {
		top = top[:max(0, rows-len(bottom))]
	}
	out := make([]string, 0, rows)
	out = append(out, top...)
	out = append(out, make([]string, max(0, rows-len(top)-len(bottom)))...)
	out = append(out, bottom...)
	return out
}

func wrapChartText(text string, width int) []string {
	if width < 1 || text == "" {
		return nil
	}
	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}
	var lines []string
	line := ""
	for _, word := range words {
		for lipgloss.Width(word) > width {
			part, rest := splitChartWord(word, width)
			if line != "" {
				lines = append(lines, line)
				line = ""
			}
			lines = append(lines, part)
			word = rest
		}
		if word == "" {
			continue
		}
		if line == "" {
			line = word
			continue
		}
		if lipgloss.Width(line)+1+lipgloss.Width(word) <= width {
			line += " " + word
		} else {
			lines = append(lines, line)
			line = word
		}
	}
	if line != "" {
		lines = append(lines, line)
	}
	return lines
}

func splitChartWord(word string, width int) (part, rest string) {
	if width < 1 {
		return "", word
	}
	end := 0
	used := 0
	for end < len(word) {
		r, size := utf8.DecodeRuneInString(word[end:])
		rw := lipgloss.Width(string(r))
		if used+rw > width {
			break
		}
		used += rw
		end += size
	}
	if end == 0 {
		_, end = utf8.DecodeRuneInString(word)
	}
	return word[:end], word[end:]
}
