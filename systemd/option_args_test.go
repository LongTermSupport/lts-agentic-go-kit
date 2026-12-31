package systemd

import (
	"context"
	"io"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/execx"
	"github.com/LongTermSupport/lts-agentic-go-kit/sudo"
	"github.com/LongTermSupport/lts-agentic-go-kit/term"
)

// A caller's value that reaches systemctl where it reads options is an option the caller never
// meant to give. Every exported method is called with such a value in each of its string
// parameters in turn, so a new method is covered without being listed here.
func TestNoCallerValueReachesSystemctlAsAnOption(t *testing.T) {
	const injected = "--injected"
	for method := range reflect.TypeFor[*Systemd]().Methods() {
		for target := 1; target < method.Type.NumIn(); target++ {
			if method.Type.In(target).Kind() != reflect.String {
				continue
			}
			f := &execx.Fake{}
			f.OnFunc(nil, func(execx.Cmd) (execx.Result, error) { return execx.Result{Stdout: []byte("x\n")}, nil })
			args := []reflect.Value{reflect.ValueOf(&Systemd{Runner: f})}
			for i := 1; i < method.Type.NumIn(); i++ {
				switch in := method.Type.In(i); {
				case i == target:
					args = append(args, reflect.ValueOf(injected).Convert(in))
				case in == reflect.TypeFor[context.Context]():
					args = append(args, reflect.ValueOf(context.Background()))
				case in == reflect.TypeFor[*sudo.Sudo]():
					args = append(args, reflect.ValueOf(&sudo.Sudo{Runner: f, Term: &term.Term{Err: io.Discard}}))
				case in == reflect.TypeFor[io.Writer]():
					args = append(args, reflect.ValueOf(io.Discard))
				case in.Kind() == reflect.String:
					args = append(args, reflect.ValueOf("x").Convert(in))
				default:
					args = append(args, reflect.Zero(in))
				}
			}
			method.Func.Call(args)
			for _, c := range f.Calls() {
				at := slices.IndexFunc(c.Args, func(a string) bool { return strings.HasPrefix(a, injected) })
				if at >= 0 && !slices.Contains(c.Args[:at], "--") {
					t.Errorf("%s, parameter %d: read as an option: %s", method.Name, target, c.Line())
				}
			}
		}
	}
}
