package frame

import (
	"context"
	"errors"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"github.com/LongTermSupport/lts-agentic-go-kit/ui/esckey"
	"github.com/LongTermSupport/lts-agentic-go-kit/ui/pathinput"
)

// ErrNotHosted is a path line whose spec draws its own heading and hint, which the screen's band
// and footer would repeat.
var ErrNotHosted = errors.New("frame: a path line whose spec is not Hosted")

// Path is a body that asks for an absolute path with ui/pathinput's line: Tab completes a
// directory, the suggestions are listed under the line, and Enter answers with the path once it
// starts with a slash. Esc, or an Esc joined to the next key, goes back rather than ending the
// program as the line does on its own.
type Path struct {
	line   pathinput.Model
	answer func(string) tea.Cmd
}

// NewPath is the path line for spec, which must set Hosted; ctx bounds every directory listing, and
// answer turns the path into the command that goes on.
func NewPath(ctx context.Context, spec pathinput.Spec, answer func(string) tea.Cmd) (Path, error) {
	if !spec.Hosted {
		return Path{}, ErrNotHosted
	}
	return Path{line: pathinput.New(ctx, spec), answer: answer}, nil
}

// Typing is true: the line takes every key as text, Ctrl+C apart, which ends the program.
func (p Path) Typing() bool { return true }

// Init starts what the line starts.
func (p Path) Init() tea.Cmd { return p.line.Init() }

// Update gives the line its messages, but takes Esc for back and the path it answers with for the
// answer, so the line never ends the program from inside a stack.
func (p Path) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if k, isKey := msg.(tea.KeyPressMsg); isKey && (key.Matches(k, backKey) || esckey.Joined(k)) {
		return p, Back()
	}
	next, cmd := p.line.Update(msg)
	line, isLine := next.(pathinput.Model)
	if !isLine {
		return p, cmd
	}
	p.line = line
	if path, err := line.Result(); err == nil {
		p.line = line.Unanswered()
		return p, p.answer(path)
	}
	return p, cmd
}

// View is the line as it draws itself, the cursor included.
func (p Path) View() tea.View { return p.line.View() }
