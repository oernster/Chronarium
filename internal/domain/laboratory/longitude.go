package laboratory

import "math"

// PartsPerMillion is how much a clock gains, as a share of the time that passes; one that loses
// is below 0.
type PartsPerMillion float64

// ArcMinutes is an angle in sixtieths of a degree.
type ArcMinutes float64

// EarthRadius is that of a ball as large as the Earth, NASA's mean.
const EarthRadius Metres = 6_371_000

// SecondsPerArcMinute is how long the Earth takes to turn through one: 360 degrees in 24 hours.
const SecondsPerArcMinute = 4

const (
	million          = 1e6
	minutesPerDegree = 60
)

// Error is how far a clock is ahead after some time at a steady rate; below 0 for behind.
func (r PartsPerMillion) Error(after Seconds) Seconds {
	return Seconds(float64(r) * float64(after) / million)
}

// Longitude is how far an error of a clock puts a ship from where it is; above 0 is too far
// west, since a clock that is ahead reads the hour of Greenwich too late.
func (s Seconds) Longitude() ArcMinutes { return ArcMinutes(s / SecondsPerArcMinute) }

// Along is how far an angle of longitude reaches along the parallel of a latitude.
func (a ArcMinutes) Along(latitude Degrees) Metres {
	return EarthRadius * Metres(math.Cos(latitude.Radians())*Degrees(a/minutesPerDegree).Radians())
}
