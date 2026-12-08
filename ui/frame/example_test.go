package frame_test

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/LongTermSupport/lts-agentic-go-kit/ui"
	"github.com/LongTermSupport/lts-agentic-go-kit/ui/frame"
)

// members is the body of the example: a screen draws what it acts on and takes its own keys.
type members struct{}

func (members) Init() tea.Cmd                         { return nil }
func (m members) Update(tea.Msg) (tea.Model, tea.Cmd) { return m, nil }
func (members) View() tea.View                        { return tea.NewView("alpha  beta  gamma") }

// A tool gives the frame where the person is, what the screen shows and the keys it takes; the
// frame draws the title band, the body and the footer, and owns help and quit.
func ExampleNewScreen() {
	heading := ui.Here("Teams", "alpha").AtStep(2, 3, "Members").About("team alpha")
	screen, err := frame.NewScreen(heading, members{}, ui.Action{ID: "add", Label: "Add a member", Key: "ctrl-a"})
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, line := range strings.Split(ansi.Strip(screen.View().Content), "\n") {
		fmt.Println(strings.TrimRight(line, " "))
	}
	// Output:
	// Teams › alpha · step 2/3 Members
	// team alpha
	// ────────────────────────────────
	// alpha  beta  gamma
	//
	// Add a member   (Ctrl-A) • ? help • q quit
}
