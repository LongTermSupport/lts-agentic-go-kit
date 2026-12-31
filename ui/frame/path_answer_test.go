package frame

import (
	"slices"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// Only the Enter that accepts a path answers it: a resize reaches every screen of the stack and
// must not run the answer again, while a path accepted again is a new answer.
func TestAPathIsAnsweredOncePerAccept(t *testing.T) {
	s, got := pathStack(t, "/srv")
	s = pressed(t, s, enterPress, tea.WindowSizeMsg{Width: 80, Height: 24}, tea.KeyPressMsg{Code: 'x', Text: "x"})
	got.only(t, "/srv")
	pressed(t, s, enterPress)
	if want := []string{"/srv", "/srvx"}; !slices.Equal(got.got, want) {
		t.Fatalf("answers %q, want %q", got.got, want)
	}
}
