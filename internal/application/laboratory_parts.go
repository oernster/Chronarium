package application

import (
	"math"
	"strconv"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/figures"

	"chronarium/internal/domain/laboratory"
)

// Setting is a figure of an experiment that arrows change (FR-071). Less and More of its Stepper
// are false where it is at a limit; Limit then says which (FR-072).
type Setting struct {
	atlas.Stepper
	Knob  Knob
	Limit string
}

// What stands beside a setting at its limit.
const (
	theLeast = "the least"
	theMost  = "the most"
)

func (d *Desk) setting(k Knob, label, value string) Setting {
	v, limits := *d.page.Laboratory.knob(k), knobSteps[min(k, TeethKnob)].limits
	s := Setting{Knob: k, Stepper: atlas.Stepper{Label: label, Value: value, Less: v > limits.Least, More: v < limits.Most}}
	switch {
	case !s.Less:
		s.Limit = theLeast
	case !s.More:
		s.Limit = theMost
	}
	return s
}

// Grounds are what a result stands on: its formulas, what each letter in them is and what is
// taken for granted.
type Grounds struct {
	Formulas         []string
	Letters, Granted string
}

// Chart is some curves over two scales that start at 0, with the reader's own point.
type Chart struct {
	Title      string
	Across, Up Scale
	Curves     []Curve
	Point      [2]float64
	Says       string // of the point
}

// Curve is a line of a chart by the units of its scales.
type Curve struct {
	Name   string
	Points [][2]float64
}

// Scale runs from 0 to Most with a mark at every step of it.
type Scale struct {
	Most  float64
	Marks []Mark
}

// Mark is a place on a scale with what is written there.
type Mark struct {
	At    float64
	Label string
}

// scaleOf is a scale with so many equal steps, its last mark with a unit.
func scaleOf(most float64, steps int, unit string) Scale {
	s := Scale{Most: most}
	for i := range steps + 1 {
		at := most * float64(i) / float64(steps)
		m := Mark{At: at, Label: five(at)}
		if i == steps {
			m.Label += unit
		}
		s.Marks = append(s.Marks, m)
	}
	return s
}

// reaching is a scale of round steps, five at the most, that a value stands on.
func reaching(most float64, unit string) Scale {
	const steps, ten = 5, 10
	if most <= 0 {
		return scaleOf(steps, steps, unit)
	}
	by := math.Pow(ten, math.Floor(math.Log10(most/steps)))
	for _, times := range []float64{2, 2.5, 2} { // 1, 2, 5 and 10 times a power of ten
		if by*steps >= most {
			break
		}
		by *= times
	}
	n := math.Ceil(most / by)
	return scaleOf(n*by, int(n), unit)
}

const (
	mostDigits = 5 // the most a result shows (NFR-DIGITS-001)
	perKilo    = 1000
)

// five is a result in at most five digits, with no comma in it, as the pages of the sources
// write 32768.
func five(v float64) string {
	return strings.ReplaceAll(figures.Plain(v, mostDigits).String(), ",", "")
}

// withSign is a whole number with its sign; 0 has none.
func withSign(n int) string {
	switch {
	case n > 0:
		return "+" + strconv.Itoa(n)
	case n < 0:
		return figures.Minus + strconv.Itoa(-n)
	}
	return "0"
}

func metresOf(centimetres int) string { return five(float64(inMetres(centimetres))) + " m" }

func inDegrees(n int) string { return strconv.Itoa(n) + "°" }

func inSeconds(s laboratory.Seconds) string { return five(float64(s)) + " s" }

func inKilometres(m laboratory.Metres) string { return five(float64(m)/perKilo) + " km" }

// inDays is so many days in words.
func inDays(n int) string {
	if n == 1 {
		return "1 day"
	}
	return strconv.Itoa(n) + " days"
}

// pull is the gravity of a world. Its digits are the source's.
func pull(w laboratory.World) string {
	return strconv.FormatFloat(float64(w.Gravity()), 'f', -1, 64) + " m/s²"
}

// resultRow is a figure of an experiment.
func resultRow(label, note, value string) atlas.Row {
	return atlas.Row{Label: label, Note: note, Value: value, Short: value}
}

// sentenceWith is the first sentence of some words with a part in it; empty where none has.
func sentenceWith(of []cited.Words, part string) string {
	for _, w := range of {
		for _, s := range w.Sentences {
			if strings.Contains(s, part) {
				return s
			}
		}
	}
	return ""
}
