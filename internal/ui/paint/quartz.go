package paint

import (
	"image"
	"image/color"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"chronarium/internal/application"
	"chronarium/internal/ui/theme"
)

// Quartz draws the page of that experiment (FR-076).
func (p *Painter) Quartz(h worded.Head, of application.QuartzPage) atlas.Drawn {
	const (
		namePx, nameDown, hertzPx, hertzDown, aside = atlas.AppNamePx, 40, atlas.SmallPx, 86, 10
		both                                        = 2
	)
	s, at := p.head(h), p.g.Laboratory.Quartz
	for i, c := range of.Cells {
		r, fill, ink := at.Cells[i], theme.White, theme.Black
		if c.On {
			fill, ink = ink, fill
		}
		s.Panel(r, 0, labEdge, fill, theme.Black)
		mid := r.Min.X + r.Dx()/2
		s.Say(c.Name, image.Pt(mid, r.Min.Y+nameDown), namePx, canvas.Sans, ink, canvas.Middle)
		px := s.Fitting(c.Hertz, r.Dx()-aside, canvas.SansBold, hertzPx, atlas.AxisPx)
		s.Say(c.Hertz, image.Pt(mid, r.Min.Y+hertzDown), px, canvas.SansBold, ink, canvas.Middle)
		s.Spot(r, HalveTo, i)
	}
	s.lanes(of, at.Signals)
	s.setting(at.Halved, of.Halved)
	s.labRows(of.Rows, at.Rows)

	words, under := []string{of.Shape}, at.Shape
	if at.Power.Room > 0 {
		s.Passages([]string{of.Power}, 1, at.Power)
	} else {
		words = append(words, of.Power)
	}
	y := s.passage(words, under) + at.NotAll
	s.Label(of.NotAll, image.Pt(under.X, y), under.Room, under.Px, canvas.SansBold, canvas.Start)
	s.labFoot(of.NotAll, y, under.Foot)
	grounds := at.Grounds
	if at.Under > 0 {
		grounds.TitleY = y + at.Under
	}
	s.grounds(of.Grounds, grounds)
	s.others(application.Quartz.Others())
	return s.Finish(h)
}

// passage draws words from the first line of a place; it answers the baseline after them.
func (s *sheet) passage(of []string, at atlas.Passage) int {
	const more = 12 // from one line to the next, over their size
	y := at.TitleY
	line := ""
	for _, w := range of {
		line += " " + w
	}
	step := at.Px + more
	return s.Para(line, image.Pt(at.X, y), at.Room, (at.Foot-y)/step, at.Px, step)
}

// lanes draws the signal after each of some steps over the same time, the step chosen in a box
// of its own.
func (s *sheet) lanes(of application.QuartzPage, r image.Rectangle) {
	const (
		aside, down, px      = 24, 54, atlas.KeyPx
		top, less, in, edge  = 76, 90, 14, 6
		wordsX, up, under    = 32, 10, 34
		namePx               = 36
		signalX, right, over = 226, 44, 20
	)
	s.Card(r)
	s.Label(of.Signal, image.Pt(r.Min.X+aside, r.Min.Y+down), r.Dx()-aside-aside, px, canvas.SansBold, canvas.Start)
	each := (r.Dy() - less) / len(of.Lanes)
	for i, l := range of.Lanes {
		lane := image.Rect(r.Min.X+in, r.Min.Y+top+each*i, r.Max.X-in, r.Min.Y+top+each*(i+1))
		hue := theme.Quiet
		if l.On {
			hue = theme.Chosen
			s.Panel(lane, 0, edge, theme.White, theme.Black)
		}
		x, mid := r.Min.X+wordsX, lane.Min.Y+each/2
		s.Label(l.Name, image.Pt(x, mid-up), signalX-wordsX, namePx, canvas.SansBold, canvas.Start)
		s.Label(l.Hertz, image.Pt(x, mid+under), signalX-wordsX, namePx, canvas.Sans, canvas.Start)
		s.signal(image.Rect(r.Min.X+signalX, lane.Min.Y+over, r.Max.X-right, lane.Max.Y-over), l.Pulses, hue, edge)
	}
}

// signal draws so many square pulses across a place.
func (s *sheet) signal(r image.Rectangle, pulses int, hue color.Color, width float64) {
	left, each := float64(r.Min.X), float64(r.Dx())/float64(pulses)
	low, high := float64(r.Max.Y), float64(r.Min.Y)
	line := []labPoint{{left, low}}
	for i := range pulses {
		from, to, next := left+each*float64(i), left+each*(float64(i)+.5), left+each*float64(i+1)
		s.Fill(image.Rect(int(from), r.Min.Y, int(to), r.Max.Y), hue)
		line = append(line, labPoint{from, high}, labPoint{to, high}, labPoint{to, low}, labPoint{next, low})
	}
	s.labLine(line, width, theme.Black)
}
