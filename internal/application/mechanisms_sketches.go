package application

import (
	"strings"

	"remarkablepro-common/domain/outlines"
)

// sketch is the one still drawing of a mechanism no construction was worked out for, with the
// names of its parts in the order of their numbers. where are the published figures it was
// compared with, by the names it was given there (FR-033).
type sketch struct {
	id      string
	marks   []PartMark
	where   string
	figures []string
}

// sketchBox is what every sketch is drawn in: 200 wide and 140 tall about its middle.
var sketchBox = [4]float64{-100, -70, 100, 70}

// sketches are those shown. Each was compared with the published figures it names (FR-033);
// one that cannot be is left out by taking its line out here. Its mechanism then has its words
// alone, on its card and on its page.
var sketches = []sketch{
	{"mainspring_and_barrel", []PartMark{{"Mainspring", spotAt(-36, 0)}, {"Arbor", spotAt(0, 0)}, {"Barrel", spotAt(42, 42)}}, "Wikimedia Commons", []string{"Barrilete.svg", "Going barrel.svg"}},
	{"fusee", []PartMark{{"Barrel", spotAt(-60, -20)}, {"Chain", spotAt(0, 17)}, {"Fusee", spotAt(44, -10.5)}}, "Wikimedia Commons", []string{"Fusee.png", "Tidens naturlære fig29.png"}},
	{"remontoire", []PartMark{{"Wheel train", spotAt(-40.3, -45.8)}, {"Escape wheel", spotAt(-31, -29.7)}, {"Weight", spotAt(76, 10)}, {"Fly", spotAt(-55, 22)}}, "Encyclopædia Britannica, 1911", []string{"Clock, Fig. 15, Gravity Train Remontoire"}},
	{"coaxial_escapement", []PartMark{{"Lever", spotAt(6, -49)}, {"Pallet", spotAt(-49, -47)}, {"Larger wheel", spotAt(-75, 15)}, {"Smaller wheel", spotAt(-28, 7)}, {"Impulse roller", spotAt(56, 38)}}, "Wikimedia Commons", []string{"Co-axial 03.gif", "CoaxialEscapement.gif"}},
	{"sundial", []PartMark{{"Gnomon", spotAt(-0.1, 2.9)}, {"Shadow", spotAt(21.7, -4.8)}, {"Hour line, 40° north", spotAt(-23.7, 42.8)}}, "Wikimedia Commons", []string{"Dubai horizontal sundial at 25.2 N.svg"}},
	{"water_clock_constant_level", []PartMark{{"Reservoir", spotAt(-70, 36)}, {"Compensating tank", spotAt(4, -2)}, {"Inflow vessel", spotAt(70, -52)}, {"Float", spotAt(76, -33)}}, "Mechanical Sciences 12, 203", []string{"Figs. 2 and 5"}},
	{"balance_and_spring", []PartMark{{"Balance wheel", spotAt(-39, 39)}, {"Balance spring", spotAt(32, 0)}, {"Balance staff", spotAt(0, 0)}, {"Stud", spotAt(-37, 0)}}, "Wikimedia Commons", []string{"Tidens naturlære fig25.png", "Balancier avec ressort spiral.png"}},
	{"tuning_fork", []PartMark{{"Tuning fork", spotAt(-18.5, 20)}, {"Electromagnet", spotAt(-55, 42)}, {"Pawl", spotAt(43, -8.8)}, {"Index wheel", spotAt(75, -41)}}, "US patent 3,209,529", []string{"the drawings of the patent"}},
	{"caesium_beam", []PartMark{{"Oven", spotAt(-86, -26)}, {"Beam of atoms", spotAt(0, 0)}, {"Magnet", spotAt(-52, 27)}, {"Microwave cavity", spotAt(-20, -36)}, {"Detector", spotAt(89, 33)}}, "NIST", []string{"publication 1404, Fig. 1"}},
	{"caesium_fountain", []PartMark{{"Vacuum chamber", spotAt(-37, 45)}, {"Microwave cavity", spotAt(26, 9)}, {"Cloud of atoms", spotAt(0, -36)}, {"Laser beam", spotAt(51, -48)}, {"Detector", spotAt(52, -8)}}, "NIST", []string{"NIST-F1 Cesium Fountain Clock"}},
	{"optical_lattice", []PartMark{{"Laser beam", spotAt(-75, 34)}, {"Lattice of light", spotAt(-32, -4)}, {"Atom", spotAt(64, -31)}}, "Wikimedia Commons", []string{"AtomsInLattice.png"}},
	{"compensated_pendulum", []PartMark{{"Steel rod", spotAt(-44, 10)}, {"Brass rod", spotAt(33, 10)}, {"Bob", spotAt(0, -49)}}, "Wikimedia Commons", []string{"Gridiron pendulum.png", "Tidens naturlære fig22.png"}},
	{"bimetal_balance", []PartMark{{"Brass", spotAt(-60, 0)}, {"Steel", spotAt(49, 0)}, {"Weight", spotAt(67.8, -4.7)}, {"Arm", spotAt(28, -53)}}, "Encyclopædia Britannica, 1911", []string{"Watch, Fig. 8"}},
	{"tourbillon", []PartMark{{"Fourth wheel", spotAt(-12, -15)}, {"Balance wheel", spotAt(-39, -33)}, {"Carriage", spotAt(-53, 37)}, {"Escape pinion", spotAt(26, 22)}, {"Escape wheel", spotAt(35.5, 29.5)}, {"Fourth pinion", spotAt(0, 0)}}, "Wikimedia Commons", []string{"Disegno tourbillon.svg", "Tourbillon, original drawing, Abraham-Louis Breguet.jpg"}},
	{"striking", []PartMark{{"Striking train", spotAt(-70, -12)}, {"Hammer", spotAt(-4, 14)}, {"Gong", spotAt(52, 53.6)}}, "Wikimedia Commons", []string{"Countwheel striking.png", "L-Uhr9.png", "Rundgong Viola (Uhr).jpg"}},
	{"quartz_divider", []PartMark{{"Quartz crystal", spotAt(-90, 20)}, {"Its signal", spotAt(92, 22)}, {"Flip-flop", spotAt(-46, -6)}, {"Halved", spotAt(92, -20)}, {"Halved again", spotAt(92, -62)}}, "Wikimedia Commons", []string{"Frequency divider animation.gif"}},
}

// checked says what a sketch was compared with: where that is, then its figures.
func (s sketch) checked() string {
	return s.where + ": " + strings.Join(s.figures, "; ")
}

func spotAt(x, y float64) outlines.Point { return outlines.Point{x, y} }

// sketchOf is that of a mechanism among some.
func sketchOf(from []sketch, id string) (of sketch) {
	for _, s := range from {
		if s.id == id {
			of = s
		}
	}
	return of
}
