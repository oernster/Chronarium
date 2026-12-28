package application

import (
	"cmp"
	"fmt"
	"strconv"
	"time"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/dates"

	"chronarium/internal/domain/laboratory"
)

// TimeScalesPage is the experiment of one instant on four ways to count the seconds (FR-085).
type TimeScalesPage struct {
	Heads [3]string // over the three seconds of the table
	Table []ScaleRow
	// The settings: the day, the month, the year, the hour, the minute and the second, by UTC.
	Sets []Setting
	Leap atlas.Stepper // from one leap second to the next

	Rows    []atlas.Row
	Words   string // of a source; empty for none
	Grounds Grounds
	Chart   Chart
}

// ScaleRow is what one scale shows a second before, at the instant and a second after.
type ScaleRow struct {
	Name   string
	Clocks [3]string
}

const (
	perMinute = 60
	perHour   = 60 * perMinute
	dayWords  = "2 January 2006"
	dayBrief  = "2 Jan 2006" // beside the name of a scale
)

func (s TimeSet) instant() laboratory.Instant {
	return laboratory.Instant{Day: dates.Date{Year: s.Year, Month: time.Month(s.Month), Day: s.Day}, Second: s.Second}
}

func setTo(i laboratory.Instant) TimeSet {
	return TimeSet{Year: i.Day.Year, Month: int(i.Day.Month), Day: i.Day.Day, Second: i.Second}
}

// instant is the one that is set: a leap second only where the list has one.
func (d *Desk) instant() laboratory.Instant {
	at := d.page.Laboratory.Time.instant()
	at.Second = min(at.Second, d.Readings.Leaps.Last(at.Day))
	return at
}

// clock is an instant as a clock shows it, 60 in a leap second.
func clock(i laboratory.Instant) string {
	h, m, s := handsOf(i)
	return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
}

// handsOf are the hour, the minute and the second of an instant.
func handsOf(i laboratory.Instant) (h, m, s int) {
	last := min(i.Second, int(laboratory.Day)-1)
	return last / perHour, last / perMinute % perMinute, last%perMinute + i.Second - last
}

// stepped is an instant after one tap on an arrow. A tap past the end of a minute, of a day or of a
// month goes on into the next, as time does; a second is the only step that stops at a leap second.
func (d *Desk) stepped(k Knob, way int, at laboratory.Instant) laboratory.Instant {
	const months = 12
	leaps := d.Readings.Leaps
	ordinary := laboratory.Instant{Day: at.Day, Second: min(at.Second, int(laboratory.Day)-1)}
	switch k {
	case InstantSecond:
		if way < 0 {
			return leaps.Before(at)
		}
		return leaps.After(at)
	case InstantMinute:
		return ordinary.Later(way * perMinute)
	case InstantHour:
		return ordinary.Later(way * perHour)
	case InstantDay:
		ordinary.Day = at.Day.AddDays(way)
	case InstantMonth:
		ordinary.Day = at.Day.AddMonths(way)
	case InstantYear:
		ordinary.Day = at.Day.AddMonths(way * months)
	case InstantLeap:
		if to, ok := d.leapFrom(at, way); ok {
			return to
		}
		return at
	}
	return ordinary
}

// leapFrom is the leap second next to an instant on either side; false where there is none.
func (d *Desk) leapFrom(at laboratory.Instant, way int) (to laboratory.Instant, ok bool) {
	for _, day := range d.Readings.Leaps.Leaps() {
		leap := laboratory.Instant{Day: day, Second: int(laboratory.Day)}
		switch off := day.Compare(at.Day); {
		case way < 0 && off < 0:
			to, ok = leap, true
		case way > 0 && (off > 0 || off == 0 && at.Second < leap.Second):
			return leap, true
		}
	}
	return to, ok
}

// changeInstant is Change for the settings of an instant. One past the limits stays where it is.
func (d *Desk) changeInstant(k Knob, way int) {
	if to := setTo(d.stepped(k, cmp.Compare(way, 0), d.instant())); to.holds() {
		d.page.Laboratory.Time = to
	}
}

// Now sets the instant by the tablet's clock (FR-085). One outside the limits is not taken.
func (d *Desk) Now() {
	t := d.own.Now().UTC()
	if to := setTo(laboratory.Instant{Day: dates.Of(t), Second: t.Hour()*perHour + t.Minute()*perMinute + t.Second()}); to.holds() {
		d.page.Laboratory.Time = to
	}
}

// instantSetting is a part of the instant between its arrows.
func (d *Desk) instantSetting(k Knob, label, value string) Setting {
	at := d.instant()
	can := func(way int) bool { to := d.stepped(k, way, at); return to != at && setTo(to).holds() }
	return limited(Setting{Knob: k, Stepper: atlas.Stepper{Label: label, Value: value, Less: can(-1), More: can(1)}})
}

// scaleShows is what a scale shows at an instant: the day, empty for none, with the time.
func (d *Desk) scaleShows(s laboratory.Scale, at laboratory.Instant) (day, shows string) {
	const thousandths = ".184" // that TT is ahead by, beside whole seconds
	on, is := d.Readings.Leaps.On(s, at)
	switch is {
	case laboratory.NotKnown:
		return "", "not known"
	case laboratory.NotBegun:
		return "", "not begun"
	}
	shows = clock(on)
	if s == laboratory.TT {
		shows += thousandths
	}
	return on.Day.Format(dayBrief), shows
}

