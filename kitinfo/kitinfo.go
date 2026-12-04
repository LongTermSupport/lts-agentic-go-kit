// Package kitinfo names this module and builds the import paths of its packages.
//
// It is the placeholder package of a repository whose code is still being extracted: it gives
// every gate (tests, coverage, linters, the cross build) real code to run. The import rewrite that
// moves a consumer onto this module uses ImportPath to name the package a moved one now lives at.
package kitinfo

import (
	"errors"
	"fmt"
	"path"
	"strings"
)

// ModulePath is the module path of this repository, as its go.mod declares it.
const ModulePath = "github.com/LongTermSupport/lts-agentic-go-kit"

// ErrNotAPackagePath is returned for a package path that does not name a directory inside the
// module: empty, absolute, not in clean slash form, or reaching outside the module with "..".
var ErrNotAPackagePath = errors.New("not a package path inside the module")

// ImportPath returns the import path of the package at pkg, a slash-separated path relative to
// the module root such as "execx" or "ui/prompt".
func ImportPath(pkg string) (string, error) {
	if pkg == "" || strings.Contains(pkg, `\`) || path.IsAbs(pkg) || path.Clean(pkg) != pkg {
		return "", fmt.Errorf("%q: %w", pkg, ErrNotAPackagePath)
	}
	if pkg == "." || pkg == ".." || strings.HasPrefix(pkg, "../") {
		return "", fmt.Errorf("%q: %w", pkg, ErrNotAPackagePath)
	}
	return ModulePath + "/" + pkg, nil
}
