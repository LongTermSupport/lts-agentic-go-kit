package main

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/LongTermSupport/lts-agentic-go-kit/qa/rules"
)

// A layout the loader refuses ends the run with exit code 1 and the loader's error on the
// writer, and the driver is never handed anything.
func TestRunRefusesALayoutTheLoaderRefuses(t *testing.T) {
	var said bytes.Buffer
	handed := false
	// The key is shellAlias, not shellAliases: the loader refuses keys it does not know.
	code := run([]byte(`{"shellAlias": ["launch"]}`), &said, func(...*analysis.Analyzer) { handed = true })
	if code != 1 {
		t.Fatalf("exit code %d, want 1", code)
	}
	if line := said.String(); !strings.HasPrefix(line, "driver: layout.json") || !strings.HasSuffix(line, "\n") {
		t.Fatalf("said %q, want a driver: line naming layout.json", line)
	}
	if handed {
		t.Fatal("the driver was handed the rules of a layout that was refused")
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("broken writer") }

// A refusal that cannot be written anywhere is still a refusal: the run ends with 1.
func TestRunStillRefusesWhenTheLineCannotBeWritten(t *testing.T) {
	if code := run([]byte(`{`), brokenWriter{}, func(...*analysis.Analyzer) {}); code != 1 {
		t.Fatalf("exit code %d, want 1", code)
	}
}

// A good layout hands the driver once, with every rule the registration holds, and says nothing.
// The wanted names come from the same function run calls, so this proves run hands over exactly
// what it returns; that it holds every rule is the registration test's proof.
func TestRunHandsTheDriverEveryRuleOnce(t *testing.T) {
	var said bytes.Buffer
	calls := 0
	var got []string
	code := run(layoutJSON, &said, func(as ...*analysis.Analyzer) {
		calls++
		for _, a := range as {
			got = append(got, a.Name)
		}
	})
	if code != 0 {
		t.Fatalf("exit code %d, want 0", code)
	}
	if said.Len() != 0 {
		t.Fatalf("said %q, want nothing", said.String())
	}
	if calls != 1 {
		t.Fatalf("the driver was handed the rules %d times, want once", calls)
	}
	var want []string
	for _, a := range analyzers(rules.Layout{}) {
		want = append(want, a.Name)
	}
	if len(want) == 0 {
		t.Fatal("the registration holds no rules, so this test would pass on nothing")
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("the driver was handed %d rules, want the %d of the registration", len(got), len(want))
	}
}
