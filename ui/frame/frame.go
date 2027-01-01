// Package frame is the frame a full-screen tool shares with the others: a title band
// (the heading: breadcrumbs, the step of a wizard, what the screen acts on), the screen's own body,
// and a footer of the keys that work here. A tool passes in its heading, its body and its actions;
// the frame lays them out, wraps them to the window and owns the keys every screen has (help and
// quit). It is built on the Charm libraries (Bubble Tea, Bubbles, Lip Gloss), and its API
// carries Bubble Tea v2's own types (tea.Model, tea.View, tea.Msg): a move of those libraries to a
// new major version is a major version of this package.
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

// helpKey is the key the frame owns to open and shut the full help; no action may take it.
const helpKey = "?"

// footerSeparator sits between the entries of the footer.
const footerSeparator = " • "

// The frame's own keys. Help and quit are drawn in the footer, so neither is the only control
// surface; Ctrl+C is the terminal's convention and is not listed. The help key and the key of quit are the same wherever they are
// drawn.
var (
	openHelp = key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help"))
	shutHelp = key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "less help"))
	quit     = key.NewBinding(key.WithKeys("q"), key.WithHelp("q", "quit"))
	// interrupt ends the program from any body: the terminal is raw, so no signal comes of it.
	// The body is given the key first, to record that it was cancelled, and the run then ends
	// in tea.ErrInterrupted.
	interrupt = key.NewBinding(key.WithKeys("ctrl+c"), key.WithHelp("Ctrl+C", "interrupts"))
)

// Screen is a screen of the frame: a heading, a body that is a Bubble Tea model of its own, and
// the actions its footer lists. It asks nothing of the body but the tea.Model contract.
type Screen struct {
	heading ui.Heading
	body    tea.Model
	actions []ui.Action
	help    help.Model
	width   int
	// back is set by a Stack when a screen lies below this one: the footer then draws the back key.
	back bool
}

// NewScreen is the screen at heading, around body, whose footer lists actions. A heading that names
// no place is ui.ErrNoHeading; an action with no words or ID, or on a key that is navigation, the
// frame's (help, quit) or another's, is ui.ErrBadAction. An action with no Key is not in the
// footer, which lists keys; a key's meaning is the body's to act on.
func NewScreen(heading ui.Heading, body tea.Model, actions ...ui.Action) (Screen, error) {
	if _, err := heading.Draw(false, defaultWidth); err != nil {
		return Screen{}, fmt.Errorf("the screen's heading: %w", err)
	}
	if err := ui.CheckActions(actions, helpKey); err != nil {
		return Screen{}, fmt.Errorf("the screen's actions: %w", err)
	}
	var keyed []ui.Action
	for _, a := range actions {
		if a.Key != "" {
			keyed = append(keyed, a)
		}
	}
	return Screen{heading: heading, body: body, actions: keyed, help: help.New(), width: defaultWidth}, nil
}

// WithWidth is the screen drawn at width until the window says its own. Bubble Tea sends the window
// size from a goroutine, so a screen run where the width is known starts at it and draws no frame
// at the default one.
func (s Screen) WithWidth(width int) Screen {
	if width > 0 {
		s.width = width
	}
	return s
}

// WithBack is the screen drawing the back key in its footer when back is set. A Stack sets it for
// a screen with another below it; the key itself is the Stack's.
func (s Screen) WithBack(back bool) Screen {
	s.back = back
	return s
}

// Init starts what the body starts.
func (s Screen) Init() tea.Cmd { return s.body.Init() }

// Update takes the window's size, Ctrl+C, and the keys of help and quit; the body gets every other
// message, and the window size as well.
func (s Screen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if msg.Width > 0 {
			s.width = msg.Width
		}
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, interrupt):
			// The body's own command is dropped: the program is ending.
			s.body, _ = s.body.Update(msg)
			return s, tea.Interrupt
		case s.typing():
			// every key is the body's text
		case key.Matches(msg, quit):
			return s, tea.Quit
		case key.Matches(msg, openHelp):
			s.help.ShowAll = !s.help.ShowAll
			return s, nil
		}
	}
	var cmd tea.Cmd
	s.body, cmd = s.body.Update(msg)
	return s, cmd
}

// typing is whether the body is taking text: a body with a Typing method that says so gets every
// key, the frame's own q and ? and a Stack's Esc included, until it says it is done; Ctrl+C
// reaches it too, and then ends the program.
func (s Screen) typing() bool {
	typer, isTyper := s.body.(interface{ Typing() bool })
	return isTyper && typer.Typing()
}

// View is the heading, the body and the footer, each wrapped to the window, never cut.
func (s Screen) View() tea.View {
	band, err := s.heading.Draw(true, s.width)
	if err != nil {
		return tea.NewView(err.Error())
	}
	inner := s.body.View()
	view := tea.NewView(band + "\n" + inner.Content + "\n\n" + s.footer())
	if inner.Cursor != nil {
		below := *inner.Cursor
		below.Y += strings.Count(band, "\n") + 1
		view.Cursor = &below
	}
	return view
}

// footer lists the keys that work here: the screen's actions, then back (when a Stack has a screen
// below), help and quit. Open, the help lists each on a line of its own.
func (s Screen) footer() string {
	toggle := openHelp
	if s.help.ShowAll {
		toggle = shutHelp
	}
	own := []key.Binding{toggle, quit}
	if s.back {
		own = []key.Binding{backKey, toggle, quit}
	}
	if s.help.ShowAll {
		lines := make([]string, 0, len(s.actions)+1)
		for _, a := range s.actions {
			lines = append(lines, a.Line())
		}
		lines = append(lines, s.help.FullHelpView([][]key.Binding{own}))
		return ansi.Wrap(strings.Join(lines, "\n"), s.width, "")
	}
	parts := make([]string, 0, len(s.actions)+1)
	for _, a := range s.actions {
		parts = append(parts, a.Line())
	}
	parts = append(parts, s.help.ShortHelpView(own))
	return ansi.Wrap(strings.Join(parts, footerSeparator), s.width, "")
}
