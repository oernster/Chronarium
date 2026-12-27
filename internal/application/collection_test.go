package application_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"

	. "chronarium/internal/application"
	"chronarium/internal/domain/collection"
	"chronarium/testkit"
)

// holding is a desk over a small collection, for what the one built in has no case of.
func holding(families []collection.Family, kinds []collection.Kind, objects ...collection.Object) *Desk {
	from := testkit.Sources()
	from.Collection = collection.New(families, kinds, objects)
	return Open(from, testkit.NewOwn().Kept(), &commonkit.Kept[atlas.State[Page]]{}, &commonkit.Notebooks[string]{}, &commonkit.Log{})
}

// FR-020: every family is on the page with what keeps its time; its numbers are those counted
// one by one; one with no object counts none and has the photograph of its first kind.
func TestTheFamilies(t *testing.T) {
	t.Parallel()
	d := opened()
	page := d.TheCollection()
	same(t, "the families", len(page.Of), len(d.Collection.Families.All()))
	same(t, "all the kinds", page.Kinds, fmt.Sprintf("%d kinds", len(d.Collection.Kinds.All())))
	same(t, "all the objects", page.Objects, fmt.Sprintf("%d objects", len(d.Collection.Objects.All())))
	for i, f := range d.Collection.Families.All() {
		kinds, objects := 0, 0
		for _, k := range d.Collection.Kinds.All() {
			if k.Family == f.ID {
				kinds++
			}
		}
		for _, o := range d.Collection.Objects.All() {
			if o.Family == f.ID {
				objects++
			}
		}
		want := ClockCard{At: i, Photo: f.Object, Name: f.Name, Keeps: f.Keeps, Count: fmt.Sprintf("%d kinds", kinds)}
		if objects > 0 {
			want.Count += fmt.Sprintf(", %d objects", objects)
		} else {
			want.Photo = "kind-" + d.Collection.KindsOf(f.ID)[0].ID
		}
		same(t, f.ID, page.Of[i], want)
		same(t, f.ID+" has a photograph where it has an object", f.Object != "", objects > 0)
	}
}

// FR-020: a tap on a family lists its kinds; every kind is reached from one family alone.
func TestEveryKindIsReachedFromOneFamily(t *testing.T) {
	t.Parallel()
	d := opened()
	reached := map[int]int{}
	for i, f := range d.Collection.Families.All() {
		d.SeeFamilyAt(i)
		page := d.TheFamily()
		same(t, "the family", page.ID+d.Head().Title, f.ID+f.Name)
		same(t, "what keeps its time", page.Keeps, f.Keeps)
		for _, k := range page.Of {
			reached[k.At]++
		}
	}
	for i, k := range d.Collection.Kinds.All() {
		same(t, k.ID, reached[i], 1)
	}
}

// FR-020, FR-022: every kind of every family has a photograph and words under it: how many objects
// it has, else what is on the photograph. The objects of no one kind have a card where there are any.
func TestTheKindsOfAFamily(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, f := range d.Collection.Families.All() {
		d.SeeFamily(f.ID)
		page, held := d.TheFamily(), 0
		for _, c := range page.Of {
			k := d.Collection.Kinds.All()[c.At]
			mine := len(d.Collection.OfKind(k.ID))
			held += mine
			if mine > 0 {
				same(t, k.ID+" shows its object", c.Photo, k.Object)
				same(t, k.ID+" counts them", strings.HasPrefix(c.Count, fmt.Sprint(mine)+" object"), true)
				continue
			}
			same(t, k.ID+" is seen", k.Picture != nil && c.Photo == "kind-"+k.ID || k.Drawn && c.Photo == "" && c.Drawn == k.ID, true)
			same(t, k.ID+" says what is on it", c.Count != "" && c.Count == k.Shows, true)
			same(t, f.ID+" says why one has no number", page.Told != "", true)
		}
		all := len(d.Collection.OfFamily(f.ID))
		same(t, f.ID+" has a card of those of no kind", page.Loose.Name != "", all > held)
		same(t, f.ID+" has more than one of them", page.Many, all > held+1)
		same(t, f.ID+" counts its objects", page.Objects != "", all > 0)
	}
	same(t, "a family of none", d.TheFamily().Told, "There is no museum object of this family here.")
}

// FR-020, FR-027: a kind's card counts its objects and says what the one shown is where that is
// no original; the objects of no one kind are told of.
func TestAFamilysPage(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeFamily("flow")
	page := d.TheFamily()
	same(t, "its numbers", page.Kinds+", "+page.Objects+", "+page.All, "7 kinds, 23 objects, All 23 objects")
	same(t, "the first", page.Of[0].Count, "1 object, a reconstruction")
	same(t, "the rest", page.Loose.Name+": "+page.Loose.Count, "Kind not recorded: 5 objects")

	one := []collection.Family{{ID: "f", Name: "F"}}
	kind := []collection.Kind{{ID: "k", Name: "K", Family: "f", Object: "a"}}
	small := holding(one, kind, collection.Object{ID: "a", Family: "f", Kind: "k", Notice: "Model"}, collection.Object{ID: "b", Family: "f", Kind: "k"}, collection.Object{ID: "c", Family: "f", Name: "The one"})
	small.SeeFamily("f")
	page = small.TheFamily()
	same(t, "a model among others", page.Of[0].Count, "2 objects, a model shown")
	same(t, "one of no kind", page.Loose, ClockCard{At: 2, Photo: "c", Name: "The one", Count: "1 object"})

	small = holding(one, kind, collection.Object{ID: "a", Family: "f", Kind: "k"})
	small.SeeFamily("f")
	page = small.TheFamily()
	same(t, "one object", page.All+page.Told, "See the one object")
	small = holding(one, kind)
	small.SeeFamily("f")
	same(t, "no object", small.TheFamily().All, "")
}

