package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

	"chronarium/internal/domain/collection"
)

// CollectionView is a page of this subject. What is kept has its number, so a new one goes at the end.
type CollectionView int

const (
	Families CollectionView = iota
	OneFamily
	OneKind
	AllObjects // by date, those of a Listing
	Choosing   // what they are chosen by
	OneObject
	SideBySide
	PickObject // asks which object stands beside the others
	WhereMade  // on maps, with a list beside them
	collectionViews
)

// MostBeside is how many objects stand side by side.
const MostBeside = 3

// CollectionAt is where the reader is in the collection. What is kept has the names of its
// fields, so a new one is added and none is renamed.
type CollectionAt struct {
	View CollectionView
	// Family, Kind and Object are the IDs of those last looked at.
	Family, Kind, Object string
	Choice               Choice
	// Among is which objects the list has.
	Among Among
	// Beside are the IDs of those side by side; an empty one is none. Place is the one that
	// another is being picked for.
	Beside [MostBeside]string
	Place  int
	// Land is the code of the country whose objects are beside the maps; OffMap says that those
	// on no map are. With neither the countries are.
	Land   string
	OffMap bool
}

// with is at gone to the page from is on: what that page does not show stays as the reader
// left it, so that an object found or kept changes no choice (FR-009).
func (at CollectionAt) with(from CollectionAt) CollectionAt {
	at.View = from.View
	switch from.View {
	case OneFamily:
		at.Family = from.Family
	case OneKind:
		at.Kind = from.Kind
	case OneObject:
		at.Object = from.Object
	case SideBySide, PickObject:
		at.Beside, at.Place = from.Beside, from.Place
	case AllObjects:
		if at.Among = from.Among; from.Among.Listing == TheChosen {
			at.Choice = from.Choice
		}
	case Choosing:
		at.Choice = from.Choice
	case WhereMade:
		at.Land, at.OffMap = from.Land, from.OffMap
	}
	return at
}

// collectionTopic is the desk as this subject uses it.
type collectionTopic struct{ plainTopic }

func (t collectionTopic) at() *CollectionAt { return &t.page.Collection }

func (t collectionTopic) Heading() string {
	switch t.at().View {
	case OneFamily:
		return t.family().Name
	case OneKind:
		return t.kind().Name
	case AllObjects:
		return "Objects by date"
	case Choosing:
		return "Choose"
	}
	return Collection.String()
}

func (t collectionTopic) Basis() string { return sourced }

func (t collectionTopic) Credits() string {
	switch t.at().View {
	case OneKind:
		foot, _ := t.kindCredits()
		return foot
	case AllObjects:
		return "Names and dates: each museum's record. Each photograph is credited on its object's page."
	case Choosing:
		return "Dates and museums: each museum's record. Families and parts of the world: set for this app."
	}
	return "Kinds: " + credits.Wikipedia + ". A tap on a photograph leads to its credit."
}

func (t collectionTopic) Reading() string {
	if t.at().View == OneKind {
		return t.kind().Article
	}
	return ""
}

func (t collectionTopic) Mend(p *Page) {
	at, d := &p.Collection, t.Desk.Collection
	bad := at.View < 0 || at.View >= collectionViews
	t.mendBeside(at)
	t.mendWhere(at)
	if bad || at.View == OneFamily && d.Families.One(at.Family) == nil || at.View == OneKind && d.Kinds.One(at.Kind) == nil || at.View == OneObject && d.Objects.One(at.Object) == nil {
		at.View = Families
	}
	at.Choice, at.Among = t.mendedChoice(at.Choice), t.mendedAmong(at.Among)
}

func (t collectionTopic) Enter() { t.at().View = Families }

// Lead goes from a kind to its family, from an object and from the choices to the list, from
// everything else to the families.
func (t collectionTopic) Lead() {
	switch at := t.at(); at.View {
	case OneKind:
		at.View, at.Family = OneFamily, t.kind().Family
	case Choosing, OneObject:
		at.View = AllObjects
	default:
		at.View = Families
	}
}

// Step goes round the families; from a kind round all the kinds, family by family.
func (t collectionTopic) Step(n int) {
	switch at := t.at(); at.View {
	case OneFamily:
		at.Family = t.Desk.Collection.Families.Beside(at.Family, n)
	case OneKind:
		var all []string
		here := 0
		for _, f := range t.Desk.Collection.Families.All() {
			for _, k := range t.Desk.Collection.KindsOf(f.ID) {
				if k.ID == at.Kind {
					here = len(all)
				}
				all = append(all, k.ID)
			}
		}
		at.Kind = all[(here+n+len(all))%len(all)]
	}
}

func (t collectionTopic) Called() string {
	at := t.at()
	if said := t.inWords(at.Among, at.Choice); at.View == AllObjects && said != "" {
		return "Objects: " + said
	}
	if at.View == Choosing {
		return "Choosing objects"
	}
	return t.Heading()
}

