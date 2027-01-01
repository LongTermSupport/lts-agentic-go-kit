package rules

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestPlanPointer(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), PlanPointer, "fix/internal/badplanpointer")
}

// The driver runs the rules over the root module only, so this module's own text is held
// to PlanPointer here. The fixtures under testdata are the defect and are left out.
func TestPlanPointerOverThisModule(t *testing.T) {
	root, err := os.OpenRoot("..")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	}()
	module := root.FS()
	files := token.NewFileSet()
	judged := 0
	err = fs.WalkDir(module, ".", func(path string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case d.IsDir() && d.Name() == "testdata":
			return fs.SkipDir
		case !d.Type().IsRegular() || !strings.HasSuffix(path, ".go"):
			return nil
		}
		source, err := fs.ReadFile(module, path)
		if err != nil {
			return err
		}
		f, err := parser.ParseFile(files, path, source, parser.ParseComments)
		if err != nil {
			return err
		}
		judged++
		for _, pos := range planPointers(f) {
			t.Errorf("%s: names a numbered plan", files.Position(pos))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if judged == 0 {
		t.Fatal("no Go file was judged")
	}
}
