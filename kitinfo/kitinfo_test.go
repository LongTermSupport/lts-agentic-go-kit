package kitinfo_test

import (
	"errors"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/kitinfo"
)

func TestImportPathJoinsTheModulePath(t *testing.T) {
	cases := map[string]string{
		"execx":     kitinfo.ModulePath + "/execx",
		"ui/prompt": kitinfo.ModulePath + "/ui/prompt",
	}
	for pkg, want := range cases {
		got, err := kitinfo.ImportPath(pkg)
		if err != nil {
			t.Fatalf("ImportPath(%q): %v", pkg, err)
		}
		if got != want {
			t.Errorf("ImportPath(%q) = %q, want %q", pkg, got, want)
		}
	}
}

func TestImportPathRefusesAPathOutsideTheModule(t *testing.T) {
	for _, pkg := range []string{"", ".", "..", "../..", "/execx", "../execx", "a/../b", "./execx", "execx/", "a//b", `a\b`} {
		got, err := kitinfo.ImportPath(pkg)
		if !errors.Is(err, kitinfo.ErrNotAPackagePath) {
			t.Errorf("ImportPath(%q) = %q, %v; want ErrNotAPackagePath", pkg, got, err)
		}
		if got != "" {
			t.Errorf("ImportPath(%q) returned %q beside its error", pkg, got)
		}
	}
}

func TestModulePathIsTheGoModModule(t *testing.T) {
	if kitinfo.ModulePath != "github.com/LongTermSupport/lts-agentic-go-kit" {
		t.Fatalf("ModulePath = %q", kitinfo.ModulePath)
	}
}
