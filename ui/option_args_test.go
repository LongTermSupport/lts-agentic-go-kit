package ui

import (
	"bytes"
	"context"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/execx"
)

// gum reads a word that begins with a dash as a flag wherever it stands before "--", a flag's
// separate value included. Every exported method of Gum is called with such a value in every
// text it takes, so a new method is covered without being listed here.
func TestNoCallerTextReachesGumAsAFlag(t *testing.T) {
	const injected = "--injected"
	for method := range reflect.TypeFor[*Gum]().Methods() {
		n := method.Type.NumIn()
		if n == 1 {
			continue // it takes no text and asks nothing
		}
		f := &execx.Fake{}
		f.OnFunc(nil, func(execx.Cmd) (execx.Result, error) { return execx.Result{Stdout: []byte("80\n")}, nil })
		args := []reflect.Value{reflect.ValueOf(&Gum{Runner: f, Stderr: &bytes.Buffer{}, Plain: true})}
		for i := 1; i < n; i++ {
			in := method.Type.In(i)
			variadic := method.Type.IsVariadic() && i == n-1
			if variadic {
				in = in.Elem()
			}
			switch {
			case in == reflect.TypeFor[context.Context]():
				args = append(args, reflect.ValueOf(context.Background()))
			case in == reflect.TypeFor[Heading]():
				args = append(args, reflect.ValueOf(Here(injected)))
			case in.Kind() == reflect.String:
				args = append(args, reflect.ValueOf(injected).Convert(in))
			case in == reflect.TypeFor[[]string]():
				args = append(args, reflect.ValueOf([]string{injected}))
			default:
				args = append(args, reflect.Zero(in))
			}
		}
		method.Func.Call(args)
		gum := 0
		for _, c := range f.Calls() {
			if c.Name != "gum" {
				continue
			}
			gum++
			at := slices.IndexFunc(c.Args, func(a string) bool { return strings.HasPrefix(a, injected) })
			if at >= 0 && !slices.Contains(c.Args[:at], "--") {
				t.Errorf("%s: read as a flag: %q", method.Name, c.Args)
			}
		}
		if gum == 0 {
			t.Errorf("%s ran no gum: the test gives it nothing to judge", method.Name)
		}
	}
}
