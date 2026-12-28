package application

import (
	"remarkablepro-common/application/atlas"
)

import "slices"

// PickCard is an object to pick; Under is its date and its museum.
type PickCard struct {
	ID, Name, Under string
	Held            bool // that there is a photograph of it
}

// PickFamily is a family among those to pick from; First is the place of the first of them.
type PickFamily struct {
	Name  string
	First int
}

// PickPage asks which object stands beside the others: all that do not yet, family by family
// and by date within one. First is the place of the first of the family of those compared.
type PickPage struct {
	Asks     string
	Of       []PickCard
	Families []PickFamily
	First    int
}

// ThePick is that page.
func (d *Desk) ThePick() PickPage {
	of, place := d.compared(), d.page.Collection.Place
	var names []string
	for _, o := range of {
		names = append(names, atlas.Shortened(o.Name, headLetters))
	}
	page := PickPage{Asks: "Which object stands beside " + atlas.InARow(names) + "?"}
	near := of[0].Family
	if place < len(of) {
		page.Asks, near = "Which object takes the place of "+names[place]+"?", of[place].Family
	}
	for _, f := range d.Collection.Families.All() {
		first := len(page.Of)
		for _, o := range d.Collection.OfFamily(f.ID) {
			if !slices.Contains(of, o) {
				page.Of = append(page.Of, PickCard{ID: o.ID, Name: atlas.Shortened(o.Name, headLetters), Under: madeAndHeld(o, cardLetters), Held: o.Picture != nil})
			}
		}
		if len(page.Of) == first {
			continue
		}
		page.Families = append(page.Families, PickFamily{f.Name, first})
		if f.ID == near {
			page.First = first
		}
	}
	return page
}
