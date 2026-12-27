package application_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/cited"

	. "chronarium/internal/application"
	"chronarium/internal/domain/collection"
	"chronarium/internal/domain/people"
)

// FR-050: the people in the order they lived, then the institutions in the order they were
// founded, each with the dates and the role or the place.
func TestTheListOfPeople(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(People)
	of := d.ThePeople()
	same(t, "all of them", len(of.People) == len(d.People.People.All()) && len(of.Institutions) == len(d.People.Institutions.All()), true)
	same(t, "nobody was looked at", of.Person == -1 && of.Institution == -1, true)
	born := d.People.People.All()[0].Born
	for i, p := range d.People.People.All() {
		same(t, p.ID+" lived after the one before", p.Born >= born, true)
		born = p.Born
		same(t, p.ID, of.People[i], PersonCard{ID: p.ID, Name: p.Name, When: p.Life, Role: p.Role, Held: p.Portrait != nil})
	}
	same(t, "the first institution", of.Institutions[0], PersonCard{ID: d.People.Institutions.All()[0].ID, Name: "Beijing Ancient Observatory", When: "founded 1442", Role: "Beijing, China"})
	same(t, "one of a year no source gives", slices.ContainsFunc(of.Institutions, func(c PersonCard) bool { return c.When == "founded in a year not known" }), true)
	same(t, "the credit", d.Head().Credit, "Names and dates: Wikipedia, CC BY-SA 4.0. Each portrait is credited on its person's page.")
}

// FR-051, FR-003: John Harrison's page has the life, the role, the words, what he made, the
// moments he has a part in and the ways to the rest.
func TestAPerson(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeePerson("harrison")
	of, p := d.ThePerson(), d.People.People.One("harrison")
	same(t, "his life", of.Life+", "+of.Role, "3 April 1693 [O.S. 24 March 1692] to 24 March 1776, clockmaker")
	same(t, "a portrait of him", of.Held && of.Later == "", true)
	same(t, "his words", of.Words[0], p.Words[0].Sentences[0])
	same(t, "of which one has to stand there", of.Must, 1)
	var made, moments []string
	for _, o := range of.Objects {
		made = append(made, o.Label)
	}
	for _, m := range of.Moments {
		moments = append(moments, m.Date+" "+m.Label+" "+m.How)
	}
	same(t, "his timekeepers", strings.Join(made, "; "), "H1, 1730-35; H2, 1737; H4, 1759")
	same(t, "his moments", strings.Join(moments, "; "), "around 1726 Gridiron pendulum invented; 1736 H1 goes to sea tried; 1762 H4 tried at sea tried")
	same(t, "the ways", strings.Join(of.Also, "; "), "Gridiron pendulum clock; Marine chronometer; Compensated pendulum; H5; H3")
	same(t, "the credit", d.Head().Credit, "Words: Wikipedia, CC BY-SA 4.0. Portrait: Thomas King, Public domain. Clocks: on their pages.")
	same(t, "his article", d.Article(), p.Article)
	for i, want := range []func(Page) bool{
		func(at Page) bool { return at.Collection.View == OneKind },
		func(at Page) bool { return at.Collection.Kind == "chronometer" },
		func(at Page) bool { return at.Subject == Mechanisms },
		func(at Page) bool {
			return strings.HasSuffix(d.Collection.Objects.One(at.Collection.Object).Name, "H5")
		},
	} {
		d.SeePerson("harrison")
		d.SeeFromPerson(i)
		same(t, "to "+of.Also[i], want(d.Page()), true)
	}
}

// FR-051: what stands on a person's page is what a record names them for, never a replica; every
// person has words and each sentence stands there once.
func TestWhatAPersonMade(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, p := range d.People.People.All() {
		d.SeePerson(p.ID)
		of := d.ThePerson()
		made := d.Collection.By(p.ID)
		same(t, p.ID+"'s objects", len(of.Objects), min(MostPictured, len(made)))
		for _, o := range made {
			same(t, o.ID+" names them", slices.Contains(o.Makers, p.ID), true)
		}
		for i, s := range of.Words {
			same(t, p.ID+" says it once", slices.Index(of.Words, s), i)
		}
		same(t, p.ID+" has words", of.Must > 0 && of.Must <= len(of.Words), true)
	}
	d.SeePerson("harrison")
	of := d.ThePerson()
	for _, o := range d.Collection.Objects.All() {
		if strings.HasPrefix(o.Name, "Replica of H1") {
			same(t, "the replica of H1", slices.ContainsFunc(of.Objects, func(p PersonObject) bool { return p.ID == o.ID }), false)
		}
	}
}

