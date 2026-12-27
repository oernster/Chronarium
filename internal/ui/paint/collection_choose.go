package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"chronarium/internal/application"
)

const clearAll = "Clear all"

// chooseHeadings stand over the choices, the shorter where the page is wide and they are narrow.
var chooseHeadings = [application.Parts][2]string{
	application.ByFamily: {"Family", "Family, by what keeps the time"}, application.ByRegion: {"Part of the world", "Part of the world"},
	application.ByCentury: {"Century", "Century it was made in"}, application.ByMuseum: {"Museum", "Museum"},
}

// ChooseObjects draws what the objects are chosen by; the pages after the first are all the
// museums (FR-024).
func (p *Painter) ChooseObjects(h worded.Head, of application.ChoosePage, page int) atlas.Drawn {
	const (
		words                 = "Any of the choices under one heading will do; each heading chosen has to fit."
		wordsPx, step, linesM = 36, 46, 4
	)
	s, at := p.head(h), p.g.Collection.Choose
	museums := of.Of[application.ByMuseum]
	if page > 0 {
		turn := atlas.PlaceIn(len(museums), len(at.Every.Of), page-1, 0)
		s.Options(chooseHeadings[application.ByMuseum][0], at.Every, museums[turn.From:turn.To], ChooseMuseum)
		s.Turning(atlas.Place{Page: turn.Page + 1, Pages: turn.Pages + 1}, atlas.Button{Label: of.Show, Act: CollectionList, At: int(application.TheChosen)})
		return s.toList(h)
	}
	for part := range application.Parts {
		title, places := chooseHeadings[part][1], at.Of[part]
		if s.g.Wide() {
			title = chooseHeadings[part][0]
		}
		room, act := len(places.Of), ChooseFamily+atlas.Act(part)
		if part == application.ByMuseum && len(museums) > room {
			room--
			s.Option(places.Of[room], worded.Option{Name: of.All, Count: worded.NoCount, At: 1}, atlas.Turn)
		}
		s.Options(title, places, worded.Few(of.Of[part], room), act)
	}
	s.Para(words, image.Pt(at.Words.X, at.Words.TitleY), at.Words.Room, linesM, wordsPx, step)
	strip := s.g.Along(2)
	s.Pressed(strip, atlas.Button{Label: clearAll, Act: ClearChoices})
	s.Choice(strip[1], of.Show, true, CollectionList, int(application.TheChosen))
	return s.toList(h)
}

// toList finishes a page that a list leads to, whose second control goes back to it.
func (s *sheet) toList(h worded.Head) atlas.Drawn {
	return s.Controls(h, atlas.Contents, atlas.ToList)
}
