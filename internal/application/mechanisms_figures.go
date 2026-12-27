package application

import (
	"math"
	"slices"

	"remarkablepro-common/domain/outlines"

	"chronarium/internal/domain/mechanisms"
)

// movingFigure is what a page adds to a drawing that moves: the parts it names, in the order of their
// numbers, with the ways that show how they are going.
type movingFigure struct {
	// box is what the page shows of the drawing where that is not its whole view.
	box [4]float64
	// small is the view its card shows where that is not the near one; holds is a part of which
	// the card shows the whole.
	small, holds string
	marks        []partMark
	turns        []partTurn
	driver       string         // of a train: the part that turns the others
	hands        map[string]int // which turn about the origin, by the arbor each is on
}

// partMark names a part. at is a place on it at one stage or other: where the part has moved away,
// its nearest edge is marked.
type partMark struct {
	name, part string
	at         outlines.Point
}

// handed is a mark that turns clockwise about the origin with the hand it is on.
func (m partMark) handed(by float64) partMark {
	const halfRound = 180
	sin, cos := math.Sincos(by * math.Pi / halfRound)
	m.at = outlines.Point{m.at[0]*cos + m.at[1]*sin, m.at[1]*cos - m.at[0]*sin}
	return m
}

// on is the place of a mark on a stage whose parts stand back to front: its own on the part, else
// the nearest beside it where no part lies over it, else the nearest of the part; false where the
// stage has no such part.
func (m partMark) on(s outlines.Stage) (outlines.Point, bool) {
	const reach = 120
	i := slices.IndexFunc(s.Parts, func(p outlines.Part) bool { return p.Name == m.part })
	if i < 0 {
		return outlines.Point{}, false
	}
	seen := func(at outlines.Point) bool {
		return s.Parts[i].Nearest(at) == at && !slices.ContainsFunc(s.Parts[i+1:], func(p outlines.Part) bool { return p.Nearest(at) == at })
	}
	for far := 0.0; far <= reach; far++ {
		for _, at := range []outlines.Point{{m.at[0] - far, m.at[1]}, {m.at[0] + far, m.at[1]}} {
			if seen(at) {
				return at, true
			}
		}
	}
	return s.Parts[i].Nearest(m.at), true
}

// mover is what says which way a part goes.
type mover int

const (
	theWheel mover = iota // the escape wheel
	theSwing              // the pendulum, the foliot or the balance
	theLever              // the other way from the balance, while it is between its stops
	theFirst              // the first arbor of a train; the others follow
)

// partTurn is a way shown on a drawing. It is part of a circle about a place, so far from it, with
// its middle at an angle clockwise from the top and half of it to each side. The crown wheel is
// seen from its side: its near teeth go straight on, from one end to the other where the wheel
// turns clockwise.
type partTurn struct {
	by             mover
	part           string // of theLever
	about          outlines.Point
	far, mid, half float64
	ends           [2]outlines.Point // of a straight one
}

// way is which way a turn goes at a stage, counted from 0.
func (t partTurn) way(d *mechanisms.Drawing, stage int) mechanisms.Way {
	now := d.Stages[stage]
	switch t.by {
	case theWheel:
		return now.Wheel
	case theSwing:
		return now.Going
	case theLever:
		if !d.Swinging(t.part, t.about, stage) {
			return mechanisms.Still
		}
		return -now.Going
	}
	arbor := int(t.by - theFirst)
	if d.Stages[len(d.Stages)-1].Turned[arbor] < d.Stages[0].Turned[arbor] {
		return mechanisms.Anticlockwise
	}
	return mechanisms.Clockwise
}

// along are the points of a turn from its start to its end.
func (t partTurn) along(way mechanisms.Way) []outlines.Point {
	if t.half == 0 {
		if way == mechanisms.Anticlockwise {
			return []outlines.Point{t.ends[1], t.ends[0]}
		}
		return t.ends[:]
	}
	const steps, halfRound = 40, 180
	of := make([]outlines.Point, steps+1)
	for i := range of {
		part := 2*float64(i)/steps - 1 // from -1 to 1
		sin, cos := math.Sincos((t.mid + float64(way)*t.half*part) * math.Pi / halfRound)
		of[i] = outlines.Point{t.about[0] + t.far*sin, t.about[1] + t.far*cos}
	}
	return of
}

// escapeWheel is the way beside a wheel that stands about the drawing's origin.
var escapeWheel = partTurn{by: theWheel, far: 106, mid: 111, half: 13}

