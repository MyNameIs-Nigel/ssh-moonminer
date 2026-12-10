package tui

import (
	"fmt"
	"math"

	"github.com/mynameis-nigel/ssh-moonminer/internal/sim"
	"github.com/mynameis-nigel/ssh-moonminer/internal/tui/theme"
)

// The optical viewport draws the locked rock as a lit, cratered body in
// half-block pixels (two per cell, so pixels are roughly square). Its shape,
// craters and ore veins come from the run's asteroid id, its size shrinks as
// ore comes out, and pressure points sit on its face.

const viewportBG = "#030c18"

// asteroidRamp runs from the shadowed limb to the sunlit face.
var asteroidRamp = []string{"#050d18", "#142a42", "#2f5272", "#6f93b3", "#c9dcef"}

// veinColour is the ore tint for each rarity tier; common rock has none.
var veinColour = []string{"", theme.HexCyan, theme.HexViolet, theme.HexGold}

// Over SSH most clients announce only 256 colours, and blended shades then
// land on whatever palette entry is nearest: teal and purple casts on grey
// rock. With fewer colours the rock is shaded in steps of exact xterm-256
// entries instead, and veins are solid.
var (
	asteroidRamp256 = []string{"#121212", "#262626", "#3a3a3a", "#5f5f87", "#5f87af", "#87afd7", "#afd7ff"}
	veinColour256   = []string{"", "#00d7ff", "#af87ff", "#ffd75f"}
)

type rockSpec struct {
	cx, cy, r float64 // centre and radius in pixels
	seed      int
	vein      string
	dim       float64 // 1 = lit normally; power outage darkens the scene
	stepped   bool    // shade from asteroidRamp256 without blending
}

type crater struct{ x, y, r float64 }

// rockPixels renders the asteroid into a pw×ph pixel buffer ("" = empty).
func rockPixels(pw, ph int, s rockSpec) [][]string {
	craters := make([]crater, 3+int(cellHash(1, 2, s.seed)%3))
	for i := range craters {
		a := unitHash(i, 1, s.seed) * 2 * math.Pi
		d := 0.15 + 0.5*unitHash(i, 2, s.seed)
		craters[i] = crater{d * math.Cos(a), d * math.Sin(a), 0.1 + 0.14*unitHash(i, 3, s.seed)}
	}
	p1, p2, p3 := unitHash(4, 4, s.seed)*6, unitHash(5, 5, s.seed)*6, unitHash(6, 6, s.seed)*6
	lx, ly, lz := -0.55, -0.62, 0.56
	ln := math.Sqrt(lx*lx + ly*ly + lz*lz)
	lx, ly, lz = lx/ln, ly/ln, lz/ln
	px := make([][]string, ph)
	for y := range px {
		px[y] = make([]string, pw)
		for x := range px[y] {
			dx, dy := float64(x)+0.5-s.cx, float64(y)+0.5-s.cy
			th := math.Atan2(dy, dx)
			r := s.r * (1 + 0.09*math.Sin(3*th+p1) + 0.06*math.Sin(5*th+p2) + 0.035*math.Sin(9*th+p3))
			if math.Hypot(dx, dy) > r {
				continue
			}
			nx, ny := dx/r, dy/r
			nz := math.Sqrt(math.Max(0, 1-nx*nx-ny*ny))
			bx := valueNoise(float64(x)*0.25, float64(y)*0.25, s.seed) - 0.5
			by := valueNoise(float64(x)*0.25+7, float64(y)*0.25+3, s.seed) - 0.5
			lam := math.Max(0, (nx+bx*0.35)*lx+(ny+by*0.35)*ly+nz*lz)
			shade := 0.08 + 0.92*lam
			for _, c := range craters {
				ux, uy := (nx-c.x)/c.r, (ny-c.y)/c.r
				if dd := math.Hypot(ux, uy); dd < 1 {
					shade *= 0.45 + 0.6*clampF(0.5+ux*0.55+uy*0.6, 0, 1)
					if dd > 0.82 {
						shade *= 1.12
					}
				}
			}
			shade += (valueNoise(float64(x)*0.9, float64(y)*0.9, s.seed+5) - 0.5) * 0.12
			shade *= s.dim
			if s.stepped {
				col := asteroidRamp256[clampInt(int(clampF(shade, 0, 1)*float64(len(asteroidRamp256))), 0, len(asteroidRamp256)-1)]
				if s.vein != "" && lam > 0.12 && s.dim >= 1 && valueNoise(float64(x)*0.22, float64(y)*0.22, s.seed+11) > 0.8 {
					col = s.vein
				}
				px[y][x] = col
				continue
			}
			col := rampHex(asteroidRamp, shade)
			if s.vein != "" && lam > 0.12 && s.dim >= 1 {
				if v := valueNoise(float64(x)*0.22, float64(y)*0.22, s.seed+11); v > 0.7 {
					col = mixHex(col, s.vein, clampF((v-0.7)*5, 0, 0.9)*clampF(shade+0.3, 0, 1))
				}
			}
			px[y][x] = col
		}
	}
	return px
}

