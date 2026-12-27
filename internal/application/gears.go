package application

import (
	"fmt"
	"strconv"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/outlines"

	"chronarium/internal/domain/mechanisms"

	"chronarium/internal/domain/laboratory"
)

// GearsPage is the experiment of the train of wheels (FR-077, FR-078).
type GearsPage struct {
	Train TrainDrawing
	// Teeth are the settings of the wheels there are; Wheels is how many those are.
	Teeth  []Setting
	Wheels Setting
	// Arbors are the two ways to set the second wheel and the third, none where there is no
	// third; Shared says which is on.
	Arbors  []string
	Shared  bool
	Rows    []atlas.Row
	Each    []WheelTold
	Grounds Grounds
}

// TrainDrawing is a train as it is drawn: Works has a part for each wheel, those behind first.
type TrainDrawing struct {
	Works  outlines.Works
	Wheels []WheelDrawn
	Note   string // that two share an arbor; empty where none do
}

// WheelDrawn is where a wheel of the drawing is, in its units: Outer is how far its teeth reach
// and Root how far the spaces between them. Way is that it turns; Behind that another on its
// arbor lies over it.
type WheelDrawn struct {
	Colour      string
	At          outlines.Point
	Outer, Root float64
	Way         mechanisms.Way
	Arbor       int
	Behind      bool
}

// WheelTold is a line of the table: a wheel's turns and its force for those of the first. The
// parts are of the longest bar of each.
type WheelTold struct {
	Teeth                string
	Turns, Force         string
	TurnsPart, ForcePart float64
	turns, force         float64
}

// colours of the wheels by their places: the names of the drawings of the mechanisms.
var wheelColours = [laboratory.MostWheels]string{"ffff00", "ff8000", "00ffff", "00ff00"}

// leaning is how far the first wheel is turned on the drawing, so that no arm lies flat.
const leaning laboratory.Degrees = 4

// drawnTrain is a train with the smaller wheel of a shared arbor in front, so that both show.
func drawnTrain(t laboratory.Train) TrainDrawing {
	set, turns := t.Set(leaning), t.Turns()
	out := TrainDrawing{Works: outlines.Works{Stage: outlines.Stage{Name: "train"}}}
	box := &out.Works.Box
	for i, w := range set {
		way := mechanisms.Clockwise
		if turns[i].Over < 0 {
			way = mechanisms.Anticlockwise
		}
		out.Wheels = append(out.Wheels, WheelDrawn{Colour: wheelColours[i], At: w.At, Outer: w.Outer, Root: w.Root, Way: way, Arbor: w.Arbor})
		box[0], box[1] = min(box[0], w.At[0]-w.Outer), min(box[1], -w.Outer)
		box[2], box[3] = max(box[2], w.At[0]+w.Outer), max(box[3], w.Outer)
	}
	order := []int{0, 1, 3, 2}
	if t.Shared && t.Wheels > 2 {
		out.Note = "2 and 3 share an arbor"
		if set[2].Teeth > set[1].Teeth {
			order = []int{3, 2, 0, 1}
			out.Wheels[2].Behind = true
		} else {
			out.Wheels[1].Behind = true
		}
	}
	for _, i := range order {
		if i < len(set) {
			out.Works.Stage.Parts = append(out.Works.Stage.Parts, outlines.Part{
				Name: strconv.Itoa(i + 1), Body: strconv.Itoa(set[i].Arbor), Plane: strconv.Itoa(set[i].Plane), Colour: wheelColours[i], Shapes: []outlines.Shape{set[i].Shape},
			})
		}
	}
	return out
}

// asRatio is a ratio as a fraction, a whole number where it is one, without its way.
func asRatio(r laboratory.Ratio) string {
	over := strconv.Itoa(max(r.Over, -r.Over))
	if r.Under == 1 {
		return over
	}
	return over + "/" + strconv.Itoa(r.Under)
}

// ratioInBrief is a ratio in as few letters as it has: a long fraction as a number.
func ratioInBrief(r laboratory.Ratio) string {
	const most = 6
	if s := asRatio(r); len(s) <= most {
		return s
	}
	return five(max(r.Value(), -r.Value()))
}

// TheGears is that page.
func (d *Desk) TheGears() GearsPage {
	set := d.page.Laboratory.Gears
	page := GearsPage{
		Train: drawnTrain(set.Train), Wheels: d.setting(WheelsKnob, "Wheels", strconv.Itoa(set.Wheels)), Shared: set.Shared,
		Grounds: Grounds{
			Formulas: []string{"turns = driving teeth / driven teeth", "force = 1 / turns"},
			Letters:  "Multiply over every pair that meshes. Each pair turns the way round.",
			Granted:  "No friction, no slipping, teeth on the outside, teeth of one size where wheels mesh. Turning force is not speed: what one gains the other loses.",
		},
	}
	if set.Wheels > 2 {
		page.Arbors = []string{"On one arbor", "On two arbors"}
	}
	var mostTurns, mostForce float64
	for i, r := range set.Turns() {
		n := strconv.Itoa(set.Teeth[i])
		page.Teeth = append(page.Teeth, d.setting(TeethKnob+Knob(i), "Teeth of "+strconv.Itoa(i+1), n))
		told := WheelTold{Teeth: n + " teeth", Turns: ratioInBrief(r), Force: ratioInBrief(r.Force()), turns: max(r.Value(), -r.Value()), force: r.Force().Value()}
		mostTurns, mostForce = max(mostTurns, told.turns), max(mostForce, told.force)
		page.Each = append(page.Each, told)
	}
	for i := range page.Each {
		w := &page.Each[i]
		w.TurnsPart, w.ForcePart = w.turns/mostTurns, w.force/mostForce
	}
	last := set.Last()
	way := "the same way"
	if last.Over < 0 {
		way = "the other way"
	}
	speed, number := asRatio(last), page.Each[len(page.Each)-1].turns
	turns := resultRow(fmt.Sprintf("Wheel %d turns", set.Wheels), "", speed)
	if last.Under != 1 {
		turns.Value, turns.Short = speed+" = "+five(number), five(number)
	}
	force := resultRow("Turning force", "friction left out", asRatio(last.Force())+" times")
	force.Short = ratioInBrief(last.Force()) + " times"
	page.Rows = []atlas.Row{turns, resultRow("It turns", "", way), force}
	return page
}
