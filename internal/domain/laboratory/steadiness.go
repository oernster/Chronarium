package laboratory

import (
	"math"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/dates"
)

// Series is how far ahead a clock was at points evenly apart, each as so many of its Unit. A point
// that is missing is not a number.
type Series struct {
	Points      []float64
	Unit, Every Seconds
}

// Run is a part of a series with no point missing and where in it that starts.
type Run struct {
	From   int
	Points []float64
}

// Runs are the parts of a series between the points that are missing.
func (s Series) Runs() (out []Run) {
	open := false
	for i, p := range s.Points {
		if math.IsNaN(p) {
			open = false
			continue
		}
		if !open {
			out = append(out, Run{From: i})
		}
		open = true
		run := &out[len(out)-1]
		run.Points = append(run.Points, p)
	}
	return out
}

// Held is how many points are there.
func (s Series) Held() (n int) {
	for _, r := range s.Runs() {
		n += len(r.Points)
	}
	return n
}

// Averages are the averaging times worth taking, each as so many points: 1, 2 and 5 times the powers
// of ten that are at most a third of the longest run.
func (s Series) Averages() (out []int) {
	const third, ten = 3, 10
	longest := 0
	for _, r := range s.Runs() {
		longest = max(longest, len(r.Points))
	}
	for by := 1; ; by *= ten {
		for _, times := range []int{1, 2, 5} {
			if times*by*third > longest {
				return out
			}
			out = append(out, times*by)
		}
	}
}

// Deviation is the overlapping Allan deviation for an averaging time of so many points, with how
// many pairs of stretches it is worked from. No pair reaches across a missing point; with no pair it
// is 0. The formula is that of NIST Special Publication 1065.
func (s Series) Deviation(points int) (deviation float64, pairs int) {
	const terms = 2 // the sum is halved
	sum := 0.0
	for _, r := range s.Runs() {
		for i := range max(len(r.Points)-2*points, 0) {
			bend := r.Points[i+2*points] - 2*r.Points[i+points] + r.Points[i]
			sum += bend * bend
			pairs++
		}
	}
	if pairs == 0 {
		return 0, 0
	}
	return math.Sqrt(sum/float64(terms*pairs)) * float64(s.Unit) / (float64(points) * float64(s.Every)), pairs
}

// SteadyGain is a clock that gains the same each day: exactly 10.5 seconds, the watch of NIST's example.
// The points are whole halves of a second, so that nothing is lost in working with them.
func SteadyGain() Series {
	const halves = 21
	return gaining(.5, func(day float64) float64 { return halves * day })
}

// GrowingGain is one that gains a tenth of a second a day more with each day.
func GrowingGain() Series {
	return gaining(.05, func(day float64) float64 { return day * day })
}

// gaining is a made clock read each day for a hundred days.
func gaining(unit Seconds, at func(day float64) float64) Series {
	const days = 100
	s := Series{Unit: unit, Every: Day}
	for d := range days + 1 {
		s.Points = append(s.Points, at(float64(d)))
	}
	return s
}

// NISTTest is what the 1000 numbers add up to that NIST Special Publication 1065 gives for trying
// such sums: each number is how far the clock gains in a second.
func NISTTest() Series {
	const first, times, over, numbers = 1_234_567_890, 16_807, 2_147_483_647, 1000
	s := Series{Unit: 1, Every: 1, Points: []float64{0}}
	n, sum := first, 0.0
	for range numbers {
		sum += float64(n) / over
		s.Points = append(s.Points, sum)
		n = n * times % over
	}
	return s
}

// Record is how far UTC was ahead of a laboratory's own on days evenly apart; nil where it has none.
type Record struct {
	First       dates.Date
	Days        int // from one to the next
	Nanoseconds []*float64
	From        cited.Source
}

// Series is the record as one.
func (r Record) Series() Series {
	const billionth = 1e-9
	s := Series{Unit: billionth, Every: Day * Seconds(r.Days)}
	for _, ns := range r.Nanoseconds {
		if ns == nil {
			s.Points = append(s.Points, math.NaN())
		} else {
			s.Points = append(s.Points, *ns)
		}
	}
	return s
}
