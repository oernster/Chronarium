package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"chronarium/internal/application"
	"chronarium/internal/domain/laboratory"
	"chronarium/internal/ui/paint"
)

// laboratoryPainter draws the pages of this subject.
type laboratoryPainter interface {
	Laboratory(h worded.Head, of application.LaboratoryPage) atlas.Drawn
	Pendulum(h worded.Head, of application.PendulumPage) atlas.Drawn
	Longitude(h worded.Head, of application.LongitudePage) atlas.Drawn
	Quartz(h worded.Head, of application.QuartzPage) atlas.Drawn
	Gears(h worded.Head, of application.GearsPage) atlas.Drawn
	Temperature(h worded.Head, of application.TemperaturePage) atlas.Drawn
	Relativity(h worded.Head, of application.RelativityPage) atlas.Drawn
	Sky(h worded.Head, of application.SkyPage) atlas.Drawn
	Steadiness(h worded.Head, of application.SteadinessPage) atlas.Drawn
	TimeScales(h worded.Head, of application.TimeScalesPage) atlas.Drawn
}

// laboratory is the page showing. The desk keeps every setting, so the app keeps nothing of it.
func (a *pages) laboratory(p Painter, _ string) atlas.Drawn {
	switch h := a.desk.Head(); a.desk.Page().Laboratory.View {
	case application.Pendulum:
		return p.Pendulum(h, a.desk.ThePendulum())
	case application.Longitude:
		return p.Longitude(h, a.desk.TheLongitude())
	case application.Quartz:
		return p.Quartz(h, a.desk.TheQuartz())
	case application.Gears:
		return p.Gears(h, a.desk.TheGears())
	case application.Temperature:
		return p.Temperature(h, a.desk.TheTemperature())
	case application.Relativity:
		return p.Relativity(h, a.desk.TheRelativity())
	case application.Sky:
		return p.Sky(h, a.desk.TheSky())
	case application.Steadiness:
		return p.Steadiness(h, a.desk.TheSteadiness())
	case application.TimeScales:
		return p.TimeScales(h, a.desk.TheTimeScales())
	default:
		return p.Laboratory(h, a.desk.TheLaboratory())
	}
}

// laboratoryTap answers a tap on one of them.
func (a *pages) laboratoryTap(_ Painter, s atlas.Spot, _ image.Point) {
	switch s.Act {
	case paint.SeeExperiment:
		a.desk.SeeExperiment(application.LaboratoryView(s.At))
	case paint.StepLess:
		a.desk.Change(application.Knob(s.At), -1)
	case paint.StepMore:
		a.desk.Change(application.Knob(s.At), 1)
	case paint.HangOn:
		a.desk.Hang(laboratory.World(s.At))
	case paint.HalveTo:
		a.desk.Halved(s.At)
	case paint.ShareArbor:
		a.desk.ShareArbor(s.At == 0)
	case paint.ChooseRod:
		a.desk.MakeRod(laboratory.Rod(s.At))
	case paint.ChooseSeries:
		a.desk.ChooseSeries(application.SteadySeries(s.At))
	case paint.SetNow:
		a.desk.Now()
	case paint.ResetExperiment:
		a.desk.ResetExperiment()
	}
}
