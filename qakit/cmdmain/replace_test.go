package cmdmain

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var errInjected = errors.New("injected failure")

// failingFile is a real sibling file whose one named step fails with errInjected, the way a full
// disk or a dying device would fail it; every other step is the file's own.
type failingFile struct {
	*os.File
	step string
}

func (f failingFile) Write(b []byte) (int, error) {
	if f.step == "write" {
		return 0, errInjected
	}
	return f.File.Write(b)
}

func (f failingFile) Chmod(m os.FileMode) error {
	if f.step == "chmod" {
		return errInjected
	}
	return f.File.Chmod(m)
}

func (f failingFile) Sync() error {
	if f.step == "sync" {
		return errInjected
	}
	return f.File.Sync()
}

// Close always closes the real file, so no descriptor is left behind, and then fails when asked.
func (f failingFile) Close() error {
	err := f.File.Close()
	if f.step == "close" {
		return errInjected
	}
	return err
}

func failingAt(step string) func(dir, pattern string) (tempFile, error) {
	return func(dir, pattern string) (tempFile, error) {
		f, err := os.CreateTemp(dir, pattern)
		if err != nil {
			return nil, err
		}
		return failingFile{File: f, step: step}, nil
	}
}

// onlyTheOldReport is whether the directory holds the old report with its old content and
// nothing else: a failed replace leaves the report as it was.
func onlyTheOldReport(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || entries[0].Name() != "r.json" {
		t.Fatalf("the directory holds %v (%v), want the old report alone", entries, err)
	}
	if data, err := os.ReadFile(filepath.Clean(filepath.Join(dir, "r.json"))); err != nil || string(data) != "old" {
		t.Fatalf("the report holds %q (%v), want it as it was", data, err)
	}
}

// Each step of the replace that can fail returns the step's own error, says which step it was,
// and leaves the old report as it was with nothing beside it.
func TestAFailingStepIsReturnedNamedAndLeavesTheOldReportAlone(t *testing.T) {
	for _, step := range []string{"write", "chmod", "sync", "close"} {
		t.Run(step, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "r.json")
			if err := os.WriteFile(path, []byte("old"), 0o600); err != nil {
				t.Fatal(err)
			}
			err := replaceFile(path, []byte("new"), 0o644, failingAt(step))
			if !errors.Is(err, errInjected) {
				t.Fatalf("returned %v, want the injected error of the %s step", err, step)
			}
			if !strings.HasPrefix(err.Error(), step+" ") {
				t.Fatalf("returned %q, want it to name the %s step first", err, step)
			}
			onlyTheOldReport(t, dir)
		})
	}
}

// The create is the other step a real fault reaches: the report's directory does not exist.
func TestACreateThatFailsInARealDirectoryIsReturnedNamed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "r.json")
	err := ReplaceFile(path, []byte("new"), 0o644)
	if !errors.Is(err, os.ErrNotExist) || !strings.HasPrefix(err.Error(), "create a sibling of "+path+": ") {
		t.Fatalf("returned %v, want the create step named with the directory's own error", err)
	}
}

func TestACreateThatFailsIsReturnedNamed(t *testing.T) {
	create := func(string, string) (tempFile, error) { return nil, errInjected }
	err := replaceFile(filepath.Join(t.TempDir(), "r.json"), nil, 0o644, create)
	if !errors.Is(err, errInjected) || !strings.HasPrefix(err.Error(), "create a sibling of ") {
		t.Fatalf("returned %v", err)
	}
}

// The rename is the one step a real fault reaches: a directory stands where the report goes.
func TestARenameThatFailsIsReturnedNamedAndLeavesNoSibling(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "r.json")
	if err := os.MkdirAll(filepath.Join(path, "held"), 0o700); err != nil {
		t.Fatal(err)
	}
	err := ReplaceFile(path, []byte("new"), 0o644)
	if err == nil || !strings.HasPrefix(err.Error(), "replace "+path+": ") {
		t.Fatalf("returned %v, want the replace step named", err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 || entries[0].Name() != "r.json" {
		t.Fatalf("the directory holds %v (%v), want what stood there alone", entries, err)
	}
}
