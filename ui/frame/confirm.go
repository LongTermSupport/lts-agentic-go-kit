package frame

import (
	"errors"
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/LongTermSupport/lts-agentic-go-kit/ui"
)

// armDelay is how long a destructive confirmation ignores keys: what was typed ahead of the
// screen (a held Enter, the rest of a paste) reaches the program at once, before this ends.
const armDelay = 300 * time.Millisecond

const (
	yesTag = "yes"
	noTag  = "no"
	// noRow is the answer that changes nothing.
	noRow = "No"
)

// ErrBadConfirm is a ConfirmSpec with no question or no action to name.
var ErrBadConfirm = errors.New("frame: a confirmation with no question or no action")

// ConfirmSpec is one yes/no: the question, and the action a yes takes, which the yes row names.
type ConfirmSpec struct {
	Question string
	// Action is what a yes does, in words that follow "Yes, ".
	Action string
	// DefaultYes starts the cursor on the yes row, for a harmless step the person came to take;
	// otherwise it starts on No.
	DefaultYes bool
	// Destructive makes the screen ignore keys until it has been up for a moment, so a key typed
	// ahead of it cannot answer a question the person has not seen.
	Destructive bool
}

type armMsg struct{}

// Confirm is a body that asks a yes/no: the question, a yes row and a No row, answered by Enter. It
// has no y or n key; the keys are the list's. Esc goes back (a no), as does q, which also leaves
// the program: a tool that sees no answer takes it as a no.
type Confirm struct {
	list  List
	guard bool
	armed bool
	// tick is Bubble Tea's timer, a field so a test can read the delay it is given.
	tick func(time.Duration, func(time.Time) tea.Msg) tea.Cmd
}

// NewConfirm is the confirmation spec, whose answer answer turns into the command that goes on.
func NewConfirm(spec ConfirmSpec, answer func(bool) tea.Cmd) (Confirm, error) {
	if spec.Question == "" || spec.Action == "" {
		return Confirm{}, ErrBadConfirm
	}
	start := 1
	if spec.DefaultYes {
		start = 0
	}
	list, err := NewList(ListSpec{
		Intro: spec.Question,
		Rows:  []string{"Yes, " + spec.Action, noRow},
		Tags:  []string{yesTag, noTag},
		Start: start,
	}, func(p ui.Picked) tea.Cmd { return answer(p.Tag == yesTag) })
	if err != nil {
		return Confirm{}, fmt.Errorf("the confirmation: %w", err)
	}
	return Confirm{list: list, guard: spec.Destructive, armed: !spec.Destructive, tick: tea.Tick}, nil
}

// Init arms a destructive confirmation after armDelay; any other starts armed.
func (c Confirm) Init() tea.Cmd {
	if !c.guard {
		return nil
	}
	return c.tick(armDelay, func(time.Time) tea.Msg { return armMsg{} })
}

// Update drops keys until armed, and gives the list everything else.
func (c Confirm) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case armMsg:
		c.armed = true
		return c, nil
	case tea.KeyPressMsg:
		if !c.armed {
			return c, nil
		}
	}
	next, cmd := c.list.Update(msg)
	list, isList := next.(List)
	if isList {
		c.list = list
	}
	return c, cmd
}

// View is the question and its two rows.
func (c Confirm) View() tea.View { return c.list.View() }
