package application_test

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"testing"

	. "chronarium/internal/application"

	"chronarium/internal/domain/mechanisms"

	"chronarium/internal/domain/laboratory"
)

// line is what is given with a space between any two.
func line(of ...any) string { return strings.TrimSpace(fmt.Sprintln(of...)) }

// FR-073, FR-074: the period of a pendulum of 1 m on the Earth and on the Moon, by the formula of a
// small swing and by the full one, the length for 2 s, which is said to be for a small swing.
func TestThePendulum(t *testing.T) {
	t.Parallel()
	d := on(Pendulum)
	of := d.ThePendulum()
	same(t, "on the Earth", figures(of.Rows), "Period at this swing: 2.0413 s; Period of a small swing: 2.0064 s; This swing takes: 1.0174 times as long; Frequency: 0.48987 Hz; Beat one swing one way: 1.0207 s; Length for 2 s small swing: 0.99362 m")
	same(t, "the drawing", line(of.Swing, of.Angle, of.Length, of.Pull, of.Worlds), "30 30° 1 m 9.80665 m/s² [Earth Moon Mars]")
	d.Hang(laboratory.Moon)
	same(t, "on the Moon", d.ThePendulum().Rows[1].Value, "4.9365 s")
	d.taps(SwingKnob, 20)
	same(t, "a swing of 90°", d.ThePendulum().Rows[2].Value, "1.1803 times as long")
}

// FR-071: the chart has the curve of each world through 0, the reader's own point on that of the
// world chosen and a scale that holds both.
func TestThePendulumsChart(t *testing.T) {
	t.Parallel()
	d := on(Pendulum)
	for _, long := range []int{0, 15, 30} {
		d.ResetExperiment()
		d.taps(LengthKnob, long)
		of := d.ThePendulum()
		c := of.Chart
		same(t, "its point", c.Point[0] <= c.Across.Most && c.Point[1] <= c.Up.Most, true)
		same(t, "what it says", c.Says, of.Rows[0].Value)
		for _, curve := range c.Curves {
			same(t, "from 0", curve.Points[0], [2]float64{})
			end := curve.Points[len(curve.Points)-1]
			same(t, "to the end", end[0] == c.Across.Most && end[1] <= c.Up.Most, true)
		}
	}
	marks := func(s Scale) (out string) {
		for _, m := range s.Marks {
			out += " " + m.Label
		}
		return out
	}
	d.ResetExperiment()
	c := d.ThePendulum().Chart
	same(t, "the first scales", marks(c.Across)+marks(c.Up), " 0 0.5 1 1.5 2 m 0 2 4 6 8 s")
	d.taps(LengthKnob, 100)
	c = d.ThePendulum().Chart
	same(t, "those of 5 m", marks(c.Across)+marks(c.Up), " 0 1 2 3 4 5 m 0 5 10 15 s")
}

// FR-075: a clock that gains puts the ship too far west, one that loses too far east; what each
// comes to by the days and the latitude.
func TestTheLongitude(t *testing.T) {
	t.Parallel()
	d := on(Longitude)
	of := d.TheLongitude()
	same(t, "a clock that gains", figures(of.Rows), "The clock gains each day: 0.864 s; Its error after 30 days: +25.92 s; Longitude wrong by minutes of arc: 6.48′; Along the parallel at 50°: 7.7193 km; Along the equator: 12.009 km; The clock puts the ship: too far west")
	same(t, "the drawing", line(of.Way, of.Wrong, of.Latitude, of.Parallel, of.Rate.Label), "-1 7.7193 km 50 The parallel of 50° The clock's rate, gaining")
	same(t, "the chart", line(of.Chart.Point[0], of.Chart.Says, of.Chart.Curves[1].Name.Whole, of.Chart.Across.Most), "30 7.7193 km 50° 60")
	same(t, "the words are the source's", strings.Contains(of.Words, "four minutes"), true)
	d.taps(RateKnob, -10)
	of = d.TheLongitude()
	same(t, "a clock that keeps time", line(of.Way, of.Wrong, of.Rate.Label, of.Rows[5].Value, of.Rows[1].Value), "0 0 km The clock's rate where it is 0 s")
	d.taps(RateKnob, -10)
	d.taps(DaysKnob, 7)
	of = d.TheLongitude()
	same(t, "a clock that loses", line(of.Way, of.Rate.Label, of.Rows[0].Label, of.Rows[1].Value, of.Rows[5].Value, of.Chart.Across.Most), "1 The clock's rate, losing The clock loses −56.16 s too far east 100")
}

