package application

import (
	"slices"
	"strings"

	"chronarium/internal/domain/collection"
)

// Where a photograph stands that somebody shared with everyone, not a museum: how its page's
// address starts and how a source of words from there does.
const (
	commons      = "Wikimedia Commons"
	onCommons    = "https://commons.wikimedia.org/"
	fromUploader = commons + ": "
)

// objectSource is what one source gives a page.
type objectSource struct {
	of   []string
	from string
}

// objectCredit names whoever gives an object's words, its record and its photograph with their
// licences, each once (FR-003).
func objectCredit(o *collection.Object) string {
	var all []objectSource
	add := func(what, who, licence string) {
		if licence != "" {
			who += ", " + licence
		}
		if i := slices.IndexFunc(all, func(c objectSource) bool { return c.from == who }); i >= 0 {
			all[i].of = append(all[i].of, what)
			return
		}
		all = append(all, objectSource{[]string{what}, who})
	}
	shared := strings.HasPrefix(o.Page, onCommons)
	if o.Words != nil {
		who := o.Words.From.Name
		if name, ok := strings.CutPrefix(who, fromUploader); ok {
			who = name + ", " + commons
		}
		add("words", who, o.Words.From.Licence)
	}
	if shared {
		add("record", commons, o.Record)
	} else {
		add("record", o.Museum, o.Record)
	}
	if o.Picture != nil {
		who := o.Picture.Maker
		if shared {
			who += ", " + commons
		}
		add("photograph", who, o.Picture.Licence)
	}
	var out []string
	for _, c := range all {
		what := inARow(c.of)
		out = append(out, strings.ToUpper(what[:1])+what[1:]+": "+c.from+".")
	}
	return strings.Join(out, " ")
}
