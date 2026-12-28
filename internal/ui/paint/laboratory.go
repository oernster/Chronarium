package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"chronarium/internal/application"
	"chronarium/internal/ui/theme"
)

// Laboratory draws the page the subject opens on: a card for each experiment (FR-070).
func (p *Painter) Laboratory(h worded.Head, of application.LaboratoryPage) atlas.Drawn {
	const (
		namePx, step, most     = 48, 44, 3
		countPx, under         = 46, 64
		toldPx, toldStep, told = atlas.KeyPx, 50, 7
	)
	s := p.head(h)
	for i, c := range of.Cards {
		at := p.g.Laboratory.Cards[i]
		s.Card(at.Box)
		s.experimentSmall(c.View, at.Art, of)
		s.Shrunk(c.Name, image.Pt(at.Name.X, at.Name.TitleY), at.Name.Room, canvas.SansBold, canvas.Middle, namePx, atlas.LabelPx)
		lines := s.Broken(c.Asks, at.Asks.Room, atlas.AsidePx, canvas.Sans)
		if at.Asks.TitleY+step*(len(lines)-1) > at.Box.Max.Y {
			s.Cut = append(s.Cut, c.Asks)
		}
		for k, l := range lines {
			s.Label(l, image.Pt(at.Asks.X, at.Asks.TitleY+step*k), at.Asks.Room, atlas.AsidePx, canvas.Sans, canvas.Middle)
		}
		s.Spot(at.Box, SeeExperiment, int(c.View))
	}
	at := p.g.Laboratory.Told
	s.Shrunk(of.Count, image.Pt(at.X, at.TitleY), at.Room, canvas.SansBold, canvas.Start, countPx, atlas.SmallPx)
	s.Para(of.Told, image.Pt(at.X, at.TitleY+under), at.Room, told, toldPx, toldStep)
	return s.Finish(h)
}

// smallTall is the least height of a card's drawing with room for the larger parts.
const smallTall = 250

// fits is one of two sizes: for a card with room and for a low one.
func fits[T any](r image.Rectangle, tall, low T) T {
	if r.Dy() < smallTall {
		return low
	}
	return tall
}

// experimentSmall draws what an experiment is of on its card.
func (s *sheet) experimentSmall(v application.LaboratoryView, r image.Rectangle, of application.LaboratoryPage) {
	switch v {
	case application.Pendulum:
		hangs, bob := fits(r, 30, 12), fits(r, 32.0, 22)
		less := fits(r, 90, 72)
		s.pendulum(swinging{hang: labPoint{float64(r.Min.X) + float64(r.Dx())/2, float64(r.Min.Y + hangs)}, long: float64(r.Dy() - less), swing: float64(of.Swing), bob: bob})
	case application.Longitude:
		s.longitudeSmall(r, of.Latitude)
	case application.Quartz:
		const over, aside, line = 6, 4, 5
		under := fits(r, 22, 12)
		each := r.Dy() / len(theme.Signals)
		for i, hue := range theme.Signals {
			lane := image.Rect(r.Min.X+aside, r.Min.Y+each*i+over, r.Max.X-aside, r.Min.Y+each*(i+1)+over-under)
			s.signal(lane, 1<<(len(theme.Signals)-i), hue, line)
		}
	case application.Gears:
		s.Works(of.Train.Works, r, tileLine, false)
	case application.Temperature:
		s.warmedSmall(r)
	case application.Relativity:
		s.heightSmall(r)
	case application.Sky:
		const apart, in, after = 4, 8, 14.9 // hours of the second dial
		round := min(float64(r.Dx())/apart-in, float64(r.Dy())/2-in)
		y := float64(r.Min.Y+r.Max.Y) / 2
		s.dial(labPoint{float64(r.Min.X) + float64(r.Dx())/apart, y}, round, hand{hours: 12, col: theme.DialHands[0]})
		s.dial(labPoint{float64(r.Max.X) - float64(r.Dx())/apart, y}, round, hand{hours: after, col: theme.DialHands[2]})
	case application.Steadiness:
		s.steadinessSmall(r)
	case application.TimeScales:
		s.scalesSmall(r, of.Clocks)
	}
}

// longitudeSmall draws the globe beside a ship with the place its clock gives.
func (s *sheet) longitudeSmall(r image.Rectangle, latitude int) {
	const (
		in, share, beside, less = 4, .24, 24, 30
		top, tall, level, row   = .52, .3, .7, .54 // of the drawing's height
		clock, real, thick      = .2, .8, 7
		head, size              = 24, .8
	)
	x, y, tallOf := float64(r.Min.X), float64(r.Min.Y), float64(r.Dy())
	round := min(tallOf/2-in, float64(r.Dx())*share)
	s.globe(labPoint{x + round + in, y + tallOf/2}, round, float64(latitude))
	left, w := x+2*round+beside, float64(r.Dx())-2*round-less
	s.water(image.Rect(int(left), int(y+tallOf*top), int(left+w), int(y+tallOf*(top+tall))))
	s.labArrow(labPoint{left + w*real, y + tallOf*level}, labPoint{left + w*clock, y + tallOf*level}, thick, head, theme.Black)
	s.ship(labPoint{left + w*clock, y + tallOf*row}, size, theme.White)
	s.ship(labPoint{left + w*real, y + tallOf*row}, size, theme.Marked)
}

// warmedSmall draws two pendulums, the warmer one longer.
func (s *sheet) warmedSmall(r image.Rectangle) {
	const (
		cold, warm, hangs = .3, .7, 30
		long, grown       = .72, .28 // of the height left to the rod
		level, on, off    = 3, 12, 10
		under             = 22
	)
	bob := fits(r, hungBob, 27)
	by := bob + 2
	room := float64(r.Dy() - hangs - 2*bob - under)
	one, more := int(long*room), int(grown*room)
	a, b := image.Pt(r.Min.X+int(cold*float64(r.Dx())), r.Min.Y+hangs), image.Pt(r.Min.X+int(warm*float64(r.Dx())), r.Min.Y+hangs)
	s.hung(hanging{at: a, bob: bob}, one, 0, "", false)
	s.hung(hanging{at: b, bob: bob}, one, more, "", true)
	y := float64(a.Y + one)
	s.Dashed([]labPoint{{float64(a.X + by), y}, {float64(b.X - by), y}}, level, atlas.Dashes{On: on, Off: off}, theme.Black)
}

// heightSmall draws a clock at the foot of a mountain and one at its top.
func (s *sheet) heightSmall(r image.Rectangle) {
	const (
		from, top, over = .3, .66, 2
		shore, aside    = 5, 16
	)
	round, up, half := fits(r, 44.0, 34), fits(r, 20, 10), fits(r, 30.0, 40)
	gap, high := round+over, fits(r, 96, 76)
	x, w := float64(r.Min.X), float64(r.Dx())
	sea, peak := float64(r.Max.Y-up), float64(r.Min.Y+high)
	s.hill(x+w*from, x+w, sea, x+w*top, peak, half)
	s.Line(x, sea, x+w, sea, shore, theme.Black)
	s.clockFace(labPoint{x + round + aside, sea - gap}, round, theme.White)
	s.clockFace(labPoint{x + w*top, peak - gap}, round, theme.Chosen)
}
