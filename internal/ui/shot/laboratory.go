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
}
