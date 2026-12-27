package fit

import (
	"slices"
	"testing"

	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"

	"chronarium/internal/application"
	"chronarium/internal/ui/layout"
	"chronarium/internal/ui/paint"
)

// FR-050, FR-019: every page of the list holds its words; it opens at whoever was looked at.
func TestTheListOfPeopleFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.People)
		of := r.ThePeople()
		for _, c := range append(of.People, of.Institutions...) {
			r.letters(c.ID, c.Name, c.When, c.Role)
		}
		const across = 2
		rows := (len(of.People)+1)/across + (len(of.Institutions)+1)/across
		for page := range atlas.PlaceIn(rows, layout.PeopleRows, 0, 0).Pages {
			r.Fits("people", r.p.People(r.Head(), of, page))
		}
		opens := func(name string, act atlas.Act, at int) {
			of := r.ThePeople()
			if !slices.ContainsFunc(r.p.People(r.Head(), of, loop.LastLookedAt).Spots, func(s atlas.Spot) bool { return s.Act == act && s.At == at }) {
				r.Errorf("the list does not open at %s", name)
			}
		}
		for i, c := range of.People {
			r.SeePerson(c.ID)
			r.First()
			opens(c.Name, paint.OpenPerson, i)
		}
		for i, c := range of.Institutions {
			r.SeeInstitution(c.ID)
			r.First()
			opens(c.Name, paint.OpenInstitution, i)
		}
	})
}

// FR-051, FR-052, FR-053: every person's page holds the first of the words with each sentence
// of a disputed credit, the photographs' names and the moments.
func TestEveryPersonFits(t *testing.T) {
	over(t, func(r rig) {
		for i, p := range r.Desk.People.People.All() {
			r.SeePerson(p.ID)
			page := r.ThePerson()
			r.letters(p.ID, page.Words...)
			r.Fits("the person "+p.ID, r.p.Person(r.Head(), page, atlaskit.Coming[i%len(atlaskit.Coming)]))
		}
	})
}

// FR-050: every institution's page holds its words.
func TestEveryInstitutionFits(t *testing.T) {
	over(t, func(r rig) {
		for n, i := range r.Desk.People.Institutions.All() {
			r.SeeInstitution(i.ID)
			page := r.TheInstitution()
			r.letters(i.ID, page.Words...)
			r.Fits("the institution "+i.ID, r.p.Institution(r.Head(), page, atlaskit.Coming[n%len(atlaskit.Coming)]))
		}
	})
}
