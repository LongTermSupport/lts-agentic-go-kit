package frame

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"github.com/LongTermSupport/lts-agentic-go-kit/ui/esckey"
)

// backKey leaves the screen on top of a stack for the one below it. The frame owns it and draws
// it in the footer whenever there is a screen to go back to, so no body binds Esc for that.
var backKey = key.NewBinding(key.WithKeys("esc"), key.WithHelp("Esc", "back"))

type (
	openMsg struct{ screen Screen }
	backMsg struct{}
)

// Open is the command a body returns to put screen on top of the stack that holds it: the
// screen a row's menu is, or a question about a row.
func Open(screen Screen) tea.Cmd {
	return func() tea.Msg { return openMsg{screen: screen} }
}

// Back is the command a body returns to leave its screen, as Esc does: the screen below is
// shown again, and on the last screen the program ends.
func Back() tea.Cmd {
	return func() tea.Msg { return backMsg{} }
}

// Stack is the screens a tool has open, the last on top: a list, then the menu of one of its rows,
// then a question about that. The crumbs of each screen say where it is, Esc goes back one level
// (and leaves the program from the first), and q leaves from any depth. Only the screen on top
// is drawn and takes keys; the ones below keep their state until it is uncovered.
type Stack struct {
	screens []Screen
	width   int
}

// NewStack is a stack of the one screen first.
func NewStack(first Screen) Stack { return Stack{screens: []Screen{first}} }

// Depth is how many screens are open.
func (s Stack) Depth() int { return len(s.screens) }

func (s Stack) top() Screen { return s.screens[len(s.screens)-1] }

// Init starts what the first screen's body starts.
func (s Stack) Init() tea.Cmd { return s.screens[0].Init() }

// Update opens and leaves screens, takes the back key, gives the window size to every screen so
// each draws at it whenever it is on top, and hands every other message to the top screen.
func (s Stack) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case openMsg:
		opened := msg.screen.WithWidth(s.width)
		s.screens = append(append([]Screen{}, s.screens...), opened)
		return s, opened.Init()
	case backMsg:
		return s.back()
	case tea.KeyPressMsg:
		if !s.top().typing() && (key.Matches(msg, backKey) || esckey.Joined(msg)) {
			return s.back()
		}
	case tea.WindowSizeMsg:
		return s.resize(msg)
	}
	next, cmd := s.top().Update(msg)
	s.screens = s.withTop(next)
	return s, cmd
}

// back drops the screen on top, or ends the program when it is the last.
func (s Stack) back() (tea.Model, tea.Cmd) {
	if len(s.screens) == 1 {
		return s, tea.Quit
	}
	s.screens = append([]Screen{}, s.screens[:len(s.screens)-1]...)
	return s, nil
}

// resize gives the new size to every screen, so one uncovered later is already at it.
func (s Stack) resize(msg tea.WindowSizeMsg) (tea.Model, tea.Cmd) {
	if msg.Width > 0 {
		s.width = msg.Width
	}
	screens := make([]Screen, len(s.screens))
	cmds := make([]tea.Cmd, 0, len(s.screens))
	for i, screen := range s.screens {
		next, cmd := screen.Update(msg)
		updated, isScreen := next.(Screen)
		if !isScreen {
			updated = screen
		}
		screens[i] = updated
		cmds = append(cmds, cmd)
	}
	s.screens = screens
	return s, tea.Batch(cmds...)
}

// withTop is the screens with the top one replaced by next, which is a Screen as Update returns it.
func (s Stack) withTop(next tea.Model) []Screen {
	screens := append([]Screen{}, s.screens...)
	if updated, isScreen := next.(Screen); isScreen {
		screens[len(screens)-1] = updated
	}
	return screens
}

// View is the screen on top, its footer drawing the back key when there is a screen below.
func (s Stack) View() tea.View {
	return s.top().WithBack(len(s.screens) > 1).View()
}
