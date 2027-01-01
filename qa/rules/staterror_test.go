package rules

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

// A stat's error is either "not there" or a failure to look (a permission, a loop, an I/O error),
// and code that drops it says "not there" for both (an unreadable
// file taken for an absent one). The
// fixtures are the defect (an if whose init stats and whose body never reads the error), its other
// spellings (Lstat, an || with the type check, the stat on the line before the if, an else that
// drops it too) and the clean forms (the error wrapped, errors.Is, os.IsNotExist, a test file).
func TestStatErrorDropped(t *testing.T) {
	root := filepath.Join(analysistest.TestData(), "staterror")
	analysistest.Run(t, root, StatErrorDropped, "fix/internal/badstat", "fix/internal/goodstat", "fix/internal/badnil", "fix/internal/goodnil")
}
