package paint

import (
	"image"
	"image/color"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"chronarium/internal/application"
	"chronarium/internal/ui/layout"
	"chronarium/internal/ui/theme"
)

// Gears draws the page of that experiment (FR-077, FR-078).
func (p *Painter) Gears(h worded.Head, of application.GearsPage) atlas.Drawn {
	s, at := p.head(h), p.g.Laboratory.Gears
	s.Card(at.Drawing)
	s.train(of.Train, at)
	for i, t := range of.Teeth {
		s.setting(at.Teeth[i], t)
	}
	s.setting(at.Wheels, of.Wheels)
	if len(of.Arbors) > 0 {
		anchor := canvas.Start
		if at.Middle {
			anchor = canvas.Middle
		}
		s.Label("Wheels 2 and 3:", image.Pt(at.Which.X, at.Which.TitleY), at.Which.Room, atlas.KeyPx, canvas.Sans, anchor)
	}
	for i, a := range of.Arbors {
		s.Choice(at.Arbors[i], a, of.Shared == (i == 0), ShareArbor, i)
	}
	s.labRows(of.Rows, at.Rows)
	s.Barred(at.Bar, "Speed and turning force, wheel by wheel")
	s.wheelByWheel(of, at.Table)
	s.grounds(of.Grounds, at.Grounds)
	s.others(application.Gears.Others())
	return s.Finish(h)
}

// wheelByWheel draws a line for each wheel with bars for its turns and its force.
func (s *sheet) wheelByWheel(of application.GearsPage, at layout.LabTable) {
	const (
		px, headDown, first      = atlas.AxisPx, 42, 56
		inside, numberX, teethX  = 12, 40, 84
		round, drop, air, edge   = 24, 13, 11, 3
		toldPx, toNumber, narrow = 36, 14, 6
	)
	for _, c := range []struct {
		x, to int
		words string
	}{{at.Left + inside, at.Turns, "Wheel"}, {at.Turns, at.Force, "Turns for one of wheel 1"}, {at.Force, at.Right, "Force, wheel 1 being 1"}} {
		s.Label(c.words, image.Pt(c.x, at.Top+headDown), c.to-c.x, px, canvas.Sans, canvas.Start)
	}
	y := at.Top + first
	for i, w := range of.Each {
		s.Ruled(at.Left, at.Right, y)
		mid := y + at.Step/2
		s.labNumber(labPoint{float64(at.Left + numberX), float64(mid)}, i+1, round, theme.Named(of.Train.Wheels[i].Colour), px)
		s.Label(w.Teeth, image.Pt(at.Left+teethX, mid+drop), at.Turns-at.Left-teethX, toldPx, canvas.Sans, canvas.Start)
		for _, b := range []struct {
			x, to int
			part  float64
			told  string
			hue   color.Color
		}{{at.Turns, at.Force, w.TurnsPart, w.Turns, theme.Path}, {at.Force, at.Right, w.ForcePart, w.Force, theme.Marked}} {
			end := b.x + max(narrow, int(float64(at.Long)*b.part))
			s.Panel(image.Rect(b.x, y+air, end, y+at.Step-air), 0, edge, b.hue, theme.Black)
			s.Label(b.told, image.Pt(end+toNumber, mid+drop), b.to-end-toNumber, toldPx, canvas.SansBold, canvas.Start)
		}
		y += at.Step
	}
	s.Ruled(at.Left, at.Right, y)
}

// train draws the wheels, each with its number, each arbor with the way it turns.
func (s *sheet) train(of application.TrainDrawing, at layout.GearsPlaces) {
	const (
		aside, up, px      = 22, 24, atlas.AxisPx
		width, head, line  = 11, 36, 4
		most, less, enough = 12, 24, 5 // the wheels are drawn smaller until every sign has a place
		thin               = 3         // the line round small teeth is this part of their size
	)
	r, note := at.Art, image.Rectangle{}
	if of.Note != "" {
		x, y := at.Drawing.Min.X+aside, at.Drawing.Max.Y-up
		note = image.Rect(x, y-px, x+s.WidthOf(of.Note, px, canvas.Sans), y+enough)
	}
	signs, ok := signsOf(of, r, at.Drawing, note)
	for i := 0; i < most && !ok; i++ {
		r.Min.X, r.Max.X = r.Min.X+less, r.Max.X-less
		r.Min.Y, r.Max.Y = r.Min.Y+less/2, r.Max.Y-less
		signs, ok = signsOf(of, r, at.Drawing, note)
	}
	if !ok {
		s.Cut = append(s.Cut, "the signs of the wheels")
	}
	fits, _ := atlas.PlaceBox(of.Works.Box, r, false)
	s.Works(of.Works, r, min(tileLine, fits.Scale/thin), false)
	for _, n := range signs.numbers {
		if n.of != n.at { // a line from a number to its wheel
			s.Line(n.at[0], n.at[1], n.of[0], n.of[1], line, theme.Black)
			s.Disc(n.of[0], n.of[1], line+line, theme.Black)
		}
	}
	for _, a := range signs.arrows {
		s.labTurn(a, width, head)
	}
	for i, n := range signs.numbers {
		s.labNumber(n.at, i+1, labRound, theme.White, n.px())
	}
	s.Say(of.Note, image.Pt(at.Drawing.Min.X+aside, at.Drawing.Max.Y-up), px, canvas.Sans, theme.Black, canvas.Start)
}

// labTurn draws an arrow round a circle with a black edge, so that it shows on any wheel.
func (s *sheet) labTurn(a turnSign, width, head float64) {
	const edge, wide, degrees = 3, 1.1, 57.3
	way := 1.0
	if a.to < a.from {
		way = -1
	}
	back := a.to - way*head/a.r*degrees
	line := labArc(a.about, a.r, a.from, back)
	half := head * wide / 2
	tip := []labPoint{labAt(a.about, a.r, a.to), labAt(a.about, a.r-half, back), labAt(a.about, a.r+half, back)}
	s.labLine(line, width+edge+edge, theme.Black)
	s.labShape(tip, theme.Marked, edge+edge)
	s.labLine(line, width, theme.Marked)
	s.Polygon(tip, theme.Marked)
}
