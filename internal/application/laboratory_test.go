package application_test

import (
	"fmt"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "chronarium/internal/application"
	"chronarium/internal/domain/mechanisms"
	"chronarium/internal/domain/principles"
)

// on is the desk with an experiment open.
func on(v LaboratoryView) desk {
	d := opened()
	d.SeeExperiment(v)
	return d
}

// taps changes a setting so many times, down where there are fewer than none.
func (d desk) taps(k Knob, n int) {
	for range max(n, -n) {
		d.Change(k, n)
	}
}

// figures are figures in one line.
func figures(rows []atlas.Row) string {
	var out []string
	for _, r := range rows {
		out = append(out, strings.TrimSpace(r.Label+" "+r.Note)+": "+r.Value)
	}
	return strings.Join(out, "; ")
}

// FR-070: an experiment has none beside it, so a step to the next goes nowhere.
func TestNoneBesideAnExperiment(t *testing.T) {
	t.Parallel()
	d := on(Pendulum)
	d.Move(1)
	same(t, "the page", d.Page().Laboratory.View, Pendulum)
}

// FR-070: the subject opens on a list of the nine experiments with a line for each. Each opens by
// its card, which another experiment's buttons do too.
func TestTheListOfExperiments(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Laboratory)
	of := d.TheLaboratory()
	var said []string
	for _, c := range of.Cards {
		said = append(said, c.Name+" "+c.Asks)
		d.SeeExperiment(c.View)
		same(t, "a page leads to it", d.Inner(), true)
	}
	same(t, "the cards", strings.Join(said, " "), "Pendulum How long does a swing there and back take? Longitude How far wrong can a clock put a ship? Quartz divider How does a quick crystal give one pulse a second? Gears How do wheels change speed, direction and force? Temperature How much does a warm clock lose? Relativity What do height and speed do to a clock? Sun and stars How far is a sundial from a clock? Steadiness How evenly does a clock run? Time scales What do UTC, TAI, TT and GPS show?")
	same(t, "how many", of.Count, "9 experiments")
	same(t, "the small drawings", fmt.Sprint(of.Swing, of.Latitude, len(of.Train.Wheels), of.Clocks), "30 50 4 [{UTC [23:59:59 23:59:60 00:00:00]} {TAI [00:00:35 00:00:36 00:00:37]}]")
	d.First()
	same(t, "back on the list", d.Head().Title, "Laboratory")
}

// FR-071: each page is headed as worked out and names its sources; each says its formula, what
// the letters are and what is taken for granted. The scales have no letters but n.
func TestWhatAnExperimentStandsOn(t *testing.T) {
	t.Parallel()
	for v, c := range map[LaboratoryView]struct {
		title, credit string
		of            func(d desk) Grounds
	}{
		Pendulum:    {"Pendulum", "NASA planetary fact sheets", func(d desk) Grounds { return d.ThePendulum().Grounds }},
		Longitude:   {"A clock and longitude", "Radius of the Earth: NASA", func(d desk) Grounds { return d.TheLongitude().Grounds }},
		Quartz:      {"Quartz divider", "Wikipedia", func(d desk) Grounds { return d.TheQuartz().Grounds }},
		Gears:       {"Gears", "F. J. Britten, 1896", func(d desk) Grounds { return d.TheGears().Grounds }},
		Temperature: {"Temperature", "expansion of rods: Wikipedia", func(d desk) Grounds { return d.TheTemperature().Grounds }},
		Sky:         {"Sun time and star time", "US Naval Observatory", func(d desk) Grounds { return d.TheSky().Grounds }},
		Steadiness:  {"How steady a clock is", "NIST", func(d desk) Grounds { return d.TheSteadiness().Grounds }},
		TimeScales:  {"Time scales", "IERS", func(d desk) Grounds { return d.TheTimeScales().Grounds }},
		Relativity: {"Relativity", "Gravity: the standard value", func(d desk) Grounds {
			of := d.TheRelativity()
			g := of.Higher.Grounds
			g.Formulas, g.Granted = append(g.Formulas, of.Faster.Grounds.Formulas...), of.Granted
			return g
		}},
	} {
		d := on(v)
		h, g := d.Head(), c.of(d)
		same(t, "its title", h.Title, c.title)
		same(t, "its kind", h.Kind, "Worked out")
		same(t, "its credit "+h.Credit, strings.Contains(h.Credit, c.credit), true)
		same(t, "its grounds", len(g.Formulas) > 0 && (g.Letters != "" || v == TimeScales) && g.Granted != "", true)
	}
}

