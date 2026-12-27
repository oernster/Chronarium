package fit

import (
	"testing"

	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"

	"chronarium/internal/application"
)

// FR-020, FR-022: the families and the page of each hold the words of their cards, those with no
// object too.
func TestCollectionFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Collection)
		r.cards(r.TheCollection().Of)
		r.Fits("collection", r.p.Collection(r.Head(), r.TheCollection()))
		for i, f := range r.Collection.Families.All() {
			r.SeeFamilyAt(i)
			of := r.TheFamily()
			r.cards(of.Of)
			r.Letters(f.ID, of.Keeps+of.Kinds+of.Objects+of.Told+of.All)
			r.cards([]application.ClockCard{of.Loose})
			r.Fits(f.ID, r.p.Family(r.Head(), of))
		}
	})
}

// cards holds the letters of some cards to the font.
func (r rig) cards(of []application.ClockCard) {
	for _, c := range of {
		r.Letters("a card", c.Name+c.Keeps+c.Count)
	}
}

// FR-005, FR-021, FR-022, FR-027: the page of every kind holds its words, whatever is known of
// it and whatever comes of asking for its article.
func TestEveryKindFits(t *testing.T) {
	const parts = 2
	parted(t, parts, func(r rig, part int) {
		for i, k := range r.Collection.Kinds.All() {
			if i%parts != part {
				continue
			}
			r.SeeKindAt(i)
			of := r.TheKind()
			said := of.Shows + of.Shown.Name + of.Shown.Notice + of.Shown.Date + of.Maker + of.Credit + of.Here + of.All
			for _, w := range append(of.Also, of.Words...) {
				said += w
			}
			for _, f := range of.Facts {
				said += f.Label + f.Value
			}
			for _, o := range of.Others {
				said += o.Notice + o.Year
			}
			r.Letters(k.ID, said)
			for _, says := range atlaskit.Coming {
				r.Fits(k.ID, r.p.Kind(r.Head(), of, says))
			}
		}
	})
}

// FR-023 to FR-025, FR-027: every page of the lists holds its cards, over all the objects, those
// of each family and of each kind; so do the pages of choices with none taken, with more and
// more of them and where none fits.
func TestTheObjectsFit(t *testing.T) {
	over(t, func(r rig) {
		list := func(what string) {
			of := r.TheObjects()
			for _, c := range of.Of {
				r.Letters(c.ID, c.Name+c.Notice+c.Date+c.Museum)
			}
			r.Letters(what, of.Said+of.None)
			r.EachPage(what, func(page int) atlas.Drawn { return r.p.Objects(r.Head(), of, page) })
		}
		r.SeeObjects(application.EveryObject)
		list("every object")
		for i, f := range r.Collection.Families.All() {
			if r.SeeFamilyAt(i); r.TheFamily().All != "" {
				r.SeeObjects(application.OfAFamily)
				list("the objects of " + f.ID)
			}
		}
		for i, f := range r.Collection.Families.All() {
			if r.SeeFamilyAt(i); r.TheFamily().Many {
				r.SeeObjects(application.OfNoKind)
				list("those of no kind of " + f.ID)
			}
		}
		for i, k := range r.Collection.Kinds.All() {
			if r.SeeKindAt(i); r.TheKind().All != "" {
				r.SeeObjects(application.OfAKind)
				list("the objects of " + k.ID)
			}
		}
		choose := func(what string) {
			r.StartChoosing()
			of := r.TheChoices()
			r.EachPage("choosing "+what, func(page int) atlas.Drawn { return r.p.ChooseObjects(r.Head(), of, page) })
			r.SeeObjects(application.TheChosen)
			list(what)
		}
		choose("with no choice")
		for part, of := range r.TheChoices().Of {
			for i, o := range of {
				r.Letters("a choice", o.Name)
				r.Choose(application.Part(part), i)
				choose("only " + o.Name)
				r.Choose(application.Part(part), i)
			}
		}
		// The two with the longest names of every heading, together.
		for part, of := range r.TheChoices().Of {
			longest, next := 0, 1
			for i, o := range of {
				switch n := len(o.Name); {
				case n > len(of[longest].Name):
					longest, next = i, longest
				case i != longest && n > len(of[next].Name):
					next = i
				}
			}
			r.Choose(application.Part(part), longest)
			r.Choose(application.Part(part), next)
			choose("the longest names")
		}
	})
}