// leapStepper goes from one leap second to the next. Between two of them it says after which.
func (d *Desk) leapStepper(at laboratory.Instant) atlas.Stepper {
	all := d.Readings.Leaps.Leaps()
	_, less := d.leapFrom(at, -1)
	_, more := d.leapFrom(at, 1)
	n := 0
	for _, day := range all {
		if !day.After(at.Day) {
			n++
		}
	}
	s := atlas.Stepper{Label: "Leap second", Less: less, More: more, Value: "after the " + nth(n)}
	switch on := n > 0 && all[n-1] == at.Day; {
	case on && at.Second == int(laboratory.Day):
		s.Value = nth(n) + " of " + strconv.Itoa(len(all))
	case on && n > 1:
		s.Value = "after the " + nth(n-1)
	case on || n == 0:
		s.Value = "before the 1st"
	}
	return s
}

// nth is a number in an order.
func nth(n int) string {
	const ten, hundred, teens = 10, 100, 10
	ending := "th"
	if n%hundred/ten*ten != teens {
		switch n % ten {
		case 1:
			ending = "st"
		case 2:
			ending = "nd"
		case 3:
			ending = "rd"
		}
	}
	return strconv.Itoa(n) + ending
}

// TheTimeScales is that page.
func (d *Desk) TheTimeScales() TimeScalesPage {
	at, leaps := d.instant(), d.Readings.Leaps
	h, m, s := handsOf(at)
	page := TimeScalesPage{
		Heads: [3]string{"Before", "This second", "After"},
		Sets: []Setting{
			d.instantSetting(InstantDay, "Day", strconv.Itoa(at.Day.Day)), d.instantSetting(InstantMonth, "Month", at.Day.Month.String()), d.instantSetting(InstantYear, "Year", strconv.Itoa(at.Day.Year)),
			d.instantSetting(InstantHour, "Hour, UTC", strconv.Itoa(h)), d.instantSetting(InstantMinute, "Minute", strconv.Itoa(m)), d.instantSetting(InstantSecond, "Second", strconv.Itoa(s)),
		},
		Leap: d.leapStepper(at),
		Grounds: Grounds{
			Formulas: []string{"TAI = UTC + n", "TT = TAI + 32.184 s", "GPS = TAI − 19 s"},
			Granted:  d.granted(),
		},
		Chart: d.stair(at),
	}
	for of := range laboratory.Scales {
		row := ScaleRow{Name: of.String()}
		for i, second := range []laboratory.Instant{leaps.Before(at), at, leaps.After(at)} {
			_, row.Clocks[i] = d.scaleShows(of, second)
		}
		page.Table = append(page.Table, row)
		day, shows := d.scaleShows(of, at)
		note := of.Full()
		if day != "" {
			note += ", " + day
		}
		page.Rows = append(page.Rows, resultRow(of.String(), note, shows))
	}
	if p := d.Principles.One("leap-seconds"); p != nil {
		page.Words = sentenceWith(p.Words, "continuous UTC")
	}
	return page
}

// granted is what the page takes for granted.
func (d *Desk) granted() string {
	leaps := d.Readings.Leaps
	return fmt.Sprintf("n is from the list, which begins on %s; before it the page says not known. From %s on, UTC has no leap seconds. GPS time begins on %s.",
		leaps.Steps[0].From.Format(dayWords), leaps.Continuous.Format(dayWords), laboratory.GPSBegins.Format(dayWords))
}

// stair is how far TAI is ahead of UTC through the years, with what is not known before the list
// and the time that has no leap seconds.
func (d *Desk) stair(at laboratory.Instant) Chart {
	const first, by, most, steps = 1900, 50, 40, 4
	last := float64(InstantYears.Most)
	leaps := d.Readings.Leaps
	year := func(day dates.Date) float64 {
		starts := dates.Date{Year: day.Year, Month: time.January, Day: 1}
		return float64(day.Year) + float64(day.Since(starts))/float64(starts.AddMonths(int(time.December)).Since(starts))
	}
	c := Chart{
		Title: "Seconds that TAI is ahead of UTC, by year", Brief: "Seconds TAI leads UTC, by year",
		Across: Scale{Least: first, Most: last}, Up: scaleOf(most, steps, ""),
	}
	for y := first; y <= InstantYears.Most; y += by {
		c.Across.Marks = append(c.Across.Marks, Mark{At: float64(y), Label: strconv.Itoa(y)})
	}
	line := Curve{Mine: true}
	n := 0
	for i, s := range leaps.Steps {
		if i > 0 {
			line.Points = append(line.Points, [2]float64{year(s.From), float64(n)})
		}
		n = s.Ahead
		line.Points = append(line.Points, [2]float64{year(s.From), float64(n)})
	}
	line.Points = append(line.Points, [2]float64{last, float64(n)})
	c.Curves = []Curve{line}
	c.Bands = []Band{{From: first, To: line.Points[0][0], Says: "not known"}, {From: year(leaps.Continuous), To: last, Says: "no leap seconds", Open: true}}
	ahead, known := leaps.Ahead(at.Day)
	c.Point, c.Says = [2]float64{year(at.Day), float64(ahead)}, strconv.Itoa(ahead)+" s"
	if !known {
		c.Upright, c.Says = true, at.Day.Format(dayWords)
	}
	return c
}
