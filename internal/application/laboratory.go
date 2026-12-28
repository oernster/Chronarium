package application

import (
	"fmt"
	"strconv"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

	"chronarium/internal/domain/laboratory"
)

// LaboratoryView is a page of this subject. What is kept has its number, so a new one goes at the
// end.
type LaboratoryView int

const (
	AllExperiments LaboratoryView = iota
	Pendulum
	Longitude
	Quartz
	Gears
	Temperature
	Relativity
	Sky
	Steadiness
	TimeScales
	laboratoryViews
)

// experiment is what is said of one wherever it is named. Asks is the question it answers; Also
// are other names it is found by.
type experiment struct {
	name, title, asks string
	also              []string
	credit            string
}

var experiments = [laboratoryViews]experiment{
	Pendulum: {
		name: "Pendulum", title: "Pendulum", asks: "How long does a swing there and back take?", also: []string{"Swing of a pendulum"},
		credit: "Formula: " + credits.Wikipedia + ". Gravity: NASA planetary fact sheets.",
	},
	Longitude: {
		name: "Longitude", title: "A clock and longitude", asks: "How far wrong can a clock put a ship?", also: []string{"Clock and longitude"},
		credit: "Formulas and words: " + credits.Wikipedia + ". Radius of the Earth: NASA.",
	},
	Quartz: {
		name: "Quartz divider", title: "Quartz divider", asks: "How does a quick crystal give one pulse a second?", also: []string{"Crystal divider"},
		credit: "Formula and words: " + credits.Wikipedia + ".",
	},
	Gears: {
		name: "Gears", title: "Gears", asks: "How do wheels change speed, direction and force?", also: []string{"Train of wheels"},
		credit: "Teeth: after F. J. Britten, 1896, out of copyright. Formula: " + credits.Wikipedia + ".",
	},
	Temperature: {
		name: "Temperature", title: "Temperature", asks: "How much does a warm clock lose?", also: []string{"Expansion of a rod"},
		credit: "Formula and expansion of rods: " + credits.Wikipedia + ". Words: NIST.",
	},
	Relativity: {
		name: "Relativity", title: "Relativity", asks: "What do height and speed do to a clock?", also: []string{"Time dilation"},
		credit: "Formulas and words: " + credits.Wikipedia + ". Gravity: the standard value, 9.80665 m/s².",
	},
	Sky: {
		name: "Sun and stars", title: "Sun time and star time", asks: "How far is a sundial from a clock?", also: []string{"Star time", "Equation of time", "Sidereal time"},
		credit: "Formulas: US Naval Observatory.",
	},
	Steadiness: {
		name: "Steadiness", title: "How steady a clock is", asks: "How evenly does a clock run?", also: []string{"Allan deviation", "Stability of a clock"},
		credit: "Record of UTC(NIST), formula and words: NIST.",
	},
	TimeScales: {
		name: "Time scales", title: "Time scales", asks: "What do UTC, TAI, TT and GPS show?", also: []string{"Leap second list", "GPS time", "Converter of time scales"},
		credit: "List of leap seconds: IERS, public domain. Words: " + credits.Wikipedia + ".",
	},
}

// madeHere is the credit of a series that the app makes.
const madeHere = "Formula and words: NIST. This series is made by the app."

// Name is what the buttons to an experiment call it.
func (v LaboratoryView) Name() string { return experiments[v].name }

// inOrder are the experiments as the list has them.
func inOrder() (out []LaboratoryView) {
	for v := Pendulum; v < laboratoryViews; v++ {
		out = append(out, v)
	}
	return out
}

// Beside are the experiments before v and after it, the last beside the first.
func (v LaboratoryView) Beside() (before, after LaboratoryView) {
	const all = laboratoryViews - Pendulum
	at := v - Pendulum
	return Pendulum + (at+all-1)%all, Pendulum + (at+1)%all
}

