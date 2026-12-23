package release

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/execx"
)

// script is the check the release workflow runs on its dist directory, run here on scratch ones.
const script = "../scripts/check-release-assets.bash"

// dist is a directory holding files by name, and a text-mode sha256sums.txt over the listed ones.
func dist(t *testing.T, files map[string]string, listed ...string) string {
	t.Helper()
	dir := t.TempDir()
	var sums string
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range listed {
		sums += sum([]byte(files[name])) + "  " + name + "\n"
	}
	if err := os.WriteFile(filepath.Join(dir, "sha256sums.txt"), []byte(sums), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

// passes is whether the script accepts dir; a refusal is the script's own non-zero exit.
func passes(t *testing.T, dir string, args ...string) bool {
	t.Helper()
	_, err := (execx.OS{}).Run(context.Background(), execx.Cmd{Name: "bash", Args: append([]string{script, dir}, args...)})
	if err == nil {
		return true
	}
	if !execx.ExitedNonZero(err) {
		t.Fatalf("the script could not run: %v", err)
	}
	return false
}

func TestTheAssetCheckAcceptsExactlyTheListedFiles(t *testing.T) {
	if !passes(t, dist(t, map[string]string{"a.tar.gz": "one", "b.bin": "two"}, "a.tar.gz", "b.bin")) {
		t.Fatal("exact match refused")
	}
}

func TestTheAssetCheckRefusesWhatTheChecksumsDoNotCover(t *testing.T) {
	for name, dir := range map[string]string{
		"an unlisted asset":      dist(t, map[string]string{"a.tar.gz": "one", "extra.bin": "x"}, "a.tar.gz"),
		"an unlisted dotfile":    dist(t, map[string]string{"a.tar.gz": "one", ".hidden": "x"}, "a.tar.gz"),
		"a listed asset missing": dist(t, map[string]string{"a.tar.gz": "one"}, "a.tar.gz", "gone.bin"),
		"nothing listed":         dist(t, map[string]string{"a.tar.gz": "one"}),
	} {
		if passes(t, dir) {
			t.Errorf("%s: accepted", name)
		}
	}
	changed := dist(t, map[string]string{"a.tar.gz": "one"}, "a.tar.gz")
	if err := os.WriteFile(filepath.Join(changed, "a.tar.gz"), []byte("tampered"), 0o600); err != nil {
		t.Fatal(err)
	}
	if passes(t, changed) {
		t.Error("a changed asset: accepted")
	}
}

// With --signed the signature must be there and non-empty, and is the one file allowed beside the
// listed ones: the publish step runs it, so a signing step that went missing stops the release.
func TestTheSignedAssetCheckNeedsTheSignature(t *testing.T) {
	signed := dist(t, map[string]string{"a.tar.gz": "one", "sha256sums.txt.sig": "sig"}, "a.tar.gz")
	if !passes(t, signed, "--signed") {
		t.Error("a signed release: refused")
	}
	if passes(t, signed) {
		t.Error("without --signed the signature is an unlisted asset")
	}
	unsigned := dist(t, map[string]string{"a.tar.gz": "one"}, "a.tar.gz")
	if passes(t, unsigned, "--signed") {
		t.Error("no signature: accepted")
	}
	empty := dist(t, map[string]string{"a.tar.gz": "one", "sha256sums.txt.sig": ""}, "a.tar.gz")
	if passes(t, empty, "--signed") {
		t.Error("an empty signature: accepted")
	}
	extra := dist(t, map[string]string{"a.tar.gz": "one", "sha256sums.txt.sig": "sig", "extra.bin": "x"}, "a.tar.gz")
	if passes(t, extra, "--signed") {
		t.Error("an unlisted asset beside a signature: accepted")
	}
}
