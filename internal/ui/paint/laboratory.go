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
		widePx, tallPx, least = 54, 56, atlas.LabelPx
		asksPx, step, lines   = atlas.LabelPx, 54, 3
	)
	s := p.head(h)
	for i, c := range of.Cards {
		at := p.g.Laboratory.Cards[i]
		s.Card(at.Box)
		s.experimentSmall(c.View, at.Art, of)
		if p.g.Wide() {
			s.Shrunk(c.Name, image.Pt(at.Name.X, at.Name.TitleY), at.Name.Room, canvas.SansBold, canvas.Middle, widePx, least)
			s.Shrunk(c.Asks, image.Pt(at.Asks.X, at.Asks.TitleY), at.Asks.Room, canvas.Sans, canvas.Middle, atlas.KeyPx, atlas.AxisPx)
		} else {
			s.Shrunk(c.Name, image.Pt(at.Name.X, at.Name.TitleY), at.Name.Room, canvas.SansBold, canvas.Start, tallPx, least)
			s.Para(c.Asks, image.Pt(at.Asks.X, at.Asks.TitleY), at.Asks.Room, lines, asksPx, step)
		}
		s.Spot(at.Box, SeeExperiment, int(c.View))
	}
	return s.Finish(h)
}

// experimentSmall draws what an experiment is of on its card.
func (s *sheet) experimentSmall(v application.LaboratoryView, r image.Rectangle, of application.LaboratoryPage) {
	const (
		hangs, less                   = 34, 126
		ball, in, sea, top, tall, all = 24, 6, 50, 56, 34, 100 // in hundredths of the drawing
		row, clock, real              = 58, 16, 86
		from, to, mid                 = 74, 27, 74
		thick, head                   = 8, 28
		wideShip, tallShip            = 1.3, 1.05
		aside, over, under, line      = 10, 8, 28, 5
	)
	x, y := float64(r.Min.X), float64(r.Min.Y)
	part := func(of, hundredths int) float64 { return float64(of*hundredths) / all }
	switch v {
	case application.Pendulum:
		s.pendulum(swinging{hang: labPoint{x + float64(r.Dx())/2, y + hangs}, long: float64(r.Dy() - less), swing: float64(of.Swing)})
	case application.Longitude:
		s.globe(labPoint{x + part(r.Dx(), ball), y + float64(r.Dy())/2}, float64(r.Dy()/2-in), float64(of.Latitude))
		wet := image.Rect(r.Min.X+r.Dx()*sea/all, r.Min.Y+r.Dy()*top/all, r.Max.X, r.Min.Y+r.Dy()*(top+tall)/all)
		s.water(wet)
		size := tallShip
		if s.g.Wide() {
			size = wideShip
		}
		left, level := float64(wet.Min.X), y+part(r.Dy(), mid)
		s.labArrow(labPoint{left + part(wet.Dx(), from), level}, labPoint{left + part(wet.Dx(), to), level}, thick, head, theme.Black)
		s.ship(labPoint{left + part(wet.Dx(), clock), y + part(r.Dy(), row)}, size, theme.White)
		s.ship(labPoint{left + part(wet.Dx(), real), y + part(r.Dy(), row)}, size, theme.Marked)
	case application.Quartz:
		each := r.Dy() / len(theme.Signals)
		for i, hue := range theme.Signals {
			lane := image.Rect(r.Min.X+aside, r.Min.Y+each*i+over, r.Max.X-aside, r.Min.Y+each*(i+1)+over-under)
			s.signal(lane, 1<<(len(theme.Signals)-i), hue, line)
		}
	case application.Gears:
		s.Works(of.Train.Works, r, tileLine, false)
	}
}