// laboratoryTopic is the desk as this subject uses it.
type laboratoryTopic struct{ plainTopic }

func (t laboratoryTopic) at() LaboratoryView { return t.page.Laboratory.View }

func (t laboratoryTopic) Heading() string {
	if t.at() == AllExperiments {
		return t.of.String()
	}
	return experiments[t.at()].title
}

func (t laboratoryTopic) Basis() string { return worked }

func (t laboratoryTopic) Credits() string {
	if t.at() == AllExperiments {
		return "Drawn for Chronarium. Each experiment's page names the sources of its formula and figures."
	}
	if at := t.page.Laboratory; at.View == Steadiness && at.Steady.Series != Recorded {
		return madeHere
	}
	return experiments[t.at()].credit
}

func (t laboratoryTopic) Mend(p *Page) {
	p.Laboratory = p.Laboratory.mended()
	if at := &p.Laboratory; at.View < 0 || at.View >= laboratoryViews {
		at.View = AllExperiments
	}
}

func (t laboratoryTopic) Enter() { t.page.Laboratory.View = AllExperiments }
func (t laboratoryTopic) Lead()  { t.Enter() }

// Called tells one kept experiment from another by its settings.
func (t laboratoryTopic) Called() string {
	at := t.page.Laboratory
	with := ""
	switch at.View {
	case AllExperiments:
		return t.of.String()
	case Pendulum:
		with = metresOf(at.Pendulum.Centimetres) + ", " + inDegrees(at.Pendulum.Swing) + ", " + at.Pendulum.World.String()
	case Longitude:
		with = withSign(at.Longitude.Rate) + " in a million, " + inDays(at.Longitude.Days) + ", " + inDegrees(at.Longitude.Latitude)
	case Quartz:
		with = stepped(at.Quartz.halvings())
	case Gears:
		var teeth []string
		for _, n := range at.Gears.Teeth[:at.Gears.Wheels] {
			teeth = append(teeth, strconv.Itoa(n))
		}
		with = strings.Join(teeth, ", ") + " teeth"
	case Temperature:
		with = at.Heat.Rod.String() + ", " + degreesOf(at.Heat.Warmer)
	case Relativity:
		with = strconv.Itoa(at.Relativity.Metres) + " m, " + strconv.Itoa(at.Relativity.Speed) + " m/s"
	case Sky:
		with = at.Sky.date().Format(dayWords) + ", " + clockOf(at.Sky.hours())[:len("00:00")] + ", " + withSign(at.Sky.East) + "°"
	case Steadiness:
		with = steadies[at.Steady.Series].name + ", " + t.TheSteadiness().Over.Value
	case TimeScales:
		i := t.instant()
		with = i.Day.Format(dayWords) + ", " + clock(i)
	}
	return at.View.Name() + ": " + with
}

// Entries are the experiments, each with the settings it was left with.
func (t laboratoryTopic) Entries() (out []atlas.Findable[Page]) {
	for _, v := range inOrder() {
		out = append(out, atlas.Findable[Page]{
			Name: v.Name(), Under: t.of.String(), Also: experiments[v].also,
			Page: Page{Subject: Laboratory, Laboratory: LaboratoryAt{View: v}},
		})
	}
	return out
}

// The articles the formulas are from and the pages of the figures, each as it was read.
var (
	formulasFrom = []cited.Words{
		{From: cited.Source{Name: cited.FromWiki + "Pendulum", Revision: 1391088262}}, {From: cited.Source{Name: cited.FromWiki + "Pendulum (mechanics)", Revision: 1391115577}},
		{From: cited.Source{Name: cited.FromWiki + "Clock drift", Revision: 1374206742}}, {From: cited.Source{Name: cited.FromWiki + "History of longitude", Revision: 1368024982}},
		{From: cited.Source{Name: cited.FromWiki + "Quartz clock", Revision: 1392112754}}, {From: cited.Source{Name: cited.FromWiki + "Gear train", Revision: 1380527254}},
		{From: cited.Source{Name: cited.FromWiki + "Thermal expansion", Revision: 1383291057}}, {From: cited.Source{Name: cited.FromWiki + "Gravitational time dilation", Revision: 1368392938}},
		{From: cited.Source{Name: cited.FromWiki + "Time dilation", Revision: 1382761380}},
	}
	sunAndStars = "US Naval Observatory, public domain, https://aa.usno.navy.mil/faq/sun_approx and https://aa.usno.navy.mil/faq/GAST"
	factSheets  = "NASA planetary fact sheets, public domain, https://nssdc.gsfc.nasa.gov/planetary/factsheet/"
)