// FR-027: what is no original says so under its photograph too.
func TestAModelOnAMakersPage(t *testing.T) {
	t.Parallel()
	d := opened()
	from := d.Sources
	from.Collection = collection.New([]collection.Family{{ID: "f", Name: "Flow"}}, nil, []collection.Object{{ID: "a", Name: "Trial watch", Notice: "Model", Family: "f", Makers: []string{"harrison"}}})
	d.Desk = Open(from, d.own.Kept(), d.kept, d.books, d.log)
	d.SeePerson("harrison")
	same(t, "its label", d.ThePerson().Objects[0].Label, "Trial watch (model), date not known")
}

// FR-052: a portrait made after anyone could remember the person says so; one whose maker no
// source names says that; there is none for the others.
func TestPortraits(t *testing.T) {
	t.Parallel()
	d := opened()
	later, none := []string{}, 0
	for _, p := range d.People.People.All() {
		d.SeePerson(p.ID)
		of := d.ThePerson()
		if !of.Held {
			none++
			same(t, p.ID+"'s credit", strings.Contains(d.Head().Credit, "Portrait"), false)
		}
		if of.Later != "" {
			later = append(later, p.ID+" "+of.Later)
		}
		same(t, p.ID+"'s maker is said", strings.Contains(d.Head().Credit, "Portrait: not known"), false)
	}
	same(t, "imagined later", strings.Join(later, "; "), "yi-xing imagined later; guo-shoujing imagined later; henlein imagined later")
	same(t, "some have none", none > 0, true)
}

// FR-053: whoever shares a disputed credit has the sentence that says so on their page. The rule
// names Clement, who is not among the people; Hooke is, whose sentences name both.
func TestADisputedCredit(t *testing.T) {
	t.Parallel()
	d := opened()
	disputed := 0
	for _, p := range d.People.People.All() {
		d.SeePerson(p.ID)
		of := d.ThePerson()
		for _, w := range p.Disputed {
			for _, s := range w.Sentences {
				disputed++
				same(t, p.ID+" has to have it", slices.Contains(of.Words[:of.Must], s), true)
			}
		}
	}
	same(t, "some credits are disputed", disputed > 0, true)
	d.SeePerson("hooke")
	of := d.ThePerson()
	same(t, "both names", slices.ContainsFunc(of.Words[:of.Must], func(s string) bool {
		return strings.Contains(s, "Clement") && strings.Contains(s, "Hooke") && strings.Contains(s, "disputed")
	}), true)
	said := ""
	for _, id := range []string{"tompion", "graham"} {
		d.SeePerson(id)
		of := d.ThePerson()
		i := slices.IndexFunc(of.Words[:of.Must], func(s string) bool {
			return strings.Contains(s, "deadbeat escapement") && strings.Contains(s, "Tompion") && strings.Contains(s, "Graham")
		})
		same(t, id+" shares one", i >= 0 && (said == "" || said == of.Words[i]), true)
		said = of.Words[max(0, i)]
	}
}

// FR-050, FR-028: an institution's page has the founding, the place, the words and what it holds,
// which says nothing of whether that can be seen.
func TestAnInstitution(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeInstitution("greenwich")
	of := d.TheInstitution()
	same(t, "it", of.Founded+", "+of.Place+", "+of.Holds, "founded 1675, Greenwich, England, Objects it holds")
	same(t, "its name stands in the head", d.Head().Title+of.Name, "Royal Observatory, Greenwich")
	var held []string
	for _, o := range of.Objects {
		held = append(held, o.Label)
	}
	same(t, "what it holds", strings.Join(held, "; "), "H1, 1730-35; H2, 1737; H4, 1759; H3, date not known; Shepherd Gate Clock, date not known")
	same(t, "its credit", d.Head().Credit, "Words: Wikipedia, CC BY-SA 4.0. Each object is credited on its page.")
	same(t, "its article", d.Article() != "" && of.Read, true)
	d.SeeInstitution("nist")
	same(t, "a long name", d.TheInstitution().Name, "National Institute of Standards and Technology")
	d.SeeInstitution(d.People.Institutions.All()[0].ID)
	same(t, "one that holds none", len(d.TheInstitution().Objects) == 0 && !strings.Contains(d.Head().Credit, "object"), true)
}

