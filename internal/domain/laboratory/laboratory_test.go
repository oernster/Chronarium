package laboratory

import (
	"math"
	"testing"
)

// near is how close a sum has to come to its value, as a share of it. The values were worked
// out in 60 digits.
const near = 1e-10

func close(t *testing.T, what string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > near*math.Abs(want) {
		t.Errorf("%s is %.14g, not %.14g", what, got, want)
	}
}

// FR-073.
func TestPendulum(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ long, g, period, frequency float64 }{
		{1, 9.80665, 2.00640929258904, 0.498402795328771},
		{0.25, 9.80665, 1.00320464629452, 0.996805590657542},
		{0.994, 9.80665, 2.00038100868093, 0.499904765972264},
		{1, 9.780, 2.00914111420912, 0.497725118921595},
		{1, 9.832, 2.00382104488867, 0.499046560345692},
		{1, 1.62, 4.93653659795374, 0.202571171135349},
		{1, 3.73, 3.25331003247278, 0.307379250676554},
	} {
		got := SmallSwing(Metres(c.long), MetresPerSecondSquare(c.g))
		close(t, "a period", float64(got), c.period)
		close(t, "a frequency", float64(got.Frequency()), c.frequency)
		close(t, "a beat", float64(got.Beat()), c.period/2)
	}
	for _, c := range []struct{ period, g, long float64 }{{2, 9.80665, 0.993621385566132}, {1, 9.80665, 0.248405346391533}, {2, 1.62, 0.164140317500587}} {
		close(t, "a length", float64(LengthFor(Seconds(c.period), MetresPerSecondSquare(c.g))), c.long)
	}
	for w, name := range [Worlds]string{"Earth", "Moon", "Mars"} {
		if World(w).String() != name || World(w).Gravity() <= 0 {
			t.Errorf("%v pulls with %v", World(w), World(w).Gravity())
		}
	}
}

// FR-074.
func TestWideSwings(t *testing.T) {
	t.Parallel()
	for to, want := range map[Degrees]float64{
		0: 1, 1: 1.0000190389210055, 3: 1.0001713742167048, 5: 1.0004761724859868, 10: 1.0019071881432166,
		20: 1.0076690257915449, 30: 1.0174087975959560, 45: 1.0399733431968039, 60: 1.0731820071493644,
		90: 1.1803405990160962, 120: 1.3728805006183502, 150: 1.7622037295037560, 170: 2.4393627196738841, 179: 3.9010651603890857,
	} {
		close(t, "a wide swing", Longer(to), want)
	}
	close(t, "a wide period", float64(Period(1, Earth.Gravity(), 90)), 2.00640929258904*1.1803405990160962)
}

// FR-075.
func TestLongitude(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ rate, after, wrong float64 }{{10, 86400, 0.864}, {-10, 86400, -0.864}, {1, 86400, 0.0864}, {0.001, 86400, 0.0000864}, {1, 31536000, 31.536}, {10, 0, 0}} {
		close(t, "an error", float64(PartsPerMillion(c.rate).Error(Seconds(c.after))), c.wrong)
	}
	for wrong, want := range map[Seconds]float64{3600: 900, 60: 15, 4: 1, 1: 0.25, 5.1: 1.275, -4: -1} {
		close(t, "a longitude", float64(wrong.Longitude()), want)
	}
	for _, c := range []struct{ wrong, latitude, want float64 }{{4, 0, 1853.24877741}, {4, 60, 926.624388705}, {60, 45, 19656.6716660}, {120, 18, 52876.3297821}} {
		close(t, "a distance", float64(Seconds(c.wrong).Longitude().Along(Degrees(c.latitude))), c.want)
	}
}

// FR-076.
func TestDivider(t *testing.T) {
	t.Parallel()
	want := Crystal
	for n := range Halvings + 1 {
		if got := After(n); got != want {
			t.Errorf("after %d it is %v Hz, not %v", n, got, want)
		}
		want /= 2
	}
	if After(Halvings) != 1 {
		t.Error("the last step is not one a second")
	}
}

// FR-077, FR-078.
func TestTrains(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		train       Train
		last, force Ratio
	}{
		{Train{Teeth: [4]int{12, 36}, Wheels: 2}, Ratio{-1, 3}, Ratio{3, 1}},
		{Train{Teeth: [4]int{12, 36, 60}, Wheels: 3}, Ratio{1, 5}, Ratio{5, 1}},
		{Train{Teeth: [4]int{12, 36, 10, 40}, Wheels: 4, Shared: true}, Ratio{1, 12}, Ratio{12, 1}},
		{Train{Teeth: [4]int{8, 64, 8, 60}, Wheels: 4, Shared: true}, Ratio{1, 60}, Ratio{60, 1}},
		{Train{Teeth: [4]int{36, 12}, Wheels: 2}, Ratio{-3, 1}, Ratio{1, 3}},
	} {
		if got := c.train.Last(); got != c.last || got.Force() != c.force {
			t.Errorf("%+v turns %v with %v the force", c.train, got, got.Force())
		}
		close(t, "a speed", c.train.Last().Value(), float64(c.last.Over)/float64(c.last.Under))
	}
}
