// Package frame is the frame every full-screen tool of the kit's consumers shares: a title band
// (the heading: breadcrumbs, the step of a wizard, what the screen acts on), the screen's own body,
// and a footer of the keys that work here. A tool passes in its heading, its body and its actions;
// the frame lays them out, wraps them to the window and owns the keys every screen has (help and
// quit). It is built on the vendored Charm libraries (Bubble Tea, Bubbles, Lip Gloss).
package frame

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/LongTermSupport/lts-agentic-go-kit/ui"
)

// defaultWidth is the width drawn to until the window says its own.
const defaultWidth = 80

// helpKey is the key that opens and shuts the full help; the frame owns it.
const helpKey = "?"

// quit is the one action every screen has. Its key is drawn in the footer, so it is never the only
// control surface (InteractiveScripts.md rule 14).
var quit = key.NewBinding(key.WithKeys("q"), key.WithHelp("q", "quit"))

// Screen is a screen of the frame: a heading, a body that is a Bubble Tea model of its own, and
// the actions its footer lists. It asks nothing of the body but the tea.Model contract.
type Screen struct {
	heading ui.Heading
	body    tea.Model
	actions []key.Binding
	help    help.Model
	width   int
}

// NewScreen is the screen at heading, around body, whose footer lists actions. A heading that names
// no place is ui.ErrNoHeading; an action with no words or ID, one on a key that is navigation, is
// the frame's (help, quit) or is another's, is ui.ErrBadAction. An action with no Key is not in the
// footer, which lists keys.
func NewScreen(heading ui.Heading, body tea.Model, actions ...ui.Action) (Screen, error) {
	if _, err := heading.Draw(false, defaultWidth); err != nil {
		return Screen{}, fmt.Errorf("the screen's heading: %w", err)
	}
	if err := ui.CheckActions(actions, helpKey); err != nil {
		return Screen{}, fmt.Errorf("the screen's actions: %w", err)
	}
	var bindings []key.Binding
	for _, a := range actions {
		if a.Key != "" {
			bindings = append(bindings, binding(a))
		}
	}
	return Screen{heading: heading, body: body, actions: bindings, help: help.New(), width: defaultWidth}, nil
}

// binding is the footer entry of an action: its key as a person reads it, and its words.
func binding(a ui.Action) key.Binding {
	return key.NewBinding(key.WithKeys(strings.ReplaceAll(a.Key, "-", "+")), key.WithHelp(ui.KeyName(a.Key), a.Label))
}

// Init starts what the body starts.
func (s Screen) Init() tea.Cmd { return s.body.Init() }

// Update takes the window's size, and the keys of help and quit; the body gets every other
// message, and the window size as well.
func (s Screen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if msg.Width > 0 {
			s.width = msg.Width
		}
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, quit):
			return s, tea.Quit
		case msg.String() == helpKey:
			s.help.ShowAll = !s.help.ShowAll
			return s, nil
		}
	}
	var cmd tea.Cmd
	s.body, cmd = s.body.Update(msg)
	return s, cmd
}

// View is the heading, the body and the footer, each wrapped to the window, never cut.
func (s Screen) View() tea.View {
	band, err := s.heading.Draw(true, s.width)
	if err != nil {
		return tea.NewView(err.Error())
	}
	return tea.NewView(band + "\n" + s.body.View().Content + "\n\n" + s.footer())
}

// footer lists the keys that work here: the screen's actions, then help and quit. Open, the help
// lists each on a line of its own.
func (s Screen) footer() string {
	toggle := key.NewBinding(key.WithKeys(helpKey), key.WithHelp(helpKey, "help"))
	if s.help.ShowAll {
		toggle = key.NewBinding(key.WithKeys(helpKey), key.WithHelp(helpKey, "less help"))
	}
	all := append(append([]key.Binding{}, s.actions...), toggle, quit)
	if s.help.ShowAll {
		return ansi.Wrap(s.help.FullHelpView([][]key.Binding{all}), s.width, "")
	}
	return ansi.Wrap(s.help.ShortHelpView(all), s.width, "")
}
