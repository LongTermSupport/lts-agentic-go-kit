package unitsandbox

import (
	"slices"
	"strings"
	"testing"
)

func FuzzParseOfAUnitText(f *testing.F) {
	f.Add("[Service]\nTemporaryFileSystem=/a /b\nBindPaths=/x:/y:rbind\nBindReadOnlyPaths=-/z\nTemporaryFileSystem=\n")
	f.Add("")
	f.Add("=\n==\n[\n")
	f.Add("BindPaths=:::\n")
	f.Add("TemporaryFileSystem=/ // /a//b/\nBindPaths=/x//y//:/a///b//c/\n")
	f.Fuzz(func(t *testing.T, text string) {
		s := parse(text)
		paths := slices.Clone(s.tmpfs)
		for _, b := range s.binds {
			paths = append(paths, b.bind.Dest)
		}
		for _, p := range paths {
			if strings.HasSuffix(p, "/") || strings.Contains(p, "//") {
				t.Fatalf("path %q from %q is not in one form: the check compares paths by prefix", p, text)
			}
		}
	})
}

// where is what a finding says of where it is, which a respelling of the paths must not change.
type where struct {
	line        int
	dest, tmpfs string
	kind        SourceKind
}

func wheres(text string) []where {
	var out []where
	for _, f := range Check(text, func(string) SourceKind { return File }) {
		out = append(out, where{f.Line, f.Bind.Dest, f.Tmpfs, f.Kind})
	}
	return out
}

func FuzzCheckIsTheSameForARespelledPath(f *testing.F) {
	f.Add("TemporaryFileSystem=/run/x\nBindPaths=/f:/run/x/y\n")
	f.Add("TemporaryFileSystem=/\nBindReadOnlyPaths=-/f:/a/b:ro\n")
	f.Add("TemporaryFileSystem=/a /a/b\nBindPaths=/f\nBindPaths=/a/b/c\n")
	f.Fuzz(func(t *testing.T, text string) {
		want := wheres(text)
		for _, slash := range []string{"//", "/./"} {
			if got := wheres(strings.ReplaceAll(text, "/", slash)); !slices.Equal(got, want) {
				t.Fatalf("with every / spelt %q the findings are %+v, not %+v", slash, got, want)
			}
		}
	})
}

func FuzzParseBindOfAnEntry(f *testing.F) {
	for _, seed := range []string{"/a", "/a:/b", "/a:/b:rbind", "-/a", "::", "", ":", "-"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, entry string) {
		if dest := parseBind(entry).Dest; strings.HasSuffix(dest, "/") || strings.Contains(dest, "//") {
			t.Fatalf("destination %q of %q is not in the one form", dest, entry)
		}
	})
}
