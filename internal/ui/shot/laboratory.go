package shot

import (
	"chronarium/internal/application"
	"chronarium/internal/ui/paint"
)

// laboratoryShots are the pages of this subject, each experiment with the settings it starts with.
func laboratoryShots(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Laboratory)
	add("laboratory", p.Laboratory(d.Head(), d.TheLaboratory()))
	d.SeeExperiment(application.Pendulum)
	add("pendulum", p.Pendulum(d.Head(), d.ThePendulum()))
	d.SeeExperiment(application.Longitude)
	add("longitude", p.Longitude(d.Head(), d.TheLongitude()))
	d.SeeExperiment(application.Quartz)
	add("quartz", p.Quartz(d.Head(), d.TheQuartz()))
	d.SeeExperiment(application.Gears)
	add("gears", p.Gears(d.Head(), d.TheGears()))
	d.SeeExperiment(application.Temperature)
	add("temperature", p.Temperature(d.Head(), d.TheTemperature()))
	d.SeeExperiment(application.Relativity)
	add("relativity", p.Relativity(d.Head(), d.TheRelativity()))
	d.SeeExperiment(application.Sky)
	add("sky", p.Sky(d.Head(), d.TheSky()))
	d.SeeExperiment(application.Steadiness)
	add("steadiness", p.Steadiness(d.Head(), d.TheSteadiness()))
	d.ChooseSeries(application.Steady)
	add("steadiness-steady", p.Steadiness(d.Head(), d.TheSteadiness()))
	d.ChooseSeries(application.Growing)
	add("steadiness-growing", p.Steadiness(d.Head(), d.TheSteadiness()))
	d.ResetExperiment()
	d.SeeExperiment(application.TimeScales)
	add("time-scales", p.TimeScales(d.Head(), d.TheTimeScales()))
	whenContinuous(d)
	add("time-scales-continuous", p.TimeScales(d.Head(), d.TheTimeScales()))
	d.ResetExperiment()
}

// whenContinuous goes from the last leap second to noon on 1 January 2028, when UTC has none any more.
func whenContinuous(d *application.Desk) {
	for _, step := range []struct {
		of         application.Knob
		way, times int
	}{{application.InstantDay, 1, 1}, {application.InstantYear, 1, 11}, {application.InstantHour, -1, 12}, {application.InstantSecond, 1, 1}} {
		for range step.times {
			d.Change(step.of, step.way)
		}
	}
}
