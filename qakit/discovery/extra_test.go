package discovery

import (
	"bytes"
	"path"
	"testing"
)

// playbooks is the sort of list a repository adds: the YAML files under one directory.
func playbooks() map[string]Listing {
	return map[string]Listing{
		"tracked-playbooks": {
			What: "tracked playbooks",
			Keep: FileUnder("playbooks/", func(b string) bool { return path.Ext(b) == ".yml" }),
		},
	}
}

func TestAnExtraListIsJudgedLikeTheBuiltInOnes(t *testing.T) {
	w := newWorld(t)
	w.extra = playbooks()
	w.track("playbooks/a.yml", "")
	w.track("playbooks/b.txt", "")
	w.track("other/c.yml", "")
	w.link("playbooks/alias.yml", "a.yml")
	wantPaths(t, w.main("tracked-playbooks"), "playbooks/a.yml", "playbooks/alias.yml")
}

func TestAnExtraListThatFindsNothingIsABrokenDiscoveryUnlessItMayBeEmpty(t *testing.T) {
	w := newWorld(t)
	w.extra = playbooks()
	w.track("a.bash", "")
	got := w.main("tracked-playbooks")
	wantExit(t, got, ExitCannotRun)
	wantStderr(t, got, "ERROR: found 0 tracked playbooks under "+w.root)

	optional := playbooks()
	l := optional["tracked-playbooks"]
	l.MayBeEmpty = true
	optional["tracked-playbooks"] = l
	w.extra = optional
	wantPaths(t, w.main("tracked-playbooks"))
}

func TestAnExtraListIsInTheUsageText(t *testing.T) {
	w := newWorld(t)
	w.extra = playbooks()
	var stdout, stderr bytes.Buffer
	env := Env{Stdout: &stdout, Stderr: &stderr, Cwd: w.root, Runner: w, TreesFile: treesFile, Extra: w.extra, ExtraUsage: "  tracked-playbooks   tracked playbooks; repository-relative\n"}
	if code := Main([]string{"--help"}, env); code != ExitOK {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	if want := "  tracked-python      tracked Python files; repository-relative\n  tracked-playbooks   tracked playbooks; repository-relative\n\n  --root DIR"; !bytes.Contains(stdout.Bytes(), []byte(want)) {
		t.Fatalf("the usage text lacks the extra list:\n%s", stdout.String())
	}
}

func TestAnExtraListCannotReplaceABuiltInOne(t *testing.T) {
	w := newWorld(t)
	w.extra = map[string]Listing{"shell": {What: "x", Keep: func(Finder, string) (bool, error) { return true, nil }}}
	w.track("a.bash", "")
	got := w.main("shell")
	wantExit(t, got, ExitCannotRun)
	wantStderr(t, got, "ERROR: the list 'shell' is built in")
}

func TestAnExtraListWithoutAKeepIsRefused(t *testing.T) {
	w := newWorld(t)
	w.extra = map[string]Listing{"mine": {What: "mine"}}
	got := w.main("mine")
	wantExit(t, got, ExitCannotRun)
	wantStderr(t, got, "ERROR: the list 'mine' has no Keep")
}

func TestARunWithoutATreesFileIsRefused(t *testing.T) {
	var stdout, stderr bytes.Buffer
	w := newWorld(t)
	code := Main([]string{"shell"}, Env{Stdout: &stdout, Stderr: &stderr, Cwd: w.root, Runner: w})
	if code != ExitCannotRun || stdout.Len() != 0 || !bytes.Contains(stderr.Bytes(), []byte("ERROR: discovery has no table of excluded trees")) {
		t.Fatalf("exit %d\nstdout %q\nstderr %s", code, stdout.String(), stderr.String())
	}
}

func TestFailReportsTheErrorOnStderr(t *testing.T) {
	var stderr bytes.Buffer
	if code := Fail(&stderr, errBoom{}); code != ExitCannotRun || stderr.String() != "ERROR: boom\n" {
		t.Fatalf("exit %d stderr %q", code, stderr.String())
	}
}

type errBoom struct{}

func (errBoom) Error() string { return "boom" }
