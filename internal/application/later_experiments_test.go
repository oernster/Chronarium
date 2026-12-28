package application_test

import (
	"fmt"
	"strings"
	"testing"

	. "chronarium/internal/application"
	"chronarium/internal/domain/laboratory"
	"chronarium/internal/domain/principles"
)

// FR-080: what a rod grows by with warmth and what its clock loses, worked out apart from the app.
func TestTheTemperature(t *testing.T) {
	t.Parallel()
	d := on(Temperature)
	of := d.TheTemperature()
	same(t, "steel, 10 °C warmer", figures(of.Rows), "Steel grows each metre, each °C: 0.0113 mm; The rod grows for 10 °C: 0.113 mm; The clock loses each day, for 1 °C: 0.48816 s; The clock loses each day, for 10 °C: 4.8812 s")
	same(t, "the drawing", line(of.After, of.Hot, fmt.Sprintf("%.3f", of.Share), of.Grown, of.Drawn), "10 °C warmer true 0.113 0.113 mm longer, drawn 1000 times too large")
	same(t, "the rods", strings.Join(of.Rods, ", "), "Steel, Brass, Aluminium, Invar 36, Fused quartz, Fir wood")
	same(t, "the words are the source's", strings.Contains(of.Words, "George Graham"), true)
	d.taps(WarmerKnob, -15)
	of = d.TheTemperature()
	same(t, "colder", line(of.After, of.Hot, of.Share < 0, of.Drawn, of.Warmer.Label, of.Warmer.Value), "5 °C colder false true shorter, drawn 1000 times too large Colder by 5 °C")
	same(t, "a clock that gains", of.Rows[1].Label+" "+of.Rows[3].Label+" "+of.Rows[3].Note, "The rod shrinks The clock gains each day, for 5 °C colder")
	d.taps(WarmerKnob, 5)
	of = d.TheTemperature()
	same(t, "as before", line(of.After, of.Hot, of.Share, of.Grown, of.Drawn, of.Rows[3].Value), "As warm as before false 0 0 mm of difference 0 s")
}

// FR-080: however much a rod grows, it is drawn as many times too large as leaves it room.
func TestARodHasRoomToGrow(t *testing.T) {
	t.Parallel()
	d := on(Temperature)
	for r, times := range map[laboratory.Rod]string{laboratory.Aluminium: "500", laboratory.Steel: "1000", laboratory.FirWood: "1000", laboratory.Invar: "10000"} {
		d.MakeRod(r)
		d.taps(WarmerKnob, 100)
		of := d.TheTemperature()
		same(t, r.String(), strings.Contains(of.Drawn, " "+times+" times"), true)
		same(t, "room for "+r.String(), of.Share > .05 && of.Share <= .47, true)
	}
	d.ResetExperiment()
	d.MakeRod(laboratory.FusedQuartz)
	d.taps(WarmerKnob, -9)
	same(t, "a rod that hardly grows", d.TheTemperature().Drawn, "longer, drawn 100000 times too large")
}

// FR-080: the chart has a line for each rod, one for the two that grow alike, with the reader's
// point on that of the rod chosen.
func TestTheRodsChart(t *testing.T) {
	t.Parallel()
	d := on(Temperature)
	for r := range laboratory.Rods {
		d.MakeRod(r)
		c := d.TheTemperature().Chart
		same(t, "the lines", len(c.Curves), int(laboratory.Rods)-1)
		var mine []string
		for _, curve := range c.Curves {
			same(t, "it has a place for its name", curve.At != nil, true)
			first, last := curve.Points[0], curve.Points[len(curve.Points)-1]
			same(t, "from end to end", first[0] == c.Across.Least && last[0] == c.Across.Most && first[1] >= c.Up.Least && last[1] <= c.Up.Most, true)
			if curve.Mine {
				mine = append(mine, curve.Name.Whole)
			}
		}
		same(t, "one is chosen", len(mine), 1)
		same(t, "that of "+r.String(), strings.Contains(strings.ToLower(mine[0]), strings.ToLower(r.String())), true)
	}
	c := d.TheTemperature().Chart
	said := ""
	for _, m := range c.Up.Marks {
		said += m.Label + ","
	}
	same(t, "a scale to both sides of 0", said, "−40,−20,0,20,40 s,")
}

