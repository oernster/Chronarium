package application_test

import (
	"cmp"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "chronarium/internal/application"
	"chronarium/internal/domain/collection"
)

// chooses takes choices by their names on their buttons.
func (d desk) chooses(t *testing.T, p Part, names ...string) {
	t.Helper()
	for _, name := range names {
		i := slices.IndexFunc(d.TheChoices().Of[p], func(o atlas.Option) bool { return o.Name == name })
		if i < 0 {
			t.Fatalf("there is no choice %q", name)
		}
		d.Choose(p, i)
	}
}

// FR-023: every object is listed once by its date, those not dated last; each says its name, its
// date and its museum or that they are not known.
func TestEveryObjectByDate(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeObjects(EveryObject)
	page := d.TheObjects()
	const least = 200
	same(t, "at least the 200 asked for", len(page.Of) >= least, true)
	same(t, "all of them", len(page.Of), len(d.Collection.Objects.All()))
	same(t, "nothing is said of all", page.Said+page.None, "")
	year := func(c ObjectCard) int {
		if o := d.Collection.Objects.One(c.ID); o.Dated {
			return o.Year
		}
		return 1 << 20
	}
	same(t, "by date", slices.IsSortedFunc(page.Of, func(a, b ObjectCard) int { return cmp.Compare(year(a), year(b)) }), true)
	seen := map[string]bool{}
	for i, c := range page.Of {
		seen[c.ID] = true
		same(t, c.ID+"'s place", c.At, i)
		same(t, c.ID+" says all", c.Name != "" && c.Date != "" && c.Museum != "", true)
		same(t, c.ID+" says that it is no original", c.Notice, d.Collection.Objects.One(c.ID).Notice)
	}
	same(t, "each once", len(seen), len(page.Of))
	d.SeeObjectAt(30)
	d.First()
	same(t, "the one last looked at", d.TheObjects().First, 30)
}

// FR-023: a long name is a title without what it is part of; else what the thing is better known by.
func TestNamesInAList(t *testing.T) {
	t.Parallel()
	names := map[string]string{
		`"Design on Each Side", Folio from a Book`:       `"Design on Each Side"`,
		"Longcase clock, also known as the Graves Clock": "The Graves Clock",
		"A clock also known as the one by the door":      "A clock also known as the one by the door",
		"Clock": "Clock",
	}
	var of []collection.Object
	for name := range names {
		of = append(of, collection.Object{ID: name, Name: name})
	}
	d := holding(nil, nil, of...)
	d.SeeObjects(EveryObject)
	for _, c := range d.TheObjects().Of {
		same(t, "its name", c.Name, names[c.ID])
		same(t, "its date and its museum", c.Date+", "+c.Museum, "not known, museum not known")
	}
}

// FR-009, FR-020, FR-021: the list of a family or of a kind has its objects alone, says so and
// changes no choice.
func TestTheObjectsOfAFamily(t *testing.T) {
	t.Parallel()
	d := opened()
	d.chooses(t, ByFamily, "Quartz")
	mine := d.Page().Collection.Choice
	d.SeeFamily("flow")
	d.SeeObjects(OfAFamily)
	same(t, "a family's", d.TheObjects().Said, "23 objects: the family Flow.")
	d.SeeObjects(OfNoKind)
	same(t, "those of no kind", d.TheObjects().Said, "5 objects: the family Flow, kind not recorded.")
	d.SeeKind("longcase")
	d.SeeObjects(OfAKind)
	same(t, "a kind's", d.TheObjects().Said, "17 objects: the kind Longcase clock.")
	same(t, "the choice", d.Page().Collection.Choice, mine)
	d.SeeObjects(TheChosen)
	same(t, "what was chosen", d.TheObjects().Said, "4 objects: Quartz.")
	d.SeeFamily("flow")
	d.SeeObjects(OfAFamily)
	d.Keep()
	d.ClearChoices()
	d.Return(0)
	same(t, "the family's list, kept with another choice", d.TheObjects().Said, "23 objects: the family Flow.")
	same(t, "changes none", d.Page().Collection.Choice, Choice{})
}