// FR-071, FR-009: Reset gives the experiment showing its first settings and leaves the others'.
func TestReset(t *testing.T) {
	t.Parallel()
	d := on(Pendulum)
	first := d.Page().Laboratory
	d.taps(LengthKnob, 3)
	d.SeeExperiment(Gears)
	d.taps(WheelsKnob, -1)
	d.ResetExperiment()
	same(t, "the wheels", d.Page().Laboratory.Gears, first.Gears)
	same(t, "the pendulum", d.Page().Laboratory.Pendulum.Centimetres, 130)
	same(t, "the page", d.Page().Laboratory.View, Gears)
}

// FR-009: settings stay as they were left, whichever way the experiment is come back to.
func TestSettingsStay(t *testing.T) {
	t.Parallel()
	d := on(Longitude)
	d.taps(DaysKnob, 2)
	left := d.Page().Laboratory.Longitude
	for what, back := range map[string]func(){
		"by its card": func() { d.SeeExperiment(Longitude) },
		"by its name": func() { d.Look(d.Find("clock and longitude").Rows[0].At) },
		"by its tile": func() { d.Show(Laboratory) },
	} {
		d.SeeExperiment(Quartz)
		d.Contents()
		back()
		same(t, what, d.Page().Laboratory.Longitude, left)
	}
}

// FR-072: a tap past a limit leaves the setting there. The arrow that leads nowhere is not shown
// and the page says which limit it is.
func TestTheLimits(t *testing.T) {
	t.Parallel()
	const far = 120
	for v, knobs := range map[LaboratoryView][]struct {
		knob        Knob
		least, most string
		of          func(d desk) Setting
	}{
		Pendulum: {
			{LengthKnob, "0.05 m", "5 m", func(d desk) Setting { return d.ThePendulum().Long }}, {SwingKnob, "1°", "90°", func(d desk) Setting { return d.ThePendulum().Wide }},
			{TenthsKnob, "0.2 s", "10 s", func(d desk) Setting { return d.ThePendulum().Wanted }},
		},
		Longitude: {
			{RateKnob, "−100 parts in a million", "+100 parts in a million", func(d desk) Setting { return d.TheLongitude().Rate }},
			{RateKnob, "−100 in a million", "+100 in a million", func(d desk) Setting { return d.TheLongitude().Brief }},
			{DaysKnob, "1 day", "100 days", func(d desk) Setting { return d.TheLongitude().Days }}, {LatitudeKnob, "0°", "80°", func(d desk) Setting { return d.TheLongitude().North }},
		},
		Quartz: {{PlaceKnob, "0 times of 15", "15 times of 15", func(d desk) Setting { return d.TheQuartz().Halved }}},
		Gears: {
			{TeethKnob, "6", "120", func(d desk) Setting { return d.TheGears().Teeth[0] }}, {TeethKnob + 3, "6", "120", func(d desk) Setting { return d.TheGears().Teeth[3] }},
			{WheelsKnob, "2", "4", func(d desk) Setting { return d.TheGears().Wheels }},
		},
		Temperature: {{RodKnob, "0.05 m", "5 m", func(d desk) Setting { return d.TheTemperature().Long }}, {WarmerKnob, "40 °C", "40 °C", func(d desk) Setting { return d.TheTemperature().Warmer }}},
		Relativity: {
			{HeightKnob, "1 m", "10000 m", func(d desk) Setting { return d.TheRelativity().Higher.Setting }},
			{SpeedKnob, "1 m/s", "299792457 m/s", func(d desk) Setting { return d.TheRelativity().Faster.Setting }},
		},
		Sky: {
			{DayKnob, "1", "30", func(d desk) Setting { return d.TheSky().Day }}, {MonthKnob, "January", "December", func(d desk) Setting { return d.TheSky().Month }},
			{YearKnob, "2000", "2100", func(d desk) Setting { return d.TheSky().Year }}, {HourKnob, "0", "23", func(d desk) Setting { return d.TheSky().Hour }},
			{MinuteKnob, "0", "55", func(d desk) Setting { return d.TheSky().Minute }}, {EastKnob, "−180°", "+180°", func(d desk) Setting { return d.TheSky().East }},
		},
	} {
		d := on(v)
		for _, k := range knobs {
			d.ResetExperiment()
			d.taps(k.knob, -far)
			at := k.of(d)
			same(t, "the least", fmt.Sprint(at.Value, at.Less, at.More, at.Limit, at.Knob), fmt.Sprint(k.least, false, true, "the least", k.knob))
			d.taps(k.knob, 1)
			same(t, "between", k.of(d).Limit, map[bool]string{true: "the most"}[!k.of(d).More])
			d.taps(k.knob, far)
			at = k.of(d)
			same(t, "the most", fmt.Sprint(at.Value, at.Less, at.More, at.Limit), fmt.Sprint(k.most, true, false, "the most"))
		}
	}
}