// asciiShade is the ASCII-safe stand-in for half-block pixels.
const asciiShade = " .:-=+*#%@"

// drawRock paints a pixel buffer into the canvas at cell (x0, y0).
func drawRock(c *canvas, x0, y0 int, px [][]string) {
	for cy := 0; cy*2 < len(px); cy++ {
		for cx := range px[cy*2] {
			top := px[cy*2][cx]
			bot := ""
			if cy*2+1 < len(px) {
				bot = px[cy*2+1][cx]
			}
			x, y := x0+cx, y0+cy
			switch {
			case top == "" && bot == "":
				continue
			case c.ascii:
				col := top
				if col == "" {
					col = bot
				}
				l := hexLuma(col)
				c.set(x, y, string(asciiShade[clampInt(int(l*float64(len(asciiShade))), 1, len(asciiShade)-1)]), cellStyle{fg: col})
			case bot == "":
				c.set(x, y, "▀", cellStyle{fg: top})
			case top == "":
				c.set(x, y, "▄", cellStyle{fg: bot})
			default:
				c.set(x, y, "▀", cellStyle{fg: top, bg: bot})
			}
		}
	}
}

// pressurePointCell places pressure point position p (0..7) on the rock's
// face: seven around a ring at 60% of the radius, the eighth at the centre.
func pressurePointCell(p int, s rockSpec) (x, y int) {
	p %= 8
	if p == 7 {
		return int(s.cx), int(s.cy / 2)
	}
	a := float64(p)*2*math.Pi/7 - math.Pi/2 + 0.35
	return int(s.cx + 0.6*s.r*math.Cos(a)), int((s.cy + 0.6*s.r*math.Sin(a)) / 2)
}

