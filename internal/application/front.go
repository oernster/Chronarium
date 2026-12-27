package application

import (
	"regexp"
	"strconv"
	"strings"

	"remarkablepro-common/domain/outlines"
)

// FrontPage is what the front page shows: the object of the day and what the drawings on its
// tiles are made of.
type FrontPage struct {
	Day DayTile
	// Objects are the IDs of those on the Collection's tile.
	Objects [3]string
	// Hanging and Lying are the mechanisms on the tile of theirs, the second on its side;
	// Train is the one on the Laboratory's.
	Hanging, Lying, Train outlines.Works
	// Years are those of every moment, below 0 before our era.
	Years []int
	Lives []Lived
}

// Works is a stage of a mechanism in its box: left, foot, right and head.
type Works struct {
	Stage outlines.Stage
	Box   [4]float64
}

// Lived is a person by their last name with the years they were born and died.
type Lived struct {
	Name     string
	From, To int
}

// whole is the name of the view that shows all of a drawing.
const whole = "whole"

// TheFront is the front page.
func (d *Desk) TheFront() FrontPage {
	of := FrontPage{
		Day:     d.objectOfTheDay(),
		Objects: [3]string{"the-metropolitan-museum-91-1-535a-h", "the-metropolitan-museum-12-23-1", "the-metropolitan-museum-44-18"},
		Hanging: d.works("anchor_escapement", 2), Lying: d.works("lever_escapement", 1), Train: d.works("going_train", 0),
	}
	for _, m := range d.Past.All() {
		of.Years = append(of.Years, m.Year)
	}
	for _, id := range []string{"huygens", "tompion", "harrison", "breguet"} {
		if l, ok := d.lived(id); ok {
			of.Lives = append(of.Lives, l)
		}
	}
	return of
}

// works is a mechanism at a stage, from 0; nothing where that is not drawn.
func (d *Desk) works(id string, stage int) outlines.Works {
	of := d.Mechanisms.Drawing(id)
	if of == nil || stage >= len(of.Stages) {
		return outlines.Works{}
	}
	return outlines.Works{Stage: of.Stages[stage].Stage, Box: of.Views[whole].Box}
}

// aYear is a year in a life as it is printed.
var aYear = regexp.MustCompile(`\d{4}`)

// lived is a person whose life is printed with both its years; false for any other.
func (d *Desk) lived(id string) (Lived, bool) {
	p := d.People.People.One(id)
	if p == nil {
		return Lived{}, false
	}
	years := aYear.FindAllString(p.Life, -1)
	if len(years) < 2 {
		return Lived{}, false
	}
	from, _ := strconv.Atoi(years[0])
	to, _ := strconv.Atoi(years[len(years)-1])
	return Lived{Name: p.Name[strings.LastIndex(p.Name, " ")+1:], From: from, To: to}, true
}
