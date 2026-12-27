package application

// Subtitle is the line under the app's name on the front page and on About.
const Subtitle = "Explore the measuring of time."

// Kinds of page (FR-002).
const (
	sourced  = "Sources"
	measured = "Measured"
	worked   = "Worked out"
	// schematic is of a drawing of the atlas's own.
	schematic = "Schematic"
)

// notFor ends every subject's part of About these figures.
const notFor = "This is a museum to explore. It does not hold every important clock. The objects are those that open collections let everybody use, most of them from Western Europe and North America; how many there are of a kind or from a place says nothing about how many were made there."

// ReadOn is the day every source was read, which stands beside what may change (FR-062).
const ReadOn = "26 December 2026"

// NotKnown stands for what no source gives (FR-005); the others for a picture none is held of
// (FR-020, FR-026, FR-052).
const (
	NotKnown     = "not known"
	NoPhotograph = "no photograph"
	NoPortrait   = "no portrait"
)

// tile is what a subject's tile says: its name and a line under it.
type tile struct{ name, under string }

var tiles = [subjects]tile{
	Collection: {"Collection", "246 objects, 60 kinds"},
	Mechanisms: {"Mechanisms", "24 of them, 8 stage by stage"},
	Timeline:   {"Timeline", "110 moments from 2300 BC"},
	People:     {"People", "40 makers and thinkers"},
	Principles: {"Principles", "35, from shadows to atoms"},
	Laboratory: {"Laboratory", "pendulum, longitude, quartz, gears"},
}

func (s Subject) String() string { return tiles[s].name }

// Under is the line under the subject's name on its tile.
func (s Subject) Under() string { return tiles[s].under }

// or is words; it is others where there are none.
func or(words, others string) string {
	if words == "" {
		return others
	}
	return words
}
