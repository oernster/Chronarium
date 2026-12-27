package application_test

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"

	. "chronarium/internal/application"
	"chronarium/internal/domain/collection"
	"chronarium/testkit"
)

// longcase is the object of the approved drawing.
const longcase = "rijksmuseum-bk-16671"

// record is what an object's page says in its rows.
func record(of ObjectPage) string {
	var rows []string
	for _, r := range of.Rows {
		rows = append(rows, r.Label+": "+r.Value)
	}
	return strings.Join(rows, " | ")
}

// FR-026, FR-005, FR-003: an object's page has its museum's record in one order, its words whole
// with whoever gives each and the ways to its kind and that kind's mechanisms.
func TestAnObject(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeObject(longcase)
	of, o := d.TheObject(), d.Collection.Objects.One(longcase)
	same(t, "its record", record(of), "Maker: Balthazar Lieutaud, Paris | Date: c. 1760 - c. 1765 | Made in: Paris | Materials: bronze (metal); wood (plant material); rosewood (wood); softwood; glass (material); oak (wood) | Size: height 242.5 cm x width 62 cm x depth 32 cm | Museum: Rijksmuseum | Its number: BK-16671")
	same(t, "its words", slices.Equal(of.Words, o.Words.Sentences), true)
	same(t, "a photograph and no notice", of.Held && of.Notice == "", true)
	same(t, "it leads to", strings.Join(of.Also, ", "), "Longcase clock, Anchor escapement")
	h := d.Head()
	same(t, "its heading", h.Title, "Longcase clock")
	same(t, "its credit", h.Credit, "Words and record: Rijksmuseum, CC0. Photograph: Rijksmuseum, Amsterdam, Public domain.")
	same(t, "no article", d.Article(), "")
	d.Keep()
	rows, _ := d.Bookmarks()
	same(t, "a kept page's name", rows[0].Name, "Longcase clock")
	d.SeeFromObject(1)
	same(t, "to the mechanism", d.Page().Mechanisms.Mechanism, "anchor_escapement")
	d.SeeObject(longcase)
	d.SeeFromObject(0)
	same(t, "to the kind", d.Page().Collection.View == OneKind && d.Page().Collection.Kind == "longcase", true)
}

// FR-005: of every object each row is there, "not known" where its record has nothing.
func TestWhatNoRecordHas(t *testing.T) {
	t.Parallel()
	d := opened()
	of := d.Collection.Objects.All()
	for i := range of {
		o := &of[i]
		d.SeeObject(o.ID)
		page := d.TheObject()
		rows := page.Rows[len(page.Rows)-7:]
		for n, v := range []string{o.Maker, o.Date, o.Place, o.Materials, o.Size, o.Museum, o.Number} {
			if v == "" {
				v = NotKnown
			}
			same(t, o.ID+" "+rows[n].Label, rows[n].Value, v)
		}
		same(t, o.ID+" says all of its name", d.Head().Title == o.Name || page.Rows[0].Value == o.Name, true)
		same(t, o.ID+" leads somewhere", len(page.Also) > 0, true)
		for n := range page.Also { // each way opens a page that is there
			d.SeeObject(o.ID)
			d.SeeFromObject(n)
			at := d.Page()
			open := at.Collection.View == OneKind && d.Collection.Kinds.One(at.Collection.Kind) != nil || at.Collection.View == OneFamily && d.Collection.Families.One(at.Collection.Family) != nil
			if at.Subject == Mechanisms {
				open = d.Mechanisms.One(at.Mechanisms.Mechanism) != nil
			} else if at.Subject == People {
				open = d.People.People.One(at.People.Person) != nil
			}
			same(t, o.ID+" to "+page.Also[n], open, true)
		}
	}
}

// FR-027: what is no original says so on its page, in Find and among those to pick; nothing else
// does.
func TestWhatIsNoOriginal(t *testing.T) {
	t.Parallel()
	d := opened()
	words := map[string]int{}
	for _, o := range d.Collection.Objects.All() {
		d.SeeObject(o.ID)
		same(t, o.ID, d.TheObject().Notice, o.Notice)
		copied := slices.ContainsFunc([]string{"replica", "reconstruction", "patent model", "drawing"}, func(is string) bool { return strings.HasPrefix(o.Is, is) })
		same(t, o.ID+" has a word", copied && o.Notice == "", false)
		if o.Notice == "" {
			continue
		}
		words[o.Notice]++
		found := false
		for _, r := range d.Find(o.Name).Rows {
			found = found || strings.HasPrefix(r.Under, o.Notice+". ")
		}
		same(t, o.ID+" is found with it", found, true)
	}
	for _, w := range []string{"Replica", "Reconstruction", "Model", "Drawing"} {
		same(t, "one is a "+w, words[w] > 0, true)
	}
}