// FR-002, FR-003, FR-012: each page of the subject has its heading and its credit; a kind alone
// has an article.
func TestWhatStandsRoundThem(t *testing.T) {
	t.Parallel()
	d := opened()
	const each, leads = " Each photograph is credited on its object's page.", " A tap on a photograph leads to its credit."
	for _, c := range []struct {
		see                    func()
		title, credit, article string
	}{
		{func() { d.Show(Collection) }, "Collection", "Kinds: Wikipedia, CC BY-SA 4.0." + leads, ""},
		{func() { d.SeeFamily("flow") }, "Flow", "Kinds: Wikipedia, CC BY-SA 4.0." + leads, ""},
		{func() { d.SeeKind("longcase") }, "Longcase clock", "Words: Wikipedia, CC BY-SA 4.0. Photograph: The Metropolitan Museum of Art, CC0.", d.Collection.Kinds.One("longcase").Article},
		{func() { d.SeeKind("tourbillon") }, "Tourbillon", "Words: Wikipedia, CC BY-SA 4.0. Photograph: Simon Schaller, Public domain.", d.Collection.Kinds.One("tourbillon").Article},
		{func() { d.SeeObjects(EveryObject) }, "Objects by date", "Names and dates: each museum's record." + each, ""},
		{func() { d.StartChoosing() }, "Choose", "Dates and museums: each museum's record. Families and parts of the world: set for this app.", ""},
	} {
		c.see()
		h := d.Head()
		same(t, "its title", h.Title, c.title)
		same(t, "its word", h.Kind, "Sources")
		same(t, "its credit", h.Credit, c.credit)
		same(t, "its article", d.Article(), c.article)
	}
}

// FR-003: a source with parts is credited by its first; a photograph whose maker nobody knows
// says that of its maker. One that the foot has no room for is credited under the photograph.
func TestTheCreditOfAKind(t *testing.T) {
	t.Parallel()
	d := opened()
	unknown := false
	for _, k := range d.Collection.Kinds.All() {
		d.SeeKind(k.ID)
		credit := d.Head().Credit + d.TheKind().Credit
		o := d.Collection.Objects.One(k.Object)
		if o != nil {
			same(t, k.ID+"'s photograph is credited once", strings.Count(credit, "Photograph: "), 1)
			same(t, k.ID+" names its licence", strings.HasSuffix(credit, ", "+o.Picture.Licence+"."), true)
		}
		if o != nil && o.Picture.Maker == NotKnown {
			unknown = true
			same(t, k.ID, strings.Contains(credit, "maker not known"), true)
		}
		for _, w := range k.Words {
			first, _, _ := strings.Cut(w.From.Name, ": ")
			same(t, k.ID+" names "+first, strings.Contains(credit, first), true)
			if w.From.Revision == 0 {
				same(t, k.ID+" leaves out the parts", strings.Contains(credit, w.From.Name+",") && strings.Contains(w.From.Name, ": "), false)
			}
		}
	}
	same(t, "one of them has a maker nobody knows", unknown, true)
}

// FR-004: what stands behind the subject names every source of the kinds, every museum, every
// licence of a photograph and what is not known.
func TestWhatStandsBehindTheCollection(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Collection)
	var said strings.Builder
	for _, p := range d.Figures().Body {
		said.WriteString(p.Text + "\n")
	}
	names := []string{"26 December 2026", "13 families", "47 have no date"}
	for _, k := range d.Collection.Kinds.All() {
		for _, w := range k.Words {
			names = append(names, strings.TrimPrefix(w.From.Name, cited.FromWiki))
		}
	}
	for _, o := range d.Collection.Objects.All() {
		names = append(names, o.Museum, o.Picture.Licence)
	}
	for _, n := range names {
		if !strings.Contains(said.String(), n) {
			t.Errorf("%q is not named", n)
		}
	}
	bare := holding(nil, nil, collection.Object{ID: "a"})
	bare.Show(Collection)
	last := ""
	for _, p := range bare.Figures().Body {
		last += p.Text
	}
	same(t, "an object with no photograph", strings.Contains(last, "Photographs are held of 0 of the objects."), true)
}

