package application

import (
	"slices"
	"strings"
	"unicode/utf8"

	"remarkablepro-common/application/atlas"

	"chronarium/internal/domain/collection"
)

// ofAnObject reports whether a page of the collection is one object's or shows objects side by side.
func (v CollectionView) ofAnObject() bool {
	return v == OneObject || v == SideBySide || v == PickObject
}

// OnAnObject reports whether such a page is showing.
func (d *Desk) OnAnObject() bool {
	return d.page.Subject == Collection && d.page.Collection.View.ofAnObject()
}

// objectTopic is the desk as those pages use it. What is of the whole subject is collectionTopic's.
type objectTopic struct{ collectionTopic }

func (t objectTopic) Heading() string {
	switch t.page.Collection.View {
	case SideBySide:
		return "Side by side"
	case PickObject:
		return "Pick an object"
	}
	return cutTo(t.object().Name, headLetters)
}

func (t objectTopic) Credits() string {
	switch t.page.Collection.View {
	case SideBySide:
		return t.comparedCredit()
	case PickObject:
		return "Names and dates: each museum's record. Each photograph is credited on its object's page."
	}
	return objectCredit(t.object())
}

func (t objectTopic) Enter() { t.page.Collection.View = Families }

// Lead goes from picking an object back to those side by side, from any other of these pages to
// the list of the objects: beside the maps where that is the one
// there and it holds the object.
func (t objectTopic) Lead() {
	switch at := &t.page.Collection; {
	case at.View == PickObject:
		at.View = SideBySide
	case at.Among.Listing == MadeIn && t.Collection.Objects.One(at.Object).Country == at.Among.ID:
		t.where(at.Among.ID, at.Among.ID == "")
	default:
		at.View = AllObjects
	}
}

// Step goes round the objects by date: those of the list last shown where the object is one of
// them, else all of them.
func (t objectTopic) Step(n int) {
	at := &t.page.Collection
	if at.View != OneObject {
		return
	}
	among := t.objectsOf(at.Among, at.Choice)
	here := slices.IndexFunc(among, func(o *collection.Object) bool { return o.ID == at.Object })
	if here < 0 {
		at.Object = t.Collection.Objects.Beside(at.Object, n)
		return
	}
	at.Object = among[(here+n+len(among))%len(among)].ID
}

func (t objectTopic) Called() string {
	switch t.page.Collection.View {
	case SideBySide:
		var names []string
		for _, o := range t.compared() {
			names = append(names, cutTo(o.Name, markLetters))
		}
		return "Compared: " + inARow(names)
	case PickObject:
		return "Pick an object to compare"
	}
	return t.Heading()
}

// Matter is the object; those side by side are about no one of them (FR-016).
func (t objectTopic) Matter() (atlas.Thing, bool) {
	if t.page.Collection.View != OneObject {
		return atlas.Thing{}, false
	}
	o := t.object()
	return atlas.Thing{Key: "object/" + o.ID, Name: cutTo(o.Name, headLetters), Sort: "Object"}, true
}

// object is the one showing.
func (d *Desk) object() *collection.Object { return d.Collection.Objects.One(d.page.Collection.Object) }

// How many letters of a name or of the line under it have room at the head of a page, in a list
// or on a card.
const (
	headLetters  = 42
	underLetters = 56
	cardLetters  = 50
	markLetters  = 20 // of each of those side by side in the name of a bookmark
)

// goesOn says that words go on.
const goesOn = "\u2026"

// cutTo is words where so many letters hold them, else as many whole ones as do with a
// sign that they go on.
func cutTo(words string, most int) string {
	if utf8.RuneCountInString(words) <= most {
		return words
	}
	short := ""
	for _, w := range strings.Fields(words) {
		longer := strings.TrimSpace(short + " " + w)
		if utf8.RuneCountInString(longer) >= most {
			break
		}
		short = longer
	}
	return strings.TrimRight(short, ",;:") + goesOn
}

// inARow are names as a sentence has them.
func inARow(names []string) string {
	last := len(names) - 1
	if last < 1 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:last], ", ") + " and " + names[last]
}

// What an object's lines say where its record has no date or no museum.
const (
	noDateKnown   = "date " + NotKnown
	noMuseumKnown = "museum " + NotKnown
)

// madeAndHeld is an object's date with its museum; what is no original says so first (FR-027).
func madeAndHeld(o *collection.Object, most int) string {
	line := or(o.Date, noDateKnown) + ", " + or(o.Museum, noMuseumKnown)
	if o.Notice != "" {
		line = o.Notice + ". " + line
	}
	return cutTo(line, most)
}

// objectEntries are the objects as Find has them: by the words of their names, by whoever made
// them and by their museums' own numbers (FR-014).
func (d *Desk) objectEntries() (all []atlas.Findable[Page]) {
	of := d.Collection.Objects.All()
	for i := range of {
		o := &of[i]
		also := []string{o.Name, o.Maker, o.Number}
		for _, id := range o.Makers {
			if p := d.People.People.One(id); p != nil {
				also = append(also, p.Name)
			}
		}
		all = append(all, atlas.Findable[Page]{
			Name: cutTo(o.Name, headLetters), Under: madeAndHeld(o, underLetters),
			Also: slices.DeleteFunc(also, func(s string) bool { return s == "" }),
			Page: Page{Subject: Collection, Collection: CollectionAt{View: OneObject, Object: o.ID}},
		})
	}
	return all
}

// ObjectPage is one object (FR-026).
type ObjectPage struct {
	ID   string
	Held bool // that there is a photograph of it
	// Notice is the word for what is no original (FR-027); empty for one that is.
	Notice string
	Rows   []atlas.Row
	Words  []string
	// Also are the names of the pages it leads to.
	Also []string
}

// TheObject is the one showing.
func (d *Desk) TheObject() ObjectPage {
	o := d.object()
	page := ObjectPage{ID: o.ID, Held: o.Picture != nil, Notice: o.Notice, Also: namesOf(d.waysFromObject(o))}
	if o.Words != nil {
		page.Words = o.Words.Sentences
	}
	if cutTo(o.Name, headLetters) != o.Name { // the head has no room for all of it
		page.Rows = append(page.Rows, atlas.Plain("Name", o.Name))
	}
	for _, r := range []atlas.Row{
		atlas.Plain("Maker", o.Maker), atlas.Plain("Date", o.Date), atlas.Plain("Made in", o.Place), atlas.Plain("Materials", o.Materials),
		atlas.Plain("Size", o.Size), atlas.Plain("Museum", o.Museum), atlas.Plain("Its number", o.Number),
	} {
		r.Value = or(r.Value, NotKnown)
		page.Rows = append(page.Rows, r)
	}
	return page
}

// waysFromObject are its kind (its family where it is of no one kind), the mechanisms of that
// kind and the people who made it.
func (d *Desk) waysFromObject(o *collection.Object) (out []onward) {
	if k := d.Collection.Kinds.One(o.Kind); k != nil {
		out = append(d.toKinds(k.ID), d.toMechanisms(k.Mechanisms...)...)
	} else {
		f := d.Collection.Families.One(o.Family)
		out = append(out, onward{f.Name, func() { d.SeeFamily(f.ID) }})
	}
	return append(out, d.toPeople(o.Makers...)...)
}

// SeeFromObject opens the page in place i of those the object showing leads to.
func (d *Desk) SeeFromObject(i int) { d.waysFromObject(d.object())[i].see() }
