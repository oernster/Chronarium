package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/cited"

	. "chronarium/internal/application"
	"chronarium/internal/domain/collection"
)

// kindPage shows a kind and answers its page.
func (d desk) kindPage(id string) KindPage {
	d.SeeKind(id)
	return d.TheKind()
}

// FR-021: the page of the longcase clock is that of its drawing; every way from it opens.
func TestTheLongcaseClock(t *testing.T) {
	t.Parallel()
	d := opened()
	page := d.kindPage("longcase")
	same(t, "the object shown", page.Shown.Name+", "+page.Maker+", "+page.Shown.Date, "The Graves Tompion, Thomas Tompion, "+d.Collection.Objects.One(page.Shown.ID).Date)
	if want := []Fact{{"Driven by", "a falling weight"}, {"Time kept by", "a pendulum"}, {"First known", "by 1680"}}; !slices.Equal(page.Facts, want) {
		t.Errorf("its facts are %v", page.Facts)
	}
	same(t, "what says when it is first known stands third", strings.HasSuffix(page.Words[2], "had made the first longcase clocks by 1680."), true)
	same(t, "how many", page.Here+"; "+page.All, "17 objects of this kind here, by their first year; All 17 objects")
	same(t, "the others", len(page.Others), 16)
	same(t, "it can be read about", page.Reads, true)
	want := []string{"Anchor escapement", "Robert Hooke", "Thomas Tompion"}
	if !slices.Equal(page.Also, want) {
		t.Fatalf("it leads to %q", page.Also)
	}
	for i, name := range want {
		d.SeeKind("longcase")
		d.SeeFromKind(i)
		p := d.Page()
		if i == 0 {
			same(t, name, d.Mechanisms.One(p.Mechanisms.Mechanism).Name, name)
			same(t, "its subject", p.Subject, Mechanisms)
			continue
		}
		same(t, name, d.People.People.One(p.People.Person).Name, name)
		same(t, "its subject", p.Subject, People)
	}
}

// FR-021: every kind tells something, says when it is first known of, shows an object of its own
// and leads to no page twice; all its objects are on it by their date.
func TestEveryKind(t *testing.T) {
	t.Parallel()
	d := opened()
	for i, k := range d.Collection.Kinds.All() {
		d.SeeKindAt(i)
		page := d.TheKind()
		same(t, "the kind", page.ID, k.ID)
		same(t, k.ID+" has words", len(page.Words) > 0, true)
		same(t, k.ID+" says when it is first known", page.Facts[len(page.Facts)-1].Label, "First known")
		mine := len(d.Collection.OfKind(k.ID))
		others := len(page.Others)
		if page.Shown.ID != "" {
			others++
		}
		same(t, k.ID+"'s objects", others, mine)
		for j, name := range page.Also {
			same(t, k.ID+" leads twice to "+name, slices.Contains(page.Also[:j], name), false)
		}
	}
}

// FR-022: a kind that no object is held of has its page, with a photograph of its own and no list.
func TestAKindWithNoObject(t *testing.T) {
	t.Parallel()
	page := opened().kindPage("tourbillon")
	same(t, "no object is shown", page.Shown, ObjectCard{})
	same(t, "its photograph", page.Photo+": "+page.Shows, "kind-tourbillon: its turning cage")
	same(t, "no list", page.All, "")
	same(t, "none beside it", len(page.Others), 0)
	same(t, "its words are there", len(page.Words) > 0, true)
}

// FR-005, FR-021: a kind that is research says so first; what no source says of a kind is left
// out. When it is first known is always there: "not known" where no source says.
func TestWhatIsNotKnownOfAKind(t *testing.T) {
	t.Parallel()
	same(t, "research", opened().kindPage("nuclear").Facts[0], Fact{"What it is", "research, not a clock in use"})
	d := holding(nil, []collection.Kind{{ID: "k", Object: "a", First: &collection.First{As: "1700"}}, {ID: "l"}},
		collection.Object{ID: "a", Kind: "k", Maker: "somebody of whom the record says a great deal", Notice: "Replica"},
		collection.Object{ID: "b", Kind: "k", Year: -1400, Dated: true}, collection.Object{ID: "c", Kind: "k", Year: 1725, Dated: true, Notice: "Model"}, collection.Object{ID: "d", Kind: "k"})
	d.SeeKind("k")
	page := d.TheKind()
	if !slices.Equal(page.Facts, []Fact{{"First known", "1700"}}) {
		t.Errorf("its facts are %v", page.Facts)
	}
	same(t, "a long maker is left to the object's page", page.Maker, "")
	same(t, "the one shown is a replica", page.Shown.Notice, "Replica")
	same(t, "with no article", page.Reads, false)
	want := []SmallCard{{At: 1, ID: "b", Year: "1400 BC"}, {At: 2, ID: "c", Year: "1725", Notice: "Model"}, {At: 3, ID: "d", Year: NotKnown}}
	if !slices.Equal(page.Others, want) {
		t.Errorf("the others are %v", page.Others)
	}
	d.SeeKind("l")
	same(t, "when it is first known", d.TheKind().Facts[0], Fact{"First known", NotKnown})
}

// FR-021: the sentence that says when a kind is first known stands after what the kind is;
// alone where nothing else is told.
func TestWhereTheFirstIsTold(t *testing.T) {
	t.Parallel()
	first := words("First.")
	told := words("What it is.")
	d := holding(nil, []collection.Kind{{ID: "k", First: &collection.First{Words: &first}}, {ID: "l", Words: []cited.Words{told, words("The rest.")}, First: &collection.First{Words: &first}}})
	d.SeeKind("k")
	same(t, "alone", strings.Join(d.TheKind().Words, " "), "First.")
	d.SeeKind("l")
	same(t, "after the first", strings.Join(d.TheKind().Words, " "), "What it is. First. The rest.")
}

// FR-021: the few that are shown are spread from the earliest to the latest, those with a strong
// photograph before the others where there are enough.
func TestSomeOfTheObjects(t *testing.T) {
	t.Parallel()
	ids := func(of []SmallCard) (out string) {
		for _, c := range of {
			out += c.ID
		}
		return out
	}
	page := KindPage{}
	for _, id := range "abcdefg" {
		page.Others = append(page.Others, SmallCard{ID: string(id), Strong: id != 'a' && id != 'd'})
	}
	for n, want := range map[int]string{9: "abcdefg", 7: "abcdefg", 6: "abcefg", 5: "bcefg", 3: "beg", 1: "a", 0: ""} {
		same(t, "some", ids(page.Some(n)), want)
	}
}
