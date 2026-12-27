package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"chronarium/internal/application"
	"chronarium/internal/ui/paint"
)

// peoplePainter draws the pages of this subject.
type peoplePainter interface {
	People(h worded.Head, of application.PeoplePage, page int) atlas.Drawn
	Person(h worded.Head, of application.PersonPage, says string) atlas.Drawn
	Institution(h worded.Head, of application.InstitutionPage, says string) atlas.Drawn
}

func (a *pages) people(p Painter, says string) atlas.Drawn {
	switch h := a.desk.Head(); a.desk.Page().People.View {
	case application.OnePerson:
		return p.Person(h, a.desk.ThePerson(), says)
	case application.OneInstitution:
		return p.Institution(h, a.desk.TheInstitution(), says)
	default:
		return p.People(h, a.desk.ThePeople(), a.view.page)
	}
}

// peopleTap answers a tap on one of them. What it leads to opens at its first page.
func (a *pages) peopleTap(_ Painter, s atlas.Spot, _ image.Point) {
	a.Leave()
	switch s.Act {
	case paint.OpenPerson:
		a.desk.SeePerson(a.desk.ThePeople().People[s.At].ID)
	case paint.OpenInstitution:
		a.desk.SeeInstitution(a.desk.ThePeople().Institutions[s.At].ID)
	case paint.OpenMade:
		a.desk.SeeObject(a.desk.ThePerson().Objects[s.At].ID)
	case paint.OpenHeld:
		a.desk.SeeObject(a.desk.TheInstitution().Objects[s.At].ID)
	case paint.OpenMoment:
		a.desk.SeeMoment(a.desk.ThePerson().Moments[s.At].ID)
	case paint.PersonLeadsOn:
		a.desk.SeeFromPerson(s.At)
	}
}
