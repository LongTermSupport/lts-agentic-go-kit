package frame

import (
	"errors"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/LongTermSupport/lts-agentic-go-kit/ui"
	"github.com/LongTermSupport/lts-agentic-go-kit/ui/esckey"
)

// The line's own keys.
var (
	acceptKey = key.NewBinding(key.WithKeys("enter"), key.WithHelp("Enter", "accept"))
	wipeKey   = key.NewBinding(key.WithKeys("ctrl+u"), key.WithHelp("Ctrl+U", "clear the line"))
	wordKey   = key.NewBinding(key.WithKeys("ctrl+w"), key.WithHelp("Ctrl+W", "erase a word"))
)

const (
	// lineHint tells the keys the line owns.
	lineHint = "Enter accept • Esc back • Backspace erase • Ctrl+U clear • Ctrl+W erase a word"
	// secretMark stands for a character of a secret line.
	secretMark = "•"
	// lineCaret marks where typing goes.
	lineCaret = "_"
)

// ErrBadLine is a LineSpec with no prompt.
var ErrBadLine = errors.New("frame: a line with no prompt")

// LineSpec is one line of text to ask for.
type LineSpec struct {
	// Prompt says what is asked, above the line.
	Prompt string
	// Value is what the line starts with.
	Value string
	// Secret shows the line as dots, for a password.
	Secret bool
	// Check, when set, judges the line on Enter: its error is shown under the line and the line is
	// kept for the person to mend.
	Check func(string) error
}

// Line is a body that asks for one line of text, typed and pasted at the end of the line (no
// cursor moves inside it). Every key but Ctrl+C is text for it, so the frame's q and ? are typed; Esc, or an
// Esc joined to the next key, goes back.
type Line struct {
	spec      LineSpec
	text      []ui.Cluster
	complaint string
	answer    func(string) tea.Cmd
	width     int
}

// NewLine is the line spec, whose answers answer turns into the command that goes on.
func NewLine(spec LineSpec, answer func(string) tea.Cmd) (Line, error) {
	if strings.TrimSpace(spec.Prompt) == "" {
		return Line{}, ErrBadLine
	}
	return Line{spec: spec, text: ui.Clusters(spec.Value), answer: answer, width: defaultWidth}, nil
}

// Typing is true: the line takes every key as text, Ctrl+C apart, which ends the program.
func (l Line) Typing() bool { return true }

// Init starts nothing.
func (l Line) Init() tea.Cmd { return nil }

// Update edits the line, answers on Enter once the check allows it, and goes back on Esc.
func (l Line) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if msg.Width > 0 {
			l.width = msg.Width
		}
	case tea.PasteMsg:
		l.complaint = ""
		l.text = ui.Clusters(l.value() + msg.Content)
	case tea.KeyPressMsg:
		return l.press(msg)
	}
	return l, nil
}

func (l Line) press(k tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(k, backKey), esckey.Joined(k):
		return l, Back()
	case key.Matches(k, acceptKey):
		return l.accept()
	}
	l.complaint = ""
	switch {
	case key.Matches(k, eraseKey):
		l.text = l.text[:max(len(l.text)-1, 0)]
	case key.Matches(k, wipeKey):
		l.text = nil
	case key.Matches(k, wordKey):
		l.text = ui.Clusters(l.withoutLastWord())
	default:
		l.text = ui.Clusters(l.value() + k.Text)
	}
	return l, nil
}

// withoutLastWord is the line less its last word and the spaces after it, the spaces before kept.
func (l Line) withoutLastWord() string {
	trimmed := strings.TrimRight(l.value(), " ")
	return trimmed[:strings.LastIndex(trimmed, " ")+1]
}

// value is the text of the line.
func (l Line) value() string {
	var b strings.Builder
	for _, c := range l.text {
		b.WriteString(c.Text)
	}
	return b.String()
}

// accept answers with the line, or shows why the check refused it.
func (l Line) accept() (tea.Model, tea.Cmd) {
	value := l.value()
	if l.spec.Check != nil {
		if err := l.spec.Check(value); err != nil {
			l.complaint = err.Error()
			return l, nil
		}
	}
	return l, l.answer(value)
}

// shown is the line as drawn: the text, or a mark for each character of a secret.
func (l Line) shown() string {
	if l.spec.Secret {
		return strings.Repeat(secretMark, len(l.text))
	}
	return l.value()
}

// View is the prompt, the line, the complaint when there is one, and the keys.
func (l Line) View() tea.View {
	lines := []string{ansi.Wrap(l.spec.Prompt, l.width, ""), ansi.Wrap(l.shown()+lineCaret, l.width, "")}
	if l.complaint != "" {
		lines = append(lines, ansi.Wrap(l.complaint, l.width, ""))
	}
	lines = append(lines, "", ansi.Wrap(lineHint, l.width, ""))
	return tea.NewView(strings.Join(lines, "\n"))
}

// typingBody is a body that takes every key as text (Ctrl+C apart), whatever it is.
type typingBody struct{ tea.Model }

// Typing marks body as taking text, so the frame's q and ? and a Stack's Esc reach it: for a body
// of another package that is a line editor, such as ui/pathinput's Model. A body that ends its
// own program on Esc still does, for the whole Stack.
func Typing(body tea.Model) tea.Model { return typingBody{body} }

// Typing is true.
func (typingBody) Typing() bool { return true }

// Update gives msg to the body and keeps its next state marked.
func (t typingBody) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	next, cmd := t.Model.Update(msg)
	return typingBody{next}, cmd
}
