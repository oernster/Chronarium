package fit

import (
	"fmt"
	"testing"

	"remarkablepro-common/ui/atlas"

	"chronarium/internal/application"
	"chronarium/internal/domain/laboratory"
)

// far is more taps than there are steps from one limit of a setting to the other.
const far = 100

// to takes a setting to a limit, then so many taps back.
func (r rig) to(k application.Knob, way, back int) {
	for range far {
		r.Change(k, way)
	}
	for range back {
		r.Change(k, -way)
	}
}

// experiment is one with its settings and how its page is drawn.
type experiment struct {
	view  application.LaboratoryView
	knobs []application.Knob
	draw  func(r rig) atlas.Drawn
}

var experiments = []experiment{
	{application.Pendulum, []application.Knob{application.LengthKnob, application.SwingKnob, application.TenthsKnob}, func(r rig) atlas.Drawn { return r.p.Pendulum(r.Head(), r.ThePendulum()) }},
	{application.Longitude, []application.Knob{application.RateKnob, application.DaysKnob, application.LatitudeKnob}, func(r rig) atlas.Drawn { return r.p.Longitude(r.Head(), r.TheLongitude()) }},
	{application.Quartz, []application.Knob{application.PlaceKnob}, func(r rig) atlas.Drawn { return r.p.Quartz(r.Head(), r.TheQuartz()) }},
	{application.Gears, []application.Knob{application.TeethKnob, application.TeethKnob + 1, application.TeethKnob + 2, application.TeethKnob + 3, application.WheelsKnob}, func(r rig) atlas.Drawn { return r.p.Gears(r.Head(), r.TheGears()) }},
	{application.Temperature, []application.Knob{application.WarmerKnob, application.RodKnob}, func(r rig) atlas.Drawn { return r.p.Temperature(r.Head(), r.TheTemperature()) }},
	{application.Relativity, []application.Knob{application.HeightKnob, application.SpeedKnob}, func(r rig) atlas.Drawn { return r.p.Relativity(r.Head(), r.TheRelativity()) }},
	{application.Sky, []application.Knob{application.DayKnob, application.MonthKnob, application.YearKnob, application.HourKnob, application.MinuteKnob, application.EastKnob}, func(r rig) atlas.Drawn { return r.p.Sky(r.Head(), r.TheSky()) }},
}

// FR-070, FR-071, FR-072: the list fits, as does the page of each experiment with every setting at
// its least and at its greatest, in every combination of those, on every world and with either
// way to set the wheels.
func TestLaboratoryFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Laboratory)
		r.Fits("laboratory", r.p.Laboratory(r.Head(), r.TheLaboratory()))
		for _, e := range experiments {
			r.SeeExperiment(e.view)
			r.Fits(e.view.Name(), e.draw(r))
			r.extremes(e, 0, e.view.Name())
		}
	})
}

// extremes draws an experiment with its settings from one on at every limit.
func (r rig) extremes(e experiment, from int, what string) {
	if from < len(e.knobs) {
		for _, way := range []int{-1, 1} {
			r.to(e.knobs[from], way, 0)
			r.extremes(e, from+1, fmt.Sprintf("%s %+d", what, way))
		}
		return
	}
	switch e.view {
	case application.Pendulum:
		for w := range laboratory.Worlds {
			r.Hang(w)
			r.Fits(what+" on "+w.String(), e.draw(r))
		}
	case application.Gears:
		for _, one := range []bool{true, false} {
			r.ShareArbor(one)
			r.Fits(fmt.Sprint(what, " shared: ", one), e.draw(r))
		}
	case application.Temperature:
		for rod := range laboratory.Rods {
			r.MakeRod(rod)
			r.Fits(what+" of "+rod.String(), e.draw(r))
		}
	default:
		r.Fits(what, e.draw(r))
	}
}

// FR-071: every step of every setting fits while the others are as they start.
func TestEveryStepFits(t *testing.T) {
	over(t, func(r rig) {
		for _, e := range experiments {
			r.SeeExperiment(e.view)
			for _, k := range e.knobs {
				r.ResetExperiment()
				r.to(k, -1, 0)
				for at := r.Page(); ; at = r.Page() {
					r.Fits(fmt.Sprintf("%s with knob %d as in %+v", e.view.Name(), k, at.Laboratory), e.draw(r))
					if r.Change(k, 1); r.Page() == at {
						break
					}
				}
			}
			r.ResetExperiment()
		}
	})
}

// FR-077: every sign of a train has a place whichever wheels are small, middling or large.
func TestEveryTrainFits(t *testing.T) {
	sizes := []int{0, 6, 14, 30, 49} // taps from the most: 120, 96, 64, 30 and 8 teeth
	parted(t, len(sizes), func(r rig, part int) {
		r.SeeExperiment(application.Gears)
		teeth := func(wheel, size int) {
			r.to(application.TeethKnob+application.Knob(wheel), 1, 0)
			r.to(application.TeethKnob+application.Knob(wheel), -1, sizes[size])
		}
		teeth(0, part)
		for n := range len(sizes) * len(sizes) * len(sizes) {
			teeth(1, n%len(sizes))
			teeth(2, n/len(sizes)%len(sizes))
			teeth(3, n/len(sizes)/len(sizes))
			for _, one := range []bool{true, false} {
				r.ShareArbor(one)
				r.Fits(fmt.Sprintf("the train %+v", r.Page().Laboratory.Gears.Train), r.p.Gears(r.Head(), r.TheGears()))
			}
		}
	})
}
