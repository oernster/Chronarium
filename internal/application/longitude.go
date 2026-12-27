package application

import (
	"strconv"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/figures"

	"chronarium/internal/domain/laboratory"
)

// LongitudePage is the experiment of a clock that is wrong at sea (FR-075).
type LongitudePage struct {
	Latitude int
	Parallel string // what is under the globe
	// Way is where the clock puts the ship: -1 west of where it is, 1 east, 0 where it is. Wrong
	// is how far from there.
	Way   int
	Wrong string

	// The settings. Brief is that of the rate where there is less room.
	Rate, Brief, Days, North Setting

	Rows    []atlas.Row
	Words   string // of a source; empty for none
	Grounds Grounds
	Chart   Chart
}

// TheLongitude is that page.
func (d *Desk) TheLongitude() LongitudePage {
	set := d.page.Laboratory.Longitude
	rate := laboratory.PartsPerMillion(set.Rate)
	wrong := rate.Error(laboratory.Day * laboratory.Seconds(set.Days))
	size := laboratory.Seconds(max(wrong, -wrong))
	along := size.Longitude().Along(laboratory.Degrees(set.Latitude))

	page := LongitudePage{
		Latitude: set.Latitude, Parallel: "The parallel of " + inDegrees(set.Latitude), Wrong: inKilometres(along),
		Days: d.setting(DaysKnob, "Time at sea", inDays(set.Days)), North: d.setting(LatitudeKnob, "Latitude", inDegrees(set.Latitude)),
		Grounds: Grounds{
			Formulas: []string{"error = rate × time", "longitude = error × 360° / 24 hours", "distance = R cos(latitude) × angle"},
			Letters:  "R radius of the Earth, " + five(float64(laboratory.EarthRadius)/perKilo) + " km; angle in radians",
			Granted:  "A rate that never changes, a day of 24 hours, a round Earth. This explains the method and finds no position.",
		},
		Chart: set.chart(float64(along) / perKilo),
	}
	does, turns, sign, put := "", "The clock gains", "", "where it is"
	switch {
	case set.Rate > 0:
		does, sign, put, page.Way = ", gaining", "+", "too far west", -1
	case set.Rate < 0:
		does, turns, sign, put, page.Way = ", losing", "The clock loses", figures.Minus, "too far east", 1
	}
	page.Rate = d.setting(RateKnob, "The clock's rate"+does, withSign(set.Rate)+" parts in a million")
	page.Brief = d.setting(RateKnob, "The clock's rate"+does, withSign(set.Rate)+" in a million")
	each := rate.Error(laboratory.Day)
	page.Rows = []atlas.Row{
		resultRow(turns, "each day", inSeconds(max(each, -each))),
		resultRow("Its error", "after "+inDays(set.Days), sign+inSeconds(size)),
		resultRow("Longitude wrong by", "minutes of arc", five(float64(size.Longitude()))+"′"),
		resultRow("Along the parallel", "at "+inDegrees(set.Latitude), page.Wrong),
		resultRow("Along the equator", "", inKilometres(size.Longitude().Along(0))),
		resultRow("The clock puts the ship", "", put),
	}
	if p := d.Principles.One("longitude"); p != nil {
		page.Words = sentenceWith(p.Words, "four minutes")
	}
	return page
}

// chart is how far wrong the ship is put by days at sea, on the equator and on the parallel.
func (s LongitudeSet) chart(wrong float64) Chart {
	const usual, steps = 60, 4 // days; a longer time has a longer scale
	most := usual
	if s.Days > usual {
		most = DaysLimits.Most
	}
	c := Chart{Title: "Kilometres wrong, by days at sea", Across: scaleOf(float64(most), steps, ""), Point: [2]float64{float64(s.Days), wrong}, Says: five(wrong) + " km"}
	at := func(latitude int) float64 {
		wrong := laboratory.PartsPerMillion(max(s.Rate, -s.Rate)).Error(laboratory.Day * laboratory.Seconds(most))
		return float64(wrong.Longitude().Along(laboratory.Degrees(latitude))) / perKilo
	}
	c.Up = reaching(at(0), "")
	for _, line := range []struct {
		name     string
		latitude int
	}{{"Equator", 0}, {strconv.Itoa(s.Latitude) + "°", s.Latitude}} {
		c.Curves = append(c.Curves, Curve{Name: Either{Whole: line.name, Brief: line.name}, Mine: line.latitude == s.Latitude, Points: [][2]float64{{}, {float64(most), at(line.latitude)}}})
	}
	return c
}
