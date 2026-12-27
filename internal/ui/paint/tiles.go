package paint

import (
	"image"
	"image/color"
	"math"
	"strconv"

	"remarkablepro-common/domain/outlines"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"chronarium/internal/application"
	"chronarium/internal/ui/theme"
)

// collectionTile shows three objects.
func (p *Painter) collectionTile(s *sheet, r image.Rectangle, of []string) {
	const apart = 20
	var shown []atlas.Shown
	for i, box := range atlas.Grid(r, len(of), 1, apart) {
		shown = append(shown, atlas.Shown{Key: of[i], Held: true, Box: box})
	}
	s.Photographs(p.photographs, true, false, shown...)
}

// tileLine is how wide the line round a part of a mechanism is on a tile.
const tileLine = 3

// across cuts r in two: what is left of a share of it in hundredths and what is right of another.
func across(r image.Rectangle, left, right int) (a, b image.Rectangle) {
	const all = 100
	a, b = r, r
	a.Max.X, b.Min.X = r.Min.X+r.Dx()*left/all, r.Min.X+r.Dx()*right/all
	return a, b
}

// mechanismsTile shows two whole: one as it hangs in a clock; one of a watch, which has no up,
// on its side.
func (s *sheet) mechanismsTile(r image.Rectangle, hanging, lying outlines.Works) {
	const left, right = 36, 38
	a, b := across(r, left, right)
	s.Works(hanging, a, tileLine, false)
	s.Works(lying, b, tileLine, true)
}

// timelineTile shows a mark for each moment.
func (s *sheet) timelineTile(r image.Rectangle, years []int) {
	const (
		inside, down, all    = 14, 56, 100 // how far down the line is, in hundredths
		low, high            = -2450, 2060
		mark, wide, line     = 60, 4, 5
		tick, wordsDown, end = 16, 54, 24 // the last word stands a little to the right
		last                 = 2000
	)
	x, w, y := float64(r.Min.X+inside), float64(r.Dx()-inside-inside), float64(r.Min.Y+r.Dy()*down/all)
	at := func(year int) float64 { return x + float64(year-low)/(high-low)*w }
	s.Line(x, y, x+w, y, line, theme.Black)
	for _, v := range years {
		left := int(at(v)) - wide/2
		s.Fill(image.Rect(left, int(y)-mark, left+wide, int(y)), theme.Dated)
	}
	for _, v := range []struct {
		year int
		name string
	}{{-2000, "2000 BC"}, {-1000, "1000 BC"}, {0, "AD 1"}, {1000, "1000"}, {last, "2000"}} {
		s.Line(at(v.year), y, at(v.year), y+tick, line, theme.Black)
		to, a := image.Pt(int(at(v.year)), int(y)+wordsDown), canvas.Middle
		if v.year == last {
			to.X, a = to.X+end, canvas.End
		}
		s.Say(v.name, to, atlas.LeastPx, canvas.Sans, theme.Black, a)
	}
}

// peopleTile shows lives on one line of years and no likeness of anybody.
func (s *sheet) peopleTile(r image.Rectangle, of []application.Lived) {
	const (
		inside, under      = 10, 44
		low, high          = 1620, 1830
		edge, gapUp, gap   = 4, 3, 8
		wordsDown, aside   = 11, 10
		axisUp, tick, line = 40, 12, 4
		first, last, every = 1650, 1800, 50
		namePx, namesDown  = atlas.AppNamePx, 2
	)
	x, w := float64(r.Min.X+inside), float64(r.Dx()-inside-inside)
	at := func(year int) int { return int(x + float64(year-low)/(high-low)*w) }
	each := (r.Dy() - under) / max(1, len(of))
	for i, l := range of {
		box := image.Rect(at(l.From), r.Min.Y+each*i+gapUp, at(l.To), r.Min.Y+each*(i+1)+gapUp-gap)
		s.Panel(box, 0, edge, theme.Lives[i%len(theme.Lives)], theme.Black)
		s.Label(l.Name, image.Pt((box.Min.X+box.Max.X)/2, r.Min.Y+each*i+each/2+wordsDown), box.Dx()-aside, namePx, canvas.SansBold, canvas.Middle)
	}
	y := float64(r.Max.Y - axisUp)
	s.Line(x, y, x+w, y, line, theme.Black)
	for v := first; v <= last; v += every {
		s.Line(float64(at(v)), y, float64(at(v)), y+tick, line, theme.Black)
		s.Say(strconv.Itoa(v), image.Pt(at(v), r.Max.Y+namesDown), atlas.LeastPx, canvas.Sans, theme.Black, canvas.Middle)
	}
}

// principlesTile shows a shadow, a wave and a jump between two states.
func (s *sheet) principlesTile(r image.Rectangle) {
	const three = 3
	cells := atlas.Grid(r, three, 1, 0)
	s.shadow(cells[0])
	s.waved(cells[1])
	s.jump(cells[2])
}

