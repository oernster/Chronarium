package application

import (
	"remarkablepro-common/application/atlas"

	"chronarium/internal/domain/laboratory"
)

// PendulumPage is the experiment of the pendulum (FR-073, FR-074).
type PendulumPage struct {
	// Swing is how far it goes to either side in degrees; Angle and Length are what the drawing
	// says of it and Pull the gravity it hangs in.
	Swing               int
	Angle, Length, Pull string
	World               laboratory.World
	Worlds              []string // each by its number

	// The settings, each by its name.
	Long, Wide, Wanted Setting

	Rows    []atlas.Row
	Grounds Grounds
	Chart   Chart
}

// ThePendulum is that page.
func (d *Desk) ThePendulum() PendulumPage {
	set := d.page.Laboratory.Pendulum
	long, g := inMetres(set.Centimetres), set.World.Gravity()
	small, this := laboratory.SmallSwing(long, g), laboratory.Period(long, g, laboratory.Degrees(set.Swing))
	wanted := laboratory.Seconds(set.Tenths) / tenths
	page := PendulumPage{
		Swing: set.Swing, Angle: inDegrees(set.Swing), Length: metresOf(set.Centimetres), Pull: pull(set.World), World: set.World,
		Long: d.setting(LengthKnob, "Length", metresOf(set.Centimetres)), Wide: d.setting(SwingKnob, "Swing either way", inDegrees(set.Swing)),
		Wanted: d.setting(TenthsKnob, "Period wanted", inSeconds(wanted)),
		Rows: []atlas.Row{
			resultRow("Period", "at this swing", inSeconds(this)),
			resultRow("Period", "of a small swing", inSeconds(small)),
			resultRow("This swing takes", "", five(laboratory.Longer(laboratory.Degrees(set.Swing)))+" times as long"),
			resultRow("Frequency", "", five(float64(this.Frequency()))+" Hz"),
			resultRow("Beat", "one swing one way", inSeconds(this.Beat())),
			resultRow("Length for "+inSeconds(wanted), "small swing", five(float64(laboratory.LengthFor(wanted, g)))+" m"),
		},
		Grounds: Grounds{
			Formulas: []string{"T₀ = 2π √(L / g)", "T = T₀ / M(1, cos(θ / 2))"},
			Letters:  "T period, T₀ period of a small swing, L length, g gravity, θ swing either way, M arithmetic-geometric mean",
			Granted:  "All the weight in one point, a stiff rod with no weight, no friction, no air, a support that stands still. The weight of the bob does not matter.",
		},
		Chart: set.chart(float64(this)),
	}
	for w := range laboratory.Worlds {
		page.Worlds = append(page.Worlds, w.String())
	}
	return page
}

const (
	tenths   = 10
	perMetre = 100
)

func inMetres(cm int) laboratory.Metres { return laboratory.Metres(cm) / perMetre }

// chart is the period against the length on each world at the swing that is set.
func (s PendulumSet) chart(period float64) Chart {
	const (
		usual, usualSteps = 2, 4 // metres; a longer pendulum has a longer scale
		points            = 80
	)
	across := scaleOf(usual, usualSteps, " m")
	if long := float64(inMetres(s.Centimetres)); long > usual {
		across = reaching(float64(inMetres(LengthLimits.Most)), " m")
	}
	c := Chart{Title: "Period against length, swing " + inDegrees(s.Swing), Across: across, Point: [2]float64{float64(inMetres(s.Centimetres)), period}, Says: inSeconds(laboratory.Seconds(period))}
	most := 0.0
	for w := range laboratory.Worlds {
		curve := Curve{Name: Either{w.String(), w.String()}, Mine: w == s.World, Points: [][2]float64{{}}}
		for i := range points { // nearer to each other where it is steep
			part := float64(i+1) / points
			long := across.Most * part * part
			t := float64(laboratory.Period(laboratory.Metres(long), w.Gravity(), laboratory.Degrees(s.Swing)))
			curve.Points, most = append(curve.Points, [2]float64{long, t}), max(most, t)
		}
		c.Curves = append(c.Curves, curve)
	}
	c.Up = reaching(most, " s")
	return c
}
