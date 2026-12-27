package application

import (
	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

	"chronarium/internal/domain/principles"
)

// PrinciplesView is a page of this subject. What is kept has its number, so a new one goes at the end.
type PrinciplesView int

const (
	AllPrinciples PrinciplesView = iota
	OnePrinciple
	Accuracy // how well clocks keep time
	principlesViews
)

// PrinciplesAt is where the reader is among the principles. Principle is the ID of the one last
// looked at; Clock that of the one told of under the chart, empty for the one it opens with.
type PrinciplesAt struct {
	View             PrinciplesView
	Principle, Clock string
}

// principlesTopic is the desk as this subject uses it.
type principlesTopic struct{ plainTopic }

func (t principlesTopic) Basis() string {
	if t.page.Principles.View == Accuracy {
		return worked
	}
	return schematic
}

// accuracyTitle is the title of the chart.
const accuracyTitle = "How well clocks keep time"

func (t principlesTopic) Heading() string {
	switch t.page.Principles.View {
	case OnePrinciple:
		return t.principle().Title
	case Accuracy:
		return accuracyTitle
	}
	return Principles.String()
}

func (t principlesTopic) Credits() string {
	switch t.page.Principles.View {
	case OnePrinciple:
		return t.principleCredit()
	case Accuracy:
		return "NIST: A Walk Through Time; The Second: past, present, future. United States government work."
	}
	return "Drawn for Chronarium. Each principle's page names the sources of its words."
}

func (t principlesTopic) Reading() string {
	if t.page.Principles.View == OnePrinciple {
		return t.principle().Article
	}
	return ""
}

func (t principlesTopic) Mend(p *Page) {
	at := &p.Principles
	bad := at.View < 0 || at.View >= principlesViews
	if bad || at.View == OnePrinciple && t.Desk.Principles.One(at.Principle) == nil {
		at.View = AllPrinciples
	}
	if t.placeOfClock(at.Clock) < 0 {
		at.Clock = ""
	}
}

func (t principlesTopic) Enter() { t.page.Principles.View = AllPrinciples }
func (t principlesTopic) Lead()  { t.page.Principles.View = AllPrinciples }

// Step goes round the principles; on the chart round the clocks.
func (t principlesTopic) Step(n int) {
	switch at := &t.page.Principles; at.View {
	case OnePrinciple:
		at.Principle = t.Desk.Principles.Beside(at.Principle, n)
	case Accuracy:
		all := t.clocksByError()
		at.Clock = all[(t.clockTold(all)+n+len(all))%len(all)].ID
	}
}

func (t principlesTopic) Called() string { return t.Heading() }

func (t principlesTopic) Matter() (atlas.Thing, bool) {
	if t.page.Principles.View != OnePrinciple {
		return atlas.Thing{}, false
	}
	p := t.principle()
	return atlas.Thing{Key: "principle/" + p.ID, Name: p.Title, Sort: "Principle"}, true
}

func (t principlesTopic) Entries() (all []atlas.Findable[Page]) {
	for _, p := range t.Desk.Principles.All() {
		all = append(all, atlas.Findable[Page]{
			Name: p.Title, Under: Principles.String() + ": " + p.Group.String(),
			Page: Page{Subject: Principles, Principles: PrinciplesAt{View: OnePrinciple, Principle: p.ID}},
		})
	}
	return append(all, atlas.Findable[Page]{
		Name: accuracyTitle, Under: Principles.String() + ": a chart", Also: []string{"Accuracy"},
		Page: Page{Subject: Principles, Principles: PrinciplesAt{View: Accuracy}},
	})
}

func (t principlesTopic) Behind() (heading string, words []string) {
	var of []cited.Words
	for _, p := range t.Desk.Principles.All() {
		of = append(of, p.Words...)
	}
	for _, c := range t.Desk.Principles.Clocks {
		of = append(of, cited.Words{From: c.From})
	}
	return Principles.String(), append([]string{
		"Each drawing explains; none is to scale. The words are whole sentences of the sources named here.",
		"The periods of the three pendulums are worked out here by the formula beside them. The Moon's gravity is the mean value of NASA's fact sheet of the Moon.",
		"The chart shows what each clock gains or loses in a day, worked out from NIST's own words. A day has 86,400 seconds and a year 365.25 days. " + notOneTest + " " + notARun,
		"Everything was read on " + ReadOn + ". A page about the present second or its future says so beside its words.",
	}, credits.Sources(of)...)
}

// principle is the one showing.
func (d *Desk) principle() *principles.Principle {
	return d.Principles.One(d.page.Principles.Principle)
}

// SeePrincipleAt shows the principle in place i of them all.
func (d *Desk) SeePrincipleAt(i int) { d.SeePrinciple(d.Principles.All()[i].ID) }

// TryIt goes to the experiment of the principle showing; it is a button only where there is one.
func (d *Desk) TryIt() {
	if v, ok := Experiment(d.principle().Experiment); ok {
		d.SeeExperiment(v)
	}
}
