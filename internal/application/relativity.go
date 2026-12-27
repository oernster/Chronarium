package application

import (
	"math"
	"strconv"

	"remarkablepro-common/application/atlas"

	"chronarium/internal/domain/laboratory"
)

// RelativityPage is the experiment of a clock that is higher and of one that goes by (FR-081). They
// are two, side by side.
type RelativityPage struct {
	Higher, Faster RelativityHalf
	Units          string // what the short names of the units are
	// Orbit is headed by Neither: neither half is the whole of a satellite's clock.
	Neither, Orbit string
	Granted        string
}

// RelativityHalf is one of the two. Shown is its setting as the drawing has it.
type RelativityHalf struct {
	Title, Shown string
	Setting      Setting
	Rows         []atlas.Row
	Grounds      Grounds // with no word of what is taken for granted
	Chart        Chart
}

// satellite is how fast one of the GPS goes, in metres a second, by the article the formula is
// from.
const satellite = 3874

const rowDays = 365 // days, of a row

// TheRelativity is that page.
func (d *Desk) TheRelativity() RelativityPage {
	set := d.page.Laboratory.Relativity
	page := RelativityPage{
		Higher: set.higher(), Faster: set.faster(),
		Units:   "ns, μs and ms are billionths, millionths and thousandths of a second.",
		Neither: "Neither is the whole of a satellite's orbit",
		Orbit:   "A satellite is both high and fast.",
		Granted: "Height: both clocks at rest, gravity the same all the way up; at 10 km that makes the gain 0.16% too large. Speed: steady, in a straight line, measured by those who stay.",
	}
	page.Higher.Setting = d.setting(HeightKnob, "Difference of height", strconv.Itoa(set.Metres)+" m")
	speed := "Speed"
	if set.Speed == satellite {
		speed = "Speed of a GPS satellite"
	}
	page.Faster.Setting = d.setting(SpeedKnob, speed, page.Faster.Shown)
	if p := d.Principles.One("relativity"); p != nil {
		if says := sentenceWith(p.Words, "Combined"); says != "" {
			page.Orbit += " Of the GPS satellites the source says: " + says
		}
	}
	return page
}

func (s RelativitySet) higher() RelativityHalf {
	const kilometres, steps = 10, 2
	up := laboratory.Metres(s.Metres)
	shown := strconv.Itoa(s.Metres) + " m"
	if s.Metres >= perKilo {
		shown = inKilometres(up)
	}
	aDay := func(up laboratory.Metres) float64 { return laboratory.Higher(up) * float64(laboratory.Day) / nano }
	return RelativityHalf{
		Title: "Higher: the clock gains", Shown: shown, Rows: ratesOf("It gains", laboratory.Higher(up)),
		Grounds: Grounds{Formulas: []string{"gain = g × h / c²"}, Letters: "g gravity, h height, c speed of light"},
		Chart: Chart{
			Title: "ns gained a day, by km", Across: scaleOf(kilometres, steps, ""), Up: reaching(aDay(kilometres*perKilo), ""),
			Curves: []Curve{{Points: [][2]float64{{}, {kilometres, aDay(kilometres * perKilo)}}, Mine: true}},
			Point:  [2]float64{float64(up) / perKilo, aDay(up)}, Says: shown,
		},
	}
}

func (s RelativitySet) faster() RelativityHalf {
	const points, quarter = 60, math.Pi / 2
	v := laboratory.MetresPerSecond(s.Speed)
	shown := strconv.Itoa(s.Speed) + " m/s"
	c := Chart{
		Title:  "Its second, by its speed",
		Across: Scale{Most: 1, Marks: []Mark{{At: 0, Label: "0"}, {At: .5, Label: "half"}, {At: 1, Label: "light"}}},
		Up:     Scale{Most: 1, Marks: []Mark{{At: 0, Label: "0 s"}, {At: .5, Label: "0.5 s"}, {At: 1, Label: "1 s"}}},
		Point:  [2]float64{float64(v / laboratory.Light), 1 - laboratory.Slower(v)}, Says: shown,
	}
	round := Curve{Mine: true}
	for i := range points + 1 { // a quarter of a circle
		sin, cos := math.Sincos(quarter * float64(i) / points)
		round.Points = append(round.Points, [2]float64{sin, cos})
	}
	c.Curves = []Curve{round}
	return RelativityHalf{
		Title: "Faster: the clock loses", Shown: shown, Rows: ratesOf("It loses", laboratory.Slower(v)),
		Grounds: Grounds{Formulas: []string{"loss = 1 − √(1 − v² / c²)"}, Letters: "v speed, c speed of light, " + strconv.Itoa(int(laboratory.Light)) + " m/s"},
		Chart:   c,
	}
}

// ratesOf is what a clock gains or loses that is wrong by a share of the time that passes.
func ratesOf(does string, share float64) []atlas.Row {
	return []atlas.Row{
		resultRow(does, "each day", inBillionths(share*float64(laboratory.Day))),
		resultRow(does, "in 365 days", inShort(share*float64(laboratory.Day)*rowDays)),
		resultRow("1 s takes", "", inLong(1/share)),
	}
}

// unit is one of time, by how many seconds it has.
type unit struct {
	name string
	of   float64
}

const (
	nano     = 1e-9
	yearDays = 365.25
)

var (
	shorts = []unit{{"ns", nano}, {"μs", 1e-6}, {"ms", 1e-3}, {"s", 1}}
	longs  = []unit{{"s", 1}, {"minutes", 60}, {"hours", 3600}, {"days", float64(laboratory.Day)}}
	ages   = []unit{{"years", 1}, {"thousand years", 1e3}, {"million years", 1e6}}
)

// in is a length of time in the largest unit it has one of.
func in(units []unit, v float64) string {
	u := units[0]
	for _, next := range units[1:] {
		if v < next.of {
			break
		}
		u = next
	}
	return five(v/u.of) + " " + u.name
}

// inBillionths is some seconds as so many ns where that has no more than four digits before the
// point, as the sources give it.
func inBillionths(seconds float64) string {
	const few = 10_000
	if seconds < few*nano {
		return five(seconds/nano) + " ns"
	}
	return inShort(seconds)
}

// inShort is some seconds in the unit that suits them, for less than a day or so.
func inShort(seconds float64) string {
	if seconds < longs[1].of {
		return in(shorts, seconds)
	}
	return in(longs, seconds)
}

// inLong is some seconds in the unit that suits them, up to the age of the world.
func inLong(seconds float64) string {
	if years := seconds / float64(laboratory.Day) / yearDays; years >= 1 {
		return in(ages, years)
	}
	return in(longs, seconds)
}
