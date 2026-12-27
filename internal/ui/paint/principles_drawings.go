package paint

import (
	"image/color"
	"math"

	"chronarium/internal/ui/theme"
)

// drawings are the principles' own, by their IDs: those of the approved drawing here, the rest
// beside them.
var drawings = func() map[string][]mark {
	all := map[string][]mark{
		"oscillation":         {markLine(theme.Rule, 3, xy{-130, 0}, xy{130, 0}), markWave(theme.Wave, 8, -130, 0, 260, 52, 2.5, 0)},
		"pendulum":            markSwing(-65, 108, 28, 17),
		"wide-swings":         markSwing(-51, 90, 80, 17),
		"damping-resonance-q": {markLine(theme.Rule, 3, xy{-130, 0}, xy{130, 0}), markWave(theme.Step, 7, -130, 0, 260, 60, 5, 2.4)},
		"balance-and-spring":  markBalance(),
		"escapement":          markEscapement(),
		"heat":                markHeat(),
		"quartz": {
			markShape(theme.Crystal, 5, xy{-34, 0}, xy{-17, -58}, xy{17, -58}, xy{34, 0}, xy{17, 58}, xy{-17, 58}),
			markArrow(theme.Black, 6, xy{-118, 0}, xy{-48, 0}), markArrow(theme.Black, 6, xy{118, 0}, xy{48, 0}),
		},
		"quartz-clock": markAll([]mark{
			markLine(theme.Black, 13, xy{-92, -56}, xy{-92, 10}, xy{-62, 10}, xy{-62, -56}), markLine(theme.Black, 13, xy{-77, 10}, xy{-77, 56}),
			markArrow(theme.Black, 6, xy{-36, 0}, xy{16, 0}),
		}, markClock(78, 0, 48, xy{0, -36}, xy{24, 12})),
		"atomic-clock":      markAll(markAtom(-74, 0, 52), []mark{markWave(theme.Atom, 6, -8, 0, 80, 22, 2.5, 0)}, markClock(108, 0, 24, xy{0, -16}, xy{12, 0})),
		"caesium":           {markBox(theme.Element, 5, -60, -60, 120, 120), markWord("Cs", 66, 0, 24)},
		"rubidium-hydrogen": {markBox(theme.Second, 5, -122, -54, 108, 108), markWord("Rb", 60, -68, 22), markBox(theme.Crystal, 5, 14, -54, 108, 108), markWord("H", 60, 68, 22)},
		"fountain":          markFountain(),
		"optical-clocks":    markLattice(),
		"frequency-comb":    markComb(),
		"nuclear-clock":     markNucleus(),
	}
	for id, of := range moreDrawings() {
		all[id] = of
	}
	return all
}()

func markBalance() []mark {
	const spokes, reach, full = 3, 50, 360
	marks := []mark{markRound(theme.Element, 5, 0, 0, 62), markRound(theme.White, 4, 0, 0, reach)}
	for i := range spokes {
		marks = append(marks, markLine(theme.Black, 5, xy{}, arced(0, 0, reach, float64(60-full/spokes*i), 0)[0]))
	}
	const turns, from, wider = 3 * full, 5, .034
	spring := plotted(func(part float64) xy {
		a := part * turns
		sin, cos := math.Sincos(a * math.Pi / 180)
		return xy{(from + wider*a) * cos, (from + wider*a) * sin}
	})
	return append(marks, markLine(theme.Wave, 4, spring...), markSpot(theme.Black, 0, 0, 6))
}

func markEscapement() []mark {
	const teeth, y, root, tip, leans = 12, 22, 32, 45, .1
	var wheel []xy
	for i := range teeth {
		a := 2 * math.Pi * float64(i) / teeth
		wheel = append(wheel, xy{root * math.Cos(a), y + root*math.Sin(a)}, xy{tip * math.Cos(a+leans), y + tip*math.Sin(a+leans)})
	}
	return []mark{
		markShape(theme.Element, 4, wheel...), markSpot(theme.Black, 0, y, 6),
		markLine(theme.Black, 12, xy{-62, -4}, xy{-48, -26}, xy{0, -57}, xy{48, -26}, xy{62, -4}), markRound(theme.White, 4, 0, -57, 8),
	}
}

// markHeat are two rods of one length when they are cold; one is warm.
func markHeat() (marks []mark) {
	const top = -65
	for _, of := range []struct {
		x, long float64
		col     color.RGBA
	}{{-60, 92, theme.Cooled}, {10, 114, theme.Heated}} {
		marks = append(marks, markLine(theme.Black, 12, xy{of.x, top}, xy{of.x, top + of.long}), markLine(of.col, 6, xy{of.x, top + 3}, xy{of.x, top + of.long}), markRound(of.col, 4, of.x, top+of.long, 15))
	}
	return append(marks, markArrow(theme.Black, 6, xy{70, top + 60}, xy{70, top + 118}))
}

// markAtom is one with three rings round its middle.
func markAtom(x, y, r float64) (marks []mark) {
	const rings, flat = 3, .36
	for i := range rings {
		tilt, across := math.Sincos(math.Pi * float64(i) / rings)
		marks = append(marks, markLine(theme.Black, 4, plotted(func(part float64) xy {
			sin, cos := math.Sincos(2 * math.Pi * part)
			return xy{x + r*cos*across - r*flat*sin*tilt, y + r*cos*tilt + r*flat*sin*across}
		})...))
	}
	return append(marks, markRound(theme.Atom, 4, x, y, 11))
}

func markFountain() []mark {
	marks := []mark{
		markDashes(4, xy{-34, 62}, xy{-30, -34}, xy{-16, -58}, xy{16, -58}, xy{30, -34}, xy{34, 38}),
		markArrow(theme.Black, 4, xy{34, 30}, xy{34, 62}),
	}
	for _, at := range []xy{{-8, -52}, {8, -46}, {0, -60}, {-2, -40}} {
		marks = append(marks, markRound(theme.Cooled, 3, at[0], at[1], 9))
	}
	return append(marks, markArrow(theme.Atom, 7, xy{-118, 20}, xy{-56, 20}), markArrow(theme.Atom, 7, xy{118, 20}, xy{56, 20}))
}

func markLattice() []mark {
	marks := []mark{markWave(theme.Wave, 6, -130, 0, 260, -34, 2, 0), markWave(theme.Wave, 6, -130, 0, 260, 34, 2, 0)}
	for _, x := range []float64{-97.5, -32.5, 32.5, 97.5} {
		marks = append(marks, markRound(theme.Element, 4, x, 0, 13))
	}
	return marks
}

func markComb() (marks []mark) {
	const teeth, apart, foot, tall, narrow = 13, 20, 58, 112, 1.6
	for i := range teeth {
		a := float64(i-teeth/2) / (teeth / 2)
		x := float64(i-teeth/2) * apart
		marks = append(marks, markLine(theme.Spectrum[i*len(theme.Spectrum)/teeth], 9, xy{x, foot}, xy{x, foot - tall*math.Exp(-narrow*a*a)}))
	}
	return append(marks, markLine(theme.Black, 4, xy{-130, 60}, xy{130, 60}))
}

func markNucleus() (marks []mark) {
	protons, neutrons := theme.Atom, theme.Wave
	for _, at := range []xy{{0, -38}, {-34, -18}, {34, -18}, {-34, 20}, {34, 20}, {0, 40}, {-13, 0}, {15, 2}} {
		marks = append(marks, markRound(protons, 4, at[0], at[1], 22))
		protons, neutrons = neutrons, protons // they come by turns
	}
	return marks
}
