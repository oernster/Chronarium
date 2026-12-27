package paint

import (
	"image"
	"math"
	"strconv"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"chronarium/internal/application"
	"chronarium/internal/ui/layout"
	"chronarium/internal/ui/theme"
)

// timed is a line of time that changes its pace.
type timed struct {
	x, room float64
	spans   []application.Span
}

func along(at layout.Dated, spans []application.Span) timed {
	return timed{float64(at.Box.Min.X), float64(at.Box.Dx()), spans}
}

// at is how far across a year stands.
func (t timed) at(year int) float64 {
	const all = 100
	x := t.x
	for _, s := range t.spans {
		wide := t.room * float64(s.Share) / all
		if year <= s.To {
			return x + wide*float64(year-s.From)/float64(s.To-s.From)
		}
		x += wide
	}
	return x
}

// yearly is a year as the ends of the line write it.
func yearly(year int) string {
	const short = 1000 // a year up to this one may be of either era
	switch {
	case year < 0:
		return strconv.Itoa(-year) + " BC"
	case year <= short:
		return "AD " + strconv.Itoa(year)
	}
	return strconv.Itoa(year)
}

// paced draws what lies behind a line of time: its pace over each part, the years at the ends of
// each and a fine line at every step.
func (s *sheet) paced(t timed, at layout.Dated) {
	const up, over, px, fine, bold = 14, 6, atlas.LeastPx, 2, 5
	top, foot := float64(at.Box.Min.Y), float64(at.Box.Max.Y)
	yearY := at.Box.Min.Y - up
	last := len(t.spans) - 1
	for i, p := range t.spans {
		left, right := t.at(p.From), t.x+t.room
		if i < last {
			right = t.at(p.To)
		}
		s.Label(strconv.Itoa(p.Step)+" years", image.Pt(int(left+right)/2, at.StepY), int(right-left), px, canvas.Sans, canvas.Middle)
		for v := p.From + p.Step; v < p.To; v += p.Step {
			s.Line(t.at(v), top, t.at(v), foot, fine, theme.Rule)
		}
		stands := canvas.Middle
		if i == 0 {
			stands = canvas.Start
		} else {
			s.Line(left, top-over, left, foot, bold, theme.Black)
		}
		s.Say(yearly(p.From), image.Pt(int(left), yearY), px, canvas.SansBold, theme.Black, stands)
	}
	s.Say(yearly(t.spans[last].To), image.Pt(at.Box.Max.X, yearY), px, canvas.SansBold, theme.Black, canvas.End)
}

// marked draws a line of time with a mark for each moment on it, up and down from y.
func (s *sheet) marked(t timed, years []int, y, reach, wide float64) {
	const line, air = 4, 8
	s.Line(t.x, y, t.x+t.room+air, y, line, theme.Black)
	for _, v := range years {
		left := int(math.Round(t.at(v) - wide/2))
		s.Fill(image.Rect(left, int(y-reach), left+int(wide), int(y+reach)), theme.Dated)
	}
}

// disced marks one moment with a disc, so that it is told from the marks by its shape.
func (s *sheet) disced(x, y, round float64) {
	const edge = 4
	s.Disc(x, y, round, theme.Listed)
	s.Ring(x, y, round+edge/2, edge, theme.Black)
}
