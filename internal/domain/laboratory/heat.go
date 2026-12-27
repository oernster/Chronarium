package laboratory

import "math"

// Celsius is a difference of warmth in degrees; below 0 for colder.
type Celsius float64

// Rod is what the rod of a pendulum is made of.
type Rod int

// The rods.
const (
	Steel Rod = iota
	Brass
	Aluminium
	Invar
	FusedQuartz
	FirWood
	Rods // how many there are
)

// String is the name of the material.
func (r Rod) String() string {
	return [Rods]string{"Steel", "Brass", "Aluminium", "Invar 36", "Fused quartz", "Fir wood"}[r]
}

// Expansion is how much longer it gets with each degree. Steel is as Wikipedia's Pendulum gives
// it, Invar 36 as the text of its Thermal expansion and the others as the table there.
func (r Rod) Expansion() PartsPerMillion {
	return [Rods]PartsPerMillion{11.3, 19, 23.1, .6, .59, 3.5}[r]
}

// strain is the share of its length that it grows by.
func (r Rod) strain(warmer Celsius) float64 {
	return float64(r.Expansion()) * float64(warmer) / million
}

// Grows is how much longer a rod is when it is warmer; below 0 for shorter.
func (r Rod) Grows(long Metres, warmer Celsius) Metres {
	return long * Metres(r.strain(warmer))
}

// Day is how long one is.
const Day Seconds = 86_400

// Loses is how far a pendulum clock with such a rod falls behind in a day when it is warmer; below 0
// for one that gains. It is Day × (1 − 1 / √(1 + strain)), worked so that no digit of a small
// one is lost.
func (r Rod) Loses(warmer Celsius) Seconds {
	return -Day * Seconds(math.Expm1(-math.Log1p(r.strain(warmer))/2))
}
