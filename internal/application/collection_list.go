package application

import (
	"regexp"
	"strings"

	"remarkablepro-common/application/atlas"

	"chronarium/internal/domain/collection"
)

// Listing is which of the objects a list has. What is kept has its number, so a new one goes at the end.
type Listing int

const (
	TheChosen Listing = iota // those that fit the reader's choice
	EveryObject
	OfAFamily
	OfAKind
	OfNoKind // those of a family whose record does not tell their kind
	MadeIn   // those made in a country; for none those on no map
	listings
)

// Among is a list of objects; ID is that of its family or kind, of OfNoKind its family, of MadeIn
// the code of the country. A list of a family changes no choice of the reader's (FR-009).
type Among struct {
	Listing Listing
	ID      string
}

// mendedAmong is a; the reader's choice where it is of a family or a kind with no object here.
func (d *Desk) mendedAmong(a Among) Among {
	bad := a.Listing < 0 || a.Listing >= listings
	if bad || a.Listing >= OfAFamily && len(d.objectsOf(a, Choice{})) == 0 {
		return Among{}
	}
	return a
}

// objectsOf are the objects a list has, by date.
func (d *Desk) objectsOf(a Among, c Choice) []*collection.Object {
	switch a.Listing {
	case OfAFamily:
		return d.Collection.OfFamily(a.ID)
	case OfAKind:
		return d.Collection.OfKind(a.ID)
	case OfNoKind:
		return d.Collection.OfNoKind(a.ID)
	case MadeIn:
		return d.Collection.MadeIn(a.ID)
	case EveryObject:
		c = Choice{}
	}
	return d.Collection.Objects.Where(c.fits)
}

// inWords says which objects a list has; empty for all of them.
func (d *Desk) inWords(a Among, c Choice) string {
	switch a.Listing {
	case OfAFamily:
		return "the family " + d.Collection.Families.One(a.ID).Name
	case OfAKind:
		return "the kind " + d.Collection.Kinds.One(a.ID).Name
	case OfNoKind:
		return "the family " + d.Collection.Families.One(a.ID).Name + ", kind not recorded"
	case MadeIn:
		return d.madeInWords(a.ID)
	case EveryObject:
		return ""
	}
	return d.choiceInWords(c)
}

// SeeObjects lists objects by date: all of them, those that are chosen or those of the family or
// of the kind last looked at.
func (d *Desk) SeeObjects(l Listing) {
	at := &d.page.Collection
	d.page.Subject, at.View, at.Among = Collection, AllObjects, Among{Listing: l}
	switch l {
	case OfAFamily, OfNoKind:
		at.Among.ID = at.Family
	case OfAKind:
		at.Among.ID = at.Kind
	}
}

// ObjectCard is an object as a list has it: At is its place among all of them. Notice is the
// word for what is no original (FR-027), empty for one that is.
type ObjectCard struct {
	At                             int
	ID, Name, Notice, Date, Museum string
}

// ObjectsPage is a list of objects by date (FR-023). First is the place in it of the one last
// looked at. Said tells which they are and how many, empty where all are listed; None is said
// where none fits (FR-025).
type ObjectsPage struct {
	Of         []ObjectCard
	First      int
	Said, None string
}

// TheObjects is that page.
func (d *Desk) TheObjects() (page ObjectsPage) {
	at := d.page.Collection
	of := d.objectsOf(at.Among, at.Choice)
	for i, o := range of {
		if o.ID == at.Object {
			page.First = i
		}
		page.Of = append(page.Of, d.objectCard(o))
	}
	words := d.inWords(at.Among, at.Choice)
	switch {
	case len(of) == 0:
		page.None = "No object fits: " + words + ". The choices are kept: change them or clear them all."
	case words != "":
		page.Said = howMany(len(of), "object") + ": " + words + "."
	}
	return page
}

func (d *Desk) objectCard(o *collection.Object) ObjectCard {
	return ObjectCard{
		At: d.Collection.Objects.Place(o.ID), ID: o.ID, Name: briefName(o.Name), Notice: o.Notice, Date: or(o.Date, NotKnown), Museum: or(o.Museum, "museum "+NotKnown),
	}
}

var (
	// aTitle is a name that starts with a title in quotation marks, then says what that is part of.
	aTitle = regexp.MustCompile(`^("[^"]+"),`)
	// betterKnown is a description with the name the thing goes by after it.
	betterKnown = regexp.MustCompile(` also known as the (\p{Lu}.+)$`)
)

// briefName is an object's name where it has little room: a title without what it is part of or
// the name the thing is better known by. The object's own page has all of it.
func briefName(name string) string {
	if m := aTitle.FindStringSubmatch(name); m != nil {
		return m[1]
	}
	if m := betterKnown.FindStringSubmatch(name); m != nil {
		return "The " + m[1]
	}
	return name
}

// anyOfThem is some names with "or" before the last; those of more than a few are counted.
func anyOfThem(names []string, things string) string {
	const most = 2
	if len(names) > most {
		return "any of " + atlas.Count(len(names)) + " " + things
	}
	return strings.Join(names, " or ")
}
