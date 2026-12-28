package application

import (
	"cmp"
	"slices"

	"chronarium/internal/domain/laboratory"
)

// PendulumSet are the settings of the pendulum: its length, how far it swings either way, where
// it hangs and the period a length is wanted for, in tenths of a second.
type PendulumSet struct {
	Centimetres, Swing int
	World              laboratory.World
	Tenths             int
}

// LongitudeSet are those of a clock at sea: its rate in parts per million, above 0 for one that
// gains.
type LongitudeSet struct{ Rate, Days, Latitude int }

// QuartzSet is which of the frequencies shows, 1 for the crystal's own; each after it is half
// the one before.
type QuartzSet struct{ Place int }

// GearsSet is the train of wheels.
type GearsSet struct{ laboratory.Train }

// HeatSet are those of the rod: what it is of, how much warmer it is in degrees and how long.
type HeatSet struct {
	Rod                 laboratory.Rod
	Warmer, Centimetres int
}

// RelativitySet are how much higher one clock is and how fast another goes, in metres a second.
type RelativitySet struct{ Metres, Speed int }

// SkySet is a date with a universal time and how many degrees east of Greenwich the reader takes
// to be. It is never the place of the tablet.
type SkySet struct{ Year, Month, Day, Hour, Minute, East int }

// SteadySet is the series that is looked at and which of its averaging times, 1 for the shortest.
type SteadySet struct {
	Series  SteadySeries
	Average int
}

// TimeSet is an instant of UTC: a day with a second of it, counted from 0.
type TimeSet struct{ Year, Month, Day, Second int }

// LaboratoryAt is where the reader is among the experiments, with the settings of each.
type LaboratoryAt struct {
	View       LaboratoryView
	Pendulum   PendulumSet
	Longitude  LongitudeSet
	Quartz     QuartzSet
	Gears      GearsSet
	Heat       HeatSet
	Relativity RelativitySet
	Sky        SkySet
	Steady     SteadySet
	Time       TimeSet
}

// Limits are the least and the most a setting may be.
type Limits struct{ Least, Most int }

// Has says that a setting is within them; Within is the nearest that is.
func (l Limits) Has(v int) bool   { return l.Within(v) == v }
func (l Limits) Within(v int) int { return min(max(v, l.Least), l.Most) }

// The limits of each setting (FR-072). Each set has one that 0 is not within, so that a set with
// nothing in it is no set.
var (
	LengthLimits   = Limits{5, 500}
	SwingLimits    = Limits{1, 90}
	TenthsLimits   = Limits{2, 100}
	RateLimits     = Limits{-100, 100}
	DaysLimits     = Limits{1, 100}
	LatitudeLimits = Limits{0, 80}
	PlaceLimits    = Limits{1, laboratory.Halvings + 1}
	WheelsLimits   = Limits{laboratory.LeastWheels, laboratory.MostWheels}
	TeethLimits    = Limits{6, 120}
	WarmerLimits   = Limits{-40, 40}
	HeightLimits   = Limits{1, 10_000}
	SpeedLimits    = Limits{1, int(laboratory.Light) - 1}
	DayLimits      = Limits{1, 31} // of the longest month
	MonthLimits    = Limits{1, 12}
	YearLimits     = Limits{2000, 2100} // that the formula of star time is for
	HourLimits     = Limits{0, 23}
	MinuteLimits   = Limits{0, 55}
	EastLimits     = Limits{-180, 180}
	AverageLimits  = Limits{1, slices.Max(averages[:])}
	// The years of an instant start before the list of leap seconds does and go on to the last that
	// is worked out.
	InstantYears   = Limits{1970, 2100}
	InstantSeconds = Limits{0, int(laboratory.Day)} // the last of them a leap second
)

func (s PendulumSet) holds() bool {
	return LengthLimits.Has(s.Centimetres) && SwingLimits.Has(s.Swing) && TenthsLimits.Has(s.Tenths) && s.World >= 0 && s.World < laboratory.Worlds
}

func (s LongitudeSet) holds() bool {
	return RateLimits.Has(s.Rate) && DaysLimits.Has(s.Days) && LatitudeLimits.Has(s.Latitude)
}

func (s QuartzSet) holds() bool { return PlaceLimits.Has(s.Place) }

func (s GearsSet) holds() bool {
	return WheelsLimits.Has(s.Wheels) && !slices.ContainsFunc(s.Teeth[:], func(n int) bool { return !TeethLimits.Has(n) })
}