// FR-024: any of the choices under one heading fits, each heading has to; the numbers on the
// buttons are those counted one by one.
func TestChoosing(t *testing.T) {
	t.Parallel()
	d := opened()
	d.StartChoosing()
	fits := func(what string, want func(*collection.Object) bool) {
		t.Helper()
		n := 0
		for _, o := range d.Collection.Objects.All() {
			if want(&o) {
				n++
			}
		}
		same(t, "how many are "+what, d.TheChoices().Found, n)
		d.SeeObjects(TheChosen)
		for _, c := range d.TheObjects().Of {
			same(t, c.ID+" is "+what, want(d.Collection.Objects.One(c.ID)), true)
		}
		same(t, "all of them "+what, len(d.TheObjects().Of), n)
		d.StartChoosing()
	}
	spring := func(o *collection.Object) bool { return o.Family == "spring-driven" }
	west := func(o *collection.Object) bool { return o.Region == "North America" }
	fits("any", func(*collection.Object) bool { return true })
	d.chooses(t, ByFamily, "Spring-driven")
	fits("of one family", spring)
	d.chooses(t, ByRegion, "North America")
	fits("of both", func(o *collection.Object) bool { return spring(o) && west(o) })
	d.chooses(t, ByFamily, "Pendulum")
	fits("of either family", func(o *collection.Object) bool { return (spring(o) || o.Family == "pendulum") && west(o) })
	d.chooses(t, ByFamily, "Pendulum", "Spring-driven")
	fits("of one part of the world", west)
	d.ClearChoices()
	d.chooses(t, ByCentury, "Not known")
	fits("undated", func(o *collection.Object) bool { return !o.Dated })
	d.chooses(t, ByMuseum, "Rijksmuseum")
	fits("undated in one museum", func(o *collection.Object) bool { return !o.Dated && o.Museum == "Rijksmuseum" })
	d.ClearChoices()

	page := d.TheChoices()
	for p := range Parts {
		sum := 0
		for i, o := range page.Of[p] {
			sum += o.Count
			same(t, o.Name+" is not chosen", o.On, false)
			same(t, o.Name+"'s place", o.At, i)
		}
		want := len(d.Collection.Objects.All())
		if p == ByMuseum {
			want = len(d.Collection.Objects.Where(func(o *collection.Object) bool { return o.Museum != "" }))
		}
		same(t, "the numbers of a heading", sum, want)
	}
	same(t, "the way to every museum", page.All, "All 33")
	same(t, "the centuries go on", page.Of[ByCentury][0].Name+" to "+page.Of[ByCentury][len(page.Of[ByCentury])-1].Name, "BC to Not known")
}

// FR-024: the choices are said in words, more than two of a heading by their number; the button
// says how many fit.
func TestTheChoicesInWords(t *testing.T) {
	t.Parallel()
	d := opened()
	d.chooses(t, ByFamily, "Pendulum", "Spring-driven")
	d.chooses(t, ByRegion, "Western Europe")
	d.chooses(t, ByCentury, "17th", "18th")
	d.chooses(t, ByMuseum, "J. Paul Getty Museum", "Rijksmuseum")
	same(t, "the button", d.TheChoices().Show, "Show the 23 objects")
	d.SeeObjects(TheChosen)
	same(t, "in words", d.TheObjects().Said, "23 objects: Pendulum or Spring-driven; Western Europe; 17th century or 18th century; Rijksmuseum or J. Paul Getty Museum.")
	d.ClearChoices()
	d.chooses(t, ByRegion, "Western Europe", "Japan", "China")
	d.chooses(t, ByCentury, "BC", "Not known")
	same(t, "what a page is called", d.keptAs(), "Objects: any of 3 parts of the world; BC or date not known")
	d.ClearChoices()
	d.chooses(t, ByMuseum, "Wells Cathedral")
	same(t, "one", d.TheChoices().Show, "Show the one object")
	same(t, "of one", d.TheObjects().Said, "1 object: Wells Cathedral.")
}

// keptAs is what the page is kept under.
func (d desk) keptAs() string {
	d.Keep()
	rows, _ := d.Bookmarks()
	return rows[0].Name
}

// FR-025: where nothing fits it is said with the choices, which are kept; clearing them lists
// every object.
func TestNoObjectFits(t *testing.T) {
	t.Parallel()
	d := opened()
	d.StartChoosing()
	d.chooses(t, ByFamily, "Atomic")
	d.chooses(t, ByCentury, "15th")
	same(t, "the button", d.TheChoices().Show, "No object fits")
	d.SeeObjects(TheChosen)
	page := d.TheObjects()
	same(t, "none", len(page.Of), 0)
	same(t, "it is said", strings.HasPrefix(page.None, "No object fits: Atomic; 15th century. "), true)
	d.StartChoosing()
	on := 0
	for p := range Parts {
		for _, o := range d.TheChoices().Of[p] {
			if o.On {
				on++
			}
		}
	}
	same(t, "the choices are kept", on, 2)
	d.SeeObjects(TheChosen)
	d.ClearChoices()
	same(t, "every object again", len(d.TheObjects().Of), len(d.Collection.Objects.All()))
}
