package paint

import (
	"math"

	"chronarium/internal/ui/theme"
)

// moreDrawings are those of the second page of the principles, made in the manner of the
// approved ones of the first.
func moreDrawings() map[string][]mark {
	return map[string][]mark{
		// one steady and off the true line, one about it and not steady
		"accuracy-stability": {
			markDashes(3, xy{-130, 0}, xy{130, 0}), markLine(theme.Wave, 8, xy{-130, -38}, xy{130, -38}), markWave(theme.Atom, 6, -130, 0, 260, 34, 6, 0),
		},
		// what two samples differ by falls as each is longer, to a floor
		"allan": {
			markArrow(theme.Black, 4, xy{-110, 58}, xy{-110, -58}), markArrow(theme.Black, 4, xy{-110, 58}, xy{124, 58}),
			markLine(theme.Step, 8, xy{-92, -46}, xy{20, 32}, xy{60, 36}, xy{108, 36}), markWord("σ", 40, -72, 44), markWord("τ", 40, 100, 24),
		},
		// the higher clock is ahead
		"relativity": markAll([]mark{
			markLine(theme.Black, 5, xy{-125, 62}, xy{125, 62}), markLine(theme.Rule, 10, xy{66, 62}, xy{66, 16}),
		}, markClock(-66, 24, 34, xy{0, -24}, xy{14, 8}), markClock(66, -22, 34, xy{8, -23}, xy{12, 12})),
		"time-transfer": markAll(markClock(-96, 32, 28, xy{0, -19}, xy{12, 0}), markClock(96, 32, 28, xy{0, -19}, xy{12, 0}), []mark{
			markBox(theme.Crystal, 4, -16, -58, 32, 26), markLine(theme.Black, 8, xy{-48, -45}, xy{-20, -45}), markLine(theme.Black, 8, xy{20, -45}, xy{48, -45}),
			markArrow(theme.Atom, 5, xy{-20, -24}, xy{-68, 8}), markArrow(theme.Atom, 5, xy{20, -24}, xy{68, 8}),
		}),
		"network-radio": markAll([]mark{
			markLine(theme.Black, 6, xy{-104, 60}, xy{-80, -14}, xy{-56, 60}), markLine(theme.Black, 4, xy{-94, 28}, xy{-66, 28}), markSpot(theme.Black, -80, -20, 9),
			markLine(theme.Atom, 5, arced(-80, -20, 24, 50, 130)...), markLine(theme.Atom, 5, arced(-80, -20, 42, 50, 130)...), markLine(theme.Atom, 5, arced(-80, -20, 60, 50, 130)...),
		}, markClock(82, 14, 44, xy{0, -32}, xy{22, 10})),
		"second": {
			markWave(theme.Wave, 6, -130, -18, 260, 36, 9, 0), markLine(theme.Black, 4, xy{-130, 28}, xy{-130, 60}), markLine(theme.Black, 4, xy{130, 28}, xy{130, 60}),
			markLine(theme.Black, 4, xy{-130, 44}, xy{-44, 44}), markLine(theme.Black, 4, xy{44, 44}, xy{130, 44}), markWord("1 s", 44, 0, 60),
		},
		// a day, then a year, cut into parts
		"older-seconds": markAll(markEarth(-72, 4, 40), markTurning(-72, 4, 56), []mark{markDashes(3, arced(78, 0, 54, 0, 360)...)}, markSun(78, 0, 18), []mark{markRound(theme.Globe, 4, 24, 0, 11)}),
		"redefinition": {
			markBox(theme.Element, 5, -122, -46, 92, 92), markWord("Cs", 52, -76, 19), markArrow(theme.Black, 6, xy{-18, 0}, xy{26, 0}),
			markBox(theme.White, 5, 38, -46, 92, 92), markWord("?", 66, 84, 24),
		},
		"tai": markAll(markClock(-104, -40, 21, xy{0, -14}, xy{9, 0}), markClock(-104, 40, 21, xy{0, -14}, xy{9, 3}), markClock(-46, 0, 21, xy{0, -14}, xy{9, -2}), []mark{
			markArrow(theme.Black, 5, xy{-76, -40}, xy{16, -16}), markArrow(theme.Black, 5, xy{-18, 0}, xy{16, 0}), markArrow(theme.Black, 5, xy{-76, 40}, xy{16, 16}),
		}, markClock(78, 0, 48, xy{0, -36}, xy{24, 12})),
		// one time out of the clocks of many places
		"utc": markAll(markEarth(0, 0, 50), markClock(-94, -32, 24, xy{0, -16}, xy{10, 0}), markClock(-94, 32, 24, xy{0, -16}, xy{10, 0}), markClock(94, -32, 24, xy{0, -16}, xy{10, 0}), markClock(94, 32, 24, xy{0, -16}, xy{10, 0})),
		"ut1": markAll(markEarth(0, 4, 46), markTurning(0, 4, 62)),
		"tt": markAll([]mark{
			markDashes(3, plotted(func(part float64) xy {
				sin, cos := math.Sincos(2 * math.Pi * part)
				return xy{118 * cos, 46 * sin}
			})...),
		}, markSun(0, 0, 22), markEarth(-84, 32, 22)),
		"leap-seconds": {markBox(theme.White, 5, -122, -40, 244, 80), markWord("23:59:60", 46, 0, 17)},
		"solar-time": markAll(markSun(-84, -26, 22), []mark{
			markLine(theme.Black, 5, xy{-122, 58}, xy{130, 58}), markLine(theme.Black, 10, xy{-24, 58}, xy{-24, 6}), markLine(theme.Black, 12, xy{-24, 54}, xy{52, 54}),
			markLine(theme.Ray, 4, xy{-58, -12}, xy{52, 54}),
		}, markClock(86, -20, 34, xy{0, -24}, xy{14, 8})),
		// a turn as the stars have it is over before the sun is there again
		"sidereal-time": markAll(markEarth(0, 22, 36), []mark{
			markStar(-52, -46, 16), markLine(theme.Black, 4, xy{-6, -14}, xy{-40, -36}), markArrow(theme.Step, 5, xy{-22, -42}, xy{40, -42}),
		}, markSun(86, -34, 16), []mark{markLine(theme.Ray, 5, xy{16, -10}, xy{60, -26})}),
		"zones":          markZones(),
		"longitude":      markMeridians(),
		"calendars":      {markCalendar(-96, "29"), markCalendar(16, "28")},
		"moon-calendars": markMoons(),
	}
}

