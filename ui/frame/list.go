package frame

import (
	"errors"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/LongTermSupport/lts-agentic-go-kit/ui"
)

// The list's own keys. Every other key a list answers is the Key of a ui.Action, listed in words on
// the screen or in the menu of the row it acts on.
var (
	upKey   = key.NewBinding(key.WithKeys("up"), key.WithHelp("↑", "up"))
	downKey = key.NewBinding(key.WithKeys("down"), key.WithHelp("↓", "down"))
	pickKey = key.NewBinding(key.WithKeys("enter"), key.WithHelp("Enter", "choose"))
)

const (
	// listHint tells the keys the list itself owns.
	listHint = "↑/↓ move • Enter choose"
	// cursorMark and noMark begin the row under the cursor and every other row.
	cursorMark = "> "
	noMark     = "  "
	// menuBack is the last row of every row menu.
	menuBack = "Back to the list"
)

// ErrBadList is a ListSpec that cannot be drawn or answered: no rows, tags or menus that do not pair
// up with the rows, or actions that fail ui.CheckActions.
var ErrBadList = errors.New("frame: a list that cannot be drawn")

// ListSpec is one list: the rows to choose among, what Enter on a row offers, and the actions of
// the screen. It carries the same words as ui.PickSpec, so a tool can swap fzf for the frame.
type ListSpec struct {
	// Heading is where the list is; a row's menu is a screen one crumb deeper.
	Heading ui.Heading
	// Intro is text drawn above the rows.
	Intro string
	Rows  []string
	// Tags, when set, is one hidden tag per row, handed back with the choice.
	Tags []string
	// Menus, when set, is one menu per row: Enter on a row opens its menu as a screen, and a key of
	// the menu pressed on the row chooses that action there. A row whose Menu has no actions has
	// no menu: Enter chooses the row.
	Menus []ui.Menu
	// Actions are the screen's own choices; a key of one pressed in the list chooses it.
	Actions []ui.Action
}

// List is a body: rows with a cursor, answered as a ui.Picked (the row, its tag, and the ID of the
// action chosen, "" when Enter chose a row with no menu).
type List struct {
	spec    ListSpec
	pick    func(ui.Picked) tea.Cmd
	menus   []Screen
	cursor  int
	width   int
	hasMenu bool
}

// NewList is the list spec, whose answers pick turns into the command that goes on from them (it
// ends the program, or opens the next screen, and may return Back to leave a menu).
func NewList(spec ListSpec, pick func(ui.Picked) tea.Cmd) (List, error) {
	if err := checkList(spec); err != nil {
		return List{}, err
	}
	l := List{spec: spec, pick: pick, width: defaultWidth}
	for i := range spec.Menus {
		if len(spec.Menus[i].Actions) == 0 {
			l.menus = append(l.menus, Screen{})
			continue
		}
		menu, err := l.menuScreen(i)
		if err != nil {
			return List{}, err
		}
		l.menus = append(l.menus, menu)
		l.hasMenu = true
	}
	return l, nil
}

func checkList(spec ListSpec) error {
	switch {
	case len(spec.Rows) == 0:
		return fmt.Errorf("%w: no rows", ErrBadList)
	case len(spec.Tags) != 0 && len(spec.Tags) != len(spec.Rows):
		return fmt.Errorf("%w: %d tags for %d rows", ErrBadList, len(spec.Tags), len(spec.Rows))
	case len(spec.Menus) != 0 && len(spec.Menus) != len(spec.Rows):
		return fmt.Errorf("%w: %d menus for %d rows", ErrBadList, len(spec.Menus), len(spec.Rows))
	}
	if err := ui.CheckActions(spec.Actions, helpKey); err != nil {
		return fmt.Errorf("%w: the screen's actions: %w", ErrBadList, err)
	}
	for i, m := range spec.Menus {
		if err := ui.CheckActions(m.Actions, helpKey); err != nil {
			return fmt.Errorf("%w: the menu of row %d: %w", ErrBadList, i+1, err)
		}
	}
	return nil
}

