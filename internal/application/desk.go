// Package application is what the atlas shows and how it answers the reader: the
// page showing, where each subject was left and the words and figures of each
// page, ready to be drawn. The bookmarks, the notes and the search are the shared
// atlas's.
package application

import (
	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/countries"

	"chronarium/internal/domain/collection"
	"chronarium/internal/domain/laboratory"
	"chronarium/internal/domain/mechanisms"
	"chronarium/internal/domain/past"
	"chronarium/internal/domain/people"
	"chronarium/internal/domain/principles"
)

// Sources are what the pages show.
type Sources struct {
	Collection *collection.Atlas
	Mechanisms *mechanisms.List
	Past       *past.Line
	People     *people.All
	Principles *principles.List
	Outlines   *countries.Outlines
	Readings   laboratory.Readings
}

// Desk is what is showing. Only the run loop uses it.
type Desk struct {
	Sources
	*atlas.Desk[Subject, Page]
	page Page
	own  Own
}

// Open is the desk on the front page with each subject as it first shows
// (FR-009) and the bookmarks. A state that cannot be read is logged and leaves
// none of them.
func Open(from Sources, own Own, store atlas.Store[Page], books atlas.Notebooks, log logging.Logger) *Desk {
	d := &Desk{Sources: from, own: own}
	d.Desk = atlas.Open(atlas.Seam[Subject, Page]{
		Page: &d.page, Subjects: Subjects, Topic: d.topic, NotFor: notFor,
		On: func(p Page) atlas.Topic[Page] { return d.on(p).topic(p.Subject) },
	}, store, books, log)
	return d
}

// on is a desk of the same data showing p. It has nothing of the shared desk,
// which shows the page of the first.
func (d *Desk) on(p Page) *Desk {
	at := *d
	at.Desk, at.page = nil, p
	return &at
}
