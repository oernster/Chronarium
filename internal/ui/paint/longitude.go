package paint

import (
	"image"
	"image/color"
	"math"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"chronarium/internal/application"
	"chronarium/internal/ui/layout"
	"chronarium/internal/ui/theme"
)

// Longitude draws the page of that experiment (FR-075).
func (p *Painter) Longitude(h worded.Head, of application.LongitudePage) atlas.Drawn {
	const wide, on, off, passage = 8, 20, 14, 1
	s, at := p.head(h), p.g.Laboratory.Longitude
	s.Card(at.Drawing)
	s.atSea(of, at)
	rate := of.Rate
	if at.Brief {
		rate = of.Brief
	}
	s.setting(at.Rate, rate)
	s.setting(at.Days, of.Days)
	s.setting(at.North, of.North)
	s.labRows(of.Rows, at.Rows)
	s.Passages([]string{of.Words}, passage, at.Words)
	s.grounds(of.Grounds, at.Grounds)
	s.chart(of.Chart, at.Chart, []labLook{{width: wide, col: theme.Path, dashes: atlas.Dashes{On: on, Off: off}}, {width: wide, col: theme.Black}})
	s.others(application.Longitude.Others())
	return s.Finish(h)
}

// atSea draws the globe with the parallel the ship is on, then the ship where it is and where
// the clock puts it. How far apart they are drawn does not change: the distance is written there.
func (s *sheet) atSea(of application.LongitudePage, at layout.LongitudePlaces) {
	const (
		px, namePx              = atlas.AxisPx, 36
		under                   = 42
		off, apart              = .18, .6 // of the sea: from its end to the ship, then to the other
		size                    = 1.05
		row, level, words       = 6, 46, 102
		thick, head, mark, post = 8, 28, 20, 5
		over, ends              = 112, 44
		half                    = 130 // the least from an end to the middle of a name
		awayPx                  = atlas.LabelPx
	)
	mid := labPoint{float64(at.Ball.Min.X+at.Ball.Max.X) / 2, float64(at.Ball.Min.Y+at.Ball.Max.Y) / 2}
	s.globe(mid, float64(at.Ball.Dx())/2, float64(of.Latitude))
	s.Label(of.Parallel, image.Pt(int(mid[0]), at.Ball.Max.Y+under), at.Ball.Dx(), px, canvas.Sans, canvas.Middle)

	s.water(at.Sea)
	x, w, y := float64(at.Sea.Min.X), float64(at.Sea.Dx()), float64(at.Sea.Min.Y)
	real, clock := x+w/2, x+w/2
	switch {
	case of.Way < 0:
		real = x + w*(1-off)
		clock = real - w*apart
	case of.Way > 0:
		real = x + w*off
		clock = real + w*apart
	}
	name := func(words string, x float64) {
		in := min(max(int(x), at.Sea.Min.X+half), at.Sea.Max.X-half)
		s.Label(words, image.Pt(in, at.Sea.Min.Y-over), at.Sea.Dx()/2, namePx, canvas.SansBold, canvas.Middle)
	}
	if of.Way != 0 {
		s.labArrow(labPoint{real, y + level}, labPoint{clock, y + level}, thick, head, theme.Black)
		s.Line(real, y+level-mark, real, y+level+mark, post, theme.Black)
		s.ship(labPoint{clock, y + row}, size, theme.White)
		name("By the clock", clock)
	}
	s.ship(labPoint{real, y + row}, size, theme.Marked)
	name("The ship", real)
	s.Label(of.Wrong, image.Pt(int((real+clock)/2), at.Sea.Min.Y+words), int(w*apart), awayPx, canvas.SansBold, canvas.Middle)
	s.Label("West", image.Pt(at.Sea.Min.X, at.Sea.Max.Y+ends), at.Sea.Dx()/2, namePx, canvas.Sans, canvas.Start)
	s.Label("East", image.Pt(at.Sea.Max.X, at.Sea.Max.Y+ends), at.Sea.Dx()/2, namePx, canvas.Sans, canvas.End)
}

func (s *sheet) water(r image.Rectangle) { s.Panel(r, 0, labEdge, theme.Sea, theme.Black) }

// ship draws one, its hull about a place on the water.
func (s *sheet) ship(at labPoint, size float64, hull color.Color) {
	const mast, edge, parts = 5, 4, 12
	to := func(x, y float64) labPoint { return labPoint{at[0] + x*size, at[1] + y*size} }
	foot, top := to(0, -18), to(0, -92)
	s.Line(foot[0], foot[1], top[0], top[1], mast, theme.Black)
	sail := func(x, y, out, down, tall float64) {
		var line []labPoint
		for i := range parts + 1 { // a curve of one bend
			t := float64(i) / parts
			line = append(line, to(x+2*t*(1-t)*out, y+2*t*(1-t)*down+t*t*tall))
		}
		s.labShape(line, theme.White, edge)
	}
	sail(12, -88, 44, 28, 60)
	sail(-12, -80, -36, 24, 50)
	s.labShape([]labPoint{to(-46, -18), to(46, -18), to(28, 8), to(-28, 8)}, hull, edge)
}

// globe draws the Earth as a ball seen from a little to the north, with one parallel marked.
func (s *sheet) globe(at labPoint, r, latitude float64) {
	const (
		tip, turn, quarter        = 22 * math.Pi / 180, 360, 90
		edge, thin, middle, thick = 5, 2, 7, 12
		between, along, by        = 30, 60, 4
	)
	sin, cos := math.Sincos(tip)
	line := func(n int, width float64, col color.Color, of func(i int) (latitude, longitude float64)) {
		var run []labPoint
		for i := range n + 1 {
			lat, lon := of(i)
			up, out := math.Sincos(lat * math.Pi / 180)
			side, near := math.Sincos(lon * math.Pi / 180)
			if up*sin+out*near*cos >= 0 {
				run = append(run, labPoint{at[0] + r*out*side, at[1] - r*(up*cos-out*near*sin)})
			}
		}
		s.labLine(run, width, col)
	}
	// It starts at the back, so that what is seen is one line.
	parallel := func(latitude, width float64, col color.Color) {
		line(turn/by, width, col, func(i int) (float64, float64) { return latitude, float64(i*by - turn/2) })
	}
	s.Disc(at[0], at[1], r+edge/2, theme.Black)
	s.Disc(at[0], at[1], r-edge/2, theme.Sea)
	for lon := 0; lon < turn; lon += between {
		line(turn/2/by, thin, theme.Black, func(i int) (float64, float64) { return float64(i*by - quarter), float64(lon) })
	}
	for lat := -along; lat <= along; lat += between {
		parallel(float64(lat), thin, theme.Black)
	}
	parallel(0, middle, theme.Black)
	parallel(latitude, thick, theme.Marked)
}