func (s HeatSet) holds() bool {
	return s.Rod >= 0 && s.Rod < laboratory.Rods && WarmerLimits.Has(s.Warmer) && LengthLimits.Has(s.Centimetres)
}

func (s RelativitySet) holds() bool { return HeightLimits.Has(s.Metres) && SpeedLimits.Has(s.Speed) }

func (s SkySet) holds() bool {
	return YearLimits.Has(s.Year) && MonthLimits.Has(s.Month) && Limits{DayLimits.Least, s.days()}.Has(s.Day) && HourLimits.Has(s.Hour) && MinuteLimits.Has(s.Minute) && EastLimits.Has(s.East)
}

func (s SteadySet) holds() bool {
	return s.Series >= 0 && s.Series < steadySeries && Limits{AverageLimits.Least, averages[s.Series]}.Has(s.Average)
}

func (s TimeSet) holds() bool {
	return InstantYears.Has(s.Year) && MonthLimits.Has(s.Month) && Limits{DayLimits.Least, daysIn(s.Year, s.Month)}.Has(s.Day) && InstantSeconds.Has(s.Second)
}

// mended is at with the first settings in the place of a set that does not hold.
func (at LaboratoryAt) mended() LaboratoryAt {
	if !at.Pendulum.holds() {
		at.Pendulum = firstSettings.Pendulum
	}
	if !at.Longitude.holds() {
		at.Longitude = firstSettings.Longitude
	}
	if !at.Quartz.holds() {
		at.Quartz = firstSettings.Quartz
	}
	if !at.Gears.holds() {
		at.Gears = firstSettings.Gears
	}
	if !at.Heat.holds() {
		at.Heat = firstSettings.Heat
	}
	if !at.Relativity.holds() {
		at.Relativity = firstSettings.Relativity
	}
	if !at.Sky.holds() {
		at.Sky = firstSettings.Sky
	}
	if !at.Steady.holds() {
		at.Steady = firstSettings.Steady
	}
	if !at.Time.holds() {
		at.Time = firstSettings.Time
	}
	return at
}

// firstSettings are those every experiment starts with, which Reset gives back (FR-071).
var firstSettings = LaboratoryAt{
	Pendulum:   PendulumSet{Centimetres: 100, Swing: 30, World: laboratory.Earth, Tenths: 20},
	Longitude:  LongitudeSet{Rate: 10, Days: 30, Latitude: 50},
	Quartz:     QuartzSet{Place: 6},
	Gears:      GearsSet{laboratory.Train{Teeth: [laboratory.MostWheels]int{12, 36, 10, 40}, Wheels: 4, Shared: true}},
	Heat:       HeatSet{Rod: laboratory.Steel, Warmer: 10, Centimetres: 100},
	Relativity: RelativitySet{Metres: 1000, Speed: satellite},
	Sky:        SkySet{Year: 2024, Month: 11, Day: 3, Hour: 12}, // when a sundial is about as far ahead as it gets
	Steady:     SteadySet{Series: Recorded, Average: 6},
	Time:       TimeSet{Year: 2016, Month: 12, Day: 31, Second: int(laboratory.Day)}, // the last leap second there has been
}

// with is at gone to the page from is on with the settings of that experiment alone (FR-009). A
// page that comes with no settings, as one found by its name, keeps those the reader left.
func (at LaboratoryAt) with(from LaboratoryAt) LaboratoryAt {
	at.View = from.View
	switch from.View {
	case Pendulum:
		at.Pendulum = cmp.Or(from.Pendulum, at.Pendulum)
	case Longitude:
		at.Longitude = cmp.Or(from.Longitude, at.Longitude)
	case Quartz:
		at.Quartz = cmp.Or(from.Quartz, at.Quartz)
	case Gears:
		at.Gears = cmp.Or(from.Gears, at.Gears)
	case Temperature:
		at.Heat = cmp.Or(from.Heat, at.Heat)
	case Relativity:
		at.Relativity = cmp.Or(from.Relativity, at.Relativity)
	case Sky:
		at.Sky = cmp.Or(from.Sky, at.Sky)
	case Steadiness:
		at.Steady = cmp.Or(from.Steady, at.Steady)
	case TimeScales:
		at.Time = cmp.Or(from.Time, at.Time)
	}
	return at
}
