package application_test

import (
	"strings"
	"testing"

	. "chronarium/internal/application"
)

// watches are the objects of the approved drawing.
var watches = []string{"rijksmuseum-bk-nm-7299", "rijksmuseum-bk-vbr-356", "the-metropolitan-museum-17-101-69a-c"}

// comparing is a desk with some objects side by side.
func comparing(ids ...string) desk {
	d := opened()
	for _, id := range ids {
		d.SeeObject(id)
		d.StartCompare()
	}
	return d
}

func besides(d desk) string {
	var ids []string
	for _, o := range d.TheCompare(NothingAsked).Of {
		ids = append(ids, o.ID)
	}
	return strings.Join(ids, " ")
}

// FR-029, FR-005: three objects in the rows of the one order, "not known" where a record has
// nothing.
func TestSideBySide(t *testing.T) {
	t.Parallel()
	d := comparing(watches...)
	h := d.Head()
	same(t, "the title", h.Title, "Side by side")
	same(t, "the credit", h.Credit, "Figures: each museum's record, CC0. Each photograph is credited on its object's page.")
	of := d.TheCompare(NothingAsked)
	var got []string
	for _, r := range of.Rows {
		got = append(got, r.Name+": "+strings.Join(r.Cells, " | "))
		same(t, r.Name+" has no sign", r.Differs, false)
	}
	same(t, "the rows", strings.Join(got, "\n"), strings.Join([]string{
		"Date: c. 1725 | 1728 | ca. 1812\u201313",
		"Made in: Amsterdam | Amsterdam | not known",
		"Maker: jeweler: attributed to Thauvet Beslay, Amsterdam; clockmaker: Clarke & Dunster, Amsterdam | jeweler: Pierre Daniel Bellanger, Amsterdam; clockmaker: Andries Vermeulen, Amsterdam | Watchmaker: George Prior",
		"Family: Spring-driven | Spring-driven | Spring-driven",
		"Materials: gold (metal) | gold (metal); glass (material) | Gold, enamel",
		"Size: diameter 5.5 cm | height 3 cm x diameter 5.1 cm x weight 158 g | Diameter: 1 7/8 in. (4.8 cm)",
		"Museum: Rijksmuseum | Rijksmuseum | The Metropolitan Museum of Art",
	}, "\n"))
	same(t, "no room for more", of.More, false)
	same(t, "one can go", of.Fewer, true)
	same(t, "nothing is asked", of.Asks, "")
	same(t, "what a bookmark says", d.Keep() != "", true)
	rows, _ := d.Bookmarks()
	same(t, "its name", rows[0].Name, "Compared: Repeating Watch, Dumb Repeating Watch and Repeating watch")
	same(t, "it is about no one thing", d.HasNotes(), false)
}

// FR-029: a fourth takes the place of the one that has stood there longest; one that stands
// there stays; one is changed, taken out and added.
func TestChangingWhatIsSideBySide(t *testing.T) {
	t.Parallel()
	d := comparing(append(watches, watches[2], longcase)...)
	same(t, "the fourth", besides(d), strings.Join([]string{watches[1], watches[2], longcase}, " "))
	same(t, "the question of a change", d.TheCompare(WhichChanges).Asks, "Which one gives way? Tap it.")
	same(t, "the question of what goes", d.TheCompare(WhichGoes).Asks, "Which one goes? Tap it.")
	d.PickFor(0)
	same(t, "what is asked", d.ThePick().Asks, "Which object takes the place of Dumb Repeating Watch?")
	same(t, "its title", d.Head().Title, "Pick an object")
	d.PickedObject(watches[0])
	same(t, "changed", besides(d), strings.Join([]string{watches[0], watches[2], longcase}, " "))
	d.TakeOut(1)
	d.PickFor(MostBeside)
	same(t, "one more", d.ThePick().Asks, "Which object stands beside Repeating Watch and Longcase clock?")
	d.PickedObject(watches[1])
	same(t, "added", besides(d), strings.Join([]string{watches[0], longcase, watches[1]}, " "))
	d.PickFor(0)
	d.PickedObject(longcase)
	same(t, "one that is there", besides(d), strings.Join([]string{watches[0], longcase, watches[1]}, " "))
	d.PickFor(1)
	d.First()
	same(t, "List leads back to them", d.Page().Collection.View, SideBySide)
	d.TakeOut(0)
	d.TakeOut(0)
	same(t, "the last cannot go", d.TheCompare(NothingAsked).Fewer, false)
	before := d.Page()
	d.Move(1)
	same(t, "no arrows", d.Page(), before)
	d.First()
	same(t, "List", d.Page().Collection.View, AllObjects)
}

