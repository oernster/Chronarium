package application

import (
	"cmp"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/keyed"

	"chronarium/internal/domain/collection"
)

// Choice is what the objects are chosen by. Within one part an object has to fit any of what is
// chosen; between them it has to fit all (FR-024). Families holds IDs, the others names.
type Choice struct{ Families, Regions, Centuries, Museums keyed.Names }

// Part is one of the headings of a choice.
type Part int

const (
	ByFamily Part = iota
	ByRegion
	ByCentury
	ByMuseum
	Parts // how many there are
)

// partNames are what those of each are called where they are counted.
var partNames = [Parts]string{ByFamily: "families", ByRegion: "parts of the world", ByCentury: "centuries", ByMuseum: "museums"}

// of are the names chosen under a heading.
func (c *Choice) of(p Part) *keyed.Names {
	return [Parts]*keyed.Names{ByFamily: &c.Families, ByRegion: &c.Regions, ByCentury: &c.Centuries, ByMuseum: &c.Museums}[p]
}

// valueOf is what an object has under a heading; empty where that is not known.
func valueOf(p Part, o *collection.Object) string {
	return [Parts]string{ByFamily: o.Family, ByRegion: o.Region, ByCentury: o.Century(), ByMuseum: o.Museum}[p]
}

// fits says that an object is of the choice.
func (c Choice) fits(o *collection.Object) bool {
	for p := range Parts {
		if names := *c.of(p); names != "" && !names.Has(valueOf(p, o)) {
			return false
		}
	}
	return true
}

// valued is one of the choices under a heading with how many objects have it.
type valued struct {
	value string
	count int
}

// choices are those under a heading that some object has: the families in their order, the
// centuries from the earliest with those not dated last, the others by how many objects they have.
func (d *Desk) choices(p Part) (all []valued) {
	place := map[string]int{}
	for i := range d.Collection.Objects.All() { // by date, so the centuries come in theirs
		v := valueOf(p, &d.Collection.Objects.All()[i])
		if v == "" {
			continue
		}
		if _, there := place[v]; !there {
			place[v], all = len(all), append(all, valued{value: v})
		}
		all[place[v]].count++
	}
	switch p {
	case ByFamily:
		slices.SortFunc(all, func(a, b valued) int {
			return cmp.Compare(d.Collection.Families.Place(a.value), d.Collection.Families.Place(b.value))
		})
	case ByRegion, ByMuseum:
		slices.SortFunc(all, func(a, b valued) int {
			return cmp.Or(cmp.Compare(b.count, a.count), cmp.Compare(a.value, b.value))
		})
	}
	return all
}

// calledUnder is what a choice under a heading is called on its button.
func (d *Desk) calledUnder(p Part, value string) string {
	switch {
	case p == ByFamily:
		return d.Collection.Families.One(value).Name
	case value == collection.Undated:
		return "Not known"
	}
	return value
}

// mendedChoice is c without what no object has.
func (d *Desk) mendedChoice(c Choice) (mended Choice) {
	for p := range Parts {
		for _, v := range d.choices(p) {
			if c.of(p).Has(v.value) {
				*mended.of(p) = mended.of(p).Turned(v.value)
			}
		}
	}
	return mended
}

// choiceInWords is c as the pages say it; empty for no choice.
func (d *Desk) choiceInWords(c Choice) string {
	var parts []string
	for p := range Parts {
		var names []string
		for _, v := range d.choices(p) {
			if !c.of(p).Has(v.value) {
				continue
			}
			name := d.calledUnder(p, v.value)
			if p == ByCentury {
				name = inACentury(v.value)
			}
			names = append(names, name)
		}
		if len(names) > 0 {
			parts = append(parts, anyOfThem(names, partNames[p]))
		}
	}
	return strings.Join(parts, "; ")
}

// inACentury is one of the centuries within a sentence.
func inACentury(value string) string {
	switch value {
	case collection.Undated:
		return "date " + NotKnown
	case dates.BeforeOurEra:
		return value
	}
	return value + " century"
}

// ChoosePage is what the objects are chosen by: Of are the choices under each heading. All is
// the way to every museum. Found is how many objects fit; Show says so on the button to them.
type ChoosePage struct {
	Of    [Parts][]atlas.Option
	All   string
	Found int
	Show  string
}

// TheChoices is that page.
func (d *Desk) TheChoices() (page ChoosePage) {
	c := d.page.Collection.Choice
	for p := range Parts {
		for i, v := range d.choices(p) {
			page.Of[p] = append(page.Of[p], atlas.Option{Name: d.calledUnder(p, v.value), Count: v.count, On: c.of(p).Has(v.value), At: i})
		}
	}
	page.All = "All " + atlas.Count(len(page.Of[ByMuseum]))
	page.Found = len(d.Collection.Objects.Where(c.fits))
	switch page.Show = "Show the " + howMany(page.Found, "object"); page.Found {
	case 0:
		page.Show = "No object fits"
	case 1:
		page.Show = "Show the one object"
	}
	return page
}

// StartChoosing goes to that page.
func (d *Desk) StartChoosing() { d.page.Subject, d.page.Collection.View = Collection, Choosing }

// Choose takes the choice in place i under a heading; one that was taken it leaves out. The
// list is then of what is chosen.
func (d *Desk) Choose(p Part, i int) {
	at := &d.page.Collection
	names := at.Choice.of(p)
	*names, at.Among = names.Turned(d.choices(p)[i].value), Among{}
}

// ClearChoices lists every object again (FR-025).
func (d *Desk) ClearChoices() {
	d.page.Collection.Choice, d.page.Collection.Among = Choice{}, Among{}
}
