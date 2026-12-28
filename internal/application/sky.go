package application

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/dates"

	"chronarium/internal/domain/laboratory"
)

// SkyPage is the experiment of the time by the sun and by the stars (FR-082).
type SkyPage struct {
	Dials []Dial // the mean sun, the sundial and the stars
	// The settings: the date, the universal time and how far east.
	Day, Month, Year, Hour, Minute, East Setting

	Rows    []atlas.Row
	Grounds Grounds
	Chart   Chart
}

// Dial is a clock of 24 hours: its hour as a number and as it is written.
type Dial struct {
	Name, What, Clock string
	Hours             float64
}

const noon laboratory.Hours = 12

func (s SkySet) date() dates.Date {
	return dates.Date{Year: s.Year, Month: time.Month(s.Month), Day: s.Day}
}

// days is how many the month has.
func (s SkySet) days() int { return daysIn(s.Year, s.Month) }

func daysIn(year, month int) int {
	return dates.Date{Year: year, Month: time.Month(month), Day: 1}.AddMonths(1).AddDays(-1).Day
}

// hours is the universal time that is set.
func (s SkySet) hours() laboratory.Hours {
	return laboratory.Hours(s.Hour) + laboratory.Minutes(s.Minute).Hours()
}

// clockOf is an hour of the day to the second.
func clockOf(h laboratory.Hours) string {
	s := int(math.Round(float64(h.OfDay().Seconds()))) % int(laboratory.Day)
	return fmt.Sprintf("%02d:%02d:%02d", s/3600, s/60%60, s%60)
}

// minutesOf is a length of time in minutes and seconds.
func minutesOf(m laboratory.Minutes) string {
	s := int(math.Round(float64(m.Hours().Seconds())))
	return fmt.Sprintf("%d min %d s", s/60, s%60)
}

// midday is when the sundial has it, by universal time. How far it is ahead changes by half a minute
// a day at the most, so it is taken where the sun is about highest.
func (s SkySet) midday() laboratory.Hours {
	about := noon - laboratory.Degrees(s.East).East()
	return about - laboratory.Fast(s.date(), about).Hours()
}

// TheSky is that page.
func (d *Desk) TheSky() SkyPage {
	set := d.page.Laboratory.Sky
	east := laboratory.Degrees(set.East).East()
	fast, mean := laboratory.Fast(set.date(), set.hours()), set.hours()+east
	sun, stars := mean+fast.Hours(), laboratory.Stars(set.date(), set.hours())+east
	is := " fast"
	if fast < 0 {
		is = " slow"
	}
	more := laboratory.StarsEachDay.Seconds()
	dial := func(name, what string, h laboratory.Hours) Dial {
		return Dial{Name: name, What: what, Clock: clockOf(h), Hours: float64(h.OfDay())}
	}
	return SkyPage{
		Dials:  []Dial{dial("Mean sun", "the sun, evened out", mean), dial("Sundial", "the sun in the sky", sun), dial("Stars", "the turning sky", stars)},
		Day:    d.setting(DayKnob, "Day", strconv.Itoa(set.Day)),
		Month:  d.setting(MonthKnob, "Month", time.Month(set.Month).String()),
		Year:   d.setting(YearKnob, "Year", strconv.Itoa(set.Year)),
		Hour:   d.setting(HourKnob, "Universal hour", strconv.Itoa(set.Hour)),
		Minute: d.setting(MinuteKnob, "Minute", strconv.Itoa(set.Minute)),
		East:   d.setting(EastKnob, "Longitude", withSign(set.East)+"°"),
		Rows: []atlas.Row{
			resultRow("The sundial is", "to within 4 s", minutesOf(max(fast, -fast))+is),
			resultRow("Midday by the sundial", "universal time", clockOf(set.midday())),
			resultRow("The stars are ahead", "of mean sun, within 0.5 s", clockOf(stars-mean)),
			resultRow("The stars gain", "each day", fmt.Sprintf("%d min %.1f s", int(more)/60, math.Mod(float64(more), 60))),
		},
		Grounds: Grounds{
			Formulas: []string{"E = q / 15 − atan2(cos e sin L, cos L)", "L = q + 1.915° sin g + 0.020° sin 2g", "stars = 6.697375 + 0.065709824 D", "    + 1.0027379 H + 0.0000258 T²"},
			Letters:  "E how far the sundial is ahead, q the sun's mean longitude, L its true one, g its place in the orbit, e tilt of the Earth, D days and T centuries from 2000, H hours; 15° make an hour",
			Granted:  "UTC is within 0.9 s of universal time. You set the longitude, east above 0; the tablet's own place is never used.",
		},
		Chart: set.chart(float64(fast)),
	}
}

// chart is how far the sundial is ahead on each day of the year that is set.
func (s SkySet) chart(fast float64) Chart {
	const most, steps, every, letters = 20, 2, 3, 3
	first := dates.Date{Year: s.Year, Month: time.January, Day: 1}
	days := dates.Date{Year: s.Year + 1, Month: time.January, Day: 1}.Since(first)
	c := Chart{
		Title: "Minutes the sundial is fast in " + strconv.Itoa(s.Year), Across: Scale{Most: float64(days)}, Up: balanced(most, steps, ""),
		Point: [2]float64{float64(s.date().Since(first)), fast}, Says: s.date().Format("2 January"),
		Above: Either{"the sundial is ahead", "ahead"}, Below: Either{"the sundial is behind", "behind"},
	}
	for m := time.January; m <= time.December; m++ {
		starts := dates.Date{Year: s.Year, Month: m, Day: 1}
		from, to := starts.Since(first), starts.AddMonths(1).Since(first)
		name := m.String()
		c.Across.Marks = append(c.Across.Marks, Mark{At: float64(from)}, Mark{At: float64(from+to) / 2, Label: name[:letters], Brief: name[:1]})
	}
	line := Curve{Mine: true}
	for i := 0; ; i = min(i+every, days) {
		line.Points = append(line.Points, [2]float64{float64(i), float64(laboratory.Fast(first.AddDays(i), noon))})
		if i == days {
			break
		}
	}
	c.Curves = []Curve{line}
	return c
}
