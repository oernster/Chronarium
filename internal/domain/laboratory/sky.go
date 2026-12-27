package laboratory

import (
	"math"
	"time"

	"remarkablepro-common/domain/dates"
)

type (
	// Hours is a time of day or a part of one.
	Hours float64
	// Minutes is a part of an hour.
	Minutes float64
)

const (
	hoursPerDay     = 24
	minutesPerHour  = 60
	secondsPerHour  = 3600
	degreesPerHour  = 15
	fullTurn        = 360
	minutesPerAngle = minutesPerHour / degreesPerHour // that the sky takes to turn a degree
	daysPerCentury  = 36_525
)

// epoch is the day at whose noon the Naval Observatory counts from.
var epoch = dates.Date{Year: 2000, Month: time.January, Day: 1}

// since is the days from that noon to an hour of a day in universal time.
func since(d dates.Date, at Hours) float64 {
	return float64(d.Since(epoch)) - .5 + float64(at)/hoursPerDay
}

// Fast is how far a sundial is ahead of the mean sun; below 0 for behind. It is the low precision
// formula of the US Naval Observatory, which the page shows.
func Fast(d dates.Date, at Hours) Minutes {
	n := since(d, at)
	q := 280.459 + .98564736*n
	g := Degrees(357.529 + .98560028*n).Radians()
	sin, cos := math.Sincos(Degrees(q + 1.915*math.Sin(g) + .020*math.Sin(2*g)).Radians())
	tilt := Degrees(23.439 - .00000036*n).Radians()
	along := math.Atan2(math.Cos(tilt)*sin, cos) * fullTurn / (2 * math.Pi)
	return Minutes(math.Remainder(q-along, fullTurn) * minutesPerAngle)
}

// StarsEachDay is how far the stars get ahead of the mean sun in a day.
const StarsEachDay Hours = .065709824279

// Stars is the mean star time at longitude 0, by the Naval Observatory's formula for the years 2000
// to 2100.
func Stars(d dates.Date, at Hours) Hours {
	n := since(d, 0)
	t := since(d, at) / daysPerCentury
	return Hours(6.697375 + float64(StarsEachDay)*n + 1.0027379*float64(at) + .0000258*t*t).OfDay()
}

// OfDay is the hour that a clock of 24 hours shows.
func (h Hours) OfDay() Hours {
	in := math.Mod(float64(h), hoursPerDay)
	if in < 0 {
		in += hoursPerDay
	}
	return Hours(in)
}

// Seconds is as many of them.
func (h Hours) Seconds() Seconds { return Seconds(h * secondsPerHour) }

// Hours is as many of them.
func (m Minutes) Hours() Hours { return Hours(m / minutesPerHour) }

// East is how much later it is by the sun that far east of longitude 0.
func (d Degrees) East() Hours { return Hours(d / degreesPerHour) }
