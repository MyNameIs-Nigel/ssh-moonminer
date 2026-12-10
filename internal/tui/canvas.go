package tui

import (
	"math"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/rivo/uniseg"
)

// canvas is a fixed grid of styled cells with a braille layer beneath it,
// for drawing the star chart: lanes, orbits and starfields go in the braille
// layer at 2×4 dots per cell, glyphs and labels go in the cells above.
// Rendering groups runs of identical style, so output stays compact.
type canvas struct {
	w, h  int
	cells []canvasCell
	dots  []uint8
	dotSt []cellStyle
	ascii bool
}

type cellStyle struct {
	fg, bg string
	bold   bool
	italic bool
}

type canvasCell struct {
	r    string // "" = empty; "\x00" = right half of a wide glyph
	st   cellStyle
	soft bool // background detail (starfield) that braille lines draw over
}

const wideTail = "\x00"

func newCanvas(w, h int, ascii bool) *canvas {
	w, h = max(0, w), max(0, h)
	return &canvas{w: w, h: h, cells: make([]canvasCell, w*h), dots: make([]uint8, w*h), dotSt: make([]cellStyle, w*h), ascii: ascii}
}

func (c *canvas) in(x, y int) bool { return x >= 0 && y >= 0 && x < c.w && y < c.h }

// set places one glyph; wide glyphs claim the next cell too.
func (c *canvas) set(x, y int, r string, st cellStyle) {
	if !c.in(x, y) {
		return
	}
	w := ansi.StringWidth(r)
	if w == 2 && x+1 >= c.w {
		return
	}
	i := y*c.w + x
	st.bg = c.bgAt(i, st.bg)
	c.cells[i] = canvasCell{r: r, st: st}
	if w == 2 {
		c.cells[i+1] = canvasCell{r: wideTail, st: st}
	}
}

// setSoft places a background glyph that any braille in the cell covers.
func (c *canvas) setSoft(x, y int, r string, st cellStyle) {
	c.set(x, y, r, st)
	if c.in(x, y) {
		c.cells[y*c.w+x].soft = true
	}
}

// bgAt keeps an existing cell background when the new style has none, so
// labels drawn over a glow stay on the glow.
func (c *canvas) bgAt(i int, bg string) string {
	if bg == "" {
		return c.cells[i].st.bg
	}
	return bg
}

// text writes s from x and returns the column after it. Text that runs off
// the canvas is clipped.
func (c *canvas) text(x, y int, s string, st cellStyle) int {
	g := uniseg.NewGraphemes(s)
	for g.Next() {
		cluster := g.Str()
		w := max(1, ansi.StringWidth(cluster))
		c.set(x, y, cluster, st)
		x += w
	}
	return x
}

// fillBG paints a cell's background without changing its glyph.
func (c *canvas) fillBG(x, y int, bg string) {
	if c.in(x, y) {
		c.cells[y*c.w+x].st.bg = bg
	}
}

// dot lights one braille dot at pixel (px, py); each cell is 2×4 pixels.
func (c *canvas) dot(px, py int, st cellStyle) {
	x, y := px>>1, py>>2
	if px < 0 || py < 0 || !c.in(x, y) {
		return
	}
	bits := [4][2]uint8{{0x01, 0x08}, {0x02, 0x10}, {0x04, 0x20}, {0x40, 0x80}}
	i := y*c.w + x
	c.dots[i] |= bits[py&3][px&1]
	c.dotSt[i] = st
}

// line draws from (x0,y0) to (x1,y1) in pixels. dash > 0 leaves gaps of
// dash pixels between dashes of the same length.
func (c *canvas) line(x0, y0, x1, y1 float64, st cellStyle, dash int) {
	steps := int(math.Max(math.Abs(x1-x0), math.Abs(y1-y0)))
	for i := 0; i <= steps; i++ {
		if dash > 0 && (i/dash)%2 == 1 {
			continue
		}
		t := 0.0
		if steps > 0 {
			t = float64(i) / float64(steps)
		}
		c.dot(int(math.Round(x0+(x1-x0)*t)), int(math.Round(y0+(y1-y0)*t)), st)
	}
}

