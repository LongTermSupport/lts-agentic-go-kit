package hostvars

import (
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

func FuzzSplitLinesKeepsEveryByteAndEndsEachLineInANewline(f *testing.F) {
	for _, seed := range []string{"", "a", "a\n", "a\nb", "a\n\nb\n", "\n", "\n\n", "a\r\nb"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, text string) {
		lines := SplitLines(text)
		if text == "" {
			if lines != nil {
				t.Fatalf("lines of no text: %q", lines)
			}
			return
		}
		for _, l := range lines {
			if !strings.HasSuffix(l, "\n") || strings.Count(l, "\n") != 1 {
				t.Fatalf("line %q is not one line ending in a newline", l)
			}
		}
		want := text
		if !strings.HasSuffix(want, "\n") {
			want += "\n"
		}
		if got := strings.Join(lines, ""); got != want {
			t.Fatalf("lines of %q join to %q, want %q", text, got, want)
		}
	})
}

func FuzzParseVaultReturnsOnlyAVaultScalar(f *testing.F) {
	f.Add([]byte("k: !vault |\n  $ANSIBLE_VAULT;1.1;AES256\n  6162\n"), "k")
	f.Add([]byte("k: plain\n"), "k")
	f.Add([]byte("k: !vault |\n  x\nj: 1\n"), "k")
	f.Add([]byte("- a\n- b\n"), "k")
	f.Add([]byte("{"), "k")
	f.Add([]byte(""), "")
	f.Fuzz(func(t *testing.T, out []byte, key string) {
		node, err := ParseVault(out, key)
		if err != nil {
			return
		}
		if node.Kind != yaml.ScalarNode || node.Tag != VaultTag || node.Value == "" {
			t.Fatalf("accepted %+v for key %q", node, key)
		}
	})
}
