package application

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"chronarium/internal/domain/collection"
)

// DayTile is the object of the day as the front page shows it. Under is the rest of a name that
// has more of it in brackets. Its ID is empty where no object has all it takes.
type DayTile struct {
	ID, Name, Under, Date, Museum string
	Told                          []string
}

// DayHeading stands over it.
const DayHeading = "Object of the day"

// enoughOfTheDay is how many letters have to be told of an object to fill its place there.
const enoughOfTheDay = 120

// mostToStartTheDay is how many letters the first sentence told may have: it is never cut.
const mostToStartTheDay = 250

// canHaveADay reports whether an object has all its place there takes: a strong photograph and
// enough told in whole sentences, the first of them not too long for it.
func canHaveADay(o *collection.Object) bool {
	return o.Strong && o.Picture != nil && o.Words != nil && utf8.RuneCountInString(strings.Join(o.Words.Sentences, " ")) >= enoughOfTheDay &&
		utf8.RuneCountInString(o.Words.Sentences[0]) <= mostToStartTheDay
}

// twoNames is a name with another in brackets after it, the one the thing is better known by.
var twoNames = regexp.MustCompile(`^(.+) \(([^()]*\p{Lu}[^()]*)\)$`)

// parted is a name as two lines have it: the better known one, then the other.
func parted(name string) (first, second string) {
	if m := twoNames.FindStringSubmatch(name); m != nil {
		return m[2], m[1]
	}
	return name, ""
}

// objectOfTheDay is one of those that can. It goes by the date alone, so it stays all day and
// changes at midnight (FR-019).
func (d *Desk) objectOfTheDay() DayTile {
	of := d.Collection.Objects.Where(canHaveADay)
	if len(of) == 0 {
		return DayTile{}
	}
	// By their IDs: a date mended in the data does not change the order of the days.
	slices.SortFunc(of, func(p, q *collection.Object) int { return cmp.Compare(p.ID, q.ID) })
	o := of[d.own.Today().Turn(len(of))]
	name, under := parted(o.Name)
	return DayTile{ID: o.ID, Name: name, Under: under, Date: or(o.Date, NotKnown), Museum: or(o.Museum, NotKnown), Told: o.Words.Sentences}
}