// FR-071: each setting has fine steps where it is small and wider ones above.
func TestTheSteps(t *testing.T) {
	t.Parallel()
	for v, knobs := range map[LaboratoryView]map[Knob]struct {
		of   func(at LaboratoryAt) int
		want string
	}{
		Pendulum: {
			LengthKnob: {func(at LaboratoryAt) int { return at.Pendulum.Centimetres }, "5 to 100 by 5, 100 to 200 by 10, 200 to 500 by 50"},
			SwingKnob:  {func(at LaboratoryAt) int { return at.Pendulum.Swing }, "1 to 10 by 1, 10 to 90 by 5"},
			TenthsKnob: {func(at LaboratoryAt) int { return at.Pendulum.Tenths }, "2 to 20 by 1, 20 to 50 by 5, 50 to 100 by 10"},
		},
		Longitude: {
			RateKnob:     {func(at LaboratoryAt) int { return at.Longitude.Rate }, "-100 to -50 by 10, -50 to -10 by 5, -10 to 10 by 1, 10 to 50 by 5, 50 to 100 by 10"},
			DaysKnob:     {func(at LaboratoryAt) int { return at.Longitude.Days }, "1 to 10 by 1, 10 to 100 by 5"},
			LatitudeKnob: {func(at LaboratoryAt) int { return at.Longitude.Latitude }, "0 to 80 by 5"},
		},
		Quartz: {PlaceKnob: {func(at LaboratoryAt) int { return at.Quartz.Place }, "1 to 16 by 1"}},
		Gears: {
			TeethKnob:  {func(at LaboratoryAt) int { return at.Gears.Teeth[0] }, "6 to 24 by 1, 24 to 60 by 2, 60 to 120 by 4"},
			WheelsKnob: {func(at LaboratoryAt) int { return at.Gears.Wheels }, "2 to 4 by 1"},
		},
		Temperature: {
			WarmerKnob: {func(at LaboratoryAt) int { return at.Heat.Warmer }, "-40 to -10 by 5, -10 to 10 by 1, 10 to 40 by 5"},
			RodKnob:    {func(at LaboratoryAt) int { return at.Heat.Centimetres }, "5 to 100 by 5, 100 to 200 by 10, 200 to 500 by 50"},
		},
		Relativity: {
			HeightKnob: {func(at LaboratoryAt) int { return at.Relativity.Metres }, "1 to 10 by 1, 10 to 100 by 10, 100 to 1000 by 100, 1000 to 10000 by 1000"},
		},
		Sky: {
			MinuteKnob: {func(at LaboratoryAt) int { return at.Sky.Minute }, "0 to 55 by 5"},
			EastKnob:   {func(at LaboratoryAt) int { return at.Sky.East }, "-180 to -20 by 5, -20 to 20 by 1, 20 to 180 by 5"},
		},
	} {
		for k, c := range knobs {
			const far = 120
			d := on(v)
			d.taps(k, -far)
			at := c.of(d.Page().Laboratory)
			from, by := at, 0
			var said []string
			for range far {
				d.Change(k, 1)
				now := c.of(d.Page().Laboratory)
				if by != 0 && now-at != by {
					said = append(said, fmt.Sprintf("%d to %d by %d", from, at, by))
					from = at
				}
				at, by = now, now-at
			}
			same(t, fmt.Sprint("knob ", k), strings.Join(said, ", "), c.want)
		}
	}
}

