package release

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestASpecThatCouldInstallSomethingUnverifiedIsRefused(t *testing.T) {
	for name, mutate := range map[string]func(s *Spec){
		"a bad repository": func(s *Spec) { s.Repo = "../x" },
		"no range":         func(s *Spec) { s.Range = Range{} },
		"no asset":         func(s *Spec) { s.Asset = nil },
	} {
		w := newWorld(t, "v0.1.0")
		mutate(&w.spec)
		if _, err := w.install(); err == nil {
			t.Errorf("%s: want an error", name)
		}
		if _, err := w.in.Rollback(context.Background(), w.spec, "v0.1.0", w.dest(), w.state()); err == nil {
			t.Errorf("%s: rollback wants an error", name)
		}
	}
}

func TestAStateThatCannotBeTrustedStopsAnInstallBeforeAnythingIsFetched(t *testing.T) {
	w := newWorld(t, "v0.1.0")
	if err := os.WriteFile(w.state(), []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	w.fake.Files = map[string][]byte{}
	if _, err := w.install(); !errors.Is(err, ErrBadState) {
		t.Fatalf("install: %v", err)
	}
	if _, err := w.in.Rollback(context.Background(), w.spec, "v0.1.0", w.dest(), w.state()); !errors.Is(err, ErrBadState) {
		t.Fatalf("rollback: %v", err)
	}
}

func TestEachDownloadThatFailsStopsTheInstall(t *testing.T) {
	for _, drop := range []string{"sha256sums.txt", "sha256sums.txt.sig", assetName} {
		w := newWorld(t, "v0.1.0")
		delete(w.fake.Files, "https://dl.test/v0.1.0/"+drop)
		if _, err := w.install(); err == nil {
			t.Errorf("without the file %s: want an error", drop)
		}
		if _, err := os.Stat(w.dest()); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("without the file %s: installed anyway: %v", drop, err)
		}
	}
}

func TestAnUnknownRepositoryIsAnErrorForInstallAndRollback(t *testing.T) {
	w := newWorld(t, "v0.1.0")
	w.spec.Repo = "o/none"
	if _, err := w.install(); err == nil {
		t.Error("install: want an error")
	}
	if _, err := w.in.Rollback(context.Background(), w.spec, "v0.1.0", w.dest(), w.state()); err == nil {
		t.Error("rollback: want an error")
	}
}

func TestAChecksumsFileThatIsNotOneIsRefusedAfterItsSignatureVerifies(t *testing.T) {
	w := newWorld(t)
	sums := []byte("not a checksum line\n")
	w.add("v0.1.0", binaryOf("v0.1.0"), sums, w.key.sign(t, "file", sums))
	if _, err := w.install(); err == nil || !strings.Contains(err.Error(), "checksum line") {
		t.Fatalf("err %v", err)
	}
}

func TestAStateThatCannotBeWrittenIsAnErrorThatNamesTheInstalledFile(t *testing.T) {
	w := newWorld(t, "v0.1.0")
	_, err := w.in.Install(context.Background(), w.spec, w.dest(), filepath.Join(w.dir, "no-such-dir", "state.json"))
	if err == nil || !strings.Contains(err.Error(), "could not record") {
		t.Fatalf("err %v", err)
	}
}

func TestAStateRecordThatDoesNotEndAtItsVersionIsRefused(t *testing.T) {
	for name, st := range map[string]State{
		"no repository":       {Range: "^0.1", Version: "v0.1.0", History: []string{"v0.1.0"}},
		"a bad range":         {Repo: "o/r", Range: "~1", Version: "v0.1.0", History: []string{"v0.1.0"}},
		"history elsewhere":   {Repo: "o/r", Range: "^0.1", Version: "v0.1.1", History: []string{"v0.1.0"}},
		"a bad history entry": {Repo: "o/r", Range: "^0.1", Version: "v0.1.1", History: []string{"nightly", "v0.1.1"}},
		"no history":          {Repo: "o/r", Range: "^0.1", Version: "v0.1.1"},
	} {
		if err := st.check(); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestAStatePathThatIsADirectoryIsAnErrorNotAbsence(t *testing.T) {
	if _, err := Status(t.TempDir()); err == nil || errors.Is(err, ErrNotInstalled) {
		t.Fatalf("err %v", err)
	}
}

func TestAnOversizedStateIsRefused(t *testing.T) {
	p := filepath.Join(t.TempDir(), "state.json")
	if err := os.WriteFile(p, []byte(strings.Repeat(" ", stateLimit+1)), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Status(p); !errors.Is(err, ErrBadState) {
		t.Fatalf("err %v", err)
	}
}

func TestGitHubDefaultsToTheRealAPIAndTheDefaultClient(t *testing.T) {
	g := &GitHub{}
	if g.base() != "https://api.github.com" || g.client() != http.DefaultClient {
		t.Fatalf("base %q", g.base())
	}
	custom := &http.Client{}
	if got := (&GitHub{Client: custom, APIBase: "https://x.test/"}); got.client() != custom || got.base() != "https://x.test" {
		t.Fatal("the given client and base must be used")
	}
}

func TestAGitHubThatCannotBeReachedIsAnError(t *testing.T) {
	g := &GitHub{APIBase: "http://127.0.0.1:1"}
	if _, err := g.List(context.Background(), "o/r"); err == nil {
		t.Fatal("want an error")
	}
	if _, err := g.Fetch(context.Background(), "http://127.0.0.1:1/x", 10); err == nil {
		t.Fatal("want an error")
	}
}