// Matter is the kind; the families and the lists are about no one thing (FR-016).
func (t collectionTopic) Matter() (atlas.Thing, bool) {
	if t.at().View != OneKind {
		return atlas.Thing{}, false
	}
	k := t.kind()
	return atlas.Thing{Key: "kind/" + k.ID, Name: k.Name, Sort: "Kind of clock"}, true
}

// Entries are the families, then the kinds by every name they go by, then the objects (FR-014).
func (t collectionTopic) Entries() (all []atlas.Findable[Page]) {
	for _, f := range t.Desk.Collection.Families.All() {
		all = append(all, atlas.Findable[Page]{
			Name: f.Name, Under: "Collection: a family of " + howMany(len(t.Desk.Collection.KindsOf(f.ID)), "kind"),
			Page: Page{Subject: Collection, Collection: CollectionAt{View: OneFamily, Family: f.ID}},
		})
		for _, k := range t.Desk.Collection.KindsOf(f.ID) {
			all = append(all, atlas.Findable[Page]{
				Name: k.Name, Under: "Collection: a kind of the family " + f.Name, Also: k.Also,
				Page: Page{Subject: Collection, Collection: CollectionAt{View: OneKind, Kind: k.ID}},
			})
		}
	}
	return append(append(all, t.landEntries()...), t.objectEntries()...)
}

func (t collectionTopic) Behind() (heading string, words []string) {
	var ofKinds, ofObjects []cited.Words
	undated, kindless, pictured, own := 0, 0, 0, 0
	var museums, free []string
	under := func(p *cited.Picture) {
		if !slices.Contains(free, p.Licence) {
			free = append(free, p.Licence)
		}
	}
	for _, o := range t.Desk.Collection.Objects.All() {
		if !o.Dated {
			undated++
		}
		if o.Kind == "" {
			kindless++
		}
		if o.Words != nil {
			ofObjects = append(ofObjects, *o.Words)
		}
		if o.Picture != nil {
			pictured++
			under(o.Picture)
		}
	}
	for _, k := range t.Desk.Collection.Kinds.All() {
		ofKinds = append(ofKinds, wordsOfKind(&k)...)
		if k.Picture != nil {
			own++
			under(k.Picture)
		}
	}
	for _, m := range t.choices(ByMuseum) {
		museums = append(museums, m.value)
	}
	of := t.Desk.Collection
	words = append([]string{
		fmt.Sprintf("The %d families go by what keeps the time. They, the parts of the world and the kind each object is put under were set for this app from what the sources say. The %d kinds of clock stand each in one family. What drives a kind and what keeps its time are shown only where a source says so.", len(of.Families.All()), len(of.Kinds.All())),
	}, credits.Sources(ofKinds)...)
	return Collection.String(), append(append(words,
		fmt.Sprintf("The name, maker, date, place, materials and size of each of the %d objects are as the record of its museum has them. What a record leaves out is said to be not known. The museums: %s.", len(of.Objects.All()), strings.Join(museums, "; ")),
		fmt.Sprintf("Objects stand by the first year their date gives; one dated by a century stands at the start of the part it names. %d have no date in their record and stand last. The records of %d do not tell which kind they are: those stand in their family alone.", undated, kindless),
		"The words told of an object are whole sentences of its museum or of whoever published its photograph: "+credits.Line(ofObjects)+".",
		fmt.Sprintf("Photographs are held of %d of the objects. Each is credited on its object's page. %d kinds with no object here have a photograph of their own, credited on the kind's page; a kind with neither is drawn for this app from the words on its page. Their licences: %s.", pictured, own, strings.Join(free, ", ")),
	), append(t.whereBehind(), "Everything here was read on "+ReadOn+".")...)
}

// family and kind are those showing.
func (d *Desk) family() *collection.Family {
	return d.Collection.Families.One(d.page.Collection.Family)
}

func (d *Desk) kind() *collection.Kind { return d.Collection.Kinds.One(d.page.Collection.Kind) }

// SeeFamilyAt shows the family in place i of them all, SeeKindAt the kind and SeeObjectAt the
// object, as the pages number them.
func (d *Desk) SeeFamilyAt(i int) { d.SeeFamily(d.Collection.Families.All()[i].ID) }
func (d *Desk) SeeKindAt(i int)   { d.SeeKind(d.Collection.Kinds.All()[i].ID) }
func (d *Desk) SeeObjectAt(i int) { d.SeeObject(d.Collection.Objects.All()[i].ID) }

// howMany is a number of things in words: "1 object", "0 objects".
func howMany(n int, thing string) string {
	if n != 1 {
		thing += "s"
	}
	return atlas.Count(n) + " " + thing
}

// everyOne is the button to some objects: empty for none.
func everyOne(n int) string {
	switch n {
	case 0:
		return ""
	case 1:
		return "See the one object"
	}
	return "All " + howMany(n, "object")
}