// menuScreen is the screen Enter on row i opens: the menu's actions, then the way back.
func (l List) menuScreen(i int) (Screen, error) {
	m := l.spec.Menus[i]
	heading := m.Heading
	if len(heading.Crumbs) == 0 {
		heading = l.spec.Heading.Push(m.Title)
	}
	rows := make([]string, 0, len(m.Actions)+1)
	tags := make([]string, 0, len(m.Actions)+1)
	for _, a := range m.Actions {
		rows = append(rows, a.Line())
		tags = append(tags, a.ID)
	}
	rows, tags = append(rows, menuBack), append(tags, "")
	row, tag := l.spec.Rows[i], l.tag(i)
	body, err := NewList(ListSpec{Heading: heading, Intro: m.Header, Rows: rows, Tags: tags},
		func(chosen ui.Picked) tea.Cmd {
			if chosen.Tag == "" {
				return Back()
			}
			return l.pick(ui.Picked{Row: row, Tag: tag, Action: chosen.Tag})
		})
	if err != nil {
		return Screen{}, fmt.Errorf("the menu of row %d: %w", i+1, err)
	}
	return NewScreen(heading, body)
}

func (l List) tag(i int) string {
	if len(l.spec.Tags) == 0 {
		return ""
	}
	return l.spec.Tags[i]
}

// Init starts nothing.
func (l List) Init() tea.Cmd { return nil }

// Update moves the cursor, and answers on Enter or on the key of an action.
func (l List) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if msg.Width > 0 {
			l.width = msg.Width
		}
	case tea.KeyPressMsg:
		return l.press(msg)
	}
	return l, nil
}

func (l List) press(k tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(k, upKey):
		l.cursor = max(l.cursor-1, 0)
	case key.Matches(k, downKey):
		l.cursor = min(l.cursor+1, len(l.spec.Rows)-1)
	case key.Matches(k, pickKey):
		return l, l.choose()
	default:
		if id, found := l.actionOf(k); found {
			return l, l.pick(l.picked(id))
		}
	}
	return l, nil
}

// choose is Enter: the row's menu when it has one, else the row.
func (l List) choose() tea.Cmd {
	if l.hasMenu && len(l.spec.Menus[l.cursor].Actions) != 0 {
		return Open(l.menus[l.cursor])
	}
	return l.pick(l.picked(""))
}

func (l List) picked(action string) ui.Picked {
	return ui.Picked{Row: l.spec.Rows[l.cursor], Tag: l.tag(l.cursor), Action: action}
}

// actionOf is the action of the screen, or of the menu of the row under the cursor, whose key k is.
func (l List) actionOf(k tea.KeyPressMsg) (string, bool) {
	actions := l.spec.Actions
	if len(l.spec.Menus) != 0 {
		actions = append(append([]ui.Action{}, actions...), l.spec.Menus[l.cursor].Actions...)
	}
	for _, a := range actions {
		if a.Key != "" && k.String() == strings.ReplaceAll(a.Key, "-", "+") {
			return a.ID, true
		}
	}
	return "", false
}

// View is the intro, the rows with the cursor on one, and the keys the list owns; every line is
// wrapped to the window, a row's own lines indented beneath its mark.
func (l List) View() tea.View {
	var lines []string
	if l.spec.Intro != "" {
		lines = append(lines, ansi.Wrap(l.spec.Intro, l.width, ""), "")
	}
	room := max(l.width-len(noMark), 1)
	for i, row := range l.spec.Rows {
		mark := noMark
		if i == l.cursor {
			mark = cursorMark
		}
		wrapped := strings.ReplaceAll(ansi.Wrap(row, room, ""), "\n", "\n"+noMark)
		lines = append(lines, mark+wrapped)
	}
	lines = append(lines, "", ansi.Wrap(listHint, l.width, ""))
	return tea.NewView(strings.Join(lines, "\n"))
}
