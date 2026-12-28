package application

import (
	"strconv"

	"chronarium/internal/domain/laboratory"
	"chronarium/internal/domain/principles"
)

// PrincipleCell is a principle in the list. At is its place among all of them.
type PrincipleCell struct {
	At        int
	ID, Title string
}

// PrincipleGroup is those about one thing under its name (FR-060).
type PrincipleGroup struct {
	Name  string
	Cells []PrincipleCell
}

// PrinciplesPage is the groups, some on each page of the list. Chosen is the page of the one last
// looked at.
type PrinciplesPage struct {
	Pages  [][]PrincipleGroup
	Chosen int
}

// onPages are the groups of each page.
var onPages = [][]principles.Group{{principles.Swings, principles.Shakes}, {principles.HowGood, principles.TheSecond, principles.TheSky}}

// ThePrinciples is that page.
func (d *Desk) ThePrinciples() (page PrinciplesPage) {
	for i, groups := range onPages {
		var on []PrincipleGroup
		for _, g := range groups {
			of := PrincipleGroup{Name: g.String()}
			for _, p := range d.Principles.Of(g) {
				of.Cells = append(of.Cells, PrincipleCell{At: d.Principles.Place(p.ID), ID: p.ID, Title: p.Title})
				if p.ID == d.page.Principles.Principle {
					page.Chosen = i
				}
			}
			on = append(on, of)
		}
		page.Pages = append(page.Pages, on)
	}
	return page
}

// PrincipleRow is a letter of a formula with what it stands for or a thing with its figure.
type PrincipleRow struct{ Name, Words string }

// PendulumFigures are what the page of the pendulum has beside its words: what each letter of
// its formula stands for and the periods of some pendulums worked out by it (FR-061).
type PendulumFigures struct{ Letters, Worked []PrincipleRow }

// thePendulum is the ID of the principle whose formula is drawn.
const thePendulum = "pendulum"

// workedFor are the pendulums whose periods are worked out.
var workedFor = []struct {
	long  laboratory.Metres
	world laboratory.World
}{{0.25, laboratory.Earth}, {1, laboratory.Earth}, {1, laboratory.Moon}}

// inDigits is a number in plain digits, so many at most.
func inDigits(v float64, most int) string { return strconv.FormatFloat(v, 'g', most, 64) }

func pendulumFigures() *PendulumFigures {
	const gravityDigits, piDigits, pi = 6, 5, 3.14159
	of := &PendulumFigures{Letters: []PrincipleRow{
		{"T", "the period: one swing there and back, in seconds"},
		{"L", "the length, in metres"},
		{"g", "the pull of gravity: " + inDigits(float64(laboratory.Earth.Gravity()), gravityDigits) + " m/s² is the standard value"},
		{"π", "about " + inDigits(pi, piDigits)},
	}}
	for _, p := range workedFor {
		of.Worked = append(of.Worked, PrincipleRow{
			five(float64(p.long)) + " m on the " + p.world.String(),
			inSeconds(laboratory.SmallSwing(p.long, p.world.Gravity())),
		})
	}
	return of
}

// PrinciplePage is one principle (FR-061).
type PrinciplePage struct {
	ID string // what its drawing is known by
	// Pendulum are the formula and its figures; nil for a principle that has none here.
	Pendulum *PendulumFigures
	Told     []SourcedWords
	// Sentences are the same words one by one.
	Sentences []string
	Read      string   // the day all this was read, for what may change (FR-062)
	Also      []string // what it leads to
	Try       string   // the button to its experiment; empty for none
	Article   bool     // there is one to read
}

// tries are the buttons to the experiments.
var tries = map[LaboratoryView]string{Pendulum: "Try the pendulum", Longitude: "Try longitude", Quartz: "Try the quartz divider", Gears: "Try the gears", Temperature: "Try a warm clock", Relativity: "Try height and speed", Sky: "Try sun and stars", Steadiness: "Try steadiness", TimeScales: "Try the time scales"}

// ThePrinciple is that page.
func (d *Desk) ThePrinciple() PrinciplePage {
	p := d.principle()
	page := PrinciplePage{ID: p.ID, Also: namesOf(d.waysFromPrinciple(p)), Article: p.Article != ""}
	for _, w := range p.Words {
		page.Told = append(page.Told, sourcedWords(w, ""))
		page.Sentences = append(page.Sentences, w.Sentences...)
	}
	if p.ID == thePendulum {
		page.Pendulum = pendulumFigures()
	}
	if p.Dated {
		page.Read = readAt
	}
	for _, id := range p.Kinds {
		if d.Collection.Kinds.One(id).Research {
			page.Read = researchAt
		}
	}
	if v, ok := Experiment(p.Experiment); ok {
		page.Try = tries[v]
	}
	return page
}

func (d *Desk) principleCredit() string {
	p := d.principle()
	if p.ID == thePendulum {
		return "Words and formula: " + wordsBy(p.Words) + ". Gravity: NASA. Drawn for Chronarium."
	}
	return "Words: " + wordsBy(p.Words) + ". Drawn for Chronarium."
}

// waysFromPrinciple are the kinds of clock that show a principle, the others with the same
// experiment and the mechanisms.
func (d *Desk) waysFromPrinciple(p *principles.Principle) []onward {
	out := d.toKinds(p.Kinds...)
	for _, o := range d.Principles.Where(func(o *principles.Principle) bool {
		return p.Experiment != "" && o.Experiment == p.Experiment && o.ID != p.ID
	}) {
		out = append(out, onward{o.Title, func() { d.SeePrinciple(o.ID) }})
	}
	return append(out, d.toMechanisms(p.Mechanisms...)...)
}

// FollowPrinciple goes where way i of the principle showing leads.
func (d *Desk) FollowPrinciple(i int) { d.waysFromPrinciple(d.principle())[i].see() }
