package execx_test

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"syscall"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/execx"
)

// A field a method would drop without a word is refused, by OS and by the Fake alike.
func TestAFieldAMethodCannotHonourIsRefused(t *testing.T) {
	const name = "/nonexistent/program"
	fields := map[string]execx.Cmd{
		"Stdin":      {Name: name, Stdin: strings.NewReader("")},
		"Stdout":     {Name: name, Stdout: &bytes.Buffer{}},
		"Stderr":     {Name: name, Stderr: &bytes.Buffer{}},
		"ExtraFiles": {Name: name, ExtraFiles: []*os.File{os.Stdin}},
		"Interrupt":  {Name: name, Interrupt: syscall.SIGINT},
		"NewSession": {Name: name, NewSession: true},
		"KillTree":   {Name: name, KillTree: true},
	}
	methods := map[string]struct {
		refused []string
		call    []func(execx.Cmd) error
	}{
		"Exec": {
			refused: []string{"Stdin", "Stdout", "Stderr", "ExtraFiles", "Interrupt", "NewSession", "KillTree"},
			call: []func(execx.Cmd) error{
				func(c execx.Cmd) error { return execx.OS{}.Exec(c) },
				func(c execx.Cmd) error { return (&execx.Fake{}).Exec(c) },
			},
		},
		"Start": {
			refused: []string{"Interrupt", "KillTree"},
			call: []func(execx.Cmd) error{
				func(c execx.Cmd) error { _, err := execx.OS{}.Start(c); return err },
				func(c execx.Cmd) error { _, err := (&execx.Fake{}).Start(c); return err },
			},
		},
		"Foreground": {
			refused: []string{"Interrupt", "NewSession", "KillTree"},
			call: []func(execx.Cmd) error{
				func(c execx.Cmd) error { _, err := execx.OS{}.Foreground(c); return err },
				func(c execx.Cmd) error { _, err := (&execx.Fake{}).Foreground(c); return err },
			},
		},
	}
	for method, m := range methods {
		for _, field := range m.refused {
			for i, call := range m.call {
				err := call(fields[field])
				if !errors.Is(err, execx.ErrBadCmd) || !strings.Contains(err.Error(), field) {
					t.Errorf("%s with %s (runner %d): %v", method, field, i, err)
				}
			}
		}
	}
}