// FR-071: a setting between two steps, as an older bookmark may have, goes to the next one.
func TestAStepFromBetweenTwo(t *testing.T) {
	t.Parallel()
	for from, c := range map[int][2]int{103: {100, 110}, 100: {95, 110}, 7: {5, 10}, 5: {5, 10}} {
		for i, way := range []int{-1, 1} {
			at := opened().Page().Laboratory
			at.View, at.Pendulum.Centimetres = Pendulum, from
			d := opened(Page{Subject: Laboratory, Laboratory: at})
			d.Return(0)
			d.Change(LengthKnob, way)
			same(t, fmt.Sprint("from ", from), d.Page().Laboratory.Pendulum.Centimetres, c[i])
		}
	}
	d := on(Longitude) // through 0 in single steps
	d.taps(RateKnob, -11)
	same(t, "a rate under 0", d.Page().Laboratory.Longitude.Rate, -1)
	d.taps(RateKnob, 2)
	same(t, "over it again", d.Page().Laboratory.Longitude.Rate, 1)
}

// FR-014: each experiment is found by its name and by another.
func TestExperimentsAreFound(t *testing.T) {
	t.Parallel()
	for typed, v := range map[string]LaboratoryView{"pendulum": Pendulum, "swing of a": Pendulum, "clock and long": Longitude, "crystal div": Quartz, "train of wh": Gears, "temperature": Temperature, "time dil": Relativity, "equation of t": Sky, "allan dev": Steadiness, "leap second list": TimeScales} {
		found := false
		for _, r := range opened().Find(typed).Rows {
			found = found || r.Name == v.Name() && r.Under == "Laboratory"
		}
		same(t, typed+" finds "+v.Name(), found, true)
	}
}

// FR-006: a bookmark of an experiment is told from another by its settings.
func TestAKeptExperimentsName(t *testing.T) {
	t.Parallel()
	d := opened()
	for v, name := range map[LaboratoryView]string{
		Pendulum: "Pendulum: 1 m, 30°, Earth", Longitude: "Longitude: +10 in a million, 30 days, 50°", Quartz: "Quartz divider: Step 5", Gears: "Gears: 12, 36, 10, 40 teeth",
		Temperature: "Temperature: Steel, 10 °C warmer", Relativity: "Relativity: 1000 m, 3874 m/s", Sky: "Sun and stars: 3 November 2024, 12:00, 0°",
		Steadiness: "Steadiness: UTC(NIST), 500 days", TimeScales: "Time scales: 31 December 2016, 23:59:60",
	} {
		d.SeeExperiment(v)
		d.Keep()
		rows, _ := d.Bookmarks()
		same(t, "the latest", rows[0].Name, name)
	}
}

// FR-004: what About these figures says of the experiments names the source of every figure.
func TestBehindTheExperiments(t *testing.T) {
	t.Parallel()
	d := on(Pendulum)
	all := ""
	for _, w := range d.Figures().Body {
		all += w.Text + "\n"
	}
	for _, part := range []string{
		"9.80665 m/s² for the Earth", "1.62 m/s² for the Moon", "3.73 m/s² for Mars", "6371 km", "https://nssdc.gsfc.nasa.gov/planetary/factsheet/", "F. J. Britten",
		"Pendulum (mechanics)", "Clock drift", "History of longitude", "Quartz clock", "Gear train",
		"Thermal expansion", "Gravitational time dilation", "https://aa.usno.navy.mil/faq/GAST", "the app never asks the tablet where it is",
		"NIST Special Publication 1065", "It runs to 28 June 2027. From 20 May 2027 on UTC has no leap second any more",
	} {
		same(t, part, strings.Contains(all, part), true)
	}
}

// FR-071: a page whose source says nothing of it leaves the place empty.
func TestAnExperimentWithNoWords(t *testing.T) {
	t.Parallel()
	d := on(Longitude)
	d.Desk.Principles, d.Desk.Mechanisms = principles.New(nil, nil), mechanisms.New(nil, nil)
	same(t, "of longitude", d.TheLongitude().Words, "")
	same(t, "of the crystal", d.TheQuartz().Shape+d.TheQuartz().Power, "")
	d.Desk.Principles = principles.New([]principles.Principle{{ID: "longitude"}}, nil)
	same(t, "of longitude with no such sentence", d.TheLongitude().Words, "")
}
