// Package people is those who measured time, with the institutions that do.
package people

import (
	"slices"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"
)

// Portrait is a picture of a person. Of is ImaginedLater for one made after anyone could
// remember them, empty for any other (FR-052). Part is what of the picture is shown, as left,
// top, right and bottom of the copy; nil for all of it.
type Portrait struct {
	Picture cited.Picture
	Of      string
	Part    *[4]int
}

// ImaginedLater are the words for a portrait that is no likeness.
const ImaginedLater = "imagined later"

// Person is one of them. Life is as printed and Born where they stand among the others.
type Person struct {
	ID, Name, Role, Life string
	Born                 int
	Words                []cited.Words
	Article              string
	Portrait             *Portrait // nil where no free one is held
	Mechanisms           []string
	Disputed             []cited.Words // what is claimed for them and for another (FR-053)
}

// Institution is one of those that keep, compare or define time. Founded is as printed; empty
// for not known.
type Institution struct {
	ID, Name, Place, Founded string
	Words                    []cited.Words
	Article                  string
}

// All is the people in the order they lived with the institutions.
type All struct {
	People       *keyed.List[Person]
	Institutions *keyed.List[Institution]
}

// New is these people and institutions.
func New(people []Person, institutions []Institution) *All {
	return &All{
		People:       keyed.New(people, func(p *Person) string { return p.ID }),
		Institutions: keyed.New(institutions, func(i *Institution) string { return i.ID }),
	}
}

// With are the people joined to a mechanism.
func (a *All) With(mechanism string) []*Person {
	return a.People.Where(func(p *Person) bool { return slices.Contains(p.Mechanisms, mechanism) })
}
