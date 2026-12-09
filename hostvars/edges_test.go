package hostvars

import (
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// ReplaceBlock's results at the edges of the text: the key on the first line, a block that runs
// to the end, blank lines that trail a block, and a removal at either end.
func TestReplaceBlockEdges(t *testing.T) {
	for _, c := range []struct {
		name, text, key string
		with            []string
		want            string
	}{
		{"key on the first line", "k: 1\nz: 2\n", "k", []string{"k: 9\n"}, "k: 9\nz: 2\n"},
		{"block runs to the end", "a: 1\nk:\n  - x\n", "k", []string{"k: 9\n"}, "a: 1\nk: 9\n"},
		{"blank lines after the block stay", "k:\n  - x\n\n\nz: 1\n", "k", []string{"k: 9\n"}, "k: 9\n\n\nz: 1\n"},
		{"remove the first key", "b: 2\n\nc: 3\n", "b", nil, "\nc: 3\n"},
		{"remove the last key", "a: 1\n\nb: 2\n", "b", nil, "a: 1\n\n"},
		{"remove between blank lines", "a: 1\n\nb: 2\n\nc: 3\n", "b", nil, "a: 1\n\nc: 3\n"},
		{"remove with a blank only before", "a: 1\n\nb: 2\nc: 3\n", "b", nil, "a: 1\n\nc: 3\n"},
		{"remove with a blank only after", "a: 1\nb: 2\n\nc: 3\n", "b", nil, "a: 1\n\nc: 3\n"},
		{"key with no newline at the end", "a: 1\nk:", "k", []string{"k: 2\n"}, "a: 1\nk: 2\n"},
		{"key with an inline value", "k: 1\n", "k", []string{"k: 2\n"}, "k: 2\n"},
		{"a longer name is another key", "kk: 1\n", "k", []string{"k: 2\n"}, "kk: 1\n\nk: 2\n"},
	} {
		got := strings.Join(ReplaceBlock(SplitLines(c.text), c.key, c.with), "")
		if got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// A key line is the key and a colon, then the end of the line or a blank: a line of only the key
// with no colon, a longer name and a value glued to the colon are other lines.
func TestIsKeyLine(t *testing.T) {
	for line, want := range map[string]bool{
		"k:":      true,
		"k:\n":    true,
		"k: 1\n":  true,
		"k:\t1":   true,
		"k:\r\n":  true,
		"k":       false,
		"k:1\n":   false,
		"kk: 1\n": false,
		" k: 1\n": false,
		"":        false,
	} {
		if got := isKeyLine(line, "k"); got != want {
			t.Errorf("%q: %v, want %v", line, got, want)
		}
	}
}

// TopValue is the value beside the key, not the key, and nil for a key the mapping lacks.
func TestTopValueIsTheValueBesideTheKey(t *testing.T) {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte("alpha: one\nbeta: two\n"), &doc); err != nil {
		t.Fatal(err)
	}
	top := doc.Content[0]
	if got := TopValue(top, "beta"); got == nil || got.Value != "two" {
		t.Errorf("beta: %+v, want the value two", got)
	}
	if got := TopValue(top, "two"); got != nil {
		t.Errorf("a value is not a key: %+v", got)
	}
}

// A mapping node whose content is odd (a key with no value, which only a hand-built node can be)
// is read to its last whole pair and no further.
func TestOddMappingIsNotReadPastItsEnd(t *testing.T) {
	odd := &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{{Kind: yaml.ScalarNode, Value: "k"}}}
	if err := UniqueKeys(odd); err != nil {
		t.Errorf("UniqueKeys: %v", err)
	}
	if got := TopValue(odd, "k"); got != nil {
		t.Errorf("TopValue: %v, want nil", got)
	}
	if err := SameOthers(odd, odd); err != nil {
		t.Errorf("SameOthers: %v", err)
	}
}
