package application

import "chronarium/internal/domain/laboratory"

// Knob is one of the settings that arrows change.
type Knob int

// The knobs. That of a wheel's teeth is TeethKnob with the wheel's place from 0 added.
const (
	LengthKnob Knob = iota
	SwingKnob
	TenthsKnob
	RateKnob
	DaysKnob
	LatitudeKnob
	PlaceKnob
	WheelsKnob
	WarmerKnob
	RodKnob
	HeightKnob
	SpeedKnob
	DayKnob
	MonthKnob
	YearKnob
	HourKnob
	MinuteKnob
	EastKnob
	AverageKnob
	InstantDay // the first of those of an instant
	InstantMonth
	InstantYear
	InstantHour
	InstantMinute
	InstantSecond
	InstantLeap // from one leap second to the next
	TeethKnob
)

// rung is how far a tap goes until a setting is as large as To.
type rung struct{ to, by int }

// ladder is how far a tap goes, finer for the small, so that either limit is a few taps away.
type ladder []rung

// after is the setting one tap on from v, down where way is below 0: always a whole number of
// steps from 0, whatever v was.
func (l ladder) after(v, way int) int {
	if v < 0 || v == 0 && way < 0 {
		return -l.after(-v, -way)
	}
	by := l[len(l)-1].by
	for _, r := range l {
		if v < r.to || v == r.to && way < 0 {
			by = r.by
			break
		}
	}
	if way < 0 {
		return (v - 1) / by * by
	}
	return (v/by + 1) * by
}

// lengths is how a rod gets longer, in centimetres.
var lengths = ladder{{100, 5}, {200, 10}, {500, 50}}

// speeds has five steps for each ten times as fast, then more of them near the speed of light.
func speeds() (out ladder) {
	const ten, first, then, fast, near = 10, 2, 2, 100_000_000, 25_000_000
	for by := 1; by < fast; by *= ten {
		out = append(out, rung{first * by, by}, rung{ten * by, then * by})
	}
	return append(out, rung{SpeedLimits.Most, near})
}

// The steps of each knob, a wheel's teeth last. Those of an instant go by the calendar instead.
var knobSteps = [...]struct {
	limits Limits
	ladder ladder
}{
	LengthKnob:   {LengthLimits, lengths},
	SwingKnob:    {SwingLimits, ladder{{10, 1}, {90, 5}}},
	TenthsKnob:   {TenthsLimits, ladder{{20, 1}, {50, 5}, {100, 10}}},
	RateKnob:     {RateLimits, ladder{{10, 1}, {50, 5}, {100, 10}}},
	DaysKnob:     {DaysLimits, ladder{{10, 1}, {100, 5}}},
	LatitudeKnob: {LatitudeLimits, ladder{{80, 5}}},
	PlaceKnob:    {PlaceLimits, ladder{{16, 1}}},
	WheelsKnob:   {WheelsLimits, ladder{{4, 1}}},
	WarmerKnob:   {WarmerLimits, ladder{{10, 1}, {40, 5}}},
	RodKnob:      {LengthLimits, lengths},
	HeightKnob:   {HeightLimits, ladder{{10, 1}, {100, 10}, {1000, 100}, {10_000, 1000}}},
	SpeedKnob:    {SpeedLimits, speeds()},
	DayKnob:      {DayLimits, ladder{{31, 1}}},
	MonthKnob:    {MonthLimits, ladder{{12, 1}}},
	YearKnob:     {YearLimits, ladder{{2100, 1}}},
	HourKnob:     {HourLimits, ladder{{23, 1}}},
	MinuteKnob:   {MinuteLimits, ladder{{55, 5}}},
	EastKnob:     {EastLimits, ladder{{20, 1}, {180, 5}}},
	AverageKnob:  {AverageLimits, ladder{{AverageLimits.Most, 1}}},
	TeethKnob:    {TeethLimits, ladder{{24, 1}, {60, 2}, {120, 4}}},
}

// knob is where a setting is kept.
func (at *LaboratoryAt) knob(k Knob) *int {
	switch k {
	case LengthKnob:
		return &at.Pendulum.Centimetres
	case SwingKnob:
		return &at.Pendulum.Swing
	case TenthsKnob:
		return &at.Pendulum.Tenths
	case RateKnob:
		return &at.Longitude.Rate
	case DaysKnob:
		return &at.Longitude.Days
	case LatitudeKnob:
		return &at.Longitude.Latitude
	case PlaceKnob:
		return &at.Quartz.Place
	case WheelsKnob:
		return &at.Gears.Wheels
	case WarmerKnob:
		return &at.Heat.Warmer
	case RodKnob:
		return &at.Heat.Centimetres
	case HeightKnob:
		return &at.Relativity.Metres
	case SpeedKnob:
		return &at.Relativity.Speed
	case DayKnob:
		return &at.Sky.Day
	case MonthKnob:
		return &at.Sky.Month
	case YearKnob:
		return &at.Sky.Year
	case HourKnob:
		return &at.Sky.Hour
	case MinuteKnob:
		return &at.Sky.Minute
	case EastKnob:
		return &at.Sky.East
	case AverageKnob:
		return &at.Steady.Average
	}
	return &at.Gears.Teeth[k-TeethKnob]
}

// limits are those of a knob as the rest is set: a day is one of its month, an averaging time one of its
// series.
func (at LaboratoryAt) limits(k Knob) Limits {
	of := knobSteps[min(k, TeethKnob)].limits
	switch k {
	case DayKnob:
		of.Most = at.Sky.days()
	case AverageKnob:
		of.Most = averages[at.Steady.Series]
	}
	return of
}

// Change moves a setting by one step, up or down; one at its limit stays there (FR-072). In a
// month that is too short for the day it is the last there.
func (d *Desk) Change(k Knob, way int) {
	if k >= InstantDay && k <= InstantLeap {
		d.changeInstant(k, way)
		return
	}
	at := &d.page.Laboratory
	v := at.knob(k)
	*v = at.limits(k).Within(knobSteps[min(k, TeethKnob)].ladder.after(*v, way))
	at.Sky.Day = min(at.Sky.Day, at.Sky.days())
}

// Hang hangs the pendulum on another world.
func (d *Desk) Hang(on laboratory.World) { d.page.Laboratory.Pendulum.World = on }

// MakeRod makes the rod of another material.
func (d *Desk) MakeRod(of laboratory.Rod) { d.page.Laboratory.Heat.Rod = of }

// Halved shows the signal when the crystal's has been halved so many times.
func (d *Desk) Halved(times int) { d.page.Laboratory.Quartz.Place = times + 1 }

// ShareArbor puts the second and the third wheel on one arbor or on two.
func (d *Desk) ShareArbor(one bool) { d.page.Laboratory.Gears.Shared = one }

// ResetExperiment gives the experiment showing the settings of the first start (FR-071).
func (d *Desk) ResetExperiment() {
	first := firstSettings
	first.View = d.page.Laboratory.View
	d.page.Laboratory = d.page.Laboratory.with(first)
}
