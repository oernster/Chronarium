package laboratory

import (
	"time"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/dates"
)

// Scale is a way to count the seconds (FR-085).
type Scale int

// The scales.
const (
	UTC Scale = iota
	TAI
	TT
	GPS
	Scales // how many there are
)

// String is what it is called.
func (s Scale) String() string { return [Scales]string{"UTC", "TAI", "TT", "GPS"}[s] }

// Full is its name in words.
func (s Scale) Full() string {
	return [Scales]string{"Coordinated Universal Time", "International Atomic Time", "Terrestrial Time", "time of the GPS satellites"}[s]
}

// ahead is how many whole seconds it is ahead of TAI. TT is a further 0.184 of one ahead.
func (s Scale) ahead() int { return [Scales]int{TT: 32, GPS: -19}[s] }

// GPSBegins is the first day of GPS time.
var GPSBegins = dates.Date{Year: 1980, Month: time.January, Day: 6}

// daySeconds is how many seconds a day has that has no leap second.
const daySeconds = int(Day)

// Instant is a second of a day, counted from 0. A leap second is the one after the last of an
// ordinary day.
type Instant struct {
	Day    dates.Date
	Second int
}

// LeapStep is how many seconds TAI is ahead of UTC from the start of a day on.
type LeapStep struct {
	From  dates.Date
	Ahead int
}

// LeapList is every step up to the day the list ends, from which on it says nothing. Continuous is
// the day from which UTC has no leap second any more, as Decided says.
type LeapList struct {
	Steps      []LeapStep
	Ends       dates.Date
	From       cited.Source
	Continuous dates.Date
	Decided    cited.Source
}

// Leaps are the days that ended with a leap second.
func (l LeapList) Leaps() (out []dates.Date) {
	for i, s := range l.Steps {
		if i > 0 {
			out = append(out, s.From.AddDays(-1))
		}
	}
	return out
}

// Ahead is how many seconds TAI is ahead of UTC on a day; false before the list. After it the last
// count stays, since UTC is continuous before the list ends.
func (l LeapList) Ahead(day dates.Date) (n int, known bool) {
	for _, s := range l.Steps {
		if s.From.After(day) {
			break
		}
		n, known = s.Ahead, true
	}
	return n, known
}

// Last is the last second of a day.
func (l LeapList) Last(day dates.Date) int {
	for _, leap := range l.Leaps() {
		if leap == day {
			return daySeconds
		}
	}
	return daySeconds - 1
}

// After is the second after one; Before the one before it.
func (l LeapList) After(at Instant) Instant {
	if at.Second < l.Last(at.Day) {
		return Instant{at.Day, at.Second + 1}
	}
	return Instant{Day: at.Day.AddDays(1)}
}

func (l LeapList) Before(at Instant) Instant {
	if at.Second > 0 {
		return Instant{at.Day, at.Second - 1}
	}
	day := at.Day.AddDays(-1)
	return Instant{day, l.Last(day)}
}

// Standing is whether a scale has a time for an instant.
type Standing int

// What it may be.
const (
	Shown Standing = iota
	NotKnown
	NotBegun
)

// On is an instant of UTC on another scale.
func (l LeapList) On(s Scale, at Instant) (Instant, Standing) {
	if s == UTC {
		return at, Shown
	}
	n, known := l.Ahead(at.Day)
	switch {
	case !known:
		return Instant{}, NotKnown
	case s == GPS && GPSBegins.After(at.Day):
		return Instant{}, NotBegun
	}
	return Instant{Day: at.Day}.Later(at.Second + n + s.ahead()), Shown
}

// Later is an instant so many seconds on (back below 0), by days that have no leap second.
func (i Instant) Later(seconds int) Instant {
	all := i.Second + seconds
	days := all / daySeconds
	if all%daySeconds < 0 {
		days--
	}
	return Instant{i.Day.AddDays(days), all - days*daySeconds}
}

// Readings are the figures of others that the experiments go by.
type Readings struct {
	Record Record
	Leaps  LeapList
}
