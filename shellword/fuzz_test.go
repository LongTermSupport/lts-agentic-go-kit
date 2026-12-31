package shellword

import (
	"strings"
	"testing"
)

// unquote reads one shell word as a POSIX shell does: plain characters stand for themselves,
// single quotes hold everything but a single quote, and \' outside quotes is a single quote.
func unquote(word string) (string, bool) {
	var out strings.Builder
	for i := 0; i < len(word); i++ {
		switch c := word[i]; {
		case c == '\'':
			end := strings.IndexByte(word[i+1:], '\'')
			if end < 0 {
				return "", false
			}
			out.WriteString(word[i+1 : i+1+end])
			i += end + 1
		case c == '\\' && i+1 < len(word) && word[i+1] == '\'':
			out.WriteByte('\'')
			i++
		case strings.IndexByte(plain, c) >= 0:
			out.WriteByte(c)
		default:
			return "", false
		}
	}
	return out.String(), true
}

func FuzzQuoteIsOneWordThatReadsBackAsItself(f *testing.F) {
	for _, seed := range []string{"", "plain", "two words", "it's", "'", "''", `\'`, "a\nb", "$(x)", "*", "é", "\x00"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, s string) {
		quoted := Quote(s)
		got, ok := unquote(quoted)
		if !ok || got != s {
			t.Fatalf("Quote(%q) = %q reads back as %q (one word: %v)", s, quoted, got, ok)
		}
	})
}

func FuzzJoinKeepsEveryWordWhole(f *testing.F) {
	f.Add("a", "b c", "d'e")
	f.Add("A=1", "b=2", "c")
	f.Fuzz(func(t *testing.T, a, b, c string) {
		// A first word holding "=" is quoted even when plain, or a shell reads an assignment.
		first := Quote(a)
		if strings.Contains(a, "=") && first == a {
			first = "'" + a + "'"
		}
		if got, ok := unquote(first); !ok || got != a {
			t.Fatalf("the first word %q reads back as %q (one word: %v)", first, got, ok)
		}
		joined := Join([]string{a, b, c})
		want := first + " " + Quote(b) + " " + Quote(c)
		if joined != want {
			t.Fatalf("Join = %q, want %q", joined, want)
		}
	})
}
