package application

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"

	"chronarium/internal/domain/collection"
	"chronarium/internal/domain/people"
)

// MostPictured is how many of the objects a person made are shown by their photographs, the
// rest by their names; MostHeld how many of those an institution holds.
const (
	MostPictured = 3
	MostHeld     = 12
)

// underPicture is how many letters of a name have room under a small photograph.
const underPicture = 26

// PersonObject is an object on the page of its maker or its holder, by the name it goes by
// there.
type PersonObject struct {
	ID, Label string
	Held      bool // that there is a photograph of it
}

// PersonMoment is a moment a person has a part in; How is what sort of event it is.
type PersonMoment struct{ ID, Date, Label, How string }

// PersonPage is one person (FR-051). Words are the sentences told of them, of which Must have to
// stand there: the first with those that say a credit is disputed (FR-053).
type PersonPage struct {
	ID, Life, Role string
	Held           bool   // that there is a portrait
	Later          string // said under one that is no likeness
	Words          []string
	Must           int
	Objects        []PersonObject
	Moments        []PersonMoment
	// Also are the names of the other pages it leads to.
	Also []string
	Read bool // there is an article to read
}

// ThePerson is that page.
func (d *Desk) ThePerson() PersonPage {
	p := d.person()
	page := PersonPage{ID: p.ID, Life: p.Life, Role: p.Role, Held: p.Portrait != nil, Also: namesOf(d.waysFromPerson(p)), Read: p.Article != ""}
	if p.Portrait != nil {
		page.Later = p.Portrait.Of
	}
	page.Words, page.Must = toldOf(p)
	made := d.Collection.By(p.ID)
	for _, o := range made[:min(MostPictured, len(made))] {
		page.Objects = append(page.Objects, PersonObject{ID: o.ID, Label: markOf(o, underPicture) + ", " + or(o.Date, noDateKnown), Held: o.Picture != nil})
	}
	for _, m := range d.Past.OfPerson(p.ID) {
		page.Moments = append(page.Moments, PersonMoment{ID: m.ID, Date: m.Date, Label: m.Label, How: m.How})
	}
	return page
}

// toldOf are the sentences told of a person, each once: the first, those of a disputed credit,
// then the others.
func toldOf(p *people.Person) (words []string, must int) {
	add := func(some []string) {
		for _, s := range some {
			if !slices.Contains(words, s) {
				words = append(words, s)
			}
		}
	}
	if len(p.Words) > 0 {
		add(p.Words[0].Sentences[:1])
	}
	for _, w := range p.Disputed {
		add(w.Sentences)
	}
	must = len(words)
	for _, w := range p.Words {
		add(w.Sentences)
	}
	return words, must
}

// itsMark is what an object is known by where its name ends with a letter and a number, as H4.
var itsMark = regexp.MustCompile(`[ ,](\p{Lu}\d+)$`)

// markOf is what an object goes by on the page of its maker; what is no original says so
// (FR-027).
func markOf(o *collection.Object, letters int) string {
	name := atlas.Shortened(o.Name, letters)
	if m := itsMark.FindStringSubmatch(o.Name); m != nil {
		name = m[1]
	}
	if o.Notice != "" {
		name += " (" + strings.ToLower(o.Notice) + ")"
	}
	return name
}

// waysFromPerson are the kinds of the moments and of the objects of a person, the mechanisms,
// then those of the objects whose photographs have no room.
func (d *Desk) waysFromPerson(p *people.Person) (out []onward) {
	made := d.Collection.By(p.ID)
	var kinds []string
	for _, m := range d.Past.OfPerson(p.ID) {
		kinds = append(kinds, m.Kinds...)
	}
	for _, o := range made {
		kinds = append(kinds, o.Kind)
	}
	for i, id := range kinds {
		if k := d.Collection.Kinds.One(id); k != nil && !slices.Contains(kinds[:i], id) {
			out = append(out, d.toKinds(id)...)
		}
	}
	out = append(out, d.toMechanisms(p.Mechanisms...)...)
	for _, o := range made[min(MostPictured, len(made)):] {
		name := markOf(o, headLetters)
		if o.Date != "" {
			name += ", " + o.Date
		}
		out = append(out, onward{name, func() { d.SeeObject(o.ID) }})
	}
	return out
}

// SeeFromPerson opens the page in place i of those the person showing leads to.
func (d *Desk) SeeFromPerson(i int) { d.waysFromPerson(d.person())[i].see() }

// InstitutionPage is one institution. Name is the whole of it where the head of the page has no
// room for that, empty where it has.
type InstitutionPage struct {
	Name, Founded, Place string
	Words                []string
	// Holds is the heading of the Objects it holds; it says so where they are not all of them.
	Holds   string
	Objects []PersonObject
	Read    bool // there is an article to read
}

// TheInstitution is that page.
func (d *Desk) TheInstitution() InstitutionPage {
	i := d.institution()
	page := InstitutionPage{Founded: foundedIn(i.Founded), Place: i.Place, Read: i.Article != ""}
	if atlas.Shortened(i.Name, headLetters) != i.Name {
		page.Name = i.Name
	}
	for _, w := range i.Words {
		page.Words = append(page.Words, w.Sentences...)
	}
	held := d.heldBy(i)
	page.Holds = "Objects it holds"
	if len(held) > MostHeld {
		page.Holds = fmt.Sprintf("Objects it holds: the first %d of %d", MostHeld, len(held))
	}
	for _, o := range held[:min(MostHeld, len(held))] {
		page.Objects = append(page.Objects, PersonObject{ID: o.ID, Label: markOf(o, underPicture) + ", " + or(o.Date, noDateKnown), Held: o.Picture != nil})
	}
	return page
}

// heldBy are the objects whose record names an institution as their holder (FR-028).
func (d *Desk) heldBy(i *people.Institution) []*collection.Object {
	return d.Collection.Objects.Where(func(o *collection.Object) bool { return o.Museum == i.Name })
}
