package application

import (
	"cmp"
	"fmt"
	"image"
	"slices"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/countries"
	"remarkablepro-common/domain/geography"

	"chronarium/internal/domain/collection"
)

const whereTitle = "Where they were made"

// The two maps of the page: the world; under or beside it, larger, the part where many of the countries are small.
var (
	worldExtent  = geography.Extent{West: -170, South: -52, East: 178, North: 78, Squeeze: 1}
	europeExtent = geography.Extent{West: -13, South: 36, East: 46, North: 60, Squeeze: 0.669}
)

// whereTopic is the desk as the page of where the objects were made uses it (FR-083).
type whereTopic struct{ collectionTopic }

func (t whereTopic) Heading() string { return whereTitle }

func (t whereTopic) Credits() string {
	return "Places: the museums' records and the photographs' pages. Outlines: Natural Earth, public domain."
}

func (t whereTopic) Called() string {
	at := t.at()
	if at.Land == "" && !at.OffMap {
		return whereTitle
	}
	return "Objects: " + t.madeInWords(at.Land)
}

// madeInWords says which objects were made in a country; for none those on no map.
func (d *Desk) madeInWords(land string) string {
	if land == "" {
		return "no country recorded"
	}
	return "made in " + d.landName(land)
}

// mendWhere takes a country that nothing here was made in for none.
func (d *Desk) mendWhere(at *CollectionAt) {
	if len(d.Collection.MadeIn(at.Land)) == 0 {
		at.Land = ""
	}
	at.OffMap = at.OffMap && at.Land == ""
}

// landName is what the source of the outlines calls a country.
func (d *Desk) landName(code string) string { return d.Outlines.Land(code).Names[0] }

// madeLand is a country with how many of the objects were made there.
type madeLand struct {
	code, name string
	count      int
}

// madeLands are the countries the objects were made in, those with the most first.
func (d *Desk) madeLands() (all []madeLand) {
	for code, n := range d.madeCounts() {
		all = append(all, madeLand{code, d.landName(code), n})
	}
	slices.SortFunc(all, func(a, b madeLand) int { return cmp.Or(cmp.Compare(b.count, a.count), cmp.Compare(a.name, b.name)) })
	return all
}

func (d *Desk) madeCounts() map[string]int {
	counts := map[string]int{}
	for _, o := range d.Collection.Objects.All() {
		if o.Country != "" {
			counts[o.Country]++
		}
	}
	return counts
}

// onMaps is how many of the objects are on the maps.
func (d *Desk) onMaps() (n int) {
	for _, many := range d.madeCounts() {
		n += many
	}
	return n
}

// WhereRooms are the sizes of the two maps on a page.
type WhereRooms struct{ World, Europe image.Point }

// WhereMap is one of the maps. Numbered is the same with the counts of those countries alone
// whose numbers stand on it, since a country has its number once.
type WhereMap struct{ Chart, Numbered atlas.MapChart }

// WhereRow is a line of the list beside the maps: At is the place of a country among those of
// the list or that of an object among all of them.
type WhereRow struct {
	At                 int
	Name, Under, Count string
}

// WherePage is the page of where the objects were made. Part is that of Europe on the world.
type WherePage struct {
	World, Europe WhereMap
	Part          atlas.MapPart
	// Words say what the numbers count; Note what is in the list, empty where its title does.
	Words, Title, Note string
	Rows               []WhereRow
	// First is the row of the object last looked at.
	First int
	// Countries says that the rows are of them; OffMap that they are of what is on no map.
	Countries, OffMap bool
}