func (t laboratoryTopic) Behind() (heading string, words []string) {
	return t.of.String(), append([]string{
		"Every result is worked out on the tablet by the formula its page shows. The formulas were tried against values worked out apart from this app in 60 digits. A result has five digits at most; what is taken for granted stands under each formula.",
		fmt.Sprintf("Gravity is %s for the Earth, the standard value, then %s for the Moon and %s for Mars. These and the radius of the Earth, %s km, are from the %s.",
			pull(laboratory.Earth), pull(laboratory.Moon), pull(laboratory.Mars), five(float64(laboratory.EarthRadius)/perKilo), factSheets),
		"The time by the sun and the stars is by the approximate formulas of the " + sunAndStars + ". On twelve dates they agreed with that observatory's own tables within 2 seconds. The place there is the one you set: the app never asks the tablet where it is.",
		"How steady a clock is goes by the overlapping Allan deviation of NIST Special Publication 1065, https://nvlpubs.nist.gov/nistpubs/Legacy/SP/nistspecialpublication1065.pdf; the app gives the figures of its tables 30 and 31. The record is what NIST publishes of UTC less UTC(NIST), " + t.Readings.Record.From.Address + ". Every other series is made by the app.",
		fmt.Sprintf("The time scales go by the %s, %s. It runs to %s. From %s on UTC has no leap second any more, by the %s, %s.", t.Readings.Leaps.From.Name, t.Readings.Leaps.From.Address, t.Readings.Leaps.Ends.Format(dayWords), t.Readings.Leaps.Continuous.Format(dayWords), t.Readings.Leaps.Decided.Name, t.Readings.Leaps.Decided.Address),
		"The teeth of the wheels are set out after F. J. Britten, The Watch and Clock Makers' Handbook, Dictionary and Guide, 1896, which is out of copyright. Everything was read on " + ReadOn + ".",
	}, credits.Sources(formulasFrom)...)
}

// LaboratoryPage is the page the subject opens on: a card for each experiment (FR-070).
type LaboratoryPage struct {
	Cards []ExperimentCard
	// Count is how many there are, Told what each lets the reader do.
	Count, Told string
	// What the small drawings show: the settings of the first start.
	Swing, Latitude int
	Train           TrainDrawing
	Clocks          []ScaleRow // the last leap second on the first two scales
}

// ExperimentCard is one of them: what it is called and the question it answers.
type ExperimentCard struct {
	View       LaboratoryView
	Name, Asks string
}

// TheLaboratory is that page.
func (d *Desk) TheLaboratory() LaboratoryPage {
	first := firstSettings
	page := LaboratoryPage{Told: "Change a setting and the result follows. Each page gives its formula and what it takes for granted.", Swing: first.Pendulum.Swing, Latitude: first.Longitude.Latitude, Train: drawnTrain(first.Gears.Train)}
	for _, v := range inOrder() {
		page.Cards = append(page.Cards, ExperimentCard{View: v, Name: v.Name(), Asks: experiments[v].asks})
	}
	at := d.on(Page{Laboratory: firstSettings})
	page.Clocks = at.TheTimeScales().Table[:2]
	page.Count = strconv.Itoa(len(page.Cards)) + " experiments"
	return page
}
