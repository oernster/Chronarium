package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"chronarium/internal/application"
	"chronarium/internal/ui/paint"
)

func (p drawn) People(h worded.Head, of application.PeoplePage, page int) atlas.Drawn {
	return p.Said(p.Painter.People(h, of, page), "people: page %d", page)
}

func (p drawn) Person(h worded.Head, of application.PersonPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Person(h, of, says), "person: %s", of.ID)
}

func (p drawn) Institution(h worded.Head, of application.InstitutionPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Institution(h, of, says), "institution: %s", h.Title)
}

// FR-001, FR-008, FR-050: the subject opens from its tile at the first of the people, turns with
// the tablet and leads back to the front page.
func TestPeopleOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.People)
	r.Sees("people: page 0")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("people: page 0")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-050, FR-051: a tap on a person opens the page; the way back opens the list where it was.
func TestAPersonOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.People)
	r.Sees("people: page 0")
	r.Does(atlas.Turn, 1)
	r.Sees("people: page 1")
	r.Does(paint.OpenPerson, 14)
	r.Sees("person: ")
	r.Does(atlas.Move, 1)
	r.Sees("person: ")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("people: page -1")
}

func onPeople(t *testing.T, of application.PeopleAt) *rig {
	return at(t, application.Page{Subject: application.People, People: of})
}

// FR-051: each part of a person's page opens what it shows.
func TestTheWaysFromAPerson(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		act  atlas.Act
		at   int
		sees string
	}{{paint.OpenMade, 1, "object: "}, {paint.OpenMoment, 0, "moment: "}, {paint.PersonLeadsOn, 2, "mechanism: "}} {
		r := onPeople(t, application.PeopleAt{View: application.OnePerson, Person: "harrison"})
		r.Sees("person: harrison")
		r.Does(c.act, c.at)
		r.Sees(c.sees)
	}
}

// FR-050: an institution opens from the last page of the list and what it holds from its own.
func TestAnInstitutionOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.People)
	r.Sees("people: page 0")
	r.Does(atlas.Turn, 3)
	r.Sees("people: page 3")
	r.Does(paint.OpenInstitution, 3)
	r.Sees("institution: ")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("people: page -1")

	r = onPeople(t, application.PeopleAt{View: application.OneInstitution, Institution: "greenwich"})
	r.Sees("institution: Royal Observatory, Greenwich")
	r.Does(paint.OpenHeld, 0)
	r.Sees("object: ")
}
