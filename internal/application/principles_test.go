package application_test

import (
	"fmt"
	"strings"
	"testing"

	. "chronarium/internal/application"
	"chronarium/internal/domain/principles"
)

// FR-060: the five groups have at least thirty principles, each in one group and none left out;
// the list opens on the page of the one last looked at.
func TestThePrinciplesInTheirGroups(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Principles)
	const least = 30
	seen, groups := map[string]bool{}, 0
	for i, page := range d.ThePrinciples().Pages {
		for _, g := range page {
			same(t, "its name", g.Name, principles.Group(groups).String())
			groups++
			for _, c := range g.Cells {
				same(t, c.ID+" stands once", seen[c.ID], false)
				seen[c.ID] = true
				d.SeePrincipleAt(c.At)
				same(t, "the page it opens", d.Page().Principles.Principle, c.ID)
				d.First()
				same(t, "the page of the list with "+c.ID, d.ThePrinciples().Chosen, i)
			}
		}
	}
	same(t, "the groups", groups, int(principles.Groups))
	same(t, "every principle", len(seen) == len(d.Desk.Principles.All()) && len(seen) >= least, true)
}

// FR-061, NFR-DIGITS-001: the pendulum's page has its words, its formula with every letter told
// and three periods worked out by it; it leads to its experiment, to its kind, to the wide swings
// and to its mechanism.
func TestThePrincipleOfThePendulum(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeePrinciple("pendulum")
	page := d.ThePrinciple()
	var said []string
	for _, r := range append(page.Pendulum.Letters, page.Pendulum.Worked...) {
		said = append(said, r.Name+": "+r.Words)
	}
	same(t, "its figures", strings.Join(said, "; "), "T: the period: one swing there and back, in seconds; L: the length, in metres; "+
		"g: the pull of gravity: 9.80665 m/s² is the standard value; π: about 3.1416; "+
		"0.25 m on the Earth: 1.0032 s; 1 m on the Earth: 2.0064 s; 1 m on the Moon: 4.9365 s")
	same(t, "its credit", d.Head().Credit, "Words and formula: Wikipedia, CC BY-SA 4.0. Gravity: NASA. Drawn for Chronarium.")
	same(t, "the button to its experiment", page.Try, "Try the pendulum")
	var names []string
	for i, name := range page.Also {
		names = append(names, name)
		d.SeePrinciple("pendulum")
		before := d.Page()
		d.FollowPrinciple(i)
		same(t, name+" has another page", d.Page() != before, true)
	}
	same(t, "what it leads to", strings.Join(names, "; "), "Pendulum clock; Wide swings take longer; Compensated pendulum")
	d.SeePrinciple("pendulum")
	d.TryIt()
	same(t, "its experiment", d.Page().Subject == Laboratory && d.Page().Laboratory.View == Pendulum, true)
}

// FR-012, FR-061: every principle has its words with their sources; one with an experiment, a kind
// or a mechanism leads to it; one with no article offers none.
func TestEveryPrinciple(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, p := range d.Desk.Principles.All() {
		d.SeePrinciple(p.ID)
		page := d.ThePrinciple()
		same(t, p.ID+" is told", len(page.Told) > 0 && len(page.Sentences) >= len(page.Told) && len(page.Told[0].From) > 0, true)
		same(t, "its kind of page", d.Head().Kind, "Schematic")
		same(t, "its credit", strings.HasPrefix(d.Head().Credit, "Words") && strings.HasSuffix(d.Head().Credit, "Drawn for Chronarium."), true)
		same(t, "its article", d.Article(), p.Article)
		same(t, "a button to it", page.Article, p.Article != "")
		same(t, "a button to its experiment", page.Try != "", p.Experiment != "")
		same(t, "the ways on", len(page.Also) >= len(p.Kinds)+len(p.Mechanisms), true)
		same(t, "a formula is the pendulum's alone", page.Pendulum != nil, p.ID == "pendulum")
	}
	before := d.Page()
	d.TryIt()
	same(t, "one with no experiment stays", d.Page(), before)
}

// FR-062: a page about the present second or its future says the day it was read; a kind of clock
// that is research is called that.
func TestAPrincipleThatMayChangeHasItsDay(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, p := range d.Desk.Principles.All() {
		d.SeePrinciple(p.ID)
		same(t, p.ID, strings.HasSuffix(d.ThePrinciple().Read, "s read on 26 December 2026."), p.Dated)
	}
	d.SeePrinciple("nuclear-clock")
	same(t, "the nuclear clock", d.ThePrinciple().Read+d.Head().Title, "Research, as read on 26 December 2026.Nuclear clocks: research")
	same(t, "the definition and its future", d.Desk.Principles.One("second").Dated && d.Desk.Principles.One("redefinition").Dated, true)
}

// FR-006, FR-008, FR-014, FR-016: the arrows go round the principles; each is found by its name,
// kept by its title and has notes of its own; so is the chart found.
func TestGoingAmongThePrinciples(t *testing.T) {
	t.Parallel()
	d := opened()
	all := d.Desk.Principles.All()
	d.SeePrinciple(all[0].ID)
	d.Move(-1)
	same(t, "before the first is the last", d.Page().Principles.Principle, all[len(all)-1].ID)
	d.Move(1)
	same(t, "after the last is the first", d.Page().Principles.Principle, all[0].ID)
	d.Keep()
	rows, _ := d.Bookmarks()
	same(t, "what it is kept as", rows[0].Name, all[0].Title)
	noted(t, d)
	same(t, "its notes", d.Head().Notes+": "+d.Notes()[0].Name, "Notes 1: "+all[0].Title)
	d.Move(1)
	same(t, "the next has none", d.Head().Notes, "Notes")
	for typed, want := range map[string]PrinciplesView{"leap seconds and": OnePrinciple, "accuracy": Accuracy, "how well clocks": Accuracy} {
		of := d.Find(typed)
		same(t, typed+" is found", len(of.Rows) > 0, true)
		shown := false
		for _, r := range of.Rows {
			d.Look(r.At)
			shown = shown || d.Page().Subject == Principles && d.Page().Principles.View == want
		}
		same(t, fmt.Sprint(typed, " shows its page"), shown, true)
	}
	d.SeeAccuracy()
	same(t, "the chart has no notes", d.Head().Notes, "")
}
