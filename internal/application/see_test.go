package application_test

import (
	"testing"

	"remarkablepro-common/application/atlas"

	. "chronarium/internal/application"
)

// FR-021, FR-026, FR-031, FR-042, FR-051, FR-061: each thing has its page, which stands in its
// own subject; what was chosen elsewhere stays.
func TestTheWaysFromOneToAnother(t *testing.T) {
	t.Parallel()
	d := opened()
	for what, c := range map[string]struct {
		see  func()
		want func(p *Page)
	}{
		"an object":   {func() { d.SeeObject("a") }, func(p *Page) { p.Subject, p.Collection = Collection, CollectionAt{View: OneObject, Object: "a"} }},
		"a kind":      {func() { d.SeeKind("a") }, func(p *Page) { p.Subject, p.Collection = Collection, CollectionAt{View: OneKind, Kind: "a"} }},
		"a family":    {func() { d.SeeFamily("a") }, func(p *Page) { p.Subject, p.Collection = Collection, CollectionAt{View: OneFamily, Family: "a"} }},
		"a mechanism": {func() { d.SeeMechanism("a") }, func(p *Page) { p.Subject, p.Mechanisms = Mechanisms, MechanismsAt{View: OneMechanism, Mechanism: "a"} }},
		"a moment": {func() { d.SeeMoment("a") }, func(p *Page) {
			p.Subject, p.Timeline = Timeline, TimelineAt{View: OneMoment, TimesAt: atlas.TimesAt{Moment: "a"}}
		}},
		"a person":       {func() { d.SeePerson("a") }, func(p *Page) { p.Subject, p.People = People, PeopleAt{View: OnePerson, Person: "a"} }},
		"an institution": {func() { d.SeeInstitution("a") }, func(p *Page) { p.Subject, p.People = People, PeopleAt{View: OneInstitution, Institution: "a"} }},
		"a principle":    {func() { d.SeePrinciple("a") }, func(p *Page) { p.Subject, p.Principles = Principles, PrinciplesAt{View: OnePrinciple, Principle: "a"} }},
		"the chart":      {func() { d.SeeAccuracy() }, func(p *Page) { p.Subject, p.Principles = Principles, PrinciplesAt{View: Accuracy} }},
		"an experiment":  {func() { d.SeeExperiment(Gears) }, func(p *Page) { p.Subject, p.Laboratory.View = Laboratory, Gears }},
	} {
		d = opened()
		want := d.Page()
		c.want(&want)
		c.see()
		same(t, what, d.Page(), want)
	}
	for i, id := range []string{"pendulum", "longitude", "quartz", "gears"} {
		v, ok := Experiment(id)
		same(t, "a page for "+id, ok && v == Pendulum+LaboratoryView(i), true)
	}
	for _, p := range d.Principles.All() {
		_, ok := Experiment(p.Experiment)
		same(t, "what "+p.ID+" leads to", ok, p.Experiment != "")
	}
	_, ok := Experiment("none")
	same(t, "a page for none", ok, false)
}

// FR-009: a page kept or found changes where the reader is in its own subject and nothing that
// it does not show: the choices and the settings of the other experiments stay.
func TestWhatStaysWithAnotherPage(t *testing.T) {
	t.Parallel()
	mine := Page{
		Subject:    Front,
		Collection: CollectionAt{Family: "f", Kind: "k", Object: "o", Choice: Choice{Museums: "m"}, Beside: [MostBeside]string{"b"}},
		Laboratory: LaboratoryAt{Pendulum: PendulumSet{Centimetres: 1}, Longitude: LongitudeSet{Rate: 1}, Quartz: QuartzSet{Place: 1}},
	}
	other := Page{
		Collection: CollectionAt{Family: "F", Kind: "K", Object: "O", Choice: Choice{Museums: "M"}, Beside: [MostBeside]string{"B"}, Place: 1},
		Laboratory: LaboratoryAt{Pendulum: PendulumSet{Centimetres: 2}, Longitude: LongitudeSet{Rate: 2}, Quartz: QuartzSet{Place: 2}, Gears: GearsSet{}},
		Mechanisms: MechanismsAt{Mechanism: "M"}, Timeline: TimelineAt{TimesAt: atlas.TimesAt{Moment: "M"}}, People: PeopleAt{Person: "P"}, Principles: PrinciplesAt{Principle: "P"},
	}
	other.Laboratory.Gears.Wheels = 2
	other.Laboratory.Steady, other.Laboratory.Time = SteadySet{Series: Steady, Average: 2}, TimeSet{2000, 1, 1, 0}
	for v, change := range map[CollectionView]func(*CollectionAt){
		Families: func(*CollectionAt) {}, OneFamily: func(at *CollectionAt) { at.Family = "F" }, OneKind: func(at *CollectionAt) { at.Kind = "K" }, OneObject: func(at *CollectionAt) { at.Object = "O" },
		AllObjects: func(at *CollectionAt) { at.Choice.Museums = "M" }, SideBySide: func(at *CollectionAt) { at.Beside, at.Place = [MostBeside]string{"B"}, 1 },
	} {
		from, want := other.At(Collection), mine.At(Collection)
		from.Collection.View, want.Collection.View = v, v
		change(&want.Collection)
		same(t, "a page of the collection", mine.With(from), want)
	}
	for v, change := range map[LaboratoryView]func(*LaboratoryAt){
		AllExperiments: func(*LaboratoryAt) {}, Pendulum: func(at *LaboratoryAt) { at.Pendulum = other.Laboratory.Pendulum }, Longitude: func(at *LaboratoryAt) { at.Longitude = other.Laboratory.Longitude },
		Quartz: func(at *LaboratoryAt) { at.Quartz = other.Laboratory.Quartz }, Gears: func(at *LaboratoryAt) { at.Gears = other.Laboratory.Gears },
		Steadiness: func(at *LaboratoryAt) { at.Steady = other.Laboratory.Steady }, TimeScales: func(at *LaboratoryAt) { at.Time = other.Laboratory.Time },
	} {
		from, want := other.At(Laboratory), mine.At(Laboratory)
		from.Laboratory.View, want.Laboratory.View = v, v
		change(&want.Laboratory)
		same(t, "an experiment", mine.With(from), want)
	}
	for s, change := range map[Subject]func(*Page){
		Mechanisms: func(p *Page) { p.Mechanisms = other.Mechanisms }, Timeline: func(p *Page) { p.Timeline = other.Timeline },
		People: func(p *Page) { p.People = other.People }, Principles: func(p *Page) { p.Principles = other.Principles },
	} {
		want := mine.At(s)
		change(&want)
		same(t, s.String(), mine.With(other.At(s)), want)
	}
}
