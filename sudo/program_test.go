package sudo

import (
	"context"
	"io"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/execx"
	"github.com/LongTermSupport/lts-agentic-go-kit/term"
)

// The first word after "sudo -n" is where sudo still reads its own options and variable
// assignments, so it must be a program's name; nothing runs otherwise.
func TestSudoRefusesAFirstWordThatIsNotAProgram(t *testing.T) {
	ctx := context.Background()
	methods := map[string]func(s *Sudo, argv []string) error{
		"Run":       func(s *Sudo, argv []string) error { return s.Run(ctx, argv...) },
		"Capture":   func(s *Sudo, argv []string) error { _, err := s.Capture(ctx, argv...); return err },
		"CaptureIn": func(s *Sudo, argv []string) error { _, err := s.CaptureIn(ctx, nil, argv...); return err },
		"AsRoot":    func(s *Sudo, argv []string) error { _, err := s.AsRoot(ctx, argv...); return err },
	}
	cases := map[string][]string{"no words": nil, "empty": {""}, "option": {"-s"}, "assignment": {"A=1", "id"}}
	for method, call := range methods {
		for label, argv := range cases {
			f := &execx.Fake{}
			f.OnFunc(nil, func(execx.Cmd) (execx.Result, error) { return execx.Result{}, nil })
			err := call(&Sudo{Runner: f, Term: &term.Term{Err: io.Discard}}, argv)
			if err == nil || len(f.Calls()) != 0 {
				t.Errorf("%s, %s: err = %v, ran %d command(s); want a refusal and none", method, label, err, len(f.Calls()))
			}
		}
	}
}
