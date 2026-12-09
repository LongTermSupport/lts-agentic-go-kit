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
