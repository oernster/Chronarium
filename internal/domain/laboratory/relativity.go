package laboratory

import "math"

// MetresPerSecond is a speed.
type MetresPerSecond float64

// Light is how fast light goes, by the definition of the metre.
const Light MetresPerSecond = 299_792_458

// Higher is the share of the time that passes by which a clock so far over another gains on it:
// g h / c². It takes gravity to be the same all the way up.
func Higher(by Metres) float64 {
	return float64(Earth.Gravity()) * float64(by) / float64(Light) / float64(Light)
}

// Slower is the share by which a clock that goes by at a speed loses: 1 − √(1 − v²/c²), worked so
// that no digit of a small one is lost.
func Slower(v MetresPerSecond) float64 {
	b := float64(v / Light)
	return b * b / (1 + math.Sqrt(1-b*b))
}