// FR-081: what a clock gains by height and loses by speed, worked out apart from the app.
func TestTheRelativity(t *testing.T) {
	t.Parallel()
	d := on(Relativity)
	of := d.TheRelativity()
	same(t, "1 km higher", figures(of.Higher.Rows), "It gains each day: 9.4274 ns; It gains in 365 days: 3.441 μs; 1 s takes: 290.41 thousand years")
	same(t, "as fast as a satellite", figures(of.Faster.Rows), "It loses each day: 7213.8 ns; It loses in 365 days: 2.633 ms; 1 s takes: 379.53 years")
	same(t, "the settings", line(of.Higher.Shown, of.Higher.Setting.Value, of.Faster.Shown, of.Faster.Setting.Label), "1 km 1000 m 3874 m/s Speed of a GPS satellite")
	same(t, "neither is an orbit", of.Neither, "Neither is the whole of a satellite's orbit")
	same(t, "the words are the source's", strings.Contains(of.Orbit, "38.6 microseconds"), true)
	d.taps(HeightKnob, -100)
	d.taps(SpeedKnob, -100)
	of = d.TheRelativity()
	same(t, "1 m higher", of.Higher.Shown+" "+figures(of.Higher.Rows), "1 m It gains each day: 0.0094274 ns; It gains in 365 days: 3.441 ns; 1 s takes: 290.41 million years")
	same(t, "at 1 m/s", of.Faster.Setting.Label+" "+figures(of.Faster.Rows), "Speed It loses each day: 0.00048066 ns; It loses in 365 days: 0.17544 ns; 1 s takes: 5696 million years")
	d.taps(SpeedKnob, 100)
	same(t, "nearly as fast as light", figures(d.TheRelativity().Faster.Rows), "It loses each day: 23.998 hours; It loses in 365 days: 364.97 days; 1 s takes: 1.0001 s")
}

// FR-082: the time by the sun and by the stars on a date the observatory's tables give.
func TestTheSky(t *testing.T) {
	t.Parallel()
	d := on(Sky)
	of := d.TheSky()
	dials := func() (out string) {
		for _, w := range d.TheSky().Dials {
			out += w.Name + " " + w.Clock + "; "
		}
		return out
	}
	same(t, "at Greenwich", dials(), "Mean sun 12:00:00; Sundial 12:16:27; Stars 14:52:57; ")
	same(t, "the figures", figures(of.Rows), "The sundial is to within 4 s: 16 min 27 s fast; Midday by the sundial universal time: 11:43:33; The stars are ahead of mean sun, within 0.5 s: 02:52:57; The stars gain each day: 3 min 56.6 s")
	same(t, "the settings", line(of.Day.Value, of.Month.Value, of.Year.Value, of.Hour.Value, of.Minute.Value, of.East.Value), "3 November 2024 12 0 0°")
	c := of.Chart
	same(t, "the chart", line(c.Says, len(c.Curves), c.Across.Most, c.Point[0], len(c.Across.Marks), c.Across.Marks[1].Label, c.Across.Marks[1].Brief), "3 November 1 366 307 24 Jan J")
	d.taps(EastKnob, 21) // 20 by 1, then 5
	same(t, "25° east", dials(), "Mean sun 13:40:00; Sundial 13:56:27; Stars 16:32:57; ")
	d.taps(EastKnob, -200)
	same(t, "180° west", dials(), "Mean sun 00:00:00; Sundial 00:16:27; Stars 02:52:57; ")
	d.ResetExperiment()
	d.taps(MonthKnob, -9)
	same(t, "in February", strings.HasSuffix(d.TheSky().Rows[0].Value, " slow"), true)
}

