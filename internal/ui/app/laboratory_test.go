package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"chronarium/internal/application"
	"chronarium/internal/domain/laboratory"
	"chronarium/internal/ui/paint"
)

func (p drawn) Laboratory(h worded.Head, of application.LaboratoryPage) atlas.Drawn {
	return p.Said(p.Painter.Laboratory(h, of), "laboratory: %d", len(of.Cards))
}

func (p drawn) Pendulum(h worded.Head, of application.PendulumPage) atlas.Drawn {
	return p.Said(p.Painter.Pendulum(h, of), "pendulum: %s, %s, %v, %s", of.Length, of.Angle, of.World, of.Wanted.Value)
}

func (p drawn) Longitude(h worded.Head, of application.LongitudePage) atlas.Drawn {
	return p.Said(p.Painter.Longitude(h, of), "longitude: %s, %s, %s", of.Rate.Value, of.Days.Value, of.North.Value)
}

func (p drawn) Quartz(h worded.Head, of application.QuartzPage) atlas.Drawn {
	return p.Said(p.Painter.Quartz(h, of), "quartz: %s", of.Halved.Value)
}

func (p drawn) Gears(h worded.Head, of application.GearsPage) atlas.Drawn {
	return p.Said(p.Painter.Gears(h, of), "gears: %d wheels, shared %v, %s", len(of.Teeth), of.Shared, of.Teeth[1].Value)
}

// FR-001, FR-008, FR-070: the subject opens from its tile on the list, turns with the tablet and
// leads to every experiment and back.
func TestLaboratoryOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Laboratory)
	r.Sees("laboratory: 4")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("laboratory: 4")
	r.Does(paint.SeeExperiment, int(application.Pendulum))
	r.Sees("pendulum: 1 m, 30°, Earth, 2 s")
	r.Does(paint.SeeExperiment, int(application.Longitude))
	r.Sees("longitude: +10 parts in a million, 30 days, 50°")
	r.Does(paint.SeeExperiment, int(application.Quartz))
	r.Sees("quartz: 5 times of 15")
	r.Does(paint.SeeExperiment, int(application.Gears))
	r.Sees("gears: 4 wheels, shared true, 36")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("laboratory: 4")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-071, FR-008: the arrows of a setting change it, a world is chosen by its button, Reset puts
// all back. Turning the tablet keeps what is set.
func TestThePendulumIsSet(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Laboratory)
	r.Sees("laboratory: 4")
	r.Does(paint.SeeExperiment, int(application.Pendulum))
	r.Sees("pendulum: 1 m, 30°, Earth, 2 s")
	r.Does(paint.StepMore, int(application.LengthKnob))
	r.Sees("pendulum: 1.1 m, 30°, Earth, 2 s")
	r.Does(paint.StepLess, int(application.SwingKnob))
	r.Sees("pendulum: 1.1 m, 25°, Earth, 2 s")
	r.Does(paint.HangOn, int(laboratory.Mars))
	r.Sees("pendulum: 1.1 m, 25°, Mars, 2 s")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("pendulum: 1.1 m, 25°, Mars, 2 s")
	r.Does(paint.ResetExperiment, 0)
	r.Sees("pendulum: 1 m, 30°, Earth, 2 s")
}

// FR-076, FR-077: a step of the divider is chosen by its cell; the wheels in the middle are set on
// one arbor or on two; there are fewer or more of them.
func TestTheOthersAreSet(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Laboratory)
	r.Sees("laboratory: 4")
	r.Does(paint.SeeExperiment, int(application.Quartz))
	r.Sees("quartz: 5 times of 15")
	r.Does(paint.HalveTo, 15)
	r.Sees("quartz: 15 times of 15")
	r.Does(paint.SeeExperiment, int(application.Gears))
	r.Sees("gears: 4 wheels, shared true, 36")
	r.Does(paint.ShareArbor, 1)
	r.Sees("gears: 4 wheels, shared false, 36")
	r.Does(paint.ShareArbor, 0)
	r.Sees("gears: 4 wheels, shared true, 36")
	r.Does(paint.StepMore, int(application.TeethKnob)+1)
	r.Sees("gears: 4 wheels, shared true, 38")
	r.Does(paint.StepLess, int(application.WheelsKnob))
	r.Sees("gears: 3 wheels, shared true, 38")
}