// shadow draws the sun, a stick and its shadow, the ray true.
func (s *sheet) shadow(r image.Rectangle) {
	const (
		sunX, sunY, sun      = 50, 48, 28
		rays, near, far, ray = 12, 34, 46, 4
		stickX, down         = 100, .47
		thick, ground, edge  = 12, 5, 4
		footUp, left, right  = 14, 8, 24
		from, on, off        = .55, 14, 10
	)
	x, foot := float64(r.Min.X), float64(r.Max.Y-footUp)
	cx, cy, stick, top := x+sunX, float64(r.Min.Y+sunY), x+stickX, float64(r.Min.Y)+float64(r.Dy())*down
	for i := range rays {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / rays)
		s.Line(cx+near*cos, cy+near*sin, cx+far*cos, cy+far*sin, ray, theme.Black)
	}
	s.Disc(cx, cy, sun, theme.Sun)
	s.Ring(cx, cy, sun+edge/2, edge, theme.Black)
	tip := stick + (foot-top)*(stick-cx)/(top-cy)
	s.Fill(canvas.Bounds([][2]float64{{stick, foot - thick}, {tip, foot}}), theme.Black)
	s.Line(x+left, foot, float64(r.Max.X-right), foot, ground, theme.Black)
	s.Line(stick, foot, stick, top, thick, theme.Black)
	s.Dashed([][2]float64{{cx + (stick-cx)*from, cy + (top-cy)*from}, {tip, foot}}, ground, atlas.Dashes{On: on, Off: off}, theme.Ray)
}

func (s *sheet) waved(r image.Rectangle) {
	const inside, tall, times, points, rest, thick = 6, 78, 2.5, 120, 4, 9
	x, w, mid := float64(r.Min.X+inside), float64(r.Dx()-inside-inside), float64(r.Min.Y)+float64(r.Dy())/2
	s.Line(x, mid, x+w, mid, rest, theme.Grey)
	line := make([][2]float64, points+1)
	for i := range line {
		part := float64(i) / points
		line[i] = [2]float64{x + w*part, mid - tall*math.Sin(2*math.Pi*times*part)}
	}
	s.Polyline(line, thick, func(int) color.Color { return theme.Wave })
}

// jump draws two states and a step from the lower to the higher.
func (s *sheet) jump(r image.Rectangle) {
	const (
		left, right, high, low = 30, 8, 44, 30
		level, in, round, ring = 8, 46, 22, 6
		up, foot, head, thick  = 118, 40, 80, 9
		wide, tip, base        = 18, 56, 86
	)
	x, top, bottom := float64(r.Min.X+left), float64(r.Min.Y), float64(r.Max.Y)
	for _, y := range []float64{top + high, bottom - low} {
		s.Line(x, y, float64(r.Max.X-right), y, level, theme.Black)
	}
	s.Disc(x+in, bottom-low, round, theme.Atom)
	s.Ring(x+in, bottom-low, round+atlasEdge/2, atlasEdge, theme.Black)
	s.Disc(x+in, top+high, round, theme.White)
	s.Ring(x+in, top+high, round+ring/2, ring, theme.Atom)
	s.Line(x+up, bottom-foot, x+up, top+head, thick, theme.Step)
	s.Polygon([][2]float64{{x + up - wide, top + base}, {x + up, top + tip}, {x + up + wide, top + base}}, theme.Step)
}

// atlasEdge is the line round a thing drawn on a tile.
const atlasEdge = 4

// laboratoryTile shows a pendulum at both ends of its swing beside a train of wheels.
func (s *sheet) laboratoryTile(r image.Rectangle, train outlines.Works) {
	const (
		px, all, down, less = 20, 100, 12, 50 // where it hangs, in hundredths; what is under it
		swing, points       = 30, 40
		dash, on, off       = 4, 12, 10
		rod, gone, bob      = 8, 5, 32
		beam, thick, pivot  = 70, 14, 9
		right               = 44
	)
	x, y, long := float64(r.Min.X+r.Dx()*px/all), float64(r.Min.Y+down), float64(r.Dy()-less)
	end := func(degrees float64) [2]float64 {
		sin, cos := math.Sincos(degrees * math.Pi / 180)
		return [2]float64{x + long*sin, y + long*cos}
	}
	arc := make([][2]float64, points+1)
	for i := range arc {
		arc[i] = end(-swing + 2*swing*float64(i)/points)
	}
	s.Dashed(arc, dash, atlas.Dashes{On: on, Off: off}, theme.Black)
	was, is := end(-swing), end(swing)
	s.Line(x, y, was[0], was[1], gone, theme.Grey)
	s.Disc(was[0], was[1], bob, theme.White)
	s.Ring(was[0], was[1], bob+atlasEdge/2, atlasEdge, theme.Grey)
	s.Line(x, y, is[0], is[1], rod, theme.Black)
	s.Disc(is[0], is[1], bob, theme.Bob)
	s.Ring(is[0], is[1], bob+atlasEdge/2, atlasEdge, theme.Black)
	s.Fill(image.Rect(int(x)-beam, r.Min.Y, int(x)+beam, r.Min.Y+thick), theme.Black)
	s.Disc(x, y+2, pivot, theme.Black)
	_, wheels := across(r, 0, right)
	s.Works(train, wheels, tileLine, true)
}
