package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"chronarium/internal/application"
	"chronarium/internal/ui/paint"
)

// principlesPainter draws the pages of this subject.
type principlesPainter interface {
	Principles(h worded.Head, of application.PrinciplesPage, page int) atlas.Drawn
	Principle(h worded.Head, of application.PrinciplePage, says string) atlas.Drawn
	Accuracy(h worded.Head, of application.AccuracyPage) atlas.Drawn
}

func (a *pages) principles(p Painter, says string) atlas.Drawn {
	switch a.desk.Page().Principles.View {
	case application.OnePrinciple:
		return p.Principle(a.desk.Head(), a.desk.ThePrinciple(), says)
	case application.Accuracy:
		return p.Accuracy(a.desk.Head(), a.desk.TheAccuracy())
	}
	return p.Principles(a.desk.Head(), a.desk.ThePrinciples(), a.view.page)
}

// principlesTap answers a tap on one of them.
func (a *pages) principlesTap(_ Painter, s atlas.Spot, _ image.Point) {
	a.Leave()
	switch s.Act {
	case paint.SeePrinciple:
		a.desk.SeePrincipleAt(s.At)
	case paint.SeeAccuracy:
		a.desk.SeeAccuracy()
	case paint.FollowPrinciple:
		a.desk.FollowPrinciple(s.At)
	case paint.TryIt:
		a.desk.TryIt()
	case paint.SeeStable:
		a.desk.SeeStable()
	case paint.SeeLongitude:
		a.desk.SeeLongitude()
	}
}