// FR-028: where an institution holds more than its page has room for the heading says so.
func TestAnInstitutionThatHoldsMany(t *testing.T) {
	t.Parallel()
	d := opened()
	from := d.Sources
	var many []collection.Object
	for i := range MostHeld + 1 {
		many = append(many, collection.Object{ID: fmt.Sprint(i), Name: "Clock", Museum: "The Hall"})
	}
	from.Collection = collection.New(nil, nil, many)
	from.People = people.New(nil, []people.Institution{{ID: "hall", Name: "The Hall", Words: []cited.Words{{Sentences: []string{"It is a hall."}, From: cited.Source{Name: "Wikipedia: Hall"}}}}})
	d.Desk = Open(from, d.own.Kept(), d.kept, d.books, d.log)
	d.SeeInstitution("hall")
	of := d.TheInstitution()
	same(t, "its heading", of.Holds, "Objects it holds: the first 12 of 13")
	same(t, "so many", len(of.Objects), MostHeld)
	same(t, "no article", of.Read || d.Article() != "", false)
}

// FR-050, FR-051: the arrows go round the people and round the institutions; the way back to the
// list keeps who was looked at.
func TestTheNextPerson(t *testing.T) {
	t.Parallel()
	d := opened()
	all, held := d.People.People.All(), d.People.Institutions.All()
	d.SeePerson(all[0].ID)
	d.Move(-1)
	same(t, "before the first", d.Page().People.Person, all[len(all)-1].ID)
	d.First()
	of := d.ThePeople()
	same(t, "the list knows them", of.Person == len(all)-1 && of.Institution == -1, true)
	before := d.Page()
	d.First()
	same(t, "from the list", d.Page(), before)
	d.SeeInstitution(held[len(held)-1].ID)
	d.Move(1)
	same(t, "after the last", d.Page().People.Institution, held[0].ID)
	d.First()
	of = d.ThePeople()
	same(t, "the list knows it", of.Person == -1 && of.Institution == 0, true)
}

// FR-016, FR-014: a person and an institution are written about under their own keys and found by
// their names and those of their articles.
func TestPeopleAreFoundAndWrittenAbout(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeePerson("hooke")
	d.writes(t, "person/hooke")
	same(t, "notes about him", d.Notes()[0].Name, "Robert Hooke")
	d.SeeInstitution("greenwich")
	d.writes(t, "institution/greenwich")
	same(t, "a kept page's name", d.Keep() != "", true)
	rows, _ := d.Bookmarks()
	same(t, "is its own", rows[0].Name, "Royal Observatory, Greenwich")
	for typed, under := range map[string]string{
		"harris":      "People: 3 April 1693 [O.S. 24 March 1692] to 24 March 1776",
		"royal obser": "Institutions: Greenwich, England, founded 1675",
	} {
		found := false
		for _, r := range d.Find(typed).Rows {
			found = found || r.Under == under
		}
		same(t, typed, found, true)
	}
	for _, p := range d.People.People.All() {
		if p.Article != "" {
			same(t, p.Article, len(d.Find(p.Article).Rows) > 0, true)
		}
	}
}

// FR-004: About these figures says when the sources were read, how many portraits there are and
// what the objects on a page are there for.
func TestWhatStandsBehindThePeople(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(People)
	var all []string
	for _, b := range d.Figures().Body {
		all = append(all, b.Text)
	}
	words := strings.Join(all, "\n")
	pictured := 0
	for _, p := range d.People.People.All() {
		if p.Portrait != nil {
			pictured++
		}
	}
	for _, w := range []string{"26 December 2026", fmt.Sprintf("Portraits are held of %d of the %d people", pictured, len(d.People.People.All())), "3 of them were made after", "A replica never does.", "nothing of whether it can be seen there"} {
		same(t, "it says "+w, strings.Contains(words, w), true)
	}
}
