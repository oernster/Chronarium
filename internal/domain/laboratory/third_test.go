package laboratory

import (
	"math"
	"slices"
	"testing"
	"time"

	"remarkablepro-common/domain/dates"
)

// adding is a clock read each second that gains by each of some numbers.
func adding(gains ...float64) Series {
	s := Series{Unit: 1, Every: 1, Points: []float64{0}}
	for i, g := range gains {
		s.Points = append(s.Points, s.Points[i]+g)
	}
	return s
}

// FR-084: the overlapping deviations that NIST Special Publication 1065 prints in tables 30 and 31,
// for its nine numbers and for its thousand.
func TestThePublishedDeviations(t *testing.T) {
	t.Parallel()
	const digits = 6e-7 // half of the last one printed
	for _, c := range []struct {
		what          string
		of            Series
		points, pairs int
		want          float64
	}{
		{"nine numbers", adding(892, 809, 823, 798, 671, 644, 883, 903, 677), 1, 8, 91.22945}, {"nine numbers", adding(892, 809, 823, 798, 671, 644, 883, 903, 677), 2, 6, 85.95287},
		{"a thousand", NISTTest(), 1, 999, .2922319}, {"a thousand", NISTTest(), 10, 981, .09159953}, {"a thousand", NISTTest(), 100, 801, .03241343},
	} {
		got, pairs := c.of.Deviation(c.points)
		if math.Abs(got/c.want-1) > digits || pairs != c.pairs {
			t.Errorf("%s, %d together: %v from %d pairs, not %v from %d", c.what, c.points, got, pairs, c.want, c.pairs)
		}
	}
}

// FR-084: a steady gain is no wandering at all; one that grows by d a second in each second gives
// d × t / √2.
func TestMadeClocks(t *testing.T) {
	t.Parallel()
	steady, growing := SteadyGain(), GrowingGain()
	for _, n := range steady.Averages() {
		if got, pairs := steady.Deviation(n); got != 0 || pairs == 0 {
			t.Errorf("a steady clock wanders by %v over %d days from %d pairs", got, n, pairs)
		}
	}
	const aDay = .1 // of a second more with each day
	got, _ := growing.Deviation(20)
	close(t, "a growing gain", got*float64(Day), aDay*20/math.Sqrt2)
	if last := steady.Points[100] * float64(steady.Unit); last != 1050 {
		t.Errorf("10.5 s a day come to %v s", last)
	}
}

// FR-084: a point that is missing parts the series: no pair reaches across it.
func TestAMissingPointJoinsNothing(t *testing.T) {
	t.Parallel()
	missing := math.NaN()
	s := Series{Unit: 1, Every: 1, Points: []float64{missing, 0, 1, 0, missing, missing, 500, 501, 500, 501}}
	runs := s.Runs()
	if len(runs) != 2 || runs[0].From != 1 || runs[1].From != 6 || s.Held() != 7 {
		t.Fatalf("the runs %v of %d points", runs, s.Held())
	}
	if got, pairs := s.Deviation(1); pairs != 3 || got != math.Sqrt2 {
		t.Errorf("%v from %d pairs", got, pairs)
	}
	if got, pairs := s.Deviation(4); got != 0 || pairs != 0 {
		t.Errorf("%v from %d pairs where no run is long enough", got, pairs)
	}
}

// FR-084: the averaging times go up to a third of the longest run.
func TestTheAveragingTimes(t *testing.T) {
	t.Parallel()
	for of, want := range map[int][]int{101: {1, 2, 5, 10, 20}, 300: {1, 2, 5, 10, 20, 50, 100}, 2: nil} {
		s := Series{Points: make([]float64, of)}
		if got := s.Averages(); !slices.Equal(got, want) {
			t.Errorf("%d points: %v, not %v", of, got, want)
		}
	}
}

// A record's nil is a missing point; its unit is a billionth of a second.
func TestARecord(t *testing.T) {
	t.Parallel()
	two := 2.0
	s := Record{Days: 10, Nanoseconds: []*float64{&two, nil}}.Series()
	if len(s.Points) != 2 || s.Points[0] != two || !math.IsNaN(s.Points[1]) || s.Every != 10*Day || s.Unit != 1e-9 {
		t.Errorf("the series %+v", s)
	}
}

// listed is a list with the first steps, the last one and the day it ends.
var listed = LeapList{Steps: []LeapStep{{day(1972, time.January, 1), 10}, {day(1980, time.January, 1), 19}, {day(2015, time.July, 1), 36}, {day(2017, time.January, 1), 37}}, Ends: day(2027, time.June, 28), Continuous: day(2027, time.May, 20)}

// FR-085: the leap second of 31 December 2016 is one second before midnight on every scale.
func TestALeapSecond(t *testing.T) {
	t.Parallel()
	leap, next := Instant{day(2016, time.December, 31), 86_400}, Instant{Day: day(2017, time.January, 1)}
	before := Instant{leap.Day, 86_399}
	if listed.After(before) != leap || listed.After(leap) != next || listed.Before(next) != leap || listed.Before(leap) != before {
		t.Error("the seconds round it do not follow each other")
	}
	if got := listed.Before(Instant{Day: leap.Day}); got != (Instant{day(2016, time.December, 30), 86_399}) {
		t.Errorf("before a day with no leap second at its end is %v", got)
	}
	for i, want := range map[Instant][Scales]int{before: {86_399, 35, 67, 16}, leap: {86_400, 36, 68, 17}, next: {0, 37, 69, 18}} {
		for s := range Scales {
			got, is := listed.On(s, i)
			if is != Shown || got.Second != want[s] {
				t.Errorf("%v at %v is %v, not %d", s, i, got, want[s])
			}
			if s != UTC && got.Day != next.Day {
				t.Errorf("%v at %v is on %v", s, i, got.Day)
			}
		}
	}
}

// FR-085: before the list nothing is known; after it the last count stays. GPS time begins at midnight on
// 6 January 1980, 19 seconds behind TAI.
func TestWhereTheListEnds(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		on    Scale
		day   dates.Date
		is    Standing
		shown int
	}{
		{TAI, day(1971, time.December, 31), NotKnown, 0}, {TAI, day(1972, time.January, 1), Shown, 10}, {TT, day(1972, time.January, 1), Shown, 42}, {GPS, day(1972, time.January, 1), NotBegun, 0},
		{GPS, day(1980, time.January, 5), NotBegun, 0}, {GPS, day(1980, time.January, 6), Shown, 0}, {TAI, day(2027, time.June, 27), Shown, 37}, {TAI, day(2027, time.June, 28), Shown, 37},
		{GPS, day(2028, time.January, 1), Shown, 18}, {TT, day(2100, time.December, 31), Shown, 69}, {UTC, day(2028, time.January, 1), Shown, 0},
	} {
		if got, is := listed.On(c.on, Instant{Day: c.day}); is != c.is || got.Second != c.shown {
			t.Errorf("%v on %v: %v, %v", c.on, c.day, got, is)
		}
	}
	for s := range Scales {
		if s.String() == "" || s.Full() == "" {
			t.Errorf("scale %d has no name", s)
		}
	}
	if got := (Instant{Day: day(2017, time.January, 1)}).Later(-1); got != (Instant{day(2016, time.December, 31), 86_399}) {
		t.Errorf("a second back is %v", got)
	}
}