// writes draws a line in the notebook of what is showing, which is kept under a key.
func (d desk) writes(t *testing.T, key string) {
	t.Helper()
	n := d.Write()
	n.Down(ink.Point{X: 100, Y: 100}, surface.Plain)
	n.Moved(ink.Point{X: 300, Y: 300}, surface.Plain)
	n.Up()
	n.Saved(n.Saving()())
	d.Wrote()
	kept, err := d.books.Read(key)
	same(t, "written under "+key, err == nil && kept.Written() == 1, true)
}

// FR-016, FR-026: a person who made an object is led to; its notebook is kept under its ID.
func TestAnObjectOfAKnownMaker(t *testing.T) {
	t.Parallel()
	d := opened()
	made := d.Collection.By("harrison")
	d.SeeObject(made[0].ID)
	also := d.TheObject().Also
	same(t, "its maker", also[len(also)-1], "John Harrison")
	d.SeeFromObject(len(also) - 1)
	same(t, "opens his page", d.Page().People.Person, "harrison")
	d.SeeObject(longcase)
	d.writes(t, "object/"+longcase)
	same(t, "its name among the notes", d.Notes()[0].Name, "Longcase clock")
}

// FR-026: the arrows go round the objects by date and come back to the first; List leads to all
// of them.
func TestTheNextObject(t *testing.T) {
	t.Parallel()
	d := opened()
	of := d.Collection.Objects.All()
	d.SeeObject(of[len(of)-1].ID)
	d.Move(1)
	same(t, "after the last", d.Page().Collection.Object, of[0].ID)
	d.Move(-1)
	same(t, "before the first", d.Page().Collection.Object, of[len(of)-1].ID)
	d.First()
	same(t, "its list", d.Page().Collection.View, AllObjects)

	const kind = "longcase"
	some := d.Collection.OfKind(kind)
	d.SeeKind(kind)
	d.SeeObjects(OfAKind)
	d.SeeObject(some[len(some)-1].ID)
	d.Move(1)
	same(t, "after the last of a list", d.Page().Collection.Object, some[0].ID)
	d.Move(-1)
	same(t, "before its first", d.Page().Collection.Object, some[len(some)-1].ID)
	for _, o := range of {
		if o.Kind != kind {
			d.SeeObject(o.ID)
			d.Move(1)
			same(t, "after one outside the list", d.Page().Collection.Object, d.Collection.Objects.Beside(o.ID, 1))
			break
		}
	}
	d.SeeObject(of[0].ID)
	d.Contents()
	d.Show(Collection)
	same(t, "from its tile", d.Page().Collection.View, Families)
}

// FR-028: no page of an object says that it can be seen.
func TestNothingSaysOnDisplay(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, o := range d.Collection.Objects.All() {
		d.SeeObject(o.ID)
		for _, r := range d.TheObject().Rows {
			if strings.Contains(strings.ToLower(r.Label), "display") || strings.Contains(strings.ToLower(r.Label), "on view") {
				t.Errorf("%s has a row %q", o.ID, r.Label)
			}
		}
		if c := strings.ToLower(d.Head().Credit); strings.Contains(c, "display") || strings.Contains(c, "on view") {
			t.Errorf("%s is credited %q", o.ID, c)
		}
	}
}

// FR-014: an object is found by its name, by its maker and by its museum's number; Breguet's name
// leads to him and to what he made.
func TestObjectsAreFound(t *testing.T) {
	t.Parallel()
	d := opened()
	under := func(typed string) (names []string) {
		for _, r := range d.Find(typed).Rows {
			names = append(names, r.Name)
		}
		return names
	}
	found := under("breg")
	same(t, "him", slices.ContainsFunc(found, func(n string) bool { return strings.Contains(n, "Breguet") }), true)
	for _, o := range d.Collection.By("breguet") {
		same(t, "his "+o.Name, slices.ContainsFunc(found, func(n string) bool { return strings.HasPrefix(o.Name, strings.TrimSuffix(n, "\u2026")) }), true)
	}
	rows := d.Find("BK-16671").Rows
	same(t, "by a number", len(rows) == 1 && rows[0].Name == "Longcase clock" && rows[0].Under == "c. 1760 - c. 1765, Rijksmuseum", true)
	d.Look(rows[0].At)
	same(t, "opens it", d.Page().Collection.Object, longcase)
	same(t, "by whom its record names", slices.Contains(under("lieutaud"), "Longcase clock"), true)
}

// A name with no room is cut between words with a sign that it goes on; the page has all of it.
func TestALongName(t *testing.T) {
	t.Parallel()
	long := "Astronomical clock of the kind that stood in one place, for a very long time"
	d := over(testkit.NewOwn(), collection.Object{ID: "a", Name: long})
	d.SeeObject("a")
	same(t, "the head", d.Head().Title, "Astronomical clock of the kind that stood\u2026")
	d = over(testkit.NewOwn(), collection.Object{ID: "a", Name: "Astronomical clock of the kinds, that never stood"})
	d.SeeObject("a")
	title := d.Head().Title
	same(t, "with no comma before the sign", strings.Contains(title, ",\u2026"), false)
	same(t, "no longer than there is room for", utf8.RuneCountInString(title) <= 42, true)
}
