// Package theme is where the atlas's colours live: the shared module's pure
// hues and greys, since a muted shade reads as grey on the panel
// (NFR-COLOUR-001). Each thing coloured is named or keyed beside its colour.
package theme

import (
	"image/color"

	shared "remarkablepro-common/ui/theme"
)

// The page's ground and its ink.
var (
	White = shared.White
	Black = shared.Black
	Grey  = shared.Grey
)

// Rule is a fine line that parts one thing from the next.
var Rule = shared.Line

// Dated is a moment on the line of time; Listed the disc on one that is listed under it.
var (
	Dated  = shared.Red
	Listed = shared.Yellow
)

// Lives tell one life from the next where some stand together; each has its name on it.
var Lives = []color.RGBA{shared.Cyan, shared.Yellow, shared.Orange, shared.Green}

// What the drawings of the principles are made of.
var (
	Sun  = shared.Yellow
	Ray  = shared.Orange
	Wave = shared.Blue
	Atom = shared.Red
	Step = shared.Purple
)

// More of what the drawings of the principles are made of. Spectrum is light from red on.
var (
	Globe    = shared.Cyan
	Crystal  = shared.Cyan
	Element  = shared.Yellow
	Second   = shared.Orange // the element beside another
	Spectrum = []color.RGBA{shared.Red, shared.Orange, shared.Green, shared.Blue, shared.Purple}
)

// Heated is what warmth makes longer; Cooled what it has left short or has no warmth in it.
var (
	Heated = shared.Red
	Cooled = shared.Cyan
)

// Tints fill a country on a map by how many of the objects were made there, the fewest first; the
// last is of one with none. Words are those of the map's key.
var Tints = shared.Tints{{Least: 1, Col: shared.Yellow, Words: "1"}, {Least: 2, Col: shared.Orange, Words: "2 to 9"}, {Least: 10, Col: shared.Red, Words: "10 or more"}, {Col: White, Words: "none"}}

// Error is the bar of what a clock gains or loses in a day.
var Error = shared.Orange

// Bob is the weight of a pendulum.
var Bob = shared.Orange

// What the experiments of the laboratory draw. Marked is what the reader set or is to look at,
// Path a way taken or a curve, Chosen the step chosen, Quiet what is beside it and Signals those
// of one drawing.
var (
	Marked  = shared.Red
	Path    = shared.Blue
	Sea     = shared.Cyan
	Chosen  = shared.Yellow
	Quiet   = shared.Idle
	Grid    = shared.Line
	Hill    = shared.Green
	Signals = []color.RGBA{shared.Red, shared.Orange, shared.Yellow, shared.Green}
)

// DialHands are the hands of the mean sun, the sundial and the stars.
var DialHands = []color.RGBA{shared.Orange, shared.Red, shared.Blue}

// What the still drawings of the mechanisms are made of. Arbor is what other things turn about or
// are held by, among them a jewel, a hammer and light that holds atoms.
var (
	Brass    = shared.Yellow
	Steel    = shared.Cyan
	Spring   = shared.Blue
	Weight   = shared.Orange
	Arbor    = shared.Red
	Detector = shared.Green
	Water    = shared.Cyan
	Stream   = shared.Blue
)

// Turning is the way a part of a mechanism is going, Touch where a tooth of it is held.
var (
	Turning = shared.Green
	Touch   = shared.Red
)

// Staff is the name of the colour a staff has where it would be lost in the part about it.
const Staff = "ff0000"

// Named is the hue a drawing kept as data names.
var Named = shared.Named
