// Package past is the moments in the history of measuring time, each dated as its source
// writes it.
package past

import (
	"slices"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"
)

// Dated is a date as one source writes it.
type Dated struct {
	Value string
	Words cited.Words
}

// Two are the dates two sources give one moment (FR-043). Agree says that they are the same,
// told to a different fineness.
type Two struct {
	First, Second Dated
	Agree         bool
}

// Moment is one of them. How is what sort of event it is, as "patented" (FR-044); Year is where
// it stands among the others, below 0 before our era.
type Moment struct {
	ID, Label, Date, Place, Region string
	Year                           int
	How                            string
	Words                          []cited.Words
	Article                        string // what Read about it opens; empty where its source is none
	Kinds, People                  []string
	Object                         string // the one it is about; empty where none is held
	Dates                          *Two
}

// Regions are the parts of the world, one line of time for each (FR-041).
var Regions = []string{"Europe", "Africa", "Middle East and Central Asia", "South Asia", "East Asia", "Oceania", "North America", "Latin America", "International"}

// Hows are the sorts of event.
var Hows = []string{"adopted", "defined", "found", "founded", "invented", "made", "patented", "published", "tried"}

// Line is the moments in their order.
type Line struct{ *keyed.List[Moment] }

// New is a line of moments.
func New(all []Moment) *Line {
	return &Line{keyed.New(all, func(m *Moment) string { return m.ID })}
}

// OfKind are the moments about a kind of clock.
func (l *Line) OfKind(id string) []*Moment {
	return l.Where(func(m *Moment) bool { return slices.Contains(m.Kinds, id) })
}

// OfPerson are the moments a person has a part in.
func (l *Line) OfPerson(id string) []*Moment {
	return l.Where(func(m *Moment) bool { return slices.Contains(m.People, id) })
}
