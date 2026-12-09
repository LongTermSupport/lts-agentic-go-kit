package frame

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/LongTermSupport/lts-agentic-go-kit/ui"
)

// replies collects what a confirmation was answered with.
type replies struct{ got []bool }

func (r *replies) answer(yes bool) tea.Cmd {
	r.got = append(r.got, yes)
	return nil
}

func confirmStack(t *testing.T, spec ConfirmSpec) (Stack, *replies) {
	t.Helper()
	got := &replies{}
	c, err := NewConfirm(spec, got.answer)
	if err != nil {
		t.Fatal(err)
	}
	sc, err := NewScreen(ui.Here("Sessions", "alpha"), c)
	if err != nil {
		t.Fatal(err)
	}
	return NewStack(sc), got
}

func dropSpec() ConfirmSpec {
	return ConfirmSpec{Question: "Drop session alpha?", Action: "drop it"}
}

func TestAConfirmationShowsTheQuestionAndStartsOnNo(t *testing.T) {
	s, got := confirmStack(t, dropSpec())
	view := stackView(s)
	if !strings.Contains(view, "Drop session alpha?") || !strings.Contains(view, "  Yes, drop it") || !strings.Contains(view, "> No") {
		t.Fatalf("view:\n%s", view)
	}
	pressed(t, s, enterPress)
	if len(got.got) != 1 || got.got[0] {
		t.Fatalf("answers %v, want a no", got.got)
	}
}

func TestMovingUpToYesAndEnterAnswersYes(t *testing.T) {
	s, got := confirmStack(t, dropSpec())
	pressed(t, s, upPress, enterPress)
	if len(got.got) != 1 || !got.got[0] {
		t.Fatalf("answers %v, want a yes", got.got)
	}
}

func TestADefaultYesStartsOnYes(t *testing.T) {
	spec := dropSpec()
	spec.DefaultYes = true
	s, got := confirmStack(t, spec)
	if !strings.Contains(stackView(s), "> Yes, drop it") {
		t.Fatalf("view:\n%s", stackView(s))
	}
	pressed(t, s, enterPress)
	if len(got.got) != 1 || !got.got[0] {
		t.Fatalf("answers %v, want a yes", got.got)
	}
}

func TestNoYOrNKeyAnswers(t *testing.T) {
	s, got := confirmStack(t, dropSpec())
	pressed(t, s, tea.KeyPressMsg{Code: 'y', Text: "y"}, tea.KeyPressMsg{Code: 'n', Text: "n"})
	if len(got.got) != 0 {
		t.Fatalf("answers %v", got.got)
	}
}

func TestADestructiveConfirmationIgnoresKeysTypedAheadUntilArmed(t *testing.T) {
	spec := dropSpec()
	spec.Destructive = true
	s, got := confirmStack(t, spec)
	cmd := s.Init()
	if cmd == nil {
		t.Fatal("a destructive confirmation arms itself after a moment")
	}
	s = pressed(t, s, upPress, enterPress)
	if len(got.got) != 0 || !strings.Contains(stackView(s), "> No") {
		t.Fatalf("keys typed ahead moved or answered: %v\n%s", got.got, stackView(s))
	}
	s = pressed(t, s, cmd(), upPress, enterPress)
	if len(got.got) != 1 || !got.got[0] {
		t.Fatalf("answers %v, want a yes once armed", got.got)
	}
	_ = s
}

// The arming tick is asked for a real wait: a delay near zero would arm the confirmation before
// the keys typed ahead had been dropped. The bound is a literal, since one taken from armDelay
// would shrink with it.
func TestTheArmingTickIsAskedForARealWait(t *testing.T) {
	spec := dropSpec()
	spec.Destructive = true
	c, err := NewConfirm(spec, (&replies{}).answer)
	if err != nil {
		t.Fatal(err)
	}
	var asked time.Duration
	c.tick = func(d time.Duration, _ func(time.Time) tea.Msg) tea.Cmd {
		asked = d
		return func() tea.Msg { return nil }
	}
	if c.Init() == nil {
		t.Fatal("a destructive confirmation arms itself after a moment")
	}
	if asked < 100*time.Millisecond {
		t.Fatalf("the arming tick was asked to wait %v", asked)
	}
}

func TestAConfirmationThatIsNotDestructiveStartsNothing(t *testing.T) {
	s, _ := confirmStack(t, dropSpec())
	if s.Init() != nil {
		t.Fatal("this confirmation arms at once")
	}
}

func TestAConfirmationNeedsAQuestionAndAnAction(t *testing.T) {
	for _, spec := range []ConfirmSpec{{Action: "drop it"}, {Question: "Drop?"}} {
		if _, err := NewConfirm(spec, (&replies{}).answer); !errors.Is(err, ErrBadConfirm) {
			t.Errorf("%+v: err %v", spec, err)
		}
	}
}

func TestTheListCursorMustStartOnARow(t *testing.T) {
	for _, start := range []int{-1, 1} {
		spec := ListSpec{Rows: []string{"a"}, Start: start}
		if _, err := NewList(spec, (&answers{}).pick); !errors.Is(err, ErrBadList) {
			t.Errorf("start %d: err %v", start, err)
		}
	}
}
