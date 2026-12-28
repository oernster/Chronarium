package paint

import (
	"image"
	"image/color"
	"math"
	"strings"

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

// band is the place of a part that has nothing to show.
func (c charted) band(of application.Band) image.Rectangle {
	from, to := c.to([2]float64{of.From, 0}), c.to([2]float64{of.To, 0})
	return image.Rect(int(from[0]), c.box.Min.Y, int(to[0]), c.box.Max.Y)
}

// chartHead is the title of a chart with a shorter one for where there is less room; empty for none.
type chartHead struct{ title, brief string }

// axes draws the title, the box and the scales of a chart with the parts that have nothing to show.
// Clear is a point that the labels keep away from; nil for none.
func (s *sheet) axes(head chartHead, across, up application.Scale, bands []application.Band, at layout.LabChart, clear *[2]float64) charted {
	const (
		px, down, aside, drop = atlas.AxisPx, 44, 14, 12
		grid, dot             = 2, labDot
		bandPx, bandStep      = atlas.LeastPx, 38
		starts                = 4 // the line where an open part begins
	)
	title := head.title
	if head.brief != "" && s.WidthOf(title, atlas.AxisPx, canvas.SansBold) > at.Title.Room {
		title = head.brief
	}
	s.Shrunk(title, image.Pt(at.Title.X, at.Title.TitleY), at.Title.Room, canvas.SansBold, canvas.Start, atlas.KeyPx, atlas.AxisPx)
	c := charted{box: at.Box, least: [2]float64{across.Least, up.Least}, most: [2]float64{across.Most, up.Most}}
	s.Card(c.box)
	for _, b := range bands {
		r := c.band(b)
		if b.Open {
			s.Fill(image.Rect(r.Min.X, r.Min.Y, r.Min.X+starts, r.Max.Y), theme.Black)
		} else {
			s.Fill(r, theme.Quiet)
		}
		for i, word := range strings.Fields(b.Says) {
			l := lettered{image.Pt((r.Min.X+r.Max.X)/2, r.Min.Y+r.Dy()/2+bandStep*i), canvas.Middle}
			s.Label(word, l.at, r.Dx(), bandPx, canvas.SansBold, l.anchor)
			c.taken = append(c.taken, s.lettersBox(word, bandPx, l))
		}
	}
	brief := s.crowded(across, c.box.Dx(), px)
	for _, m := range across.Marks {
		x, label := int(c.to([2]float64{m.At, 0})[0]), m.Label
		if m.Brief == "" {
			s.Fill(image.Rect(x, c.box.Min.Y, x+grid, c.box.Max.Y), theme.Grid)
		} else if brief {
			label = m.Brief
		}
		s.Say(label, image.Pt(x, c.box.Max.Y+down), px, canvas.Sans, theme.Black, canvas.Middle)
	}
	for _, m := range up.Marks {
		y := int(c.to([2]float64{0, m.At})[1])
		s.Fill(image.Rect(c.box.Min.X, y, c.box.Max.X, y+grid), theme.Grid)
		by := aside
		if clear != nil {
			if spot := c.to(*clear); spot[0] < float64(c.box.Min.X+dot) && math.Abs(spot[1]-float64(y)) < 2*dot {
				by += dot
			}
		}
		s.Label(m.Label, image.Pt(c.box.Min.X-by, y+drop), c.box.Min.X-aside, px, canvas.Sans, canvas.End)
	}
	s.zeros(c)
	s.Panel(c.box, 0, labEdge, nil, theme.Black)
	return c
}

// labDot is how large the reader's own point is.
const labDot = 17

// chart draws curves over their scales with the reader's own point and a name at each curve.
func (s *sheet) chart(of application.Chart, at layout.LabChart, looks []labLook) {
	const (
		dot, edge, every = labDot, 5, 6
		namePx, spotPx   = 36, atlas.KeyPx
		part, all        = 7, 10 // of the chart's width, for what is said of the point
		small, ring      = 11, 3 // a point of a curve that is not the reader's
		stands, by, foot = 7, 16, 24
	)
	c := s.axes(chartHead{of.Title, of.Brief}, of.Across, of.Up, of.Bands, at, &of.Point)
	spot := c.to(of.Point)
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
		if curve.Dots {
			for _, p := range line {
				s.Disc(p[0], p[1], small+ring/2, theme.Black)
				s.Disc(p[0], p[1], small-ring/2, looks[i].col)
			}
		}
		c.curves = append(c.curves, thickened(line, every))
	}
	if of.Upright {
		s.Line(spot[0], float64(c.box.Min.Y), spot[0], float64(c.box.Max.Y), stands, theme.Marked)
		at := image.Pt(int(spot[0]), c.box.Max.Y-foot)
		s.labName(&c, of.Says, atlas.AxisPx, []lettered{{at.Sub(image.Pt(by, 0)), canvas.End}, {at.Add(image.Pt(by, 0)), canvas.Start}})
		return
	}
	s.Disc(spot[0], spot[1], dot+edge/2, theme.Black)
	s.Disc(spot[0], spot[1], dot-edge/2, theme.Marked)
	for _, b := range of.Bands {
		if !b.Open {
			c.taken = append(c.taken, c.band(b))
		}
	}
	c.taken = append(c.taken, canvas.CircleBox(spot[0], spot[1], dot+edge))
	for i, curve := range of.Curves {
		if curve.At != nil {
			s.curveName(&c, i, curve, atlas.LeastPx)
		}
	}
	says := s.Fitting(of.Says, c.box.Dx()*part/all, canvas.SansBold, spotPx, atlas.LeastPx)
	s.labName(&c, of.Says, says, about(spot), around(spot))
	left, right := image.Pt(c.box.Min.X+sideIn, c.box.Min.Y+topIn), image.Pt(c.box.Max.X-sideIn, c.box.Max.Y-footIn)
	s.labSide(&c, of.Above, []lettered{{left, canvas.Start}, {image.Pt(right.X, left.Y), canvas.End}, {left.Add(image.Pt(0, topIn)), canvas.Start}},
		[]lettered{{image.Pt(right.X, left.Y+topIn), canvas.End}, {left.Add(image.Pt(0, 2*topIn)), canvas.Start}, {image.Pt(left.X, right.Y), canvas.Start}, {right, canvas.End}})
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
func (s *sheet) labSide(c *charted, of application.Either, places ...[]lettered) {
	if of.Whole != "" {
		s.labName(c, s.either(of, c.box, atlas.LeastPx), atlas.LeastPx, places...)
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

// zeros draws the lines at 0 of the scales that go from under it to over it.
func (s *sheet) zeros(c charted) {
	const line = 3
	zero := c.to([2]float64{})
	if c.least[0] < 0 && c.most[0] > 0 {
		s.Line(zero[0], float64(c.box.Min.Y), zero[0], float64(c.box.Max.Y), line, theme.Black)
	}
	if c.least[1] < 0 && c.most[1] > 0 {
		s.Line(float64(c.box.Min.X), zero[1], float64(c.box.Max.X), zero[1], line, theme.Black)
	}
}
