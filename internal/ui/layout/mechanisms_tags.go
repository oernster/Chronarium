package layout

import "image"

// Tag is where the number of a part stands on the page, with its name after it; before it where
// it is at the End of its line.
type Tag struct {
	At  image.Point
	End bool
}

// MechanismDrawing is where the drawing of a mechanism goes on its page: Tags are the places of
// the names of its parts and Way that of the words for which way its wheel goes.
type MechanismDrawing struct {
	Frame, Art image.Rectangle
	Tags       []Tag
	Way        Tag
	Inset      image.Point
}

// MechanismDrawing is that of a mechanism; moves says that it has stages.
func (g Geometry) MechanismDrawing(id string, moves bool) MechanismDrawing {
	m := g.Mechanisms
	of := MechanismDrawing{Frame: m.Frame, Inset: m.Inset}
	if !moves {
		of.Frame = m.Still
	}
	at := tagged[id][0]
	if !g.Wide() {
		at = tagged[id][1]
	}
	off := of.Frame.Min
	of.Art = at.art.Add(off)
	of.Way = Tag{At: at.way.At.Add(off), End: at.way.End}
	for _, t := range at.tags {
		of.Tags = append(of.Tags, Tag{At: t.At.Add(off), End: t.End})
	}
	return of
}
