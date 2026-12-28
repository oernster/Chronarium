package application_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	. "chronarium/internal/application"
	"chronarium/internal/domain/principles"
)

// atInstant is the desk with an instant set.
func atInstant(set TimeSet) desk {
	page := opened().Page()
	page.Subject, page.Laboratory.View, page.Laboratory.Time = Laboratory, TimeScales, set
	d := opened(page)
	d.Return(0)
	return d
}

// shown is the instant that is set, as the page says it.
func (d desk) shown() string {
	s := d.TheTimeScales().Sets
	return line(s[0].Value, s[1].Value, s[2].Value, s[3].Value, s[4].Value, s[5].Value)
}

// table is what the scales show in the three seconds.
func (d desk) table() string {
	var out []string
	for _, r := range d.TheTimeScales().Table {
		out = append(out, r.Name+" "+strings.Join(r.Clocks[:], " "))
	}
	return strings.Join(out, "; ")
}

// FR-085: the leap second at the end of 2016 on every scale, worked out apart from the app.
func TestTheScalesAtALeapSecond(t *testing.T) {
	t.Parallel()
	d := on(TimeScales)
	of := d.TheTimeScales()
	same(t, "the table", d.table(), "UTC 23:59:59 23:59:60 00:00:00; TAI 00:00:35 00:00:36 00:00:37; TT 00:01:07.184 00:01:08.184 00:01:09.184; GPS 00:00:16 00:00:17 00:00:18")
	same(t, "the figures", figures(of.Rows), "UTC Coordinated Universal Time, 31 Dec 2016: 23:59:60; TAI International Atomic Time, 1 Jan 2017: 00:00:36; TT Terrestrial Time, 1 Jan 2017: 00:01:08.184; GPS time of the GPS satellites, 1 Jan 2017: 00:00:17")
	same(t, "the chart", line(of.Chart.Says, of.Chart.Upright, len(of.Chart.Bands), len(of.Chart.Curves[0].Points)), "36 s false 2 56")
	same(t, "the words are the source's", strings.Contains(of.Words, "continuous UTC"), true)
	d.Desk.Principles = principles.New(nil, nil)
	same(t, "with no such words", d.TheTimeScales().Words, "")
}

// FR-085: what is before the list is not known; after it no leap second is added. Before it begins
// GPS time is not begun.
func TestWhatIsNotKnown(t *testing.T) {
	t.Parallel()
	const noon = 43_200
	for what, c := range map[string]struct {
		set   TimeSet
		table string
		says  string
	}{
		"as the list begins":   {TimeSet{1972, 1, 1, 0}, "UTC 23:59:59 00:00:00 00:00:01; TAI not known 00:00:10 00:00:11; TT not known 00:00:42.184 00:00:43.184; GPS not known not begun not begun", "10 s false"},
		"as GPS time begins":   {TimeSet{1980, 1, 6, 0}, "UTC 23:59:59 00:00:00 00:00:01; TAI 00:00:18 00:00:19 00:00:20; TT 00:00:50.184 00:00:51.184 00:00:52.184; GPS not begun 00:00:00 00:00:01", "19 s false"},
		"after the list":       {TimeSet{2028, 1, 1, noon}, "UTC 11:59:59 12:00:00 12:00:01; TAI 12:00:36 12:00:37 12:00:38; TT 12:01:08.184 12:01:09.184 12:01:10.184; GPS 12:00:17 12:00:18 12:00:19", "37 s false"},
		"before the list":      {TimeSet{1971, 1, 1, noon}, "UTC 11:59:59 12:00:00 12:00:01; TAI not known not known not known; TT not known not known not known; GPS not known not known not known", "1 January 1971 true"},
		"no leap second there": {TimeSet{2020, 3, 5, 86_400}, "UTC 23:59:58 23:59:59 00:00:00; TAI 00:00:35 00:00:36 00:00:37; TT 00:01:07.184 00:01:08.184 00:01:09.184; GPS 00:00:16 00:00:17 00:00:18", "37 s false"},
	} {
		d := atInstant(c.set)
		same(t, what, d.table(), c.table)
		chart := d.TheTimeScales().Chart
		same(t, what+", the chart", line(chart.Says, chart.Upright), c.says)
	}
}

