package application

import (
	"fmt"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

	"chronarium/internal/domain/people"
)

// PeopleView is a page of this subject. What is kept has its number, so a new one goes at the end.
type PeopleView int

const (
	AllPeople PeopleView = iota
	OnePerson
	OneInstitution
	peopleViews
)

// PeopleAt is where the reader is among the people. Person and Institution are the IDs of those
// last looked at.
type PeopleAt struct {
	View                PeopleView
	Person, Institution string
}

// peopleTopic is the desk as this subject uses it.
type peopleTopic struct{ plainTopic }

func (t peopleTopic) Basis() string { return sourced }

func (t peopleTopic) Heading() string {
	switch t.page.People.View {
	case OnePerson:
		return atlas.Shortened(t.person().Name, headLetters)
	case OneInstitution:
		return atlas.Shortened(t.institution().Name, headLetters)
	}
	return People.String()
}

func (t peopleTopic) Called() string { return t.Heading() }

func (t peopleTopic) Credits() string {
	switch t.page.People.View {
	case OnePerson:
		return t.personCredit()
	case OneInstitution:
		words := "Words: " + credits.Line(t.institution().Words) + "."
		if len(t.heldBy(t.institution())) > 0 {
			words += " Each object is credited on its page."
		}
		return words
	}
	return "Names and dates: " + credits.Wikipedia + ". Each portrait is credited on its person's page."
}

func (t peopleTopic) Reading() string {
	switch t.page.People.View {
	case OnePerson:
		return t.person().Article
	case OneInstitution:
		return t.institution().Article
	}
	return ""
}

func (t peopleTopic) Mend(p *Page) {
	at := &p.People
	bad := at.View < 0 || at.View >= peopleViews
	if all := t.Desk.People; bad || at.View == OnePerson && all.People.One(at.Person) == nil || at.View == OneInstitution && all.Institutions.One(at.Institution) == nil {
		at.View = AllPeople
	}
}

func (t peopleTopic) Enter() { t.page.People.View = AllPeople }

// Lead goes to the list, which opens at the one that was showing.
func (t peopleTopic) Lead() {
	switch at := &t.page.People; at.View {
	case OnePerson:
		*at = PeopleAt{Person: at.Person}
	case OneInstitution:
		*at = PeopleAt{Institution: at.Institution}
	}
}

// Step goes round the people in the order they lived or round the institutions.
func (t peopleTopic) Step(n int) {
	switch at := &t.page.People; at.View {
	case OnePerson:
		at.Person = t.People.People.Beside(at.Person, n)
	case OneInstitution:
		at.Institution = t.People.Institutions.Beside(at.Institution, n)
	}
}

func (t peopleTopic) Matter() (atlas.Thing, bool) {
	switch at := t.page.People; at.View {
	case OnePerson:
		return atlas.Thing{Key: "person/" + at.Person, Name: t.person().Name, Sort: "Person"}, true
	case OneInstitution:
		return atlas.Thing{Key: "institution/" + at.Institution, Name: t.institution().Name, Sort: "Institution"}, true
	}
	return atlas.Thing{}, false
}

// Entries are the people, then the institutions, by their names and those of their articles
// (FR-014).
func (t peopleTopic) Entries() (all []atlas.Findable[Page]) {
	add := func(name, under, article string, at PeopleAt) {
		var also []string
		if article != "" && article != name {
			also = []string{article}
		}
		all = append(all, atlas.Findable[Page]{Name: name, Under: under, Also: also, Page: Page{Subject: People, People: at}})
	}
	for _, p := range t.People.People.All() {
		add(p.Name, "People: "+p.Life, p.Article, PeopleAt{View: OnePerson, Person: p.ID})
	}
	for _, i := range t.People.Institutions.All() {
		add(i.Name, "Institutions: "+i.Place+", "+foundedIn(i.Founded), i.Article, PeopleAt{View: OneInstitution, Institution: i.ID})
	}
	return all
}

// foundedIn is when an institution was founded as a line has it.
func foundedIn(printed string) string {
	if printed == "" || printed == NotKnown {
		printed = "in a year " + NotKnown
	}
	return "founded " + printed
}

func (t peopleTopic) Behind() (heading string, words []string) {
	var of []cited.Words
	pictured, later := 0, 0
	for _, p := range t.People.People.All() {
		of = append(append(of, p.Words...), p.Disputed...)
		if p.Portrait != nil {
			pictured++
			if p.Portrait.Of == people.ImaginedLater {
				later++
			}
		}
	}
	for _, i := range t.People.Institutions.All() {
		of = append(of, i.Words...)
	}
	return People.String(), append([]string{
		"What is told of a person or an institution are whole sentences of their sources, unchanged. Dates are as printed. They were read on " + ReadOn + ".",
		"An object stands on a person's page only where its record names them as its maker, in the maker's field or in the object's own title, with no doubt. A replica never does.",
		"Where a source says that an invention is claimed for more than one person that sentence stands on the page of each of them.",
		fmt.Sprintf("Portraits are held of %d of the %d people, from Wikimedia Commons; each is credited on its person's page. %d of them were made after anyone could remember the person and say so. No likeness is drawn of the others.", pictured, len(t.People.People.All()), later),
		"An object stands on an institution's page where its record names that institution as its holder. It says nothing of whether it can be seen there.",
	}, credits.Sources(of)...)
}

// person and institution are the ones showing.
func (d *Desk) person() *people.Person { return d.People.People.One(d.page.People.Person) }

func (d *Desk) institution() *people.Institution {
	return d.People.Institutions.One(d.page.People.Institution)
}

// PersonCard is a person or an institution as the list has them.
type PersonCard struct {
	ID, Name, When, Role string
	Held                 bool // that there is a portrait
}

// PeoplePage is the people in the order they lived with the institutions after them (FR-050).
// Person and Institution are the places of those last looked at, -1 for none.
type PeoplePage struct {
	People, Institutions []PersonCard
	Person, Institution  int
}

// The headings of the list, then that of what a person made on the person's page.
const (
	PeopleBar       = "People, in the order they lived"
	InstitutionsBar = "Institutions, in the order they were founded"
	MadeBar         = "Timekeepers"
)

// ThePeople is that page.
func (d *Desk) ThePeople() PeoplePage {
	at, all := d.page.People, d.People
	page := PeoplePage{Person: all.People.Place(at.Person), Institution: all.Institutions.Place(at.Institution)}
	for _, p := range all.People.All() {
		page.People = append(page.People, PersonCard{ID: p.ID, Name: p.Name, When: p.Life, Role: p.Role, Held: p.Portrait != nil})
	}
	for _, i := range all.Institutions.All() {
		page.Institutions = append(page.Institutions, PersonCard{ID: i.ID, Name: i.Name, When: foundedIn(i.Founded), Role: i.Place})
	}
	return page
}

// personCredit names the sources of the words and whoever made the portrait (FR-003).
func (d *Desk) personCredit() string {
	p := d.person()
	parts := []string{"Words: " + credits.Line(append(append([]cited.Words{}, p.Words...), p.Disputed...)) + "."}
	if p.Portrait != nil {
		by := p.Portrait.Picture.Maker
		if by == NotKnown {
			by = "maker " + NotKnown
		}
		parts = append(parts, "Portrait: "+by+", "+p.Portrait.Picture.Licence+".")
	}
	if len(d.Collection.By(p.ID)) > 0 {
		parts = append(parts, "Clocks: on their pages.")
	}
	return strings.Join(parts, " ")
}
