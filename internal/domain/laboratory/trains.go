package laboratory

// Crystal is the frequency of the crystal most quartz clocks use; Halvings is how often it is
// halved to give one beat a second.
const (
	Crystal  Hertz = 32_768
	Halvings int   = 15
)

// After is the frequency when the crystal's has been halved so many times.
func After(halvings int) Hertz { return Crystal / Hertz(uint(1)<<halvings) }

// MostWheels and LeastWheels are how many a train may have.
const (
	LeastWheels = 2
	MostWheels  = 4
)

// Train is a row of wheels by their teeth, the first of which drives. Wheels is how many of
// Teeth it uses. Shared says that the second and the third stand on one arbor, so that they
// turn as one and only the third drives the wheel after it.
type Train struct {
	Teeth  [MostWheels]int
	Wheels int
	Shared bool
}

// Ratio is a whole number over another with nothing left to cancel.
type Ratio struct{ Over, Under int }

// Turns is how far each wheel goes for one turn of the first, below 0 for the other way.
func (t Train) Turns() (out []Ratio) {
	out = append(out, Ratio{1, 1})
	for i := 1; i < t.Wheels; i++ {
		last := out[i-1]
		if t.Shared && i == 2 {
			out = append(out, last)
			continue
		}
		out = append(out, Ratio{-last.Over * t.Teeth[i-1], last.Under * t.Teeth[i]}.least())
	}
	return out
}

// Last is how far the last wheel goes for one turn of the first.
func (t Train) Last() Ratio { return t.Turns()[t.Wheels-1] }

// Force is how many times as hard the last wheel turns as the first where nothing is lost to
// friction (FR-078).
func (r Ratio) Force() Ratio { return Ratio{r.Under, max(r.Over, -r.Over)} }

// Value is the ratio as a number.
func (r Ratio) Value() float64 { return float64(r.Over) / float64(r.Under) }

// least is a ratio with nothing left to cancel.
func (r Ratio) least() Ratio {
	a, b := max(r.Over, -r.Over), r.Under
	for b != 0 {
		a, b = b, a%b
	}
	return Ratio{r.Over / a, r.Under / a}
}
