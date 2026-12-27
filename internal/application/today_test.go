package application_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/outlines"
	commonkit "remarkablepro-common/testkit"

	. "chronarium/internal/application"
	"chronarium/internal/domain/collection"
	"chronarium/internal/domain/mechanisms"
	"chronarium/internal/domain/past"
	"chronarium/internal/domain/people"
	"chronarium/internal/domain/principles"
	"chronarium/testkit"
)

// over is a desk with these objects and nothing else.
func over(own *testkit.Own, all ...collection.Object) *Desk {
	return Open(Sources{Collection: collection.New(nil, nil, all), Mechanisms: mechanisms.New(nil, nil), Past: past.New(nil), People: people.New(nil, nil), Principles: principles.New(nil, nil)},
		own.Kept(), &commonkit.Kept[atlas.State[Page]]{}, &commonkit.Notebooks[string]{}, &commonkit.Log{})
}

// told is an object of which enough is told for it to have its day.
func told(id string) collection.Object {
	return collection.Object{ID: id, Name: id, Strong: true, Picture: &cited.Picture{}, Words: &cited.Words{Sentences: []string{strings.Repeat("It keeps time well. ", 8)}}}
}

// FR-019: every object with a strong photograph and enough told comes once before any comes
// twice, whatever the clock says; a date gives the same one on every start.
func TestTheObjectOfTheDay(t *testing.T) {
	t.Parallel()
	const least = 40
	for _, start := range []dates.Date{testkit.Today, {Year: 1969, Month: time.November, Day: 3}, {Year: 1, Month: time.January, Day: 1}, {}} {
		d := opened()
		able := map[string]bool{}
		for _, o := range d.Collection.Objects.All() {
			if o.Strong && o.Words != nil && len([]rune(strings.Join(o.Words.Sentences, " "))) >= 120 && len([]rune(o.Words.Sentences[0])) <= 250 {
				able[o.ID] = true
			}
		}
		same(t, "enough of them for weeks", len(able) >= least, true)
		seen := map[string]bool{}
		for n := range len(able) {
			d.own.Day = start.AddDays(n)
			of := d.TheFront().Day
			if again := d.TheFront().Day; again.ID != of.ID {
				t.Fatalf("%v has %s and %s", d.own.Day, of.ID, again.ID)
			}
			if !able[of.ID] || seen[of.ID] {
				t.Fatalf("%v: %q cannot come or comes again", d.own.Day, of.ID)
			}
			seen[of.ID] = true
			same(t, "what is said of it", of.Name != "" && of.Date != "" && of.Museum != "" && len(of.Told) > 0, true)
		}
		same(t, "how many came", len(seen), len(able))
	}
}

// FR-019: however many there are, each has its day before any has a second.
func TestEachHasItsDay(t *testing.T) {
	t.Parallel()
	const most = 40
	var all []collection.Object
	for n := 1; n <= most; n++ {
		all = append(all, told(fmt.Sprint(n)))
		own, seen := testkit.NewOwn(), map[string]bool{}
		d := over(own, all...)
		for range n {
			seen[d.TheFront().Day.ID] = true
			own.Day = own.Day.AddDays(1)
		}
		same(t, "how many came", len(seen), n)
	}
}

// FR-005, FR-019: what is told of it; a name with a better known one in brackets has that first;
// where no object has all it takes there is none.
func TestWhatIsToldOfTheDay(t *testing.T) {
	t.Parallel()
	o := told("a")
	o.Name, o.Date = "Table Watch (Somebody's Watch)", "1530"
	of := over(testkit.NewOwn(), o).TheFront().Day
	same(t, "its names", of.Name+", "+of.Under, "Somebody's Watch, Table Watch")
	same(t, "its date and its museum", of.Date+", "+of.Museum, "1530, "+NotKnown)
	o.Name = "Longcase clock (regulator)"
	of = over(testkit.NewOwn(), o).TheFront().Day
	same(t, "a name with a remark", of.Name+of.Under, o.Name)
	for what, less := range map[string]func(*collection.Object){
		"with a weak photograph": func(o *collection.Object) { o.Strong = false },
		"with none":              func(o *collection.Object) { o.Picture = nil },
		"with no words":          func(o *collection.Object) { o.Words = nil },
		"with little told":       func(o *collection.Object) { o.Words = &cited.Words{Sentences: []string{"It is old."}} },
		"with a long start":      func(o *collection.Object) { o.Words = &cited.Words{Sentences: []string{strings.Repeat("a", 251)}} },
	} {
		bad := told("a")
		less(&bad)
		same(t, what, over(testkit.NewOwn(), bad).TheFront().Day.ID, "")
	}
}

// FR-001: the drawings of the tiles are made of what is built in; a person whose years are not
// both known is left out.
func TestWhatTheTilesShow(t *testing.T) {
	t.Parallel()
	d := opened()
	of := d.TheFront()
	for _, id := range of.Objects {
		same(t, id, d.Collection.Objects.One(id) != nil, true)
	}
	for _, w := range []outlines.Works{of.Hanging, of.Lying, of.Train} {
		same(t, "a mechanism is drawn", len(w.Stage.Parts) > 0 && w.Box != [4]float64{}, true)
	}
	same(t, "a mark for each moment", len(of.Years), len(d.Past.All()))
	same(t, "the lives", fmt.Sprint(of.Lives), "[{Huygens 1629 1695} {Tompion 1639 1713} {Harrison 1693 1776} {Breguet 1747 1823}]")
	from := d.Sources
	from.People = people.New([]people.Person{{ID: "huygens", Life: "born 1629"}}, nil)
	same(t, "with half a life", len(Open(from, d.own.Kept(), d.kept, d.books, d.log).TheFront().Lives), 0)
	none := over(testkit.NewOwn()).TheFront()
	same(t, "with nothing built in", len(none.Lives)+len(none.Years)+len(none.Lying.Stage.Parts), 0)
}
