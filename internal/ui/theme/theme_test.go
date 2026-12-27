package theme

import (
	"fmt"
	"image/color"
	"slices"
	"testing"

	shared "remarkablepro-common/ui/theme"
)

// NFR-COLOUR-001: whatever the atlas draws is black, white, a grey or one of the
// seven pure hues; no two parts of one drawing share one.
func TestOnlyPureHuesAndGreys(t *testing.T) {
	t.Parallel()
	pure := []string{"ff0000", "ff8000", "ffff00", "00ff00", "00ffff", "0000ff", "8000ff"}
	for what, of := range map[string][]color.RGBA{
		"the page": {White, Black, Grey}, "a line of time": {White, Black, Dated}, "lives": append([]color.RGBA{White, Black}, Lives...),
		"the principles":      {White, Black, Grey, Sun, Ray, Wave, Atom, Step},
		"the light of a comb": append([]color.RGBA{White, Black}, Spectrum...), "rods of a pendulum": {White, Black, Heated, Cooled},
		"listed moments": {White, Black, Rule, Dated, Listed}, "how well clocks keep time": {White, Black, Rule, Error}, "the principle of a pendulum": {White, Black, Grey, Bob},
		"a pendulum": {White, Black, Quiet, Bob, Path, Marked},
		"a chart":    {White, Black, Grid, Path, Marked}, "the sea": {White, Black, Sea, Marked}, "a signal": {White, Black, Quiet, Chosen}, "signals": append([]color.RGBA{White, Black}, Signals...),
		"a sketch": {White, Black, Grey, Brass, Steel, Spring, Weight, Arbor, Detector}, "a water clock": {White, Black, Water, Stream, Arbor}, "a stage": {White, Black, Turning, Touch},
	} {
		var seen []string
		for _, c := range of {
			n := fmt.Sprintf("%02x%02x%02x", c.R, c.G, c.B)
			if grey := c.R == c.G && c.G == c.B; !grey && !slices.Contains(pure, n) || slices.Contains(seen, n) {
				t.Errorf("%s: %s is no pure hue of its own", what, n)
			}
			seen = append(seen, n)
		}
	}
}

// NFR-COLOUR-002: the words drawn on a colour are black, which reads better there than white.
func TestWordsReadOnTheirColour(t *testing.T) {
	t.Parallel()
	for what, c := range map[string]color.RGBA{"an element": Element, "a chosen number": Chosen, "a moment listed": Listed} {
		if shared.On(c) != Black {
			t.Errorf("black does not read best on %s", what)
		}
	}
}
