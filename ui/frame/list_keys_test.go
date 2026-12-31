package frame

import (
	"errors"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/ui"
)

// A key that would mean two things on one row is refused, not won by whichever is looked at first.
func TestAListKeyThatMeansTwoThingsIsRefused(t *testing.T) {
	act := func(id, key string) []ui.Action { return []ui.Action{{ID: id, Label: id, Key: key}} }
	bad := map[string]ListSpec{
		"a menu key the screen has": {
			Heading: ui.Here("Sessions"), Rows: []string{"a"},
			Actions: act("new", "ctrl-n"),
			Menus:   []ui.Menu{{Title: "a", Actions: act("next", "ctrl-n")}},
		},
		"the filter key as an action": {
			Heading: ui.Here("Sessions"), Rows: []string{"a"}, Filter: true,
			Actions: act("find", "/"),
		},
		"the filter key in a menu": {
			Heading: ui.Here("Sessions"), Rows: []string{"a"}, Filter: true,
			Menus: []ui.Menu{{Title: "a", Actions: act("find", "/")}},
		},
	}
	for name, spec := range bad {
		if _, err := NewList(spec, (&answers{}).pick); !errors.Is(err, ErrBadList) {
			t.Errorf("%s: err %v", name, err)
		}
	}
}
