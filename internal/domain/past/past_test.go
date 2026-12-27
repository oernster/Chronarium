package past

import "testing"

// FR-042: a moment is found by its ID, by a kind of clock and by a person.
func TestTheLine(t *testing.T) {
	t.Parallel()
	l := New([]Moment{{ID: "tower", People: []string{"su-song"}}, {ID: "shortt", Kinds: []string{"free"}}})
	if l.One("tower") == nil || l.One("none") != nil {
		t.Error("the wrong moment is held")
	}
	if got := l.OfKind("free"); len(got) != 1 || got[0].ID != "shortt" {
		t.Errorf("a kind's moments are %v", got)
	}
	if got := l.OfPerson("su-song"); len(got) != 1 || got[0].ID != "tower" {
		t.Errorf("a person's moments are %v", got)
	}
}
