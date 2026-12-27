// Package laboratory is the sums of the experiments, in SI units. Each is worked by the
// formula its page shows and held to values worked out apart from it.
package laboratory

import "math"

// The units, each part of the name of its type (C-10).
type (
	Metres                float64
	Seconds               float64
	Hertz                 float64
	Degrees               float64
	MetresPerSecondSquare float64
)

// World is where a pendulum hangs.
type World int

// The worlds.
const (
	Earth World = iota
	Moon
	Mars
	Worlds // how many there are
)

// String is the world's name.
func (w World) String() string { return [Worlds]string{"Earth", "Moon", "Mars"}[w] }

// Gravity is that of a world: the standard value for the Earth, NASA's mean for the others.
func (w World) Gravity() MetresPerSecondSquare {
	return [Worlds]MetresPerSecondSquare{9.80665, 1.62, 3.73}[w]
}

// Radians is an angle as the formulas need it.
func (d Degrees) Radians() float64 { return float64(d) * math.Pi / 180 }

// SmallSwing is the period of a pendulum whose swing is small: 2π√(L/g).
func SmallSwing(long Metres, g MetresPerSecondSquare) Seconds {
	return Seconds(2 * math.Pi * math.Sqrt(float64(long)/float64(g)))
}

// Longer is how many times as long a swing takes that goes so far to either side, by the full
// formula: 1 / AGM(1, cos(a/2)), for less than 180 degrees.
func Longer(to Degrees) float64 {
	a, b := 1.0, math.Cos(to.Radians()/2)
	for next := (a + b) / 2; next < a; next = (a + b) / 2 {
		a, b = next, math.Sqrt(a*b)
	}
	return 1 / a
}

// Period is that of a pendulum that swings so far to either side.
func Period(long Metres, g MetresPerSecondSquare, to Degrees) Seconds {
	return SmallSwing(long, g) * Seconds(Longer(to))
}

// Frequency is how often something of a period happens.
func (s Seconds) Frequency() Hertz { return Hertz(1 / s) }

// Beat is one swing one way: half a period.
func (s Seconds) Beat() Seconds { return s / 2 }

// LengthFor is how long a pendulum is that has a period when its swing is small.
func LengthFor(period Seconds, g MetresPerSecondSquare) Metres {
	each := float64(period) / (2 * math.Pi)
	return Metres(float64(g) * each * each)
}
