// Package principles is why clocks keep time and what the time they keep is, with how well
// some of them have kept it.
package principles

import (
	"slices"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"
)

// Group is what a principle is about (FR-060).
type Group int

// The groups, in the order they are listed.
const (
	Swings Group = iota
	Shakes
	HowGood
	TheSecond
	TheSky
	Groups // how many there are
)

// String is the group's name.
func (g Group) String() string {
	return [Groups]string{"What swings", "What shakes in quartz and atoms", "How good a clock is", "What a second is", "The sky and the calendar"}[g]
}

// Principle is one of them. Experiment is the ID of the one that shows it, empty for none.
type Principle struct {
	ID, Title         string
	Group             Group
	Words             []cited.Words
	Article           string
	Experiment        string
	Kinds, Mechanisms []string
	Dated             bool // its page gives the day it was read (FR-062)
}

// Clock is one that NIST gives a figure for (FR-063). Quote is the figure as it is written and
// Sentence the whole it stands in, empty where that cannot be shown. Under says that the figure
// is one the clock stays below.
type Clock struct {
	ID, Name, Full, Date string
	Quote, Sentence      string
	SecondsPerDay        float64
	Under                bool
	From                 cited.Source
}

// List is the principles, group by group, with the clocks of the chart.
type List struct {
	*keyed.List[Principle]
	Clocks []Clock
}

// New is a list of principles and clocks.
func New(all []Principle, clocks []Clock) *List {
	return &List{keyed.New(all, func(p *Principle) string { return p.ID }), clocks}
}

// Of are the principles of a group.
func (l *List) Of(g Group) []*Principle {
	return l.Where(func(p *Principle) bool { return p.Group == g })
}

// With are the principles a mechanism shows.
func (l *List) With(mechanism string) []*Principle {
	return l.Where(func(p *Principle) bool { return slices.Contains(p.Mechanisms, mechanism) })
}
