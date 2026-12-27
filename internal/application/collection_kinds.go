package application

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/dates"

	"chronarium/internal/domain/collection"
)

// ClockCard is a family or a kind as a list has it: At is its place among all of them, Photo the
// key of the photograph it shows; without one the kind Drawn is drawn. Count is how many objects it has; of a kind that has none it is
// what the photograph shows (FR-020, FR-022).
type ClockCard struct {
	At                 int
	Photo, Drawn       string
	Name, Keeps, Count string
}

// CollectionPage is the families, from the sky to light, with how many kinds and objects there
// are in all (FR-020).
type CollectionPage struct {
	Of             []ClockCard
	Kinds, Objects string
}

// TheCollection is that page.
func (d *Desk) TheCollection() CollectionPage {
	of := d.Collection
	page := CollectionPage{Kinds: howMany(len(of.Kinds.All()), "kind"), Objects: howMany(len(of.Objects.All()), "object")}
	for i, f := range of.Families.All() {
		kinds := of.KindsOf(f.ID)
		card := ClockCard{At: i, Photo: f.Object, Name: f.Name, Keeps: f.Keeps, Count: howMany(len(kinds), "kind")}
		if f.Object != "" {
			card.Count += ", " + d.objectsShown(of.OfFamily(f.ID), f.Object)
		} else {
			card.Photo = kinds[0].Photograph()
		}
		page.Of = append(page.Of, card)
	}
	return page
}

// objectsShown is how many objects there are, with the word for the one that is shown where that
// is no original (FR-027).
func (d *Desk) objectsShown(of []*collection.Object, shown string) string {
	count, o := howMany(len(of), "object"), d.Collection.Objects.One(shown)
	if o == nil || o.Notice == "" {
		return count
	}
	notice := ", a " + strings.ToLower(o.Notice)
	if len(of) > 1 {
		notice += " shown"
	}
	return count + notice
}

// toDraw is the ID of a kind that is drawn for want of a photograph, else empty.
func toDraw(k *collection.Kind) string {
	if k.Drawn {
		return k.ID
	}
	return ""
}

// FamilyPage is one family with its kinds. Loose is the card of its objects of no one kind, with
// no Name where there are none; it is that of one object, At its place, unless Many. Told says why
// some kinds have no number. Objects and All, the button to them, are empty where it has none.
type FamilyPage struct {
	ID, Keeps      string
	Of             []ClockCard
	Loose          ClockCard
	Many           bool
	Kinds, Objects string
	Told, All      string
}

// TheFamily is that page.
func (d *Desk) TheFamily() FamilyPage {
	f := d.family()
	kinds, mine := d.Collection.KindsOf(f.ID), d.Collection.OfFamily(f.ID)
	page := FamilyPage{ID: f.ID, Keeps: f.Keeps, Kinds: howMany(len(kinds), "kind"), All: everyOne(len(mine))}
	for _, k := range kinds {
		card := ClockCard{At: d.Collection.Kinds.Place(k.ID), Photo: k.Photograph(), Name: k.Name, Count: k.Shows}
		if k.Object != "" {
			card.Count = d.objectsShown(d.Collection.OfKind(k.ID), k.Object)
		} else {
			card.Drawn = toDraw(k)
			page.Told = "No number means no museum object of that kind here."
		}
		page.Of = append(page.Of, card)
	}
	if len(mine) > 0 {
		page.Objects = howMany(len(mine), "object")
	} else {
		page.Told = "There is no museum object of this family here."
	}
	page.Loose, page.Many = d.loose(f)
	return page
}

// loose is the card of the objects of a family whose record does not tell their kind; many says
// that it stands for more than one.
func (d *Desk) loose(f *collection.Family) (card ClockCard, many bool) {
	of := d.Collection.OfNoKind(f.ID)
	if len(of) == 0 {
		return ClockCard{}, false
	}
	shown := of[max(0, slices.IndexFunc(of, func(o *collection.Object) bool { return o.ID == f.Object }))]
	card = ClockCard{At: d.Collection.Objects.Place(shown.ID), Photo: shown.ID, Name: briefName(shown.Name), Count: d.objectsShown(of, shown.ID)}
	if many = len(of) > 1; many {
		card.Name = "Kind not recorded"
	}
	return card, many
}

// KindPage is one kind of clock (FR-021). Photo is the key of its photograph, else it is Drawn; Shown is the object
// in it; the ID of that is empty where none is held, when Shows says what the photograph is of
// (FR-022). Others are the objects beside it and Here says how many there are.
type KindPage struct {
	ID     string
	Photo  string
	Drawn  string
	Shown  ObjectCard
	Shows  string
	Maker  string // of the one shown; empty where that is not known or long
	Credit string // of its photograph; empty where the line at the foot has it
	Facts  []Fact
	Words  []string
	Others []SmallCard
	Here   string
	Also   []string // the ways to its mechanisms and its people
	All    string   // the button to every object of it; empty where it has none
	Reads  bool     // there is an article about it
}

// Fact is something told in a few words with what it is.
type Fact struct{ Label, Value string }

// SmallCard is an object among others: Year is the first its date gives.
type SmallCard struct {
	At               int
	ID, Notice, Year string
	Strong           bool
}

