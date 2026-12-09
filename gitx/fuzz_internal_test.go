package gitx

import (
	"errors"
	"strings"
	"testing"
	"unicode"
)

func hasSpaceControlOrBackslash(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) || r == '\\' })
}

func FuzzParseTrustedRefusesWhatItCannotReadAndTrustsNothingOdd(f *testing.F) {
	for _, seed := range []string{
		"",
		"# a comment\n\nhttps://github.com/org/*\n",
		"https://github.com/org/name\nssh://git@github.com/org/name\ngit@github.com:org/name*\n",
		"ssh://git@host:2222/org/*\n",
		"https://github.com/org/../x\n",
		"https://github.com/org/name*\n",
		"https://[::1]/x/y\n",
		"git@host:org/a b\n",
		"ssh://host\n",
		"host:path::x\n",
		"ssh://u@h:port/p\n",
		"\x00\n\\\n",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, text string) {
		set, err := parseTrusted(text)
		if err != nil {
			if !errors.Is(err, errTrusted) || len(set.https) != 0 || len(set.ssh) != 0 {
				t.Fatalf("a refused list is %v and holds %+v", err, set)
			}
			return
		}
		for _, h := range set.https {
			for _, scope := range h.scopes {
				_, path, _ := strings.Cut(strings.TrimPrefix(scope, "https://"), "/")
				if !strings.HasPrefix(scope, "https://") || hasSpaceControlOrBackslash(scope) || dotSegment(path) {
					t.Fatalf("trusted https scope %q", scope)
				}
			}
		}
		for _, s := range set.ssh {
			if hasSpaceControlOrBackslash(s.host) || hasSpaceControlOrBackslash(s.path) || hasSpaceControlOrBackslash(s.port) {
				t.Fatalf("trusted ssh remote %+v", s)
			}
		}
	})
}
