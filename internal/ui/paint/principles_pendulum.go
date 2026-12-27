package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"chronarium/internal/ui/theme"
)

// swinging draws the pendulum at both ends of its swing with the names of its parts and the
// letters of its formula.
func (s *sheet) swinging(r image.Rectangle) {
	const (
		long, swing, down, half   = 420, 24, 76, 2
		downTall, left            = 100, 40 // in portrait
		beamX, beamUp, beamW      = 150, 30, 160
		beamTall, arc, rest, over = 24, 4, 3, 60
		beamEdge, pullHead        = 4, 28
		rod, weight, edge         = 9, 44, 6
		pivot, middle             = 12, 5
		pull, reach, pullWide     = 50, 134, 10
		letterPx, wordPx          = 60, atlas.AxisPx
		gX, gY, lX, lY            = 24, 112, 18, 14
		pivotX, pivotY            = 168, 8
		weightX, weightY, restY   = 62, 12, 108
		on, off, onRest           = 14, 10, 10
	)
	x, y := float64(r.Min.X+r.Dx()/half), float64(r.Min.Y+down)
	if !s.g.Wide() {
		x, y = x-left, float64(r.Min.Y+downTall)
	}
	s.Panel(canvas.Bounds([]xy{{x - beamX, y - beamUp}, {x - beamX + beamW, y - beamUp + beamTall}}), 0, beamEdge, theme.Rule, theme.Black)
	s.Dashed(arced(x, y, long, -swing, swing), arc, atlas.Dashes{On: on, Off: off}, theme.Black)
	s.Dashed([]xy{{x, y}, {x, y + long + over}}, rest, atlas.Dashes{On: onRest, Off: off}, theme.Black)
	for _, end := range []struct {
		degrees   float64
		fill, ink color.RGBA
	}{{-swing, theme.White, theme.Rule}, {swing, theme.Bob, theme.Black}} {
		b := arced(x, y, long, end.degrees, 0)[0]
		s.Line(x, y, b[0], b[1], rod, end.ink)
		s.Disc(b[0], b[1], weight, end.fill)
		s.Ring(b[0], b[1], weight+edge/half, edge, end.ink)
	}
	s.Disc(x, y, pivot, theme.Black)
	b := arced(x, y, long, swing, 0)[0]
	s.Disc(b[0], b[1], middle, theme.Black)
	headed(theme.Wave, pullWide, pullHead, xy{b[0], b[1] + pull}, xy{b[0], b[1] + reach})(s)
	word := func(words string, x, y float64, px int, st canvas.Style, a canvas.Anchor) {
		s.Say(words, image.Pt(int(x), int(y)), px, st, theme.Black, a)
	}
	word("g", b[0]+gX, b[1]+gY, letterPx, canvas.SerifBold, canvas.Start)
	s.measured(xy{x, y}, b, swing, weight)
	sin, cos := math.Sincos(swing * math.Pi / 180)
	word("L", (x+b[0])/half+cos*weight+lX, (y+b[1])/half-sin*weight+lY, letterPx, canvas.SerifBold, canvas.Start)
	word("pivot", x-pivotX, y-pivotY, wordPx, canvas.Sans, canvas.End)
	word("weight", b[0]+weightX, b[1]+weightY, wordPx, canvas.Sans, canvas.Start)
	word("at rest", x, y+long+restY, wordPx, canvas.Sans, canvas.Middle)
}

// measured draws the line that says how long a pendulum is beside its rod, with a stroke at
// each end.
func (s *sheet) measured(from, to xy, degrees, away float64) {
	const wide, beside, past, near = 4, 1.1, 1.3, .3
	sin, cos := math.Sincos(degrees * math.Pi / 180)
	off := func(p xy, by float64) xy { return xy{p[0] + cos*away*by, p[1] - sin*away*by} }
	for _, l := range [][2]xy{{off(from, near), off(from, past)}, {off(to, beside), off(to, past)}, {off(from, beside), off(to, beside)}} {
		s.Line(l[0][0], l[0][1], l[1][0], l[1][1], wide, theme.Black)
	}
}

// formula draws T ≈ 2π√(L/g) from at, on the line it stands on; the root is drawn, since no
// letter is as tall as what is under it.
func (s *sheet) formula(at image.Point, size float64) {
	const gap, thick, halfBar, whole = .18, .06, .4650, 1.08
	const overBar, barUp, underBar = .56, .3, .42
	y, ink := float64(at.Y), theme.Black
	px := int(size)
	x := float64(s.Say("T ≈ 2π", at, px, canvas.SerifBold, ink, canvas.Start)) + size*gap
	root := []xy{{0, -.3}, {.13, -.38}, {.32, .62}, {.55, -1.42}, {1.6, -1.42}}
	for i := range root {
		root[i] = xy{x + size*root[i][0], y + size*root[i][1]}
	}
	s.Polyline(root, size*thick, func(int) color.Color { return ink })
	mid := x + size*whole
	s.Say("L", image.Pt(int(mid), int(y-size*overBar)), px, canvas.SerifBold, ink, canvas.Middle)
	s.Line(mid-size*halfBar, y-size*barUp, mid+size*halfBar, y-size*barUp, size*thick, ink)
	s.Say("g", image.Pt(int(mid), int(y+size*underBar)), px, canvas.SerifBold, ink, canvas.Middle)
}
