package paint

import (
	"slices"

	"remarkablepro-common/ui/atlas"

	"chronarium/internal/application"
)

// firsts are the foot's second control: from an inner page of a subject the way back to
// the one it opens on, from that one the way on to another subject.
var firsts = atlas.Firsts{
	Control: map[int]atlas.Control{
		int(application.Collection): back("Families"), int(application.Mechanisms): atlas.ToList, int(application.Timeline): back("Timeline"),
		int(application.People): back("People"), int(application.Principles): back("Principles"), int(application.Laboratory): atlas.ToList,
	},
	Onward: map[int]atlas.Control{
		int(application.Collection): on(application.Mechanisms), int(application.Mechanisms): on(application.Collection), int(application.Timeline): on(application.People),
		int(application.People): on(application.Timeline), int(application.Principles): on(application.Laboratory), int(application.Laboratory): on(application.Principles),
	},
}

// back goes to the page the subject opens on.
func back(label string) atlas.Control { return atlas.Control{Label: label, Nav: atlas.NavFirst} }

// on opens another subject as its tile does.
func on(s application.Subject) atlas.Control {
	return atlas.Control{Label: s.String(), Act: atlas.Open, At: slices.Index(application.Subjects, s)}
}