// FR-085: a step past the end of a minute, an hour, a day or a month goes on into the next, as time
// does. Only a step by a second stops at a leap second.
func TestAnInstantIsSet(t *testing.T) {
	t.Parallel()
	d := on(TimeScales)
	for _, step := range []struct {
		of   Knob
		way  int
		want string
	}{
		{InstantSecond, 1, "1 January 2017 0 0 0"}, {InstantSecond, -1, "31 December 2016 23 59 60"}, {InstantSecond, -1, "31 December 2016 23 59 59"},
		{InstantMinute, 1, "1 January 2017 0 0 59"}, {InstantHour, -1, "31 December 2016 23 0 59"}, {InstantMonth, -10, "29 February 2016 23 0 59"},
		{InstantYear, 1, "28 February 2017 23 0 59"}, {InstantDay, 1, "1 March 2017 23 0 59"}, {InstantLeap, -1, "31 December 2016 23 59 60"}, {InstantLeap, 1, "31 December 2016 23 59 60"},
		{InstantDay, 1, "1 January 2017 23 59 59"},
	} {
		d.taps(step.of, step.way)
		same(t, fmt.Sprintf("setting %d by %d", step.of, step.way), d.shown(), step.want)
	}
}

// FR-072, FR-085: an instant stays between its limits. The arrow that leads out is not shown.
func TestTheLimitsOfAnInstant(t *testing.T) {
	t.Parallel()
	d := atInstant(TimeSet{1970, 1, 1, 0})
	for i, s := range d.TheTimeScales().Sets {
		same(t, "the first instant", line(s.Less, s.More, s.Limit), "false true the least")
		d.taps(s.Knob, -1)
		same(t, fmt.Sprint("nothing before it by setting ", i), d.shown(), "1 January 1970 0 0 0")
	}
	d = atInstant(TimeSet{2100, 12, 31, 86_399})
	for _, s := range d.TheTimeScales().Sets {
		same(t, "the last instant", line(s.Less, s.More, s.Limit), "true false the most")
	}
}

// FR-085: the arrows beside Leap second go through all 27; between two the page says after which.
func TestEveryLeapSecond(t *testing.T) {
	t.Parallel()
	d := atInstant(TimeSet{1970, 1, 1, 0})
	same(t, "before the first", line(d.TheTimeScales().Leap.Value, d.TheTimeScales().Leap.Less), "before the 1st false")
	endings := map[int]string{1: "st", 2: "nd", 3: "rd", 21: "st", 22: "nd", 23: "rd"}
	for n := 1; n <= 27; n++ {
		d.taps(InstantLeap, 1)
		of, ending := d.TheTimeScales(), "th"
		if e, ok := endings[n]; ok {
			ending = e
		}
		same(t, "a leap second", line(of.Leap.Value, of.Leap.More, of.Table[0].Clocks[1]), fmt.Sprintf("%d%s of 27 %v 23:59:60", n, ending, n < 27))
	}
	d.taps(InstantSecond, -1)
	same(t, "a second before it", line(d.TheTimeScales().Leap.Value, d.TheTimeScales().Leap.More), "after the 26th true")
	d.taps(InstantSecond, 2)
	same(t, "a second after it", line(d.TheTimeScales().Leap.Value, d.TheTimeScales().Leap.More), "after the 27th false")
	d = atInstant(TimeSet{1972, 6, 30, 86_399})
	same(t, "a second before the first", d.TheTimeScales().Leap.Value, "before the 1st")
}

// FR-085: Now is the present by UTC, whatever the tablet's zone; a clock set to no year there is
// changes nothing.
func TestNow(t *testing.T) {
	t.Parallel()
	d := on(TimeScales)
	d.own.At = time.Date(2026, time.December, 26, 23, 41, 5, 0, time.FixedZone("somewhere", -2*3600))
	d.Now()
	same(t, "now", d.shown(), "27 December 2026 1 41 5")
	d.own.At = time.Date(1969, time.May, 1, 0, 0, 0, 0, time.UTC)
	d.Now()
	same(t, "a clock that is far out", d.shown(), "27 December 2026 1 41 5")
}
