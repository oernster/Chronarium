package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"chronarium/internal/application"
	"chronarium/internal/ui/layout"
	"chronarium/internal/ui/theme"
)

// Steadiness draws the page of how evenly a clock runs (FR-084).
func (p *Painter) Steadiness(h worded.Head, of application.SteadinessPage) atlas.Drawn {
	const width, words = 5, 4
	s, at := p.head(h), p.g.Laboratory.Steadiness
	s.track(of.Track, at.Track)
	for i, name := range of.Series {
		s.Choice(at.Series[i], name, i == int(of.Chosen), ChooseSeries, i)
	}
	s.setting(at.Over, of.Over)
	s.labRows(of.Rows, at.Rows)
	c := at.Words
	y := s.Para(of.Says, image.Pt(c.X, c.TitleY), c.Room, 1, at.WordsPx, at.WordsStep)
	s.labFoot(of.Words, s.Para(of.Words, image.Pt(c.X, y), c.Room, words, at.WordsPx, at.WordsStep)-at.WordsStep, at.WordsFoot)
	s.grounds(of.Grounds, at.Grounds)
	if of.Nothing == nil {
		s.chart(of.Chart, at.Chart, []labLook{{width: width, col: theme.Path}})
	} else {
		s.nothing(*of.Nothing, at.Nothing)
	}
	s.beside(application.Steadiness)
	return s.Finish(h)
}

// track draws a series as it ran, parted where points are missing, with one pair of stretches
// between their three points.
func (s *sheet) track(of application.Track, at layout.LabChart) {
	const (
		width, tick, mark        = 4, 3, 14
		aside, down, from, until = 12, 42, 18, 78 // of what is said of a gap
		arrows, over, up         = 62, 12, 20
		line, head, clear, least = 4, 18, 4, 60 // least is the shortest stretch with room for arrows
	)
	c := s.axes(chartHead{title: of.Title}, of.Across, of.Up, nil, at, nil)
	for _, run := range of.Lines {
		points := make([]labPoint, len(run))
		for i, p := range run {
			points[i] = c.to(p)
		}
		s.labLine(points, width, theme.Path)
	}
	top := float64(c.box.Min.Y)
	if of.Gap != nil {
		x := c.to([2]float64{of.Gap.At, 0})[0]
		s.Line(x, top+from, x, top+from+until, tick, theme.Black)
		s.Haloed(of.Gap.Label, image.Pt(int(x)+aside, c.box.Min.Y+down), atlas.AppNamePx, canvas.Sans, canvas.Start)
	}
	var points [3]labPoint
	for i, p := range of.Stretch {
		points[i] = c.to(p)
	}
	y := top + arrows
	for i := range points[1:] {
		a, b := labPoint{points[i][0] + clear, y}, labPoint{points[i+1][0] - clear, y}
		if b[0]-a[0] >= least {
			s.labArrow(a, b, line, head, theme.Black)
			s.labTip(b, a, head, theme.Black)
		}
	}
	for _, p := range points {
		s.Line(p[0], y-over, p[0], p[1], tick, theme.Black)
	}
	for _, p := range points {
		s.Disc(p[0], p[1], mark+line/2, theme.Black)
		s.Disc(p[0], p[1], mark-line/2, theme.Marked)
	}
	s.Haloed(of.Each, image.Pt(int(points[1][0]), c.box.Min.Y+arrows-up), atlas.AppNamePx, canvas.Sans, canvas.Middle)
}

// nothing says in the place of the chart why there is none.
func (s *sheet) nothing(of application.Nothing, r image.Rectangle) {
	const (
		figurePx, figure, under, first = 90, 92, 142, 194
		aside, step, more, lines       = 30, 42, 14, 5
	)
	s.Card(r)
	mid, room := r.Min.X+r.Dx()/2, r.Dx()-aside-aside
	s.Label(of.Figure, image.Pt(mid, r.Min.Y+figure), room, figurePx, canvas.SansBold, canvas.Middle)
	s.Label(of.Under, image.Pt(mid, r.Min.Y+under), room, atlas.KeyPx, canvas.Sans, canvas.Middle)
	y := r.Min.Y + first
	for _, words := range of.Words {
		y = s.Para(words, image.Pt(r.Min.X+aside, y), room, lines, atlas.AxisPx, step) + more
		s.labFoot(words, y-more-step, r.Max.Y)
	}
}

// steadinessSmall draws the shape of such a chart: the longer a clock is averaged, the steadier.
func (s *sheet) steadinessSmall(r image.Rectangle) {
	const in, foot, line, curve, mark, ring, chosen = 20, 8, 5, 6, 13, 4, 2
	x, y := float64(r.Min.X+in), float64(r.Max.Y-foot)
	s.Line(x, float64(r.Min.Y), x, y, line, theme.Black)
	s.Line(x, y, float64(r.Max.X), y, line, theme.Black)
	var points []labPoint
	for _, p := range [][2]float64{{.1, .14}, {.32, .32}, {.54, .52}, {.76, .68}, {.93, .76}} {
		points = append(points, labPoint{x + float64(r.Dx()-in)*p[0], float64(r.Min.Y) + float64(r.Dy())*p[1]})
	}
	s.labLine(points, curve, theme.Path)
	for i, p := range points {
		fill := theme.Path
		if i == chosen {
			fill = theme.Marked
		}
		s.Disc(p[0], p[1], mark+ring/2, theme.Black)
		s.Disc(p[0], p[1], mark-ring/2, fill)
	}
}
