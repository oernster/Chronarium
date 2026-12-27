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
	most   [2]float64
	curves [][]labPoint // every few pixels
	taken  []image.Rectangle
}

func (c charted) to(p [2]float64) labPoint {
	return labPoint{
		float64(c.box.Min.X) + p[0]/c.most[0]*float64(c.box.Dx()),
		float64(c.box.Max.Y) - p[1]/c.most[1]*float64(c.box.Dy()),
	}
}

// chart draws curves over their scales with the reader's own point and a name at each curve.
func (s *sheet) chart(of application.Chart, at layout.LabChart, looks []labLook) {
	const (
		px, down, aside, drop  = atlas.AxisPx, 44, 14, 12
		grid, dot, edge, every = 2, 17, 5, 6
		namePx, spotPx         = 36, atlas.KeyPx
	)
	s.Shrunk(of.Title, image.Pt(at.Title.X, at.Title.TitleY), at.Title.Room, canvas.SansBold, canvas.Start, atlas.KeyPx, atlas.AxisPx)
	c := charted{box: at.Box, most: [2]float64{of.Across.Most, of.Up.Most}}
	s.Card(c.box)
	for _, m := range of.Across.Marks {
		x := int(c.to([2]float64{m.At, 0})[0])
		s.Fill(image.Rect(x, c.box.Min.Y, x+grid, c.box.Max.Y), theme.Grid)
		s.Say(m.Label, image.Pt(x, c.box.Max.Y+down), px, canvas.Sans, theme.Black, canvas.Middle)
	}
	for _, m := range of.Up.Marks {
		y := int(c.to([2]float64{0, m.At})[1])
		s.Fill(image.Rect(c.box.Min.X, y, c.box.Max.X, y+grid), theme.Grid)
		s.Label(m.Label, image.Pt(c.box.Min.X-aside, y+drop), c.box.Min.X-aside, px, canvas.Sans, canvas.End)
	}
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
	spot := c.to(of.Point)
	s.Disc(spot[0], spot[1], dot+edge/2, theme.Black)
	s.Disc(spot[0], spot[1], dot-edge/2, theme.Marked)
	c.taken = append(c.taken, canvas.CircleBox(spot[0], spot[1], dot+edge))
	s.labName(&c, of.Says, spotPx, about(spot))
	for i, curve := range of.Curves {
		s.labName(&c, curve.Name, namePx, beside(c.curves[i], c.box))
	}
}

// thickened is a line with points no more than some pixels apart.
func thickened(line []labPoint, every float64) (out []labPoint) {
	for i := 1; i < len(line); i++ {
		a, b := line[i-1], line[i]
		n := int(math.Hypot(b[0]-a[0], b[1]-a[1])/every) + 1
		for k := range n {
			part := float64(k) / float64(n)
			out = append(out, labPoint{a[0] + (b[0]-a[0])*part, a[1] + (b[1]-a[1])*part})
		}
	}
	return append(out, line[len(line)-1])
}

// lettered is a place words may go.
type lettered struct {
	at     image.Point
	anchor canvas.Anchor
}

// about are the places for words at a point, the best first.
func about(p labPoint) (out []lettered) {
	x, y := int(p[0]), int(p[1])
	for _, c := range []struct {
		dx, dy int
		a      canvas.Anchor
	}{
		{0, 64, canvas.Middle}, {28, 48, canvas.Start}, {-28, -20, canvas.End}, {0, -32, canvas.Middle}, {30, 12, canvas.Start}, {-30, 12, canvas.End},
		{28, -20, canvas.Start}, {-28, 48, canvas.End}, {30, 90, canvas.Start}, {-30, -70, canvas.End}, {30, -70, canvas.Start}, {-30, 90, canvas.End},
	} {
		out = append(out, lettered{image.Pt(x+c.dx, y+c.dy), c.a})
	}
	return out
}

// beside are the places for the name of a line, from its far end back: under it anywhere before
// over it.
func beside(line []labPoint, box image.Rectangle) (out []lettered) {
	const first, by, last = 86, 6, 14 // hundredths of the way across
	const all = 100
	for _, l := range []lettered{{image.Pt(0, 46), canvas.Middle}, {image.Pt(0, 62), canvas.Middle}, {image.Pt(-20, -14), canvas.End}, {image.Pt(0, -30), canvas.Middle}} {
		for part := first; part >= last; part -= by {
			x := float64(box.Min.X + box.Dx()*part/all)
			for _, p := range line {
				if p[0] >= x {
					out = append(out, lettered{image.Pt(int(x), int(p[1])).Add(l.at), l.anchor})
					break
				}
			}
		}
	}
	return out
}

// labName writes words in the first place where they are inside the chart, clear of the other
// words and over no line; where every place is over one, in the place that is over the least.
func (s *sheet) labName(c *charted, words string, px int, places []lettered) {
	const up, under, inside, air, enough = .78, .22, 6, 4, 0
	w, best, least := s.WidthOf(words, px, canvas.SansBold), -1, math.MaxInt
	box := func(l lettered) image.Rectangle {
		x := l.at.X
		switch l.anchor {
		case canvas.Middle:
			x -= w / 2
		case canvas.End:
			x -= w
		}
		return image.Rect(x-air, l.at.Y-int(up*float64(px))-air, x+w+air, l.at.Y+int(under*float64(px))+air)
	}
	for i, l := range places {
		r := box(l)
		if !r.In(c.box.Inset(inside)) || c.meets(r) {
			continue
		}
		if over := c.under(r); over < least {
			best, least = i, over
			if over == enough {
				break
			}
		}
	}
	if best < 0 {
		s.Cut = append(s.Cut, words)
		return
	}
	s.Haloed(words, places[best].at, px, canvas.SansBold, places[best].anchor)
	c.taken = append(c.taken, box(places[best]))
}

func (c charted) meets(r image.Rectangle) bool {
	for _, t := range c.taken {
		if r.Overlaps(t) {
			return true
		}
	}
	return false
}

// under is how much of the curves is in a place, with half the width of a line round it.
func (c charted) under(r image.Rectangle) (n int) {
	const half = 5
	r = r.Inset(-half)
	for _, line := range c.curves {
		for _, p := range line {
			if image.Pt(int(p[0]), int(p[1])).In(r) {
				n++
			}
		}
	}
	return n
}
