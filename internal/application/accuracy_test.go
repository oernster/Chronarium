package application_test

import (
	"strings"
	"testing"

	. "chronarium/internal/application"
	"chronarium/internal/domain/principles"
)

// FR-063, NFR-DIGITS-001: the chart has every clock, the one that errs most first, each with
// NIST's own words and its error in plain ones; its scale goes up by powers of ten and holds them.
func TestTheChart(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeAccuracy()
	page := d.TheAccuracy()
	var says []string
	for i, c := range page.Clocks {
		says = append(says, c.Says)
		same(t, c.Name+" stands under one that errs more", i == 0 || page.Clocks[i-1].Error >= c.Error, true)
		same(t, "NIST's words", strings.HasPrefix(c.Quote, "“") && strings.HasSuffix(c.Quote, "”"), true)
	}
	same(t, "every clock", len(says), len(d.Desk.Principles.Clocks))
	same(t, "their errors", strings.Join(says, "; "), "15 minutes; 10 minutes; under 1 minute; under 10 seconds; 1 second; 0.2 second; 0.01 second; 8 thousandths; 3 thousandths; "+
		"0.9 millionth; 90 billionths; 7 billionths; 500 trillionths; 100 trillionths; 9 trillionths; 0.9 trillionth; under 0.2 trillionth")
	words := 0
	for i, e := range page.Scale {
		same(t, "a power after the one before", e.Of, page.Scale[0].Of+i)
		if e.Words != "" {
			words++
		}
	}
	same(t, "the scale", page.Scale[0].Of == -13 && page.Scale[len(page.Scale)-1].Of == 3 && words == 6, true)
	same(t, "its kind", d.Head().Kind+": "+d.Head().Title, "Worked out: How well clocks keep time")
	same(t, "whose the figures are", strings.HasPrefix(d.Head().Credit, "NIST: "), true)
	same(t, "no article", d.Article(), "")
}

// FR-063, FR-064: the page opens with Harrison's clock told of and says what no figure on it means;
// the arrows go round the clocks, each with its sentence or with its words in quotes.
func TestTheClockToldOf(t *testing.T) {
	t.Parallel()
	d := opened()
	d.SeeAccuracy()
	page := d.TheAccuracy()
	same(t, "the first", page.Name, "Harrison's marine chronometer, on a ship, by 1761")
	same(t, "what is said of all", strings.Join(page.Notes, " "), "These are figures as NIST tells them, not one test under one set of conditions. “One second in so many years” is a size of error, not how long a clock ran.")
	seen := map[string]bool{}
	for range page.Clocks {
		d.Move(1)
		now := d.TheAccuracy()
		seen[now.Name] = true
		same(t, now.Name+" is told of", now.Words != "", true)
		on := 0
		for _, c := range now.Clocks {
			if c.On {
				on++
			}
		}
		same(t, "one is marked", on, 1)
	}
	same(t, "every one comes", len(seen), len(page.Clocks))
	same(t, "the first again", d.TheAccuracy().Name, page.Name)
	kept := opened(Page{Subject: Principles, Principles: PrinciplesAt{View: Accuracy, Clock: "early-mechanical-clocks"}}, Page{Subject: Principles, Principles: PrinciplesAt{View: Accuracy, Clock: "none"}})
	kept.Return(0)
	same(t, "a clock with no sentence", kept.TheAccuracy().Words, "NIST's own words: “15 minutes per day”.")
	kept.Return(1)
	same(t, "a clock there is not", kept.TheAccuracy().Name, page.Name)
	d.SeeStable()
	same(t, "accurate and stable", d.Page().Principles.Principle, "accuracy-stability")
	same(t, "it has a page", d.ThePrinciple().ID, "accuracy-stability")
	d.SeeLongitude()
	same(t, "longitude", d.Page().Laboratory.View, Longitude)
}

// FR-063: a clock whose words make no number stands beside the chart, last and with no error.
func TestAClockWithNoNumber(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Desk.Principles = principles.New(nil, []principles.Clock{{ID: "none", Name: "N", Full: "N", Quote: "very well"}, {ID: "a", SecondsPerDay: 90}})
	d.SeeAccuracy()
	page := d.TheAccuracy()
	last := page.Clocks[1]
	same(t, "it is last", last.Name+last.Says, "N")
	same(t, "it has no error", last.Error, 0)
	same(t, "the other", page.Clocks[0].Says, "1.5 minutes")
}
