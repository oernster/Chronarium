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
}

// Name is what the buttons to an experiment call it.
func (v LaboratoryView) Name() string { return experiments[v].name }

// Others are the experiments but v, in their order.
func (v LaboratoryView) Others() (out []LaboratoryView) {
	for o := Pendulum; o < laboratoryViews; o++ {
		if o != v {
			out = append(out, o)
		}
	}
	return out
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
	}
	return at.View.Name() + ": " + with
}

// Entries are the experiments, each with the settings it was left with.
func (t laboratoryTopic) Entries() (out []atlas.Findable[Page]) {
	for _, v := range AllExperiments.Others() {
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
	}
	factSheets = "NASA planetary fact sheets, public domain, https://nssdc.gsfc.nasa.gov/planetary/factsheet/"
)

func (t laboratoryTopic) Behind() (heading string, words []string) {
	return t.of.String(), append([]string{
		"Every result is worked out on the tablet by the formula its page shows. The formulas were tried against values worked out apart from this app in 60 digits. A result has five digits at most; what is taken for granted stands under each formula.",
		fmt.Sprintf("Gravity is %s for the Earth, the standard value, then %s for the Moon and %s for Mars. These and the radius of the Earth, %s km, are from the %s.",
			pull(laboratory.Earth), pull(laboratory.Moon), pull(laboratory.Mars), five(float64(laboratory.EarthRadius)/perKilo), factSheets),
		"The teeth of the wheels are set out after F. J. Britten, The Watch and Clock Makers' Handbook, Dictionary and Guide, 1896, which is out of copyright. Everything was read on " + ReadOn + ".",
	}, credits.Sources(formulasFrom)...)
}

// LaboratoryPage is the page the subject opens on: a card for each experiment (FR-070).
type LaboratoryPage struct {
	Cards []ExperimentCard
	// What the small drawings show: the settings of the first start.
	Swing, Latitude int
	Train           TrainDrawing
}

// ExperimentCard is one of them: what it is called and the question it answers.
type ExperimentCard struct {
	View       LaboratoryView
	Name, Asks string
}

// TheLaboratory is that page.
func (d *Desk) TheLaboratory() LaboratoryPage {
	first := firstSettings
	page := LaboratoryPage{Swing: first.Pendulum.Swing, Latitude: first.Longitude.Latitude, Train: drawnTrain(first.Gears.Train)}
	for _, v := range AllExperiments.Others() {
		page.Cards = append(page.Cards, ExperimentCard{View: v, Name: v.Name(), Asks: experiments[v].asks})
	}
	return page
}