// renderOptical draws the viewport interior (w×h cells): starfield, reticle,
// the lit rock and its pressure points. scale shrinks the rock (escape burn).
// It returns the canvas and the active point's cell, if one is lit.
func (g *Game) renderOptical(run *sim.ActiveRun, ast *sim.Asteroid, w, h int, scale float64) (*canvas, int, int, bool) {
	st := &g.snap.State
	c := newCanvas(w, h, st.Settings.ASCIISafe)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c.fillBG(x, y, viewportBG)
		}
	}
	seed := run.AsteroidID*131 + run.AsteroidSprite*17 + 7
	if !st.Settings.HighContrast {
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				if v := cellHash(x, y, seed) % 1000; v < 22 {
					glyph, col := "·", "#1c3552"
					if v < 4 {
						glyph, col = "+", "#28476b"
					}
					if c.ascii {
						glyph = "."
					}
					c.setSoft(x, y, glyph, cellStyle{fg: col})
				}
			}
		}
	}
	if w >= 12 && h >= 6 {
		rc := cellStyle{fg: "#2a6a9a"}
		c.set(1, 0, "┌", rc)
		c.set(w-2, 0, "┐", rc)
		c.set(1, h-1, "└", rc)
		c.set(w-2, h-1, "┘", rc)
	}

	remaining := 1.0
	tier := 0
	if ast != nil {
		tier = ast.Tier
		if ast.Volume > 0 {
			remaining = clampF(1-sim.RunExtractedUnits(run)/float64(ast.Volume), 0, 1)
			// Shrink in eighths: the rock redraws a few times per run rather
			// than on every tick, which keeps the SSH stream small.
			remaining = math.Ceil(remaining*8) / 8
		}
	}
	pw, ph := w, h*2
	r := math.Min(float64(pw), float64(ph)) * 0.40 * scale * (0.55 + 0.45*math.Sqrt(remaining))
	spec := rockSpec{cx: float64(pw) / 2, cy: float64(ph) / 2, r: math.Max(2, r), seed: seed, dim: 1, stepped: g.lowColour()}
	if tier >= 0 && tier < len(veinColour) {
		spec.vein = veinColour[tier]
		if spec.stepped {
			spec.vein = veinColour256[tier]
		}
	}
	if run.ActiveEvent != nil && run.ActiveEvent.Kind == sim.EventPowerOutage {
		spec.dim = 0.35
	}
	drawRock(c, 0, 0, rockPixels(pw, ph, spec))

	ax, ay, active := 0, 0, false
	for _, pt := range run.PressurePoints {
		x, y := pressurePointCell(pt.Position, spec)
		if !c.in(x, y) {
			continue
		}
		bg := c.bgAt(y*c.w+x, "")
		switch pt.Status {
		case sim.PressurePointActive:
			ax, ay, active = x, y, true
		case sim.PressurePointHit:
			c.set(x, y, "+", cellStyle{fg: theme.HexGreen, bg: bg, bold: true})
		case sim.PressurePointMissed:
			c.set(x, y, "x", cellStyle{fg: theme.HexRed, bg: bg, bold: true})
		default:
			c.set(x, y, "·", cellStyle{fg: theme.HexViolet, bg: bg, bold: true})
		}
	}
	if active {
		glyph := "◉"
		if c.ascii {
			glyph = "*"
		}
		fg, bg := theme.HexGold, "#5a4410"
		if g.pulse() {
			fg, bg = "#fff1c4", "#8a6a1a"
		}
		c.set(ax, ay, glyph, cellStyle{fg: fg, bg: bg, bold: true})
		if sc := run.SkillCheck; sc != nil {
			label := " E " + fmtSeconds(math.Max(0, sc.Window-sc.Elapsed)) + " "
			lx, ly := ax+2, ay-2
			lead := "╱"
			if lx+len(label) > w {
				lx, lead = ax-1-len(label), "╲"
			}
			if ly < 0 {
				ly = ay + 2
			}
			if c.ascii {
				lead = "/"
			}
			c.set(ax+1, ay-1, lead, cellStyle{fg: theme.HexGold})
			c.text(max(0, lx), ly, label, cellStyle{fg: theme.HexBG, bg: theme.HexGold, bold: true})
		}
	}
	return c, ax, ay, active
}

func fmtSeconds(s float64) string { return fmt.Sprintf("%.1fs", s) }

func unitHash(x, y, seed int) float64 { return float64(cellHash(x, y, seed)%10000) / 10000 }

func valueNoise(x, y float64, seed int) float64 {
	ix, iy := int(math.Floor(x)), int(math.Floor(y))
	fx, fy := x-float64(ix), y-float64(iy)
	sx, sy := fx*fx*(3-2*fx), fy*fy*(3-2*fy)
	a, b := unitHash(ix, iy, seed), unitHash(ix+1, iy, seed)
	c, d := unitHash(ix, iy+1, seed), unitHash(ix+1, iy+1, seed)
	return a + (b-a)*sx + (c-a)*sy + (a-b-c+d)*sx*sy
}

func rampHex(stops []string, t float64) string {
	t = clampF(t, 0, 1)
	seg := t * float64(len(stops)-1)
	i := int(seg)
	if i >= len(stops)-1 {
		return stops[len(stops)-1]
	}
	return mixHex(stops[i], stops[i+1], seg-float64(i))
}

func hexLuma(s string) float64 {
	p := parseHex(s)
	return (0.2126*float64(p[0]) + 0.7152*float64(p[1]) + 0.0722*float64(p[2])) / 255
}