// FR-029: every object that does not stand there can be picked, under its family; the list opens
// at the family of what is compared.
func TestWhatThereIsToPick(t *testing.T) {
	t.Parallel()
	d := comparing(watches[0], watches[1])
	d.PickFor(MostBeside)
	of := d.ThePick()
	same(t, "all of the others", len(of.Of), len(d.Collection.Objects.All())-2)
	for _, c := range of.Of {
		if c.ID == watches[0] || c.ID == watches[1] {
			t.Errorf("%s can be picked twice", c.ID)
		}
	}
	first := -1
	for _, f := range of.Families {
		same(t, f.Name+" stands after the one before", f.First > first, true)
		first = f.First
		o := d.Collection.Objects.One(of.Of[f.First].ID)
		same(t, "its first", d.Collection.Families.One(o.Family).Name, f.Name)
	}
	same(t, "it opens at", d.Collection.Objects.One(of.Of[of.First].ID).Family, d.Collection.Objects.One(watches[0]).Family)
	same(t, "what a bookmark says", d.Keep() != "", true)
	rows, _ := d.Bookmarks()
	same(t, "its name", rows[0].Name, "Pick an object to compare")
}

// What has no room beside others says where the rest is.
func TestALongRecordSideBySide(t *testing.T) {
	t.Parallel()
	d := opened()
	const rest = "\u2026 (the rest is on its page)"
	cut := 0
	for _, o := range d.Collection.Objects.All() {
		d.SeeObject(o.ID)
		d.StartCompare()
		for _, r := range d.TheCompare(NothingAsked).Rows {
			if c, short := strings.CutSuffix(r.Cells[len(r.Cells)-1], rest); short {
				cut++
				of := map[string]string{"Maker": o.Maker, "Size": o.Size, "Materials": o.Materials, "Made in": o.Place, "Museum": o.Museum, "Date": o.Date}[r.Name]
				same(t, o.ID+" starts as its record does", strings.HasPrefix(strings.Join(strings.Fields(of), " "), c), true)
			}
		}
	}
	same(t, "some are cut", cut > 0, true)
}

// FR-003: records of other licences are not said to have one.
func TestTheCreditOfSeveralRecords(t *testing.T) {
	t.Parallel()
	d := opened()
	none, other := "", ""
	for _, o := range d.Collection.Objects.All() {
		if o.Record == "" {
			none = o.ID
		} else if o.Record != "CC0" {
			other = o.ID
		}
	}
	const plain = "Figures: each museum's record. Each photograph is credited on its object's page."
	same(t, "one with none", comparing(none).Head().Credit, plain)
	same(t, "beside one with one", comparing(none, longcase).Head().Credit, plain)
	if other != "" {
		same(t, "two licences", comparing(other, longcase).Head().Credit, plain)
	}
}

// FR-006: a page kept from before that names what is no longer there shows those that are; with
// none of them it shows the families.
func TestAKeptComparison(t *testing.T) {
	t.Parallel()
	const far = 9
	d := opened(
		Page{Subject: Collection, Collection: CollectionAt{View: SideBySide, Beside: [MostBeside]string{"none", longcase, longcase}, Place: far}},
		Page{Subject: Collection, Collection: CollectionAt{View: PickObject, Beside: [MostBeside]string{"none"}, Place: -far}},
	)
	d.Return(1)
	same(t, "none of them", d.Page().Collection.View, Families)
	d.Return(0)
	same(t, "the one there is", besides(d), longcase)
	same(t, "in its first place", d.Page().Collection.Beside[0], longcase)
	same(t, "a place there is", d.Page().Collection.Place, 1)
}
