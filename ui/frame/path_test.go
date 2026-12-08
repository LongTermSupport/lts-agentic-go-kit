package frame

import (
	"context"
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/LongTermSupport/lts-agentic-go-kit/ui"
	"github.com/LongTermSupport/lts-agentic-go-kit/ui/pathinput"
)

func noListing(context.Context, string) (pathinput.Listing, error) {
	return pathinput.Listing{}, nil
}

func pathStack(t *testing.T, value string) (Stack, *lines) {
	t.Helper()
	got := &lines{}
	p, err := NewPath(context.Background(), pathinput.Spec{Hosted: true, Plain: true, Prompt: "Path: ", Value: value, List: noListing}, got.answer)
	if err != nil {
		t.Fatal(err)
	}
	sc, err := NewScreen(ui.Here("Sessions", "path"), p)
	if err != nil {
		t.Fatal(err)
	}
	return pressed(t, stackOf(t, &body{}, "Sessions"), open(sc)), got
}

func TestAHostedPathLineDrawsNoHeadingOfItsOwn(t *testing.T) {
	s, got := pathStack(t, "/srv")
	view := stackView(s)
	if strings.Count(view, "Sessions › path") != 1 || !strings.Contains(view, "Path: /srv") {
		t.Fatalf("view:\n%s", view)
	}
	if strings.Contains(view, "completes a directory name") {
		t.Fatalf("the line drew its own hint beside the footer:\n%s", view)
	}
	got.none(t)
}

func TestEnterAnswersTheCleanedPath(t *testing.T) {
	s, got := pathStack(t, "/srv/")
	pressed(t, s, enterPress)
	got.only(t, "/srv")
}

func TestAPathThatDoesNotStartWithASlashIsNotAnswered(t *testing.T) {
	s, got := pathStack(t, "srv")
	s = pressed(t, s, enterPress)
	got.none(t)
	if !strings.Contains(stackView(s), "A path starts with /") {
		t.Fatalf("view:\n%s", stackView(s))
	}
}

func TestQAndQuestionMarkAreTextInAPathLine(t *testing.T) {
	s, got := pathStack(t, "/")
	s = pressed(t, s, qKey, tea.KeyPressMsg{Code: '?', Text: "?"})
	if !strings.Contains(stackView(s), "/q?") {
		t.Fatalf("view:\n%s", stackView(s))
	}
	got.none(t)
}

func TestEscGoesBackFromAPathLineAndDoesNotEndTheProgram(t *testing.T) {
	for _, k := range []tea.KeyPressMsg{escKey, {Code: tea.KeyDown, Mod: tea.ModAlt}} {
		s, got := pathStack(t, "/srv")
		s = pressed(t, s, k)
		if s.Depth() != 1 {
			t.Fatalf("%v: depth %d", k, s.Depth())
		}
		got.none(t)
	}
}

func TestAPathLineThatDrawsItsOwnHeadingIsRefused(t *testing.T) {
	_, err := NewPath(context.Background(), pathinput.Spec{List: noListing}, (&lines{}).answer)
	if !errors.Is(err, ErrNotHosted) {
		t.Fatalf("err %v", err)
	}
}

func TestThePathLineKeepsItsCursorBelowTheBand(t *testing.T) {
	s, _ := pathStack(t, "/srv")
	cursor := s.View().Cursor
	if cursor == nil || cursor.Position.Y < 2 {
		t.Fatalf("cursor %+v", cursor)
	}
}

func TestThePathLineStartsWhatTheLineStarts(t *testing.T) {
	s, _ := pathStack(t, "/srv")
	if s.Init() != nil {
		t.Fatal("the line starts nothing")
	}
	if cmd := s.screens[len(s.screens)-1].Init(); cmd != nil {
		t.Fatal("the path body starts nothing")
	}
}
