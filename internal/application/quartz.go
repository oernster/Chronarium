package application

import (
	"fmt"
	"strconv"

	"remarkablepro-common/application/atlas"

	"chronarium/internal/domain/laboratory"
)

// QuartzPage is the experiment of the crystal's frequency, halved step by step (FR-076).
type QuartzPage struct {
	Cells []QuartzCell
	// Signal is over the lanes, which show the step chosen among those beside it.
	Signal string
	Lanes  []QuartzLane
	Halved Setting
	Rows   []atlas.Row
	// Shape and Power are sentences of a source, empty for none; NotAll says that other
	// frequencies are used too.
	Shape, Power, NotAll string
	Grounds              Grounds
}

// QuartzCell is one of the steps with its frequency.
type QuartzCell struct {
	Name, Hertz string
	On          bool
}

// QuartzLane is the signal after one of them: Pulses is how many there are in the time shown.
type QuartzLane struct {
	QuartzCell
	Pulses int
}

// halvings is how often the crystal's frequency has been halved.
func (s QuartzSet) halvings() int { return s.Place - 1 }

const theCrystal = "The crystal"

// stepped is the name of a step; the crystal itself is none.
func stepped(n int) string {
	if n == 0 {
		return theCrystal
	}
	return "Step " + strconv.Itoa(n)
}

func hertz(halvings int) string { return five(float64(laboratory.After(halvings))) + " Hz" }

// lanesShown is how many steps are drawn at once.
const lanesShown = 4

// TheQuartz is that page.
func (d *Desk) TheQuartz() QuartzPage {
	at := d.page.Laboratory.Quartz.halvings()
	page := QuartzPage{
		Halved: d.setting(PlaceKnob, "Halved", fmt.Sprintf("%s of %d", howOften(at), laboratory.Halvings)),
		NotAll: "Not every quartz clock uses " + hertz(0) + ".",
		Grounds: Grounds{
			Formulas: []string{"f = " + hertz(0) + " / 2ⁿ"}, Letters: "f frequency, n number of halvings",
			Granted: "Each step passes on every second pulse and loses none.",
		},
	}
	for n := range laboratory.Halvings + 1 {
		page.Cells = append(page.Cells, QuartzCell{Name: stepped(n), Hertz: hertz(n), On: n == at})
	}
	first := min(max(at-1, 0), laboratory.Halvings+1-lanesShown)
	last := first + lanesShown - 1
	for n := first; n <= last; n++ {
		lane := QuartzLane{QuartzCell: page.Cells[n], Pulses: 1 << (last - n)}
		if n == 0 {
			lane.Name = "Crystal"
		}
		page.Lanes = append(page.Lanes, lane)
	}
	page.Signal = "The signal over one second"
	if slowest := laboratory.After(last); slowest > 1 {
		page.Signal = "The signal over 1/" + five(float64(slowest)) + " of a second"
	}
	after := "after step " + strconv.Itoa(at)
	if at == 0 {
		after = "of the crystal"
	}
	page.Rows = []atlas.Row{
		resultRow("Frequency", after, hertz(at)),
		resultRow("One pulse every", "", five(perKilo/float64(laboratory.After(at)))+" ms"),
		resultRow("Crystal's pulses", "for one here", strconv.Itoa(1<<at)),
	}
	if m := d.Mechanisms.One("quartz_divider"); m != nil {
		page.Shape, page.Power = sentenceWith(m.Explains, "tuning fork shape"), sentenceWith(m.Explains, "divide-by-2")
	}
	return page
}

// howOften is how often something is done.
func howOften(n int) string {
	if n == 1 {
		return "1 time"
	}
	return strconv.Itoa(n) + " times"
}