// movingFigures are those of the drawings that move, by their mechanisms' IDs. A pivot is where the
// drawing's own construction has it.
var movingFigures = map[string]movingFigure{
	"verge_and_foliot": {
		box: [4]float64{-105, -60, 105, 106},
		marks: []partMark{
			{"Foliot", "foliot", outlines.Point{-44, 64}}, {"Verge", "verge", outlines.Point{0, 11.6}},
			{"Near pallet", "near pallet", outlines.Point{24, 12}}, {"Far pallet", "far pallet", outlines.Point{-4, -10}},
			{"Crown wheel", "near teeth of the crown wheel", outlines.Point{70, -46}}, {"Its far teeth", "far teeth of the crown wheel", outlines.Point{40, -10}},
		},
		turns: []partTurn{{by: theSwing, about: outlines.Point{0, 11.6}, far: 86, half: 15}, {by: theWheel, ends: [2]outlines.Point{{-24, -45}, {24, -45}}}},
	},
	"anchor_escapement": {
		box: [4]float64{-108, -101, 101, 170}, holds: "anchor",
		marks: []partMark{
			{"Escape wheel", "escape wheel", outlines.Point{-62, -64}}, {"Anchor", "anchor", outlines.Point{-14, 127}}, {"Pallet staff", "pallet staff", outlines.Point{4, 141}},
			{"Left pallet", "anchor", outlines.Point{-97, 82}}, {"Right pallet", "anchor", outlines.Point{87, 80}},
		},
		turns: []partTurn{escapeWheel, {by: theSwing, about: outlines.Point{0, 140}, far: 23, half: 52}},
	},
	"deadbeat_escapement": {
		box: [4]float64{-108, -101, 108, 172}, holds: "anchor",
		marks: []partMark{
			{"Escape wheel", "escape wheel", outlines.Point{-62, -64}}, {"Anchor", "anchor", outlines.Point{-34, 119}}, {"Pallet staff", "pallet staff", outlines.Point{4, 142}},
			{"Left pallet", "anchor", outlines.Point{-78, 76}}, {"Right pallet", "anchor", outlines.Point{77, 74}},
		},
		turns: []partTurn{escapeWheel, {by: theSwing, about: outlines.Point{0, 141.4}, far: 23, half: 52}},
	},
	"detent_escapement": {
		box: [4]float64{-108, -120, 236, 216}, small: whole,
		marks: []partMark{
			{"Escape wheel", "escape wheel", outlines.Point{-62, -64}}, {"Locking stone", "locking stone", outlines.Point{64, 81}}, {"Detent", "detent", outlines.Point{150, -18}},
			{"Gold spring", "gold spring", outlines.Point{84, 58}}, {"Discharging pallet", "discharging roller and pallet", outlines.Point{0, 128}},
			{"Impulse roller", "impulse roller", outlines.Point{-40, 160}}, {"Impulse pallet", "impulse pallet", outlines.Point{-20, 108}}, {"Balance staff", "balance staff", outlines.Point{0, 148}},
		},
		turns: []partTurn{escapeWheel, {by: theSwing, about: outlines.Point{0, 148}, far: 58, half: 26}},
	},
	"lever_escapement": {
		box: [4]float64{-108, -104, 108, 316}, holds: "pallets",
		marks: []partMark{
			{"Escape wheel", "escape wheel", outlines.Point{-62, -64}}, {"Left pallet", "pallets", outlines.Point{-54, 90}}, {"Right pallet", "pallets", outlines.Point{54, 90}},
			{"Lever", "lever", outlines.Point{0, 195}}, {"Banking pin", "right banking pin", outlines.Point{26, 211}}, {"Impulse pin", "impulse pin", outlines.Point{0, 233}},
			{"Safety pin", "safety pin", outlines.Point{0, 224}}, {"Roller", "roller", outlines.Point{-26, 280}}, {"Balance staff", "balance staff", outlines.Point{0, 263.7}},
		},
		turns: []partTurn{
			escapeWheel, {by: theSwing, about: outlines.Point{0, 263.7}, far: 45, half: 36},
			{by: theLever, part: "pallets", about: outlines.Point{0, 115}, far: 50, half: 24},
		},
	},
	"gear_train": {
		marks:  []partMark{{"Wheel of 80", "wheel of 80", outlines.Point{-20, 86}}, {"Pinion of 10", "pinion of 10", outlines.Point{0, 118}}, {"Arbor", "arbor 2", outlines.Point{0, 112.5}}},
		turns:  []partTurn{{by: theFirst, far: 88, half: 9}, {by: theFirst + 1, about: outlines.Point{0, 112.5}, far: 17, half: 48}},
		driver: "wheel of 80",
	},
	"going_train": {
		box: [4]float64{-112, -102, 104, 272},
		marks: []partMark{
			{"Great wheel", "great wheel", outlines.Point{-84, -42}}, {"Centre pinion", "centre pinion", outlines.Point{4, 100}}, {"Centre wheel", "centre wheel", outlines.Point{66, 116}},
			{"Third pinion", "third pinion", outlines.Point{-48, 164}}, {"Third wheel", "third wheel", outlines.Point{-100, 178}},
			{"Escape pinion", "escape pinion", outlines.Point{-20, 226}}, {"Escape wheel", "escape wheel", outlines.Point{0, 246}},
		},
		turns: []partTurn{
			{by: theFirst, far: 62, mid: 180, half: 26}, {by: theFirst + 1, about: outlines.Point{0, 104}, far: 46, mid: 90, half: 32},
			{by: theFirst + 2, about: outlines.Point{-45.4, 168.9}, far: 36, mid: 270, half: 38}, {by: theFirst + 3, about: outlines.Point{-23.5, 229}, far: 21, half: 55},
		},
		driver: "great wheel",
	},
	"motion_work": {
		marks: []partMark{
			{"Cannon pinion", "cannon pinion", outlines.Point{18, -18}}, {"Minute wheel", "minute wheel", outlines.Point{-60, 142}}, {"Minute wheel pinion", "minute wheel pinion", outlines.Point{8, 108}},
			{"Hour wheel", "hour wheel", outlines.Point{-62, -48}}, {"Hour hand", "hour hand", outlines.Point{12, 42}}, {"Minute hand", "minute hand", outlines.Point{0, 70}},
		},
		turns: []partTurn{
			{by: theFirst, far: 38, mid: 135, half: 30}, {by: theFirst + 1, about: outlines.Point{0, 100}, far: 50, half: 30},
			{by: theFirst + 2, far: 62, mid: 215, half: 22},
		},
		hands:  map[string]int{"minute hand": 0, "hour hand": 2},
		driver: "cannon pinion",
	},
}
