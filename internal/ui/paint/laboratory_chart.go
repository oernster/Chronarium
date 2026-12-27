package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"chronarium/internal/application"
	"chronarium/internal/ui/layout"
	"chronarium/internal/ui/theme"
)

// labLook is how a curve is drawn: whole where it has no dashes.
type labLook struct {
	width  float64
	dashes atlas.Dashes
	col    color.Color
}

// charted is a chart being drawn: its box and what is taken there.
type charted struct {
	box    image.Rectangle
	least  [2]float64
	most   [2]float64
	curves [][]labPoint // every few pixels
	taken  []image.Rectangle
}

func (c charted) to(p [2]float64) labPoint {
	return labPoint{
		float64(c.box.Min.X) + (p[0]-c.least[0])/(c.most[0]-c.least[0])*float64(c.box.Dx()),
		float64(c.box.Max.Y) - (p[1]-c.least[1])/(c.most[1]-c.least[1])*float64(c.box.Dy()),
	}
}

// chart draws curves over their scales with the reader's own point and a name at each curve.
func (s *sheet) chart(of application.Chart, at layout.LabChart, looks []labLook) {
	const (
		px, down, aside, drop  = atlas.AxisPx, 44, 14, 12
		grid, dot, edge, every = 2, 17, 5, 6
		namePx, spotPx         = 36, atlas.KeyPx
		part, all              = 7, 10 // of the chart's width, for what is said of the point
	)
	s.Shrunk(of.Title, image.Pt(at.Title.X, at.Title.TitleY), at.Title.Room, canvas.SansBold, canvas.Start, atlas.KeyPx, atlas.AxisPx)
	c := charted{box: at.Box, least: [2]float64{of.Across.Least, of.Up.Least}, most: [2]float64{of.Across.Most, of.Up.Most}}
	s.Card(c.box)
	brief := s.crowded(of.Across, c.box.Dx(), px)
	for _, m := range of.Across.Marks {
		x, label := int(c.to([2]float64{m.At, 0})[0]), m.Label
		if m.Brief == "" {
			s.Fill(image.Rect(x, c.box.Min.Y, x+grid, c.box.Max.Y), theme.Grid)
		} else if brief {
			label = m.Brief
		}
		s.Say(label, image.Pt(x, c.box.Max.Y+down), px, canvas.Sans, theme.Black, canvas.Middle)
	}
	spot := c.to(of.Point)
	for _, m := range of.Up.Marks {
		y := int(c.to([2]float64{0, m.At})[1])
		s.Fill(image.Rect(c.box.Min.X, y, c.box.Max.X, y+grid), theme.Grid)
		by := aside
		if spot[0] < float64(c.box.Min.X+dot) && math.Abs(spot[1]-float64(y)) < 2*dot {
			by += dot // clear of the reader's point
		}
		s.Label(m.Label, image.Pt(c.box.Min.X-by, y+drop), c.box.Min.X-aside, px, canvas.Sans, canvas.End)
	}
	s.zeros(c)
	s.Panel(c.box, 0, labEdge, nil, theme.Black)
	for i, curve := range of.Curves {
		line := make([]labPoint, len(curve.Points))
		for k, p := range curve.Points {
			line[k] = c.to(p)
		}
		if look := looks[i]; look.dashes.On == 0 {
			s.labLine(line, look.width, look.col)
		} else {
			s.Dashed(line, look.width, look.dashes, look.col)
		}
		c.curves = append(c.curves, thickened(line, every))
	}
	s.Disc(spot[0], spot[1], dot+edge/2, theme.Black)
	s.Disc(spot[0], spot[1], dot-edge/2, theme.Marked)
	c.taken = append(c.taken, canvas.CircleBox(spot[0], spot[1], dot+edge))
	for i, curve := range of.Curves {
		if curve.At != nil {
			s.curveName(&c, i, curve, atlas.LeastPx)
		}
	}
	says := s.Fitting(of.Says, c.box.Dx()*part/all, canvas.SansBold, spotPx, atlas.LeastPx)
	s.labName(&c, of.Says, says, about(spot), around(spot))
	left, right := image.Pt(c.box.Min.X+sideIn, c.box.Min.Y+topIn), image.Pt(c.box.Max.X-sideIn, c.box.Max.Y-footIn)
	s.labSide(&c, of.Above, []lettered{{left, canvas.Start}, {image.Pt(right.X, left.Y), canvas.End}, {left.Add(image.Pt(0, topIn)), canvas.Start}})
	s.labSide(&c, of.Below, []lettered{{right, canvas.End}, {image.Pt(left.X, right.Y), canvas.Start}, {right.Sub(image.Pt(0, topIn)), canvas.End}})
	for i, curve := range of.Curves {
		if curve.At == nil && curve.Name.Whole != "" {
			s.curveName(&c, i, curve, namePx)
		}
	}
}

// Where the words for the two sides of 0 are, from the edges of a chart.
const sideIn, topIn, footIn = 16, 42, 20

// curveName writes the name of a line in the place it has; where that is taken, further along the
// line towards 0, in the same place on the other side of 0, else beside the line.
func (s *sheet) curveName(c *charted, i int, of application.Curve, px int) {
	const along, slides = 4, 4 // units of the scale; one is where it is
	words := s.either(of.Name, c.box, px)
	if of.At != nil {
		here, there := canvas.Start, canvas.End
		if of.At.End {
			here, there = there, here
		}
		far, slope := of.At.Point, of.Points[0][1]/of.Points[0][0]
		var places []lettered
		for k := range slides {
			by := math.Copysign(float64(along*k), -far[0])
			p := c.to([2]float64{far[0] + by, far[1] + slope*by})
			places = append(places, lettered{image.Pt(int(p[0]), int(p[1])), here})
		}
		q := c.to([2]float64{-far[0], -far[1]})
		places = append(places, lettered{image.Pt(int(q[0]), int(q[1]+capHeight*float64(px))), there})
		for _, l := range places {
			if s.free(c, words, px, l) {
				s.lettered(c, words, px, l)
				return
			}
		}
	}
	s.labName(c, words, px, beside(c.curves[i], c.box))
}

// labSide writes what one side of 0 is.
func (s *sheet) labSide(c *charted, of application.Either, places []lettered) {
	if of.Whole != "" {
		s.labName(c, s.either(of, c.box, atlas.LeastPx), atlas.LeastPx, places)
	}
}

// either is the whole of some words where they take less than so much of a chart's width.
func (s *sheet) either(of application.Either, box image.Rectangle, px int) string {
	const share, all = 55, 100
	if s.WidthOf(of.Whole, px, canvas.SansBold) > box.Dx()*share/all {
		return of.Brief
	}
	return of.Whole
}

// crowded says that the labels of a scale that has brief ones are too near to each other.
func (s *sheet) crowded(of application.Scale, room, px int) bool {
	const apart = 6
	all := 0
	for _, m := range of.Marks {
		if m.Brief != "" {
			all += s.WidthOf(m.Label, px, canvas.Sans) + apart
		}
	}
	return all > room
}

// zeros draws the lines at 0 of the scales that go under it.
func (s *sheet) zeros(c charted) {
	const line = 3
	zero := c.to([2]float64{})
	if c.least[0] < 0 {
		s.Line(zero[0], float64(c.box.Min.Y), zero[0], float64(c.box.Max.Y), line, theme.Black)
	}
	if c.least[1] < 0 {
		s.Line(float64(c.box.Min.X), zero[1], float64(c.box.Max.X), zero[1], line, theme.Black)
	}
}
