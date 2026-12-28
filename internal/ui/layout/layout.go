// Package layout is where everything sits on the atlas's screens, in pixels, in
// each layout: the places of the approved drawings. It draws nothing.
package layout

import (
	"image"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"
)

func rect(x, y, w, h int) image.Rectangle { return screens.Rect(x, y, w, h) }

// Geometry is one layout: what every atlas shares, then each of this one's pages.
type Geometry struct {
	atlas.Geometry

	Front      []atlas.FrontTile
	Day        Day
	Collection Collection
	Object     Object
	Mechanisms Mechanisms
	Timeline   Timeline
	People     People
	Principles Principles
	Laboratory Laboratory
}

// The two layouts.
var (
	Landscape = of(surface.Landscape)
	Portrait  = of(surface.Portrait)
)

// For is the geometry of layout l.
func For(l surface.Layout) Geometry {
	if l == surface.Portrait {
		return Portrait
	}
	return Landscape
}

func of(l surface.Layout) Geometry {
	g := Geometry{Geometry: atlas.For(l)}
	g.day()
	g.Front = g.SixBeside()
	g.collection()
	g.object()
	g.mechanisms()
	g.timeline()
	g.people()
	g.principles()
	g.laboratory()
	return g
}
