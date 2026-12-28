package application

import (
	"math"
	"strconv"

	"remarkablepro-common/application/atlas"

	"chronarium/internal/domain/laboratory"
)

// SteadySeries is one of the clocks whose steadiness is worked out.
type SteadySeries int

// The series. All but the first are made by the app.
const (
	Recorded SteadySeries = iota
	Tried
	Steady
	Growing
	steadySeries
)

// steadyOf is what is said of a series. Middle is where the two stretches that are shown meet.
type steadyOf struct {
	name, title, says string
	middle            int
	up                Scale
	across            int // the steps of the scale across
}

var steadies = [steadySeries]steadyOf{
	Recorded: {name: "UTC(NIST)", title: "Recorded: ns that UTC was ahead of UTC(NIST)", says: "UTC(NIST) is the UTC that NIST keeps in the United States.", middle: 318},
	Tried:    {name: "NIST's test", title: "Made by the app: seconds fast, by second", says: "NIST gives these 1000 steps to try such sums with.", middle: 500, up: scaleOf(600, 3, ""), across: 5},
	Steady:   {name: "Steady gain", title: "Made by the app: seconds fast, by day", says: "This clock gains 10.5 seconds every day.", middle: 50, up: scaleOf(1200, 4, ""), across: 5},
	Growing:  {name: "Growing gain", title: "Made by the app: seconds fast, by day", says: "This clock gains 0.1 seconds more with each day.", middle: 50, up: scaleOf(600, 3, ""), across: 5},
}

// averages is how many averaging times each has (FR-072); a test holds them to the points.
var averages = [steadySeries]int{Recorded: 7, Tried: 8, Steady: 5, Growing: 5}

// SteadinessPage is the experiment of how evenly a clock runs (FR-084).
type SteadinessPage struct {
	Series []string // each by its number
	Chosen SteadySeries
	Over   Setting // the averaging time
	Track  Track

	Says    string // of the series
	Rows    []atlas.Row
	Words   string
	Grounds Grounds
	// Chart is the deviation by the averaging time. A clock that wanders by nothing has no place on it:
	// it has Nothing instead.
	Chart   Chart
	Nothing *Nothing
}

// Track is a series as it ran. Lines are its runs, Stretch the three points one pair of stretches
// is of and Each how long one is.
type Track struct {
	Title      string
	Across, Up Scale
	Lines      [][][2]float64
	Gap        *Mark // where points are missing with how many; nil for none
	Stretch    [3][2]float64
	Each       string
}

// Nothing is what is said where the deviation is 0.
type Nothing struct {
	Figure, Under string
	Words         []string
}

// steadily is a series by its number.
func (d *Desk) steadily(of SteadySeries) spaced {
	switch of {
	case Tried:
		return spaced{laboratory.NISTTest()}
	case Steady:
		return spaced{laboratory.SteadyGain()}
	case Growing:
		return spaced{laboratory.GrowingGain()}
	}
	return spaced{d.Readings.Record.Series()}
}

// ChooseSeries takes another series, its averaging time the longest there is where it has none so
// long.
func (d *Desk) ChooseSeries(of SteadySeries) {
	at := &d.page.Laboratory.Steady
	at.Series, at.Average = of, min(at.Average, averages[of])
}

// TheSteadiness is that page.
func (d *Desk) TheSteadiness() SteadinessPage {
	set := d.page.Laboratory.Steady
	s, of := d.steadily(set.Series), steadies[set.Series]
	points := s.Averages()[set.Average-1]
	deviation, pairs := s.Deviation(points)
	page := SteadinessPage{
		Chosen: set.Series, Over: d.setting(AverageKnob, "Averaging time", s.lasting(points)), Track: d.track(set.Series, s, points), Says: of.says,
		Rows: []atlas.Row{
			resultRow("Allan deviation", "over "+s.lasting(points), smallOrPlain(deviation)),
			resultRow("Typical change of pace", s.among("in each day", "in each second"), paceOf(deviation*math.Sqrt2*float64(s.pace()))),
			resultRow("Points", s.spacing(), strconv.Itoa(s.Held())),
			resultRow("Pairs of stretches compared", "", strconv.Itoa(pairs)),
		},
		Words: "The red points mark two stretches side by side. How much did the pace change from the first to the second? The Allan deviation sums that up for every such pair.",
		Grounds: Grounds{
			Formulas: []string{"s² = Σ (x₃ − 2 x₂ + x₁)² / (2 t² n)"},
			Letters:  "s Allan deviation; x₁ x₂ x₃ readings t apart; t averaging time; n pairs. This is the overlapping estimator: a pair starts at every point.",
			Granted:  "Points stand evenly apart. No pair reaches across a missing one. t is at most a third of the longest run.",
		},
	}
	for _, one := range steadies {
		page.Series = append(page.Series, one.name)
	}
	if deviation == 0 {
		page.Nothing = &Nothing{Figure: "0", Under: "at every averaging time", Words: []string{"The chart's scale goes by tens, so 0 has no place on it."}}
		if p := d.Principles.One("accuracy-stability"); p != nil {
			page.Nothing.Words = append(page.Nothing.Words, sentenceWith(p.Words, "quartz watch that gains"))
		}
		return page
	}
	page.Chart = s.wandering(points)
	return page
}