// ellipse draws an axis-aligned ellipse centred at (cx,cy) in pixels.
func (c *canvas) ellipse(cx, cy, rx, ry float64, st cellStyle, dash int) {
	n := int(2 * math.Pi * math.Max(rx, ry) * 1.5)
	n = max(n, 16)
	for i := 0; i < n; i++ {
		if dash > 0 && (i/dash)%2 == 1 {
			continue
		}
		a := 2 * math.Pi * float64(i) / float64(n)
		c.dot(int(math.Round(cx+rx*math.Cos(a))), int(math.Round(cy+ry*math.Sin(a))), st)
	}
}

// String renders every row, cells over braille, merging equal styles.
func (c *canvas) String() string {
	cache := map[cellStyle]lipgloss.Style{}
	style := func(st cellStyle) lipgloss.Style {
		if s, ok := cache[st]; ok {
			return s
		}
		s := lipgloss.NewStyle().Bold(st.bold).Italic(st.italic)
		if st.fg != "" {
			s = s.Foreground(lipgloss.Color(st.fg))
		}
		if st.bg != "" {
			s = s.Background(lipgloss.Color(st.bg))
		}
		cache[st] = s
		return s
	}
	rows := make([]string, c.h)
	var row, run strings.Builder
	for y := 0; y < c.h; y++ {
		row.Reset()
		run.Reset()
		var cur cellStyle
		flush := func() {
			if run.Len() == 0 {
				return
			}
			if cur == (cellStyle{}) {
				row.WriteString(run.String())
			} else {
				row.WriteString(style(cur).Render(run.String()))
			}
			run.Reset()
		}
		for x := 0; x < c.w; x++ {
			i := y*c.w + x
			cell := c.cells[i]
			if cell.r == wideTail {
				continue
			}
			r, st := cell.r, cell.st
			if (r == "" || cell.soft) && c.dots[i] != 0 {
				r = string(rune(0x2800 + int(c.dots[i])))
				if c.ascii {
					r = "."
				}
				st = c.dotSt[i]
				st.bg = cell.st.bg
			}
			if r == "" {
				r = " "
			}
			if st != cur {
				flush()
				cur = st
			}
			run.WriteString(r)
		}
		flush()
		rows[y] = row.String()
	}
	return strings.Join(rows, "\n")
}

// mixHex blends two #rrggbb colours: t=0 gives a, t=1 gives b.
func mixHex(a, b string, t float64) string {
	t = math.Max(0, math.Min(1, t))
	pa, pb := parseHex(a), parseHex(b)
	var out [3]int
	for i := range out {
		out[i] = int(math.Round(float64(pa[i]) + (float64(pb[i])-float64(pa[i]))*t))
	}
	const digits = "0123456789abcdef"
	buf := []byte{'#', 0, 0, 0, 0, 0, 0}
	for i, v := range out {
		buf[1+i*2] = digits[v>>4]
		buf[2+i*2] = digits[v&15]
	}
	return string(buf)
}

func parseHex(s string) [3]int {
	var out [3]int
	s = strings.TrimPrefix(s, "#")
	if len(s) != 6 {
		return out
	}
	for i := range out {
		var v int
		for _, ch := range s[i*2 : i*2+2] {
			v <<= 4
			switch {
			case ch >= '0' && ch <= '9':
				v |= int(ch - '0')
			case ch >= 'a' && ch <= 'f':
				v |= int(ch-'a') + 10
			case ch >= 'A' && ch <= 'F':
				v |= int(ch-'A') + 10
			}
		}
		out[i] = v
	}
	return out
}

// cellHash is a small deterministic hash for procedural starfields.
func cellHash(x, y, seed int) uint32 {
	h := uint32(x)*374761393 + uint32(y)*668265263 + uint32(seed)*2246822519
	h = (h ^ (h >> 13)) * 1274126177
	return h ^ (h >> 16)
}
