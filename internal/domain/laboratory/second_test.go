package laboratory

import (
	"math"
	"testing"
	"time"

	"remarkablepro-common/domain/dates"
)

// FR-080: what a rod loses against values worked out in 60 digits; one that is colder gains.
func TestHeat(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		rod    Rod
		warmer Celsius
		loses  float64
	}{{Steel, 1, 0.488155862883}, {Steel, 33, 16.1047760367}, {Steel, -10, -4.88201375456}, {Invar, 10, 0.259198833606}, {Brass, 0, 0}} {
		close(t, c.rod.String(), float64(c.rod.Loses(c.warmer)), c.loses)
	}
	close(t, "a rod that grows", float64(Steel.Grows(2, 10)), 226e-6)
	close(t, "one that shrinks", float64(Brass.Grows(1, -5)), -95e-6)
	for r := range Rods {
		if r.String() == "" || r.Expansion() <= 0 {
			t.Errorf("rod %d has no name or does not grow", r)
		}
	}
}

// FR-081: height and speed against values worked out in 60 digits, in billionths of a second a
// day. A slow clock loses too, where the formula as it is written would give 0.
func TestRelativity(t *testing.T) {
	t.Parallel()
	const aDay = float64(Day) * 1e9
	for up, want := range map[Metres]float64{1: 0.00942742339678, 0.33: 0.00311104972094, 1000: 9.42742339678, 0: 0, -1: -0.00942742339678} {
		close(t, "a height", Higher(up)*aDay, want)
	}
	for v, want := range map[MetresPerSecond]float64{
		0: 0, 1: 0.000480664824215, 250: 30.0415515135, 3874: 7213.75807968, 29792.458: 426633.558514, 29979245.8: 433085433988,
		149896229: 1.15754051130e13, 269813212.2: 4.87391131278e13,
	} {
		close(t, "a speed", Slower(v)*aDay, want)
	}
}

func day(year int, month time.Month, d int) dates.Date {
	return dates.Date{Year: year, Month: month, Day: d}
}

// FR-082: the sundial on twelve dates within two seconds of the US Naval Observatory's own tables,
// which are in minutes.
func TestTheSundial(t *testing.T) {
	t.Parallel()
	const noon, within = 12, 2.0 / 60
	for d, want := range map[dates.Date]float64{
		day(1950, 11, 3): 16.3941, day(2000, 1, 1): -3.2851, day(2024, 2, 11): -14.1936, day(2024, 4, 15): 0.0859, day(2024, 5, 14): 3.6457, day(2024, 6, 13): -0.1978,
		day(2024, 7, 26): -6.5465, day(2024, 9, 1): 0.1589, day(2024, 11, 3): 16.45, day(2024, 12, 25): -0.2792, day(2026, 12, 26): -0.5387, day(2050, 2, 11): -14.1272,
	} {
		if got := float64(Fast(d, noon)); math.Abs(got-want) > within {
			t.Errorf("on %v it is %.4f minutes fast, not %.4f", d, got, want)
		}
	}
}

// FR-082: star time against the Naval Observatory's, within a hundredth of a second.
func TestTheStars(t *testing.T) {
	t.Parallel()
	const within = .01
	hms := func(h, m, s float64) Hours { return Hours(h + m/60 + s/3600) }
	for _, c := range []struct {
		d       dates.Date
		at, are Hours
	}{
		{day(2024, 3, 20), 0, hms(11, 52, 4.5018)}, {day(1950, 11, 3), 3, hms(5, 47, 13.6864)}, {day(2000, 1, 1), 12, hms(18, 41, 50.5494)}, {day(2024, 2, 11), 0, hms(9, 22, 15.3978)},
		{day(2024, 7, 26), 18.5, hms(14, 49, 45.9338)}, {day(2024, 12, 25), 6, hms(12, 16, 59.1439)}, {day(2026, 12, 26), hms(21, 15, 30), hms(3, 37, 1.5118)}, {day(2050, 2, 11), 0, hms(9, 25, 1.74)},
	} {
		if got := Stars(c.d, c.at); math.Abs(float64((got - c.are).Seconds())) > within {
			t.Errorf("on %v at %v they stand at %v, not %v", c.d, c.at, got, c.are)
		}
	}
}

// FR-082: a clock goes round in 24 hours; 15 degrees east it is an hour later.
func TestHours(t *testing.T) {
	t.Parallel()
	for h, want := range map[Hours]float64{-1: 23, 24: 0, 25.5: 1.5, 12: 12} {
		close(t, "an hour of the day", float64(h.OfDay()), want)
	}
	close(t, "an hour east", float64(Degrees(-105).East()), -7)
	close(t, "half an hour", float64(Minutes(30).Hours().Seconds()), 1800)
}
