package sources

import (
	"cmp"
	"fmt"
	"image"
	"maps"
	"slices"
	"strings"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/infrastructure/freepicture"
	"remarkablepro-common/infrastructure/sources"

	"chronarium/internal/infrastructure/packed"
)

// Shots are the photographs of the objects, those of the kinds that have none, then the portraits
// of the people.
func Shots(all packed.All) (out []sources.Shot) {
	for _, o := range all.Collection.Objects.All() {
		if o.Picture != nil {
			out = append(out, sources.Shot{Key: o.ID, Picture: *o.Picture})
		}
	}
	for _, k := range all.Collection.Kinds.All() {
		if k.Picture != nil {
			out = append(out, sources.Shot{Key: k.Photograph(), Picture: *k.Picture})
		}
	}
	for _, p := range all.People.People.All() {
		if p.Portrait == nil {
			continue
		}
		s := sources.Shot{Key: p.ID, Picture: p.Portrait.Picture}
		if c := p.Portrait.Part; c != nil {
			s.Part = image.Rect(c[0], c[1], c[2], c[3])
		}
		out = append(out, s)
	}
	return out
}

const (
	creditsHead = `# Sources of what is built in

` + "`cmd/packchronarium`" + ` writes this file from the lists built into Chronarium, so the two always
agree. [NOTICE.md](NOTICE.md) says what each licence covers.

## Photographs

Each is made smaller and is otherwise unchanged; one marked "cropped" shows a part of the picture
alone. Each is linked to the page that publishes it and to its licence. A picture in the
public domain has no licence to link: its page says why it is free. An object or a person that is
not listed has no photograph here. A kind of clock is listed where no object of it is held: its
photograph is of the kind itself.

| What | Picture | Maker | Licence |
|---|---|---|---|
`
	articlesHead = `
## Articles

The words are whole sentences of these articles of the English Wikipedia, under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/), each from the revision
linked.

`
	pagesHead = `
## Other pages

Whole sentences and figures.

| Page | Licence |
|---|---|
`
	recordsHead = `
## Records and constructions

- What an object is made of, its size, its maker and its date are as the record of its museum has
  them. The page of each photograph above leads to that record or tells of it.
- The proportions of the eight mechanisms that move follow F. J. Britten, The Watch and Clock
  Makers' Handbook, Dictionary and Guide, 1896, which is in the public domain.
- The country each object is counted under on the map is the one its record names, as it is today; for
  a few it is from the page of its photograph. One with no single country is on no map.
- The outlines of the countries are from [Natural Earth](https://www.naturalearthdata.com/)
  5.1.2 at 1:50 million, in the public domain, with Crimea drawn as part of Ukraine.
- The record in the laboratory of how far UTC(NIST) is from UTC is from
  [NIST's archives](https://www.nist.gov/pml/time-and-frequency-division/time-services/utc-utc-nist-correlation),
  in the public domain. It has a point every 10 days.
- The leap seconds are those of the
  [list of the IERS](https://data.iana.org/time-zones/tzdb/leap-seconds.list), in the public domain.
`
	cropped = ", cropped"
)

// linked is a name with where it leads; the name alone where that is nowhere.
func linked(name, address string) string {
	if address == "" {
		return freepicture.Cell(name)
	}
	return fmt.Sprintf("[%s](%s)", freepicture.Cell(name), address)
}

// Credits are the sources of everything built in with whoever made the photographs, as
// SOURCES.md says it.
func Credits(all packed.All) string {
	names := map[string]string{}
	for _, o := range all.Collection.Objects.All() {
		names[o.ID] = o.Name
	}
	for _, k := range all.Collection.Kinds.All() {
		if k.Picture != nil {
			names[k.Photograph()] = k.Name + ": " + k.Shows
		}
	}
	for _, p := range all.People.People.All() {
		names[p.ID] = p.Name
	}
	var out strings.Builder
	out.WriteString(creditsHead)
	for _, s := range Shots(all) {
		licence := linked(s.Licence, s.LicenceAddress)
		if !s.Part.Empty() {
			licence += cropped
		}
		fmt.Fprintf(&out, "| %s | %s | %s | %s |\n", freepicture.Cell(names[s.Key]), linked(s.File, s.Address), freepicture.Cell(s.Maker), licence)
	}
	out.WriteString(articlesHead)
	seen := map[cited.Source]bool{}
	for _, w := range Words(all) {
		seen[w.From] = true
	}
	var others []cited.Source
	for _, s := range slices.SortedFunc(maps.Keys(seen), func(a, b cited.Source) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.Address, b.Address))
	}) {
		if title, ok := strings.CutPrefix(s.Name, cited.FromWiki); ok {
			fmt.Fprintf(&out, "- %s\n", linked(title, s.Address))
		} else {
			others = append(others, s)
		}
	}
	out.WriteString(pagesHead)
	for _, s := range others {
		at, _ := freepicture.Licence(s.Licence)
		fmt.Fprintf(&out, "| %s | %s |\n", linked(s.Name, s.Address), linked(s.Licence, at))
	}
	out.WriteString(recordsHead)
	return out.String()
}
