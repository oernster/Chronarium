package application

import (
	"math"
	"strconv"
	"strings"
	"time"

	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/figures"

	"chronarium/internal/domain/laboratory"
)

// spaced is a series with the words for its times. Its points are some days or some seconds apart.
type spaced struct{ laboratory.Series }

func (s spaced) daily() bool { return s.Every >= laboratory.Day }

// pace is the length of time that a change of pace is given for.
func (s spaced) pace() laboratory.Seconds {
	if s.daily() {
		return laboratory.Day
	}
	return 1
}

// each is how many days or seconds are from one point to the next.
func (s spaced) each() int { return int(s.Every / s.pace()) }

// among is one of two words, for days or for seconds.
func (s spaced) among(days, seconds string) string {
	if s.daily() {
		return days
	}
	return seconds
}

// lasting is as long as so many points.
func (s spaced) lasting(points int) string {
	n := points * s.each()
	return s.among(inDays(n), strconv.Itoa(n)+" s")
}

// spacing says how far apart the points are and how many are missing.
func (s spaced) spacing() string {
	every, missing := s.among("day", "second"), "none"
	if n := s.each(); n > 1 {
		every = inDays(n)
	}
	if n := len(s.Points) - s.Held(); n > 0 {
		missing = strconv.Itoa(n)
	}
	return "one every " + every + ", " + missing + " missing"
}

// track is a series as it ran with the two stretches of so many points each side of its middle.
func (d *Desk) track(of SteadySeries, s spaced, points int) Track {
	is := steadies[of]
	t := Track{Title: is.title, Each: s.lasting(points) + " each", Up: is.up}
	starts, unit := 0, float64(s.Unit)
	if of == Recorded {
		first := d.Readings.Record.First
		t.Across, starts = twoYears(first, first.AddDays((len(s.Points)-1)*s.each()))
		unit = 1
		t.Up = inFives(s.Points)
	} else {
		t.Across = scaleOf(float64(len(s.Points)-1), is.across, "")
	}
	at := func(i int) [2]float64 { return [2]float64{float64(starts + i*s.each()), s.Points[i] * unit} }
	ends := -1
	for _, r := range s.Runs() {
		if ends >= 0 {
			t.Gap = &Mark{At: float64(starts) + float64(s.each()*(ends+r.From))/2, Label: strconv.Itoa(r.From-ends-1) + " points missing"}
		}
		var line [][2]float64
		for i := range r.Points {
			line = append(line, at(r.From+i))
		}
		t.Lines, ends = append(t.Lines, line), r.From+len(r.Points)-1
	}
	for i := range t.Stretch {
		t.Stretch[i] = at(is.middle + (i-1)*points)
	}
	return t
}

// twoYears is a scale of whole years, every other one marked, that holds two days; the first of
// them is so many days from its start.
func twoYears(first, last dates.Date) (s Scale, starts int) {
	const by = 2
	from := dates.Date{Year: first.Year, Month: time.January, Day: 1}
	for y := first.Year; ; y += by {
		at := dates.Date{Year: y, Month: time.January, Day: 1}
		s.Marks = append(s.Marks, Mark{At: float64(at.Since(from)), Label: strconv.Itoa(y)})
		if at.After(last) {
			s.Most = float64(at.Since(from))
			return s, first.Since(from)
		}
	}
}

// inFives is a scale of steps of five that holds every point.
func inFives(points []float64) (s Scale) {
	const by = 5
	for _, p := range points {
		if !math.IsNaN(p) {
			s.Least, s.Most = min(s.Least, math.Floor(p/by)*by), max(s.Most, math.Ceil(p/by)*by)
		}
	}
	for v := s.Least; v <= s.Most; v += by {
		s.Marks = append(s.Marks, Mark{At: v, Label: signed(v)})
	}
	return s
}

// signed is a whole number, one below 0 with its sign.
func signed(v float64) string {
	if v < 0 {
		return figures.Minus + five(-v)
	}
	return five(v)
}

// wandering is the chart of the deviation by the averaging time, both by powers of ten.
func (s spaced) wandering(points int) Chart {
	c := Chart{
		Title: "Allan deviation, by averaging time in " + s.among("days", "seconds"), Brief: "Deviation, by averaging time in " + s.among("days", "s"),
		Above: Either{"lower is steadier", "lower is steadier"},
	}
	line := Curve{Mine: true, Dots: true}
	least, most := math.Inf(1), math.Inf(-1)
	for _, n := range s.Averages() {
		v, _ := s.Deviation(n)
		p := [2]float64{math.Log10(float64(n * s.each())), math.Log10(v)}
		least, most = min(least, p[1]), max(most, p[1])
		line.Points = append(line.Points, p)
		if n == points {
			c.Point, c.Says = p, smallOrPlain(v)
		}
	}
	c.Curves = []Curve{line}
	c.Across = tens(line.Points[0][0], line.Points[len(line.Points)-1][0], func(e int) string { return five(math.Pow10(e)) })
	c.Up = tens(least, most, tenTo)
	return c
}

// tens is a scale of the powers of ten that hold two logarithms.
func tens(least, most float64, called func(e int) string) Scale {
	s := Scale{Least: math.Floor(least), Most: math.Ceil(most)}
	for e := s.Least; e <= s.Most; e++ {
		s.Marks = append(s.Marks, Mark{At: e, Label: called(int(e))})
	}
	return s
}

// smallOrPlain is a share with three digits and a power of ten; 0 as it is.
func smallOrPlain(v float64) string {
	const digits, ten = 2, 10
	if v == 0 {
		return "0"
	}
	e := math.Floor(math.Log10(v))
	return strconv.FormatFloat(v/math.Pow(ten, e), 'f', digits, 64) + " × " + tenTo(int(e))
}

var raised = strings.NewReplacer("-", "⁻", "0", "⁰", "1", "¹", "2", "²", "3", "³", "4", "⁴", "5", "⁵", "6", "⁶", "7", "⁷", "8", "⁸", "9", "⁹")

// tenTo is a power of ten.
func tenTo(e int) string { return "10" + raised.Replace(strconv.Itoa(e)) }

// paceOf is a change of pace in two digits; that of a clock that has none is in seconds.
func paceOf(seconds float64) string {
	const digits = 2
	u := shorts[0]
	for _, next := range shorts[1:] {
		if seconds >= next.of || seconds == 0 {
			u = next
		}
	}
	return figures.Plain(seconds/u.of, digits).String() + " " + u.name
}
