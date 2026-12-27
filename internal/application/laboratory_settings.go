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

// LaboratoryAt is where the reader is among the experiments, with the settings of each.
type LaboratoryAt struct {
	View      LaboratoryView
	Pendulum  PendulumSet
	Longitude LongitudeSet
	Quartz    QuartzSet
	Gears     GearsSet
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
	return at
}

// firstSettings are those every experiment starts with, which Reset gives back (FR-071).
var firstSettings = LaboratoryAt{
	Pendulum:  PendulumSet{Centimetres: 100, Swing: 30, World: laboratory.Earth, Tenths: 20},
	Longitude: LongitudeSet{Rate: 10, Days: 30, Latitude: 50},
	Quartz:    QuartzSet{Place: 6},
	Gears:     GearsSet{laboratory.Train{Teeth: [laboratory.MostWheels]int{12, 36, 10, 40}, Wheels: 4, Shared: true}},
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
	}
	return at
}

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

// The steps of each knob, a wheel's teeth last.
var knobSteps = [...]struct {
	limits Limits
	ladder ladder
}{
	LengthKnob:   {LengthLimits, ladder{{100, 5}, {200, 10}, {500, 50}}},
	SwingKnob:    {SwingLimits, ladder{{10, 1}, {90, 5}}},
	TenthsKnob:   {TenthsLimits, ladder{{20, 1}, {50, 5}, {100, 10}}},
	RateKnob:     {RateLimits, ladder{{10, 1}, {50, 5}, {100, 10}}},
	DaysKnob:     {DaysLimits, ladder{{10, 1}, {100, 5}}},
	LatitudeKnob: {LatitudeLimits, ladder{{80, 5}}},
	PlaceKnob:    {PlaceLimits, ladder{{16, 1}}},
	WheelsKnob:   {WheelsLimits, ladder{{4, 1}}},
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
	}
	return &at.Gears.Teeth[k-TeethKnob]
}

// Change moves a setting by one step, up or down; one at its limit stays there (FR-072).
func (d *Desk) Change(k Knob, way int) {
	v, of := d.page.Laboratory.knob(k), knobSteps[min(k, TeethKnob)]
	*v = of.limits.Within(of.ladder.after(*v, way))
}

// Hang hangs the pendulum on another world.
func (d *Desk) Hang(on laboratory.World) { d.page.Laboratory.Pendulum.World = on }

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
