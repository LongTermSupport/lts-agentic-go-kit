package discovery

import "testing"

// An empty root would be read as "not given" and the run would judge the current directory; a
// value starting with '-' is another flag, not a directory.
func TestARootFlagWithoutARealValueIsRefused(t *testing.T) {
	for name, args := range map[string][]string{
		"empty":        {"--root", "", "shell"},
		"another flag": {"--root", "--help", "shell"},
		"dash":         {"--root", "-x", "shell"},
		"missing":      {"shell", "--root"},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.track("a.bash", "")
			got := w.main(args...)
			wantExit(t, got, ExitCannotRun)
			wantStderr(t, got, "ERROR: --root needs a directory", "usage: qa-discovery")
			if got.stdout != "" {
				t.Fatalf("stdout %q", got.stdout)
			}
		})
	}
}

// FileUnder's directory is a path prefix; without its trailing slash it would also match the
// sibling directory that starts with the same letters.
func TestFileUnderRefusesADirectoryWithoutATrailingSlash(t *testing.T) {
	w := newWorld(t)
	w.track("a.bash", "")
	w.extra = map[string]Listing{"mine": {What: "mine", Keep: FileUnder("scripts", func(string) bool { return true })}}
	got := w.main("mine")
	wantExit(t, got, ExitCannotRun)
	wantStderr(t, got, "ERROR:", "scripts", "trailing slash")
}
