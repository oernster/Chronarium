package packed

import (
	"errors"
	"fmt"
	"slices"

	"chronarium/internal/domain/mechanisms"
	"chronarium/internal/domain/past"
	"chronarium/internal/domain/principles"
)

// finder is what one of a kind of thing is looked for in; it says whether an ID is there.
type finder func(id string) bool

// checker finds what names a thing that is not there.
type checker struct{ wrong []error }

// held is wrong unless what who names is there.
func (c *checker) held(who, what string, there bool) {
	if !there {
		c.wrong = append(c.wrong, fmt.Errorf("%w: %s names %q", ErrData, who, what))
	}
}

// each holds every ID that who names to where it is looked for.
func (c *checker) each(who string, in finder, ids ...string) {
	for _, id := range ids {
		c.held(who, id, in(id))
	}
}

// maybe is each for an ID that is empty where there is none.
func (c *checker) maybe(who string, in finder, id string) {
	if id != "" {
		c.each(who, in, id)
	}
}

// among is a finder in a closed list.
func among(of []string) finder {
	return func(id string) bool { return slices.Contains(of, id) }
}

// check holds every name to what it names.
func (a All) check() error {
	var c checker
	family := finder(func(id string) bool { return a.Collection.Families.One(id) != nil })
	kind := finder(func(id string) bool { return a.Collection.Kinds.One(id) != nil })
	object := finder(func(id string) bool { return a.Collection.Objects.One(id) != nil })
	mechanism := finder(func(id string) bool { return a.Mechanisms.One(id) != nil })
	person := finder(func(id string) bool { return a.People.People.One(id) != nil })
	land := finder(func(id string) bool { return a.Outlines.Land(id) != nil })
	for _, f := range a.Collection.Families.All() {
		c.maybe(f.ID, object, f.Object)
	}
	for _, k := range a.Collection.Kinds.All() {
		c.each(k.ID, family, k.Family)
		c.each(k.ID, mechanism, k.Mechanisms...)
		c.maybe(k.ID, object, k.Object)
		c.held(k.ID, "a photograph of its own or a drawing, with what it shows, for want of an object", (k.Object == "") == ((k.Picture != nil) != k.Drawn && k.Shows != ""))
	}
	for _, o := range a.Collection.Objects.All() {
		c.each(o.ID, family, o.Family)
		c.maybe(o.ID, kind, o.Kind)
		if k := a.Collection.Kinds.One(o.Kind); k != nil {
			c.held(o.ID, "the family "+o.Family+", which is not that of its kind", k.Family == o.Family)
		}
		c.each(o.ID, person, o.Makers...)
		c.maybe(o.ID, land, o.Country)
	}
	for _, m := range a.Mechanisms.All() {
		c.held(m.ID, "its job", m.Job >= 0 && m.Job < mechanisms.Jobs)
		if d := a.Mechanisms.Drawing(m.ID); d != nil {
			for _, s := range m.Steps {
				for _, n := range s.Stages {
					c.held(m.ID, fmt.Sprintf("stage %d", n), n > 0 && n <= len(d.Stages))
				}
			}
		}
	}
	for _, m := range a.Past.All() {
		c.each(m.ID, among(past.Regions), m.Region)
		c.each(m.ID, among(past.Hows), m.How)
		c.each(m.ID, kind, m.Kinds...)
		c.each(m.ID, person, m.People...)
		c.maybe(m.ID, object, m.Object)
	}
	for _, p := range a.People.People.All() {
		c.each(p.ID, mechanism, p.Mechanisms...)
	}
	for _, p := range a.Principles.All() {
		c.held(p.ID, "its group", p.Group >= 0 && p.Group < principles.Groups)
		c.each(p.ID, kind, p.Kinds...)
		c.each(p.ID, mechanism, p.Mechanisms...)
		c.maybe(p.ID, among(Experiments), p.Experiment)
	}
	c.held(RecordFile, "how many days are from one point to the next", len(a.Readings.Record.Nanoseconds) == 0 || a.Readings.Record.Days > 0)
	for i, s := range a.Readings.Leaps.Steps {
		if i > 0 {
			last := a.Readings.Leaps.Steps[i-1]
			c.held(LeapsFile, fmt.Sprintf("a step to %d s", s.Ahead), s.Ahead == last.Ahead+1 && s.From.After(last.From))
		}
		c.held(LeapsFile, "an end after its steps", a.Readings.Leaps.Ends.After(s.From))
	}
	c.held(LeapsFile, "a time without leap seconds before the list ends", len(a.Readings.Leaps.Steps) == 0 || !a.Readings.Leaps.Continuous.After(a.Readings.Leaps.Ends))
	return errors.Join(c.wrong...)
}