// FR-082: a day is one of its month: in a shorter one it is the last there, in a leap year too.
func TestADayIsOneOfItsMonth(t *testing.T) {
	t.Parallel()
	d := on(Sky)
	at := func() string { s := d.Page().Laboratory.Sky; return line(s.Day, s.Month, s.Year) }
	d.taps(DayKnob, 100)
	same(t, "the last of November", at(), "30 11 2024")
	d.taps(MonthKnob, -9)
	same(t, "the last of February", at(), "29 2 2024")
	same(t, "there is no later day", d.TheSky().Day.Limit, "the most")
	d.taps(YearKnob, 1)
	same(t, "a year with no such day", at(), "28 2 2025")
}

// FR-070: the experiments follow each other, the last by the first.
func TestBeside(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Laboratory)
	cards := d.TheLaboratory().Cards
	for i, c := range cards {
		before, after := c.View.Beside()
		same(t, "before "+c.Name, before, cards[(i+len(cards)-1)%len(cards)].View)
		same(t, "after "+c.Name, after, cards[(i+1)%len(cards)].View)
	}
}

// FR-009, FR-080 to FR-082: a page kept with a setting that cannot be opens with the first ones,
// the other experiments as they were.
func TestSettingsThatCannotBe(t *testing.T) {
	t.Parallel()
	good := opened().Page().Laboratory
	for what, spoil := range map[string]func(at *LaboratoryAt){
		"no such rod":            func(at *LaboratoryAt) { at.Heat.Rod = laboratory.Rods },
		"a rod under the first":  func(at *LaboratoryAt) { at.Heat.Rod = -1 },
		"too warm":               func(at *LaboratoryAt) { at.Heat.Warmer = 41 },
		"no length":              func(at *LaboratoryAt) { at.Heat.Centimetres = 0 },
		"no height":              func(at *LaboratoryAt) { at.Relativity.Metres = 0 },
		"as fast as light":       func(at *LaboratoryAt) { at.Relativity.Speed = int(laboratory.Light) },
		"30 February":            func(at *LaboratoryAt) { at.Sky.Month, at.Sky.Day = 2, 30 },
		"a year past the tables": func(at *LaboratoryAt) { at.Sky.Year = 2101 },
		"no such month":          func(at *LaboratoryAt) { at.Sky.Month = 13 },
		"no such hour":           func(at *LaboratoryAt) { at.Sky.Hour = 24 },
		"no such minute":         func(at *LaboratoryAt) { at.Sky.Minute = 60 },
		"no such series":         func(at *LaboratoryAt) { at.Steady.Series = 4 },
		"a series under 0":       func(at *LaboratoryAt) { at.Steady.Series = -1 },
		"too long a time":        func(at *LaboratoryAt) { at.Steady = SteadySet{Series: Steady, Average: 6} },
		"30 February 2016":       func(at *LaboratoryAt) { at.Time.Month, at.Time.Day = 2, 30 },
		"a year past the chart":  func(at *LaboratoryAt) { at.Time.Year = 2050 },
		"no such instant month":  func(at *LaboratoryAt) { at.Time.Month = 0 },
		"no such second":         func(at *LaboratoryAt) { at.Time.Second = 86_401 },
		"too far west":           func(at *LaboratoryAt) { at.Sky.East = -181 },
	} {
		at := good
		spoil(&at)
		d := opened(Page{Subject: Laboratory, Laboratory: at})
		d.Return(0)
		same(t, what, d.Page().Laboratory, good)
	}
}

// FR-080, FR-081: a page whose source says nothing of it leaves the place empty.
func TestLaterExperimentsWithNoWords(t *testing.T) {
	t.Parallel()
	d := on(Temperature)
	for _, of := range [][]principles.Principle{nil, {{ID: "heat"}, {ID: "relativity"}}} {
		d.Desk.Principles = principles.New(of, nil)
		same(t, "of a warm rod", d.TheTemperature().Words, "")
		same(t, "of an orbit", d.TheRelativity().Orbit, "A satellite is both high and fast.")
	}
}
