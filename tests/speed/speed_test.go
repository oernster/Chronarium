// Package speed times the pages; it holds no checks (TESTING.md says how to run
// it on the tablet).
package speed

import (
	"fmt"
	"image"
	"log"
	"testing"

	"remarkablepro-common/infrastructure/qtfb"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"chronarium/internal/application"
	"chronarium/internal/infrastructure/packed"
	"chronarium/internal/ui/layout"
	"chronarium/internal/ui/paint"
	"chronarium/internal/ui/shot"
	"chronarium/testkit"
)

// page is one screen: how it is come to and how it is drawn.
type page struct {
	name string
	to   func()
	draw func(*paint.Painter) atlas.Drawn
}

var pictures = atlas.Pictures{Read: packed.Picture, Log: log.Default()}

// afresh is p with every photograph still to be read.
func afresh(p *paint.Painter) *paint.Painter { return p.Showing(pictures) }

// NFR-SPEED-001: from a tap to the frame handed to AppLoad.
func BenchmarkPages(b *testing.B) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		b.Fatal(err)
	}
	d := application.Open(testkit.Sources(), shot.Sample(), shots.Nowhere[application.Page]{}, &shots.Notebooks{}, log.Default())
	pages := []page{
		{"front", func() {}, func(p *paint.Painter) atlas.Drawn { return p.Front(d.TheFront()) }},
		{"front, the first time", func() {}, func(p *paint.Painter) atlas.Drawn { return afresh(p).Front(d.TheFront()) }},
		{"collection", func() { d.Show(application.Collection) }, func(p *paint.Painter) atlas.Drawn { return p.Collection(d.Head(), d.TheCollection()) }},
		{"collection, the first time", func() { d.Show(application.Collection) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Collection(d.Head(), d.TheCollection()) }},
		{"a family", func() { d.SeeFamily("flow") }, func(p *paint.Painter) atlas.Drawn { return p.Family(d.Head(), d.TheFamily()) }},
		{"a family, the first time", func() { d.SeeFamily("flow") }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Family(d.Head(), d.TheFamily()) }},
		{"a kind", func() { d.SeeKind("longcase") }, func(p *paint.Painter) atlas.Drawn { return p.Kind(d.Head(), d.TheKind(), "") }},
		{"a kind, the first time", func() { d.SeeKind("longcase") }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Kind(d.Head(), d.TheKind(), "") }},
		{"objects", func() { d.SeeObjects(application.EveryObject) }, func(p *paint.Painter) atlas.Drawn { return p.Objects(d.Head(), d.TheObjects(), 0) }},
		{"objects, the first time", func() { d.SeeObjects(application.EveryObject) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Objects(d.Head(), d.TheObjects(), 0) }},
		{"choosing", func() { d.StartChoosing() }, func(p *paint.Painter) atlas.Drawn { return p.ChooseObjects(d.Head(), d.TheChoices(), 0) }},
		{"mechanisms", func() { d.Show(application.Mechanisms) }, func(p *paint.Painter) atlas.Drawn { return p.Mechanisms(d.Head(), d.TheMechanisms()) }},
		{"timeline", func() { d.Show(application.Timeline) }, func(p *paint.Painter) atlas.Drawn { return p.Timeline(d.Head(), d.TheTimeline(), 0) }},
		{"timeline by event", func() { d.LayOut(true) }, func(p *paint.Painter) atlas.Drawn { return p.Timeline(d.Head(), d.TheTimeline(), 0) }},
		{"moment, the first time", func() { d.SeeMoment("clock-tower-of-su-song") }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Moment(d.Head(), d.TheMoment(), "") }},
		{"moment with no photograph", func() { d.SeeMoment("gnomon-pole-of-taosi") }, func(p *paint.Painter) atlas.Drawn { return p.Moment(d.Head(), d.TheMoment(), "") }},
		{"principles", func() { d.Show(application.Principles) }, func(p *paint.Painter) atlas.Drawn { return p.Principles(d.Head(), d.ThePrinciples(), 0) }},
		{"principles, page 2", func() {}, func(p *paint.Painter) atlas.Drawn { return p.Principles(d.Head(), d.ThePrinciples(), 1) }},
		{"principle of the pendulum", func() { d.SeePrinciple("pendulum") }, func(p *paint.Painter) atlas.Drawn { return p.Principle(d.Head(), d.ThePrinciple(), "") }},
		{"nuclear clock", func() { d.SeePrinciple("nuclear-clock") }, func(p *paint.Painter) atlas.Drawn { return p.Principle(d.Head(), d.ThePrinciple(), "") }},
		{"accuracy", d.SeeAccuracy, func(p *paint.Painter) atlas.Drawn { return p.Accuracy(d.Head(), d.TheAccuracy()) }},
		{"mechanism", func() { d.SeeMechanism("going_train") }, func(p *paint.Painter) atlas.Drawn { return p.Mechanism(d.Head(), d.TheMechanism(), "") }},
		{"mechanism, lever", func() { d.SeeMechanism("lever_escapement") }, func(p *paint.Painter) atlas.Drawn { return p.Mechanism(d.Head(), d.TheMechanism(), "") }},
		{"laboratory", func() { d.Show(application.Laboratory) }, func(p *paint.Painter) atlas.Drawn { return p.Laboratory(d.Head(), d.TheLaboratory()) }},
		{"pendulum", func() { d.SeeExperiment(application.Pendulum) }, func(p *paint.Painter) atlas.Drawn { return p.Pendulum(d.Head(), d.ThePendulum()) }},
		{"longitude", func() { d.SeeExperiment(application.Longitude) }, func(p *paint.Painter) atlas.Drawn { return p.Longitude(d.Head(), d.TheLongitude()) }},
		{"quartz", func() { d.SeeExperiment(application.Quartz) }, func(p *paint.Painter) atlas.Drawn { return p.Quartz(d.Head(), d.TheQuartz()) }},
		{"gears", func() { d.SeeExperiment(application.Gears) }, func(p *paint.Painter) atlas.Drawn { return p.Gears(d.Head(), d.TheGears()) }},
		{"steadiness", func() { d.SeeExperiment(application.Steadiness) }, func(p *paint.Painter) atlas.Drawn { return p.Steadiness(d.Head(), d.TheSteadiness()) }},
		{"time scales", func() { d.SeeExperiment(application.TimeScales) }, func(p *paint.Painter) atlas.Drawn { return p.TimeScales(d.Head(), d.TheTimeScales()) }},
		{"gears, all as large as they may be", func() {
			const far = 100 // more taps than there are steps
			d.ShareArbor(false)
			for i := range d.TheGears().Teeth {
				for range far {
					d.Change(application.TeethKnob+application.Knob(i), 1)
				}
			}
		}, func(p *paint.Painter) atlas.Drawn { return p.Gears(d.Head(), d.TheGears()) }},
	}
	pages = append(append(pages, objectPages(d)...), peoplePages(d)...)
	size := image.Pt(layout.Portrait.Width, layout.Portrait.Height)
	surface := make([]byte, qtfb.Bytes(size))
	for _, page := range pages {
		page.to()
		for turn, g := range map[qtfb.Turn]layout.Geometry{qtfb.TurnNone: layout.Portrait, qtfb.TurnLeft: layout.Landscape} {
			p := paint.New(g, fonts, screens.About{}).Showing(pictures)
			b.Run(fmt.Sprintf("%s/%s", page.name, g.Layout), func(b *testing.B) {
				for b.Loop() {
					if err := qtfb.Pack(surface, page.draw(p).Frame, size, turn); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