// TheWhere is that page.
func (d *Desk) TheWhere(rooms WhereRooms) WherePage {
	at, counts := d.page.Collection, d.madeCounts()
	small, large := map[string]int{}, map[string]int{}
	for code, n := range counts {
		if europeExtent.Has(d.Outlines.Main(d.Outlines.Land(code)).Middle()) {
			large[code] = n
		} else {
			small[code] = n
		}
	}
	drawn := func(e geography.Extent, room image.Point, own map[string]int) WhereMap {
		chart := atlas.MapChart{Frame: e.On(e.Whole(), room.X, room.Y), Outlines: d.Outlines, Counts: counts, Here: at.Land}
		numbered := chart
		numbered.Counts = own
		return WhereMap{chart, numbered}
	}
	page := WherePage{
		World: drawn(worldExtent, rooms.World, small), Europe: drawn(europeExtent, rooms.Europe, large),
		Words: fmt.Sprintf("The number on a country counts the objects of this collection made there: %d of %d. It does not count all that a country made. Countries are as they are today.", d.onMaps(), len(d.Collection.Objects.All())),
	}
	page.Part = atlas.MapPart{NorthWest: page.Europe.Chart.Place(0, 0), SouthEast: page.Europe.Chart.Place(float64(rooms.Europe.X), float64(rooms.Europe.Y))}
	switch {
	case at.Land != "":
		page.Rows = d.whereRows(d.Collection.MadeIn(at.Land), func(o *collection.Object) string { return or(o.Date, noDateKnown) })
		page.Title = d.landName(at.Land)
	case at.OffMap:
		page.OffMap, page.Title, page.Note = true, "Not on the map", "No single country of making is recorded here for these."
		page.Rows = d.whereRows(d.Collection.MadeIn(""), func(o *collection.Object) string {
			if o.Place != "" {
				return "Its record: " + o.Place
			}
			return or(o.Date, noDateKnown)
		})
	default:
		page.Countries, page.Title = true, "Countries"
		for i, l := range d.madeLands() {
			page.Rows = append(page.Rows, WhereRow{At: i, Name: l.name, Count: atlas.Count(l.count)})
		}
	}
	if last := d.Collection.Objects.Place(at.Object); !page.Countries {
		page.First = max(0, slices.IndexFunc(page.Rows, func(r WhereRow) bool { return r.At == last }))
	}
	page.Title += ": " + atlas.Count(len(page.Rows))
	return page
}

// whereRows are objects in a list; what is no original says so first (FR-027).
func (d *Desk) whereRows(of []*collection.Object, under func(*collection.Object) string) (rows []WhereRow) {
	for _, o := range of {
		line := under(o)
		if o.Notice != "" {
			line = o.Notice + ". " + line
		}
		rows = append(rows, WhereRow{At: d.Collection.Objects.Place(o.ID), Name: briefName(o.Name), Under: line})
	}
	return rows
}

// SeeWhere shows the maps with the list of the countries beside them, else with that of the
// objects on neither.
func (d *Desk) SeeWhere(offMap bool) { d.where("", offMap) }

// SeeLandAt shows what was made in the country in place i of the list.
func (d *Desk) SeeLandAt(i int) { d.where(d.madeLands()[i].code, false) }

// TapWhere shows what was made in the country at a pixel of a map; none is there where nothing
// here was made.
func (d *Desk) TapWhere(at image.Point, on WhereMap) {
	if code := on.Chart.Tapped(at); code != "" {
		d.where(code, false)
	}
}

// SeeMadeAt shows the object in place i of them all from the list beside the maps, to which it
// leads back.
func (d *Desk) SeeMadeAt(i int) {
	at := &d.page.Collection
	at.Among = Among{Listing: MadeIn, ID: at.Land}
	d.SeeObjectAt(i)
}

func (d *Desk) where(land string, offMap bool) {
	at := &d.page.Collection
	d.page.Subject, at.View, at.Land, at.OffMap = Collection, WhereMade, land, offMap
}

// landEntries are the countries as Find has them (FR-014).
func (d *Desk) landEntries() (all []atlas.Findable[Page]) {
	for _, l := range d.madeLands() {
		all = append(all, atlas.Findable[Page]{
			Name: l.name, Under: "Collection: " + howMany(l.count, "object") + " made there", Also: d.Outlines.Land(l.code).Names,
			Page: Page{Subject: Collection, Collection: CollectionAt{View: WhereMade, Land: l.code}},
		})
	}
	return all
}

// whereBehind says where the countries are from.
func (d *Desk) whereBehind() []string {
	all := len(d.Collection.Objects.All())
	return []string{
		fmt.Sprintf("An object has a country only where the record of its museum or the page of its photograph names one place it was made in: %d of the %d. The country a maker came from gives none. The others stand in the list Not on the map, with what is recorded.", d.onMaps(), all),
		countries.Told,
	}
}