// FR-076: the crystal's frequency halved fifteen times, one step after another, to 1 Hz.
func TestTheQuartz(t *testing.T) {
	t.Parallel()
	d := on(Quartz)
	of := d.TheQuartz()
	var hertz []string
	for _, c := range of.Cells {
		hertz = append(hertz, strings.TrimSuffix(c.Hertz, " Hz"))
	}
	same(t, "the steps", strings.Join(hertz, " "), "32768 16384 8192 4096 2048 1024 512 256 128 64 32 16 8 4 2 1")
	same(t, "after five", figures(of.Rows), "Frequency after step 5: 1024 Hz; One pulse every: 0.97656 ms; Crystal's pulses for one here: 32")
	same(t, "not every clock", of.NotAll, "Not every quartz clock uses 32768 Hz.")
	same(t, "the words are the source's", strings.Contains(of.Shape, "tuning fork") && strings.Contains(of.Power, "divide-by-2"), true)
	for at, c := range map[int]string{
		0:  "The signal over 1/4096 of a second: Crystal* 8, Step 1 4, Step 2 2, Step 3 1, 0 times of 15",
		1:  "The signal over 1/4096 of a second: Crystal 8, Step 1* 4, Step 2 2, Step 3 1, 1 time of 15",
		5:  "The signal over 1/256 of a second: Step 4 8, Step 5* 4, Step 6 2, Step 7 1, 5 times of 15",
		15: "The signal over one second: Step 12 8, Step 13 4, Step 14 2, Step 15* 1, 15 times of 15",
	} {
		d.Halved(at)
		of := d.TheQuartz()
		said := of.Signal + ": "
		for _, l := range of.Lanes {
			said += l.Name + map[bool]string{true: "*"}[l.On] + fmt.Sprintf(" %d, ", l.Pulses)
		}
		same(t, "the lanes", said+of.Halved.Value, c)
	}
	d.Halved(0)
	d.Keep()
	rows, _ := d.Bookmarks()
	same(t, "the crystal kept", rows[0].Name, "Quartz divider: The crystal")
	same(t, "its figures", d.TheQuartz().Rows[0].Note, "of the crystal")
}

// FR-077, FR-078: what the last wheel turns, which way and with what force, on one arbor and on two.
func TestTheGears(t *testing.T) {
	t.Parallel()
	d := on(Gears)
	of := d.TheGears()
	same(t, "on one arbor", figures(of.Rows), "Wheel 4 turns: 1/12 = 0.083333; It turns: the same way; Turning force friction left out: 12 times")
	table := ""
	for _, w := range of.Each {
		table += fmt.Sprintf("%s %s %s %.3f %.3f; ", w.Teeth, w.Turns, w.Force, w.TurnsPart, w.ForcePart)
	}
	same(t, "wheel by wheel", table, "12 teeth 1 1 1.000 0.083; 36 teeth 1/3 3 0.333 0.250; 10 teeth 1/3 3 0.333 0.250; 40 teeth 1/12 12 0.083 1.000; ")
	d.ShareArbor(false)
	of = d.TheGears()
	same(t, "on two arbors", figures(of.Rows), "Wheel 4 turns: 3/10 = 0.3; It turns: the other way; Turning force friction left out: 10/3 times")
	same(t, "the brief force", of.Rows[2].Short, "10/3 times")
	d.taps(WheelsKnob, -2)
	same(t, "two wheels have no arbor to share", len(d.TheGears().Arbors)+len(d.TheGears().Teeth), 2)
	d.taps(TeethKnob+1, -100)
	same(t, "a whole number of turns", d.TheGears().Rows[0].Value, "2")
}

// FR-077: the drawing has every wheel with its teeth, the way it turns and the note on a shared
// arbor; of the two there the smaller is in front.
func TestTheTrainAsItIsDrawn(t *testing.T) {
	t.Parallel()
	d := on(Gears)
	order := func() (names string, of TrainDrawing) {
		of = d.TheGears().Train
		for _, p := range of.Works.Stage.Parts {
			names += p.Name
		}
		return names, of
	}
	names, of := order()
	same(t, "wheel 3 in front of wheel 2", names, "1243")
	same(t, "the note", of.Note, "2 and 3 share an arbor")
	ways := ""
	for i, w := range of.Wheels {
		same(t, "in its box", of.Works.Box[0] <= w.At[0]-w.Outer && w.At[0]+w.Outer <= of.Works.Box[2] && w.Outer <= of.Works.Box[3], true)
		same(t, "another over it", w.Behind, i == 1)
		ways += map[mechanisms.Way]string{mechanisms.Clockwise: "+", mechanisms.Anticlockwise: "-"}[w.Way]
	}
	same(t, "the ways", ways, "+--+")
	deep, _, _ := of.Works.Stage.Clash()
	same(t, "no wheel in another", deep < .01, true)
	d.taps(TeethKnob+2, 40)
	names, of = order()
	same(t, "wheel 2 in front of wheel 3", names, "4312")
	same(t, "wheel 3 behind", of.Wheels[2].Behind, true)
	d.ShareArbor(false)
	names, of = order()
	same(t, "each on its own", names+of.Note, "1243")
}

// NFR-DIGITS-001: no result of any experiment has more than five digits that count.
func TestFiveDigitsAtMost(t *testing.T) {
	t.Parallel()
	const most = 5
	number := regexp.MustCompile(`[0-9]+(\.[0-9]+)?`)
	zeros := regexp.MustCompile(`^0\.0*`)
	d := opened()
	for n := range 12 {
		for k := LengthKnob; k <= TeethKnob+3; k++ {
			d.Change(k, int(math.Pow(-1, float64(n/7))))
		}
		rows := append(d.ThePendulum().Rows, d.TheLongitude().Rows...)
		rows = append(append(append(rows, d.TheQuartz().Rows...), d.TheGears().Rows...), d.TheTemperature().Rows...)
		for _, r := range append(append(rows, d.TheRelativity().Higher.Rows...), d.TheRelativity().Faster.Rows...) {
			for _, v := range number.FindAllString(r.Value, -1) {
				if len(strings.ReplaceAll(zeros.ReplaceAllString(v, ""), ".", "")) > most {
					t.Errorf("%s has %s", r.Label, v)
				}
			}
		}
	}
}