// Some are at most n of the other objects, spread over their years: those with a strong
// photograph where there are enough of them.
func (page KindPage) Some(n int) []SmallCard {
	of := page.Others
	if len(of) <= n || n < 2 {
		return of[:min(n, len(of))]
	}
	if strong := slices.DeleteFunc(slices.Clone(of), func(c SmallCard) bool { return !c.Strong }); len(strong) >= n {
		of = strong
	}
	some := make([]SmallCard, n)
	for i := range some {
		some[i] = of[int(math.RoundToEven(float64(i*(len(of)-1))/float64(n-1)))]
	}
	return some
}

// firstKnown stands before when a kind is first known of.
const firstKnown = "First known"

// TheKind is that page.
func (d *Desk) TheKind() KindPage {
	k := d.kind()
	page := KindPage{ID: k.ID, Photo: k.Photograph(), Drawn: toDraw(k), Shows: k.Shows, Reads: k.Article != ""}
	if k.Research {
		page.Facts = append(page.Facts, Fact{"What it is", "research, not a clock in use"})
	}
	for _, f := range []Fact{{"Driven by", k.Drives}, {"Time kept by", k.Keeps}} {
		if f.Value != "" {
			page.Facts = append(page.Facts, f)
		}
	}
	first := NotKnown
	if k.First != nil {
		first = k.First.As
	}
	page.Facts = append(page.Facts, Fact{firstKnown, first})
	for _, w := range wordsOfKind(k) {
		page.Words = append(page.Words, w.Sentences...)
	}
	mine := d.Collection.OfKind(k.ID)
	page.All, page.Here = everyOne(len(mine)), howMany(len(mine), "object")+" of this kind here, by their first year"
	for _, o := range mine {
		if o.ID == k.Object {
			page.Shown, page.Maker = d.objectCard(o), d.makerInBrief(o)
			continue
		}
		page.Others = append(page.Others, SmallCard{At: d.Collection.Objects.Place(o.ID), ID: o.ID, Notice: o.Notice, Year: yearOf(o), Strong: o.Strong})
	}
	_, page.Credit = d.kindCredits()
	page.Also = namesOf(d.waysFromKind(k))
	return page
}

// wordsOfKind are those told of it: what it is, when it is first known of, then the rest.
func wordsOfKind(k *collection.Kind) []cited.Words {
	if k.First == nil || k.First.Words == nil {
		return k.Words
	}
	return slices.Insert(slices.Clone(k.Words), min(1, len(k.Words)), *k.First.Words)
}

// makerInBrief are the people an object's record names without doubt, else what it says of the
// maker; empty where that is a lot, which the object's own page has.
func (d *Desk) makerInBrief(o *collection.Object) string {
	const most = 40
	var names []string
	for _, id := range o.Makers {
		names = append(names, d.People.People.One(id).Name)
	}
	if len(names) > 0 {
		return strings.Join(names, ", ")
	}
	if utf8.RuneCountInString(o.Maker) > most {
		return ""
	}
	return o.Maker
}

// yearOf is the first year an object's date gives.
func yearOf(o *collection.Object) string {
	switch {
	case !o.Dated:
		return NotKnown
	case o.Year < 0:
		return strconv.Itoa(-o.Year) + " " + dates.BeforeOurEra
	}
	return strconv.Itoa(o.Year)
}

// waysFromKind are its mechanisms, then its people: those of its moments and the makers of its
// objects. Where no moment of it names anyone, those of its mechanisms stand before the makers.
func (d *Desk) waysFromKind(k *collection.Kind) (out []onward) {
	var who []string
	out = d.toMechanisms(k.Mechanisms...)
	for _, m := range d.Past.OfKind(k.ID) {
		who = append(who, m.People...)
	}
	if len(who) == 0 {
		for _, id := range k.Mechanisms {
			for _, p := range d.People.With(id) {
				who = append(who, p.ID)
			}
		}
	}
	for _, o := range d.Collection.OfKind(k.ID) {
		who = append(who, o.Makers...)
	}
	for i, id := range who {
		if !slices.Contains(who[:i], id) {
			out = append(out, d.toPeople(id)...)
		}
	}
	return out
}

// SeeFromKind opens the way in place i of the kind showing.
func (d *Desk) SeeFromKind(i int) { d.waysFromKind(d.kind())[i].see() }

// kindCredits credit the words and the photograph of the page of a kind (FR-003): in the line at
// its foot, the photograph's under the photograph where that line has no room for both. A source
// with parts is named by its first.
func (d *Desk) kindCredits() (foot, under string) {
	const most = 96 // letters in that line
	k := d.kind()
	of := slices.Clone(wordsOfKind(k))
	for i := range of {
		if name, _, parts := strings.Cut(of[i].From.Name, ": "); parts && of[i].From.Revision == 0 {
			of[i].From.Name = name
		}
	}
	foot = "Words: " + credits.Line(of) + "."
	shows := k.Picture
	if o := d.Collection.Objects.One(k.Object); o != nil {
		shows = o.Picture
	}
	if shows != nil {
		shown := *shows
		if shown.Maker == NotKnown {
			shown.Maker = "maker " + NotKnown
		}
		under = credits.Picture("Photograph", &shown)
	}
	if both := strings.TrimSpace(foot + " " + under); utf8.RuneCountInString(both) <= most {
		return both, ""
	}
	return foot, under
}