// FR-012: the arrows go round the families and round all the kinds, each once.
func TestTheArrowsGoRound(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeFamily("flow")
	d.Move(1)
	same(t, "the family after", d.Page().Collection.Family, "combustion")
	d.Move(-1)
	same(t, "and back", d.Page().Collection.Family, "flow")

	d.SeeKind("longcase")
	seen := map[string]bool{}
	for range d.Collection.Kinds.All() {
		seen[d.Page().Collection.Kind] = true
		d.Move(1)
	}
	same(t, "the kinds seen", len(seen), len(d.Collection.Kinds.All()))
	same(t, "and round", d.Page().Collection.Kind, "longcase")
	d.Move(-1)
	d.Move(1)
	same(t, "back and on", d.Page().Collection.Kind, "longcase")
}

// FR-006, FR-009: from each page the way back goes to the page over it, the list as it was left.
func TestTheWayBack(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeKind("longcase")
	d.First()
	same(t, "a kind's", d.Page().Collection.View, OneFamily)
	same(t, "its family", d.Page().Collection.Family, "pendulum")
	d.First()
	same(t, "a family's", d.Page().Collection.View, Families)
	d.SeeKind("longcase")
	d.SeeObjects(OfAKind)
	d.SeeObjectAt(0)
	d.First()
	same(t, "an object's", d.Page().Collection.Among, Among{OfAKind, "longcase"})
	same(t, "is the list", d.Page().Collection.View, AllObjects)
	d.StartChoosing()
	d.First()
	same(t, "the choices'", d.Page().Collection.View, AllObjects)
	d.First()
	same(t, "the list's", d.Page().Collection.View, Families)
}

// FR-006: a page kept is called by what it shows; a list by what it is of. One of what is no
// longer held lists what is chosen, without what no object has.
func TestTheCollectionsBookmarks(t *testing.T) {
	t.Parallel()
	d := opened()
	keep := func(see func()) {
		see()
		same(t, "keeping", d.Keep(), atlas.NoteKept)
	}
	keep(func() { d.SeeFamily("flow") })
	keep(func() { d.SeeObjects(OfAFamily) })
	keep(func() { d.SeeKind("longcase") })
	keep(func() { d.SeeObjects(OfAKind) })
	keep(func() { d.SeeObjects(EveryObject) })
	keep(d.StartChoosing)
	rows, _ := opened(d.kept.State.Bookmarks...).Bookmarks()
	for i, want := range []string{"Choosing objects", "Objects by date", "Objects: the kind Longcase clock", "Longcase clock", "Objects: the family Flow", "Flow"} {
		same(t, "a name", rows[i].Name, want)
	}

	for _, bad := range []Among{{Listing: 17}, {Listing: -1}, {Listing: OfAFamily, ID: "none"}, {Listing: OfAKind, ID: "tourbillon"}} {
		d := opened(Page{Subject: Collection, Collection: CollectionAt{View: AllObjects, Among: bad, Choice: Choice{Families: "flow\nnone", Centuries: "99th"}}})
		d.Return(0)
		same(t, "a list of nothing", d.Page().Collection.Among, Among{})
		same(t, "a choice of nothing", d.Page().Collection.Choice, Choice{Families: "flow"})
		same(t, "what is left", len(d.TheObjects().Of), 23)
	}
}

// FR-016: the notes of a kind are its own; a list has none.
func TestWhatACollectionPageIsAbout(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeKind("longcase")
	same(t, "a kind has notes", d.NotesLabel(), atlas.NotesTitle)
	n := d.Write()
	n.Down(ink.Point{X: 100, Y: 100}, surface.Plain)
	n.Moved(ink.Point{X: 300, Y: 300}, surface.Plain)
	n.Up()
	n.Saved(n.Saving()())
	d.Wrote()
	kept, err := d.books.Read("kind/longcase")
	same(t, "written under its key", err == nil && kept.Written() == 1, true)
	same(t, "in the list of notes", d.Notes()[0].Name+", "+d.Notes()[0].Sort, "Longcase clock, Kind of clock")
	d.SeeFamily("flow")
	same(t, "a family has none", d.NotesLabel(), "")
}

// FR-014: every family and every kind is found by its name, a kind by every other name it goes by.
func TestFindingAKind(t *testing.T) {
	t.Parallel()
	d := opened()
	finds := func(typed, name string, want CollectionAt) {
		t.Helper()
		found := d.Find(typed)
		i := slices.IndexFunc(found.Rows, func(r atlas.Listed) bool { return r.Name == name && strings.HasPrefix(r.Under, "Collection: a ") })
		if i < 0 {
			t.Errorf("%q does not find %s", typed, name)
			return
		}
		d.Look(found.Rows[i].At)
		got := d.Page().Collection
		same(t, "it opens", CollectionAt{View: got.View, Family: got.Family, Kind: got.Kind}, want)
	}
	for _, f := range d.Collection.Families.All() {
		d = opened()
		finds(f.Name, f.Name, CollectionAt{View: OneFamily, Family: f.ID})
	}
	for _, k := range d.Collection.Kinds.All() {
		for _, name := range append([]string{k.Name}, k.Also...) {
			d = opened()
			finds(name, k.Name, CollectionAt{View: OneKind, Kind: k.ID})
		}
	}
}

// words are some sentences from a source.
func words(sentences ...string) cited.Words { return cited.Words{Sentences: sentences} }
