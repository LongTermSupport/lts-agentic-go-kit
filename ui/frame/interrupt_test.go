package frame

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/LongTermSupport/lts-agentic-go-kit/ui"
)

// typingStub is a body that is taking text.
type typingStub struct{ *body }

func (typingStub) Typing() bool { return true }

// The terminal is raw, so Ctrl+C arrives as a key and nothing else ends the program on it.
func TestCtrlCQuitsWhateverTheScreenIsDoing(t *testing.T) {
	press := tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
	typing, err := NewScreen(ui.Here("Teams"), typingStub{&body{}})
	if err != nil {
		t.Fatal(err)
	}
	for name, s := range map[string]Screen{"idle": screen(t, &body{}, ui.Here("Teams")), "typing": typing} {
		_, cmd := NewStack(s).Update(press)
		if cmd == nil {
			t.Fatalf("%s: ctrl+c made no command", name)
		}
		if _, quits := cmd().(tea.QuitMsg); !quits {
			t.Fatalf("%s: ctrl+c did not quit", name)
		}
	}
}
