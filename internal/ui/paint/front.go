package paint

import (
	"image"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"chronarium/internal/application"
	"chronarium/internal/ui/theme"
)

// Front draws the front page: the object of the day (FR-019) and a tile for each subject with a
// drawing of its own (FR-001).
func (p *Painter) Front(of application.FrontPage) atlas.Drawn {
	const edge, namePx, underPx, aside = 4, 54, 35, 20
	s := p.over(p.HeadedOver(p.Name(), application.Subtitle))
	p.day(s, of.Day)
	for i, subject := range application.Subjects {
		t := s.g.Front[i]
		s.Panel(t.Box, 0, edge, theme.White, theme.Black)
		switch subject {
		case application.Collection:
			p.collectionTile(s, t.Art, of.Objects[:])
		case application.Mechanisms:
			s.mechanismsTile(t.Art, of.Hanging, of.Lying)
		case application.Timeline:
			s.timelineTile(t.Art, of.Years)
		case application.People:
			s.peopleTile(t.Art, of.Lives)
		case application.Principles:
			s.principlesTile(t.Art)
		case application.Laboratory:
			s.laboratoryTile(t.Art, of.Train)
		}
		mid, room := t.Box.Min.X+t.Box.Dx()/2, t.Box.Dx()-aside
		s.Label(subject.String(), image.Pt(mid, t.NameY), room, namePx, canvas.SansBold, canvas.Middle)
		s.Label(subject.Under(), image.Pt(mid, t.UnderY), room, underPx, canvas.Sans, canvas.Middle)
		s.Spot(t.Box, atlas.Open, i)
	}
	return s.Along(atlas.Contents, atlas.Find, atlas.Bookmarks)
}

// day draws the object of the day in its box, all of which opens its page.
func (p *Painter) day(s *sheet, of application.DayTile) {
	const namePx, datePx, must = 60, 36, 1
	at, a := s.g.Day, canvas.Start
	if at.Middle {
		a = canvas.Middle
	}
	s.Card(at.Box)
	line := func(words string, c atlas.Column, px int, st canvas.Style) { // on two where it is long
		s.InTwo(words, image.Pt(c.X, c.TitleY-screens.LabelDrop(px)), c.Room, px, st, a)
	}
	line(application.DayHeading, at.Heading, atlas.SmallPx, canvas.SansBold)
	if of.ID == "" {
		return
	}
	s.Photographs(p.photographs, false, false, atlas.Shown{Key: of.ID, Held: true, Box: at.Photo})
	line(of.Name, at.Name, namePx, canvas.SerifBold)
	lines := []string{of.Under, of.Date, of.Museum}
	if at.Museum.Room == 0 {
		lines = []string{of.Under, of.Date + ", " + of.Museum}
	}
	if of.Under == "" { // no gap in its place
		lines = lines[1:]
	}
	for i, c := range []atlas.Column{at.Under, at.Date, at.Museum}[:len(lines)] {
		line(lines[i], c, datePx, canvas.Sans)
	}
	s.Passages(of.Told, must, at.Told)
	s.Spot(at.Box, SeeDay, 0)
}
