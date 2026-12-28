package application_test

import (
	"math"
	"strings"
	"testing"

	. "chronarium/internal/application"
	"chronarium/internal/domain/principles"
)

// FR-084: the figures of the record of UTC(NIST), worked out apart from the app at every
// averaging time.
func TestTheSteadinessOfARecord(t *testing.T) {
	t.Parallel()
	d := on(Steadiness)
	of := d.TheSteadiness()
	same(t, "over 500 days", figures(of.Rows), "Allan deviation over 500 days: 5.51 × 10⁻¹⁷; Typical change of pace in each day: 0.0067 ns; Points one every 10 days, 3 missing: 436; Pairs of stretches compared: 236")
	same(t, "the series", line(strings.Join(of.Series, ", "), of.Chosen == Recorded, of.Nothing == nil), "UTC(NIST), NIST's test, Steady gain, Growing gain true true")
	d.taps(AverageKnob, -10)
	for _, want := range []string{"10 days 1.23 × 10⁻¹⁵ 432", "20 days 1.39 × 10⁻¹⁵ 428", "50 days 8.53 × 10⁻¹⁶ 416", "100 days 5.10 × 10⁻¹⁶ 396", "200 days 2.62 × 10⁻¹⁶ 356", "500 days 5.51 × 10⁻¹⁷ 236", "1000 days 2.96 × 10⁻¹⁷ 135"} {
		of := d.TheSteadiness()
		same(t, "a time", line(of.Over.Value, of.Rows[0].Value, of.Rows[3].Value), want)
		same(t, "the point says the figure", of.Chart.Says, of.Rows[0].Value)
		d.taps(AverageKnob, 1)
	}
	same(t, "no longer time", d.TheSteadiness().Over.Limit, "the most")
}

// FR-084: the record is drawn in two runs with the gap between them; two stretches as long as the
// averaging time meet in its middle.
func TestTheTrack(t *testing.T) {
	t.Parallel()
	d := on(Steadiness)
	of := d.TheSteadiness().Track
	same(t, "the runs", line(len(of.Lines), len(of.Lines[0]), len(of.Lines[1]), of.Gap.Label, of.Each), "2 101 335 3 points missing 500 days each")
	same(t, "the scales", line(of.Across.Marks[0].Label, of.Across.Marks[len(of.Across.Marks)-1].Label, of.Up.Marks[0].Label, of.Up.Most), "2014 2026 −10 20")
	same(t, "the stretches", line(of.Stretch[1][0]-of.Stretch[0][0], of.Stretch[2][0]-of.Stretch[1][0]), "500 500")
	for _, run := range of.Lines {
		for _, p := range run {
			if math.IsNaN(p[1]) || p[0] < of.Across.Least || p[0] > of.Across.Most || p[1] < of.Up.Least || p[1] > of.Up.Most {
				t.Fatalf("the point %v is off the chart", p)
			}
		}
	}
}

// FR-084: every series says who made it; one whose deviation is 0 has words where the chart has no
// place for it.
func TestTheMadeSeries(t *testing.T) {
	t.Parallel()
	d := on(Steadiness)
	same(t, "the record's credit", strings.HasPrefix(d.Head().Credit, "Record of UTC(NIST)"), true)
	for s, want := range map[SteadySeries]string{
		Tried:   "Allan deviation over 50 s: 3.95 × 10⁻² 56 ms one every second, none missing 1001 901 Allan deviation, by averaging time in seconds",
		Growing: "Allan deviation over 20 days: 1.64 × 10⁻⁵ 2 s one every day, none missing 101 61 Allan deviation, by averaging time in days",
		Steady:  "Allan deviation over 20 days: 0 0 s one every day, none missing 101 61",
	} {
		d.ResetExperiment()
		d.ChooseSeries(s)
		of := d.TheSteadiness()
		got := line(figures(of.Rows[:1]), of.Rows[1].Value, of.Rows[2].Note, of.Rows[2].Value, of.Rows[3].Value, of.Chart.Title)
		same(t, "a made series", got, want)
		same(t, "its credit", d.Head().Credit, "Formula and words: NIST. This series is made by the app.")
		same(t, "it is made", strings.HasPrefix(of.Track.Title, "Made by the app") && of.Track.Gap == nil, true)
		same(t, "it wanders by nothing", of.Nothing != nil, s == Steady)
	}
	d.ChooseSeries(Steady)
	same(t, "why there is no chart", strings.Join(d.TheSteadiness().Nothing.Words, " "), "The chart's scale goes by tens, so 0 has no place on it. For example, a quartz watch that gains exactly 10.5 seconds every day is very inaccurate, but very stable.")
	d.Desk.Principles = principles.New(nil, nil)
	same(t, "with no such words", len(d.TheSteadiness().Nothing.Words), 1)
}

// FR-072, FR-084: each series has as many averaging times as its points allow; the one chosen is
// one of them.
func TestTheAveragingTimesOfEach(t *testing.T) {
	t.Parallel()
	d := on(Steadiness)
	for s, most := range map[SteadySeries]string{Recorded: "1000 days", Tried: "200 s", Steady: "20 days", Growing: "20 days"} {
		d.ChooseSeries(s)
		d.taps(AverageKnob, 20)
		of := d.TheSteadiness()
		same(t, "the longest", line(of.Over.Value, of.Over.More), most+" false")
		points := of.Chart.Curves
		if s != Steady {
			same(t, "a point for each time", len(points[0].Points), d.Page().Laboratory.Steady.Average)
		}
		d.taps(AverageKnob, -20)
		same(t, "the shortest", d.TheSteadiness().Over.Limit, "the least")
	}
}
