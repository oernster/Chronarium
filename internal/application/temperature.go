package application

import (
	"strconv"

	"remarkablepro-common/application/atlas"

	"chronarium/internal/domain/laboratory"
)

// TemperaturePage is the experiment of a rod that grows with warmth (FR-080).
type TemperaturePage struct {
	Rod  laboratory.Rod
	Rods []string // each by its number
	// Hot says that the second pendulum is warmer than the first, After what it is called. Share
	// is the part of its length that its rod is drawn longer by; below 0 for shorter. Grown is
	// how much that is and Drawn what is said of it.
	Hot          bool
	Share        float64
	After        string
	Grown, Drawn string

	// The settings.
	Warmer, Long Setting

	Rows    []atlas.Row
	Words   string // of a source; empty for none
	Grounds Grounds
	Chart   Chart
}

// perMetreInMM is how many millimetres are in one.
const perMetreInMM = 1000

func inMillimetres(m laboratory.Metres) string { return five(float64(max(m, -m))*perMetreInMM) + " mm" }

// degreesOf is a difference of warmth in words.
func degreesOf(warmer int) string {
	switch {
	case warmer > 0:
		return strconv.Itoa(warmer) + " °C warmer"
	case warmer < 0:
		return strconv.Itoa(-warmer) + " °C colder"
	}
	return "As warm as before"
}

// drawnTimes is how many times too large the growth of a rod is drawn: as many as leave it room.
func drawnTimes(share float64) int {
	const most = .47 // of the rod's length
	times := 100_000
	for _, fewer := range []int{10_000, 1000, 500} {
		if share*float64(times) <= most {
			break
		}
		times = fewer
	}
	return times
}

// TheTemperature is that page.
func (d *Desk) TheTemperature() TemperaturePage {
	set := d.page.Laboratory.Heat
	long, warmer := inMetres(set.Centimetres), laboratory.Celsius(set.Warmer)
	grows, each, loses := set.Rod.Grows(long, warmer), set.Rod.Loses(1), set.Rod.Loses(warmer)
	share := float64(grows / long)
	times := drawnTimes(max(share, -share))
	page := TemperaturePage{
		Rod: set.Rod, Hot: set.Warmer > 0, After: degreesOf(set.Warmer), Share: share * float64(times),
		Grown: inMillimetres(grows), Drawn: "longer, drawn " + strconv.Itoa(times) + " times too large",
		Warmer: d.setting(WarmerKnob, "Warmer by", strconv.Itoa(set.Warmer)+" °C"), Long: d.setting(RodKnob, "Length of the rod", metresOf(set.Centimetres)),
		Grounds: Grounds{
			Formulas: []string{"growth = a × L × t", "loss = 86400 × (1 − 1 / √(1 + a × t))"},
			Letters:  "a expansion, L length, t °C warmer; loss a day in s",
			Granted:  "Only the rod changes, evenly with each degree; fir is taken along its grain. In a real clock the bob, the spring, the oil and the air change too.",
		},
		Chart: set.chart(),
	}
	rod, clock, by := "The rod grows", "The clock loses", "for "+strconv.Itoa(set.Warmer)+" °C"
	switch {
	case set.Warmer < 0:
		rod, clock, by = "The rod shrinks", "The clock gains", "for "+strconv.Itoa(-set.Warmer)+" °C colder"
		page.Drawn = "shorter, drawn " + strconv.Itoa(times) + " times too large"
		page.Warmer.Label, page.Warmer.Value = "Colder by", strconv.Itoa(-set.Warmer)+" °C"
	case set.Warmer == 0:
		page.Drawn = "of difference"
	}
	page.Rows = []atlas.Row{
		resultRow(set.Rod.String()+" grows", "each metre, each °C", inMillimetres(set.Rod.Grows(1, 1))),
		resultRow(rod, by, page.Grown),
		resultRow("The clock loses", "each day, for 1 °C", inSeconds(each)),
		resultRow(clock, "each day, "+by, inSeconds(max(loses, -loses))),
	}
	for r := range laboratory.Rods {
		page.Rods = append(page.Rods, r.String())
	}
	if p := d.Principles.One("heat"); p != nil {
		page.Words = sentenceWith(p.Words, "George Graham")
	}
	return page
}

// rodNames are where the lines of the rods are named, each clear of the others.
var rodNames = map[laboratory.Rod]*Named{
	laboratory.Steel: {Point: [2]float64{-38.4, -14}}, laboratory.Brass: {Point: [2]float64{-38.4, -27}}, laboratory.Aluminium: {Point: [2]float64{-25, -34}},
	laboratory.Invar: {Point: [2]float64{-38.4, 3.4}}, laboratory.FirWood: {Point: [2]float64{38.4, 7.6}, End: true},
}

// chart is what a clock with each rod loses in a day by how much warmer it is. Fused quartz grows
// as little as Invar 36, so one line stands for the two.
func (s HeatSet) chart() Chart {
	const steps, points = 2, 20 // to either side of 0
	loses := float64(s.Rod.Loses(laboratory.Celsius(s.Warmer)))
	most := float64(WarmerLimits.Most)
	c := Chart{
		Title: "Seconds lost in a day, by °C warmer", Across: balanced(most, steps, ""), Up: balanced(most, steps, " s"),
		Point: [2]float64{float64(s.Warmer), loses}, Says: inSeconds(laboratory.Seconds(max(loses, -loses))),
		Above: Either{"loses, above the line", "loses, above"}, Below: Either{"gains, below it", "gains, below"},
	}
	for r := range laboratory.Rods {
		if r == laboratory.FusedQuartz {
			continue
		}
		curve := Curve{Name: Either{r.String(), r.String()}, Mine: r == s.Rod, At: rodNames[r]}
		if r == laboratory.Invar {
			curve.Name, curve.Mine = Either{"Invar 36, fused quartz", "Invar, quartz"}, curve.Mine || s.Rod == laboratory.FusedQuartz
		}
		for i := -points; i <= points; i++ {
			t := most * float64(i) / points
			curve.Points = append(curve.Points, [2]float64{t, float64(r.Loses(laboratory.Celsius(t)))})
		}
		c.Curves = append(c.Curves, curve)
	}
	return c
}
