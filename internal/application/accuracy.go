package application

import (
	"cmp"
	"math"
	"slices"

	"chronarium/internal/domain/principles"
)

// What the chart says of its figures (FR-064).
const (
	notOneTest = "These are figures as NIST tells them, not one test under one set of conditions."
	notARun    = "“One second in so many years” is a size of error, not how long a clock ran."
)

// firstTold is the clock told of when the chart opens; stableID the principle it leads to.
const (
	firstTold = "harrison-s-clock-on-a-ship"
	stableID  = "accuracy-stability"
)

// AccuracyClock is a clock on the chart (FR-063). Error is the seconds it gains or loses in a day
// and Says the same in words; one whose words make no number has 0 and none.
type AccuracyClock struct {
	Name, Quote, Says string
	Error             float64
	On                bool // told of under the chart
}

// PowerOfTen is a line of the chart's scale; Words are written over some.
type PowerOfTen struct {
	Of    int
	Words string
}

// AccuracyPage is the chart, the clocks that err most first.
type AccuracyPage struct {
	Clocks []AccuracyClock
	Scale  []PowerOfTen
	// Name and Words are of the clock told of; Notes what no figure on the chart says.
	Name, Words string
	Notes       []string
}

// powers are the words of the powers of ten that have some, in seconds.
var powers = map[int]string{3: "1,000 s", 0: "1 second", -3: "thousandth", -6: "millionth", -9: "billionth", -12: "trillionth"}

// TheAccuracy is that page.
func (d *Desk) TheAccuracy() AccuracyPage {
	all := d.clocksByError()
	page := AccuracyPage{Notes: []string{notOneTest, notARun}}
	low, high := 0.0, 0.0
	told := d.clockTold(all)
	for i, c := range all {
		of := AccuracyClock{Name: c.Name, Quote: quoted(c.Quote), On: i == told}
		if c.SecondsPerDay > 0 {
			of.Error, of.Says = c.SecondsPerDay, inADay(c.SecondsPerDay)
			if c.Under {
				of.Says = "under " + of.Says
			}
			e := math.Log10(c.SecondsPerDay)
			low, high = min(low, math.Floor(e)), max(high, math.Ceil(e))
		}
		page.Clocks = append(page.Clocks, of)
	}
	for e := int(low); e <= int(high); e++ {
		page.Scale = append(page.Scale, PowerOfTen{e, powers[e]})
	}
	one := all[told]
	page.Name, page.Words = one.Full, one.Sentence
	if one.Date != "" {
		page.Name += ", " + one.Date
	}
	if one.Sentence == "" {
		page.Words = "NIST's own words: " + quoted(one.Quote) + "."
	}
	return page
}

func quoted(words string) string { return "“" + words + "”" }

// clocksByError are the clocks, those that err most first; one whose words make no number is last.
func (d *Desk) clocksByError() []principles.Clock {
	all := slices.Clone(d.Principles.Clocks)
	slices.SortStableFunc(all, func(a, b principles.Clock) int { return cmp.Compare(b.SecondsPerDay, a.SecondsPerDay) })
	return all
}

// placeOfClock is where a clock stands in the data; -1 for none.
func (d *Desk) placeOfClock(id string) int {
	return slices.IndexFunc(d.Principles.Clocks, func(c principles.Clock) bool { return c.ID == id })
}

// clockTold is the place among all of the clock told of under the chart.
func (d *Desk) clockTold(all []principles.Clock) int {
	id := or(d.page.Principles.Clock, firstTold)
	return max(0, slices.IndexFunc(all, func(c principles.Clock) bool { return c.ID == id }))
}

// parts are the parts of a second with a name of their own, by how many make one.
var parts = []struct {
	many float64
	name string
}{{1e3, "thousandth"}, {1e6, "millionth"}, {1e9, "billionth"}, {1e12, "trillionth"}}

// inADay is an error in plain units: a figure below a hundredth of a second to one digit, since
// NIST's words give no more.
func inADay(seconds float64) string {
	const (
		minute, least, enough = 60, .01, .5 // enough of a part to be told in it
		plain, few            = 3, 1        // digits
	)
	many := func(n float64, digits int, unit string) string {
		n = rounded(n, digits)
		said := inDigits(n, plain) + " " + unit
		if n > 1 {
			said += "s"
		}
		return said
	}
	switch {
	case seconds >= minute:
		return many(seconds/minute, plain, "minute")
	case seconds >= least:
		return many(seconds, plain, "second")
	}
	for _, p := range parts[:len(parts)-1] {
		if n := seconds * p.many; n >= enough {
			return many(n, few, p.name)
		}
	}
	last := parts[len(parts)-1]
	return many(seconds*last.many, few, last.name)
}

// rounded is a number to so many digits.
func rounded(v float64, digits int) float64 {
	const ten = 10
	to := math.Pow(ten, float64(digits-1)-math.Floor(math.Log10(v)))
	return math.Round(v*to) / to
}

// SeeStable shows the principle that accurate is not the same as stable; SeeLongitude the
// experiment of what an error of a clock does at sea.
func (d *Desk) SeeStable()    { d.SeePrinciple(stableID) }
func (d *Desk) SeeLongitude() { d.SeeExperiment(Longitude) }
