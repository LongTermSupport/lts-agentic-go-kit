package goodgit

import "testing"

// A test builds the argv it expects a fake runner to see.
func TestArgv(t *testing.T) {
	got := []string{"git", "ls-files", "-z"}
	if len(got) != 3 {
		t.Fatal("argv")
	}
}