// markTurning is an arrow round a thing from one side to the other.
func markTurning(x, y, r float64) []mark {
	const from, to, last = 250, 120, 126
	line := arced(x, y, r, from, to)
	return []mark{markLine(theme.Atom, 6, line...), markArrow(theme.Atom, 6, arced(x, y, r, last, 0)[0], line[len(line)-1])}
}

func markStar(x, y, r float64) mark {
	const points, inner = 5, .42
	var at []xy
	for i := range points * 2 {
		far := r
		if i%2 == 1 {
			far *= inner
		}
		at = append(at, arced(x, y, far, 180-float64(i)*180/points, 0)[0])
	}
	return markShape(theme.Sun, 3, at...)
}

// markZones is a map cut into bands, each an hour on from the one before.
func markZones() (marks []mark) {
	const bands, wide, tall, left, top = 5, 52, 74, -130, -66
	for i := range bands {
		x := left + wide*float64(i)
		fill := theme.White
		if i%2 == 1 {
			fill = theme.Crystal
		}
		marks = append(marks, markBox(fill, 4, x, top, wide, tall))
		marks = append(marks, markClock(x+wide/2, 40, 20, xy{0, -13}, arced(0, 0, 9, 120-30*float64(i), 0)[0])...)
	}
	return marks
}

// markMeridians is the Earth from over a pole with the angle between two places on it.
func markMeridians() []mark {
	const x, y, r, one, other = 0, 0, 58, 200, 130
	a, b := arced(x, y, r, one, 0)[0], arced(x, y, r, other, 0)[0]
	return markAll([]mark{
		markRound(theme.Globe, 5, x, y, r), markShape(theme.Element, 4, append([]xy{{x, y}}, arced(x, y, r, one, other)...)...),
		markRound(theme.Atom, 4, a[0], a[1], 9), markRound(theme.Atom, 4, b[0], b[1], 9), markSpot(theme.Black, x, y, 6),
	}, markClock(-98, -30, 28, xy{0, -19}, xy{12, 0}), markClock(100, -30, 28, xy{0, -19}, xy{-8, -9}))
}

// markCalendar is a leaf of one with a number of days.
func markCalendar(left float64, days string) mark {
	const wide, top, tall, head, numberDown = 80, -54, 108, 26, 38
	leaf, bar := markBox(theme.White, 5, left, top, wide, tall), markBox(theme.Atom, 5, left, top, wide, head)
	number := markWord(days, 50, int(left)+wide/2, numberDown)
	return func(s *sheet) {
		leaf(s)
		bar(s)
		number(s)
	}
}

// markMoons are the phases of the Moon from new to full.
func markMoons() (marks []mark) {
	const many, apart, r = 5, 56, 24
	for i := range many {
		x := float64(i-many/2) * apart
		marks = append(marks, markRound(theme.Black, 4, x, 0, r))
		if i == 0 {
			continue
		}
		edge := math.Cos(math.Pi * float64(i) / (many - 1)) // of the light from the middle, 1 at the right rim
		lit := append(arced(x, 0, r, 0, 180), plotted(func(part float64) xy {
			sin, cos := math.Sincos(math.Pi * part)
			return xy{x + r*edge*sin, -r * cos}
		})...)
		marks = append(marks, func(s *sheet) { s.Polygon(lit, theme.Sun) })
	}
	return marks
}
