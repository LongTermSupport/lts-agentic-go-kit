package release

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LongTermSupport/lts-agentic-go-kit/clock"
	"github.com/LongTermSupport/lts-agentic-go-kit/execx"
)

const (
	repoName1 = "o/r"
	assetName = "tool-linux-amd64"
	nowMS     = 1_800_000_000_000
)

// key is a throwaway signing key made by the real ssh-keygen.
type key struct{ priv, signer string }

func newKey(t *testing.T) key {
	t.Helper()
	priv := filepath.Join(t.TempDir(), "key")
	run(t, execx.Cmd{Name: "ssh-keygen", Args: []string{"-q", "-t", "ed25519", "-N", "", "-C", "", "-f", priv}})
	pub, err := os.ReadFile(filepath.Clean(priv + ".pub"))
	if err != nil {
		t.Fatal(err)
	}
	fields := strings.Fields(string(pub))
	return key{priv: priv, signer: "release " + fields[0] + " " + fields[1] + "\n"}
}

func run(t *testing.T, c execx.Cmd) {
	t.Helper()
	if _, err := (execx.OS{}).Run(context.Background(), c); err != nil {
		t.Fatalf("%s: %v", c.Line(), err)
	}
}

// sign is the signature of data under namespace, as ssh-keygen -Y sign makes it.
func (k key) sign(t *testing.T, namespace string, data []byte) []byte {
	t.Helper()
	file := filepath.Join(t.TempDir(), "sums")
	if err := os.WriteFile(file, data, 0o600); err != nil {
		t.Fatal(err)
	}
	run(t, execx.Cmd{Name: "ssh-keygen", Args: []string{"-Y", "sign", "-f", k.priv, "-n", namespace, file}})
	sig, err := os.ReadFile(filepath.Clean(file + ".sig"))
	if err != nil {
		t.Fatal(err)
	}
	return sig
}

func sum(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// world is a signed repository: releases whose binary says its version, signed by key.
type world struct {
	t     *testing.T
	key   key
	fake  *Fake
	spec  Spec
	clock *clock.Fake
	in    Installer
	dir   string
}

func binaryOf(tag string) []byte { return []byte("binary " + tag + "\n") }

func newWorld(t *testing.T, tags ...string) *world {
	t.Helper()
	w := &world{t: t, key: newKey(t), fake: &Fake{Releases: map[string][]Release{}, Files: map[string][]byte{}}, dir: t.TempDir()}
	w.clock = clock.NewFake(0, nowMS)
	w.spec = Spec{
		Repo:      repoName1,
		Range:     mustRange(t, "^0.1"),
		Asset:     func(Release) string { return assetName },
		Signers:   []byte(w.key.signer),
		Identity:  "release",
		Namespace: "file",
	}
	w.in = Installer{Source: w.fake, Runner: execx.OS{}, Clock: w.clock}
	for _, tag := range tags {
		w.publish(tag)
	}
	return w
}

// publish adds a correctly signed release.
func (w *world) publish(tag string) {
	w.t.Helper()
	bin := binaryOf(tag)
	sums := []byte(sum(bin) + "  " + assetName + "\n")
	w.add(tag, bin, sums, w.key.sign(w.t, "file", sums))
}

// add puts a release in with exactly these files; a nil sig has no signature asset.
func (w *world) add(tag string, bin, sums, sig []byte) {
	w.t.Helper()
	r := Release{Tag: tag}
	put := func(name string, data []byte) {
		url := "https://dl.test/" + tag + "/" + name
		r.Assets = append(r.Assets, Asset{Name: name, URL: url})
		w.fake.Files[url] = data
	}
	if bin != nil {
		put(assetName, bin)
	}
	if sums != nil {
		put("sha256sums.txt", sums)
	}
	if sig != nil {
		put("sha256sums.txt.sig", sig)
	}
	w.replace(r)
}

func (w *world) replace(r Release) {
	rs := w.fake.Releases[repoName1]
	for i := range rs {
		if rs[i].Tag == r.Tag {
			rs[i] = r
			w.fake.Releases[repoName1] = rs
			return
		}
	}
	w.fake.Releases[repoName1] = append(rs, r)
}

func (w *world) dest() string  { return filepath.Join(w.dir, "bin", "tool") }
func (w *world) state() string { return filepath.Join(w.dir, "state.json") }

func (w *world) install() (Installed, error) {
	w.t.Helper()
	return w.in.Install(context.Background(), w.spec, w.dest(), w.state())
}

func (w *world) installed() string {
	w.t.Helper()
	data, err := os.ReadFile(w.dest())
	if err != nil {
		w.t.Fatal(err)
	}
	return string(data)
}

func TestInstallTakesTheNewestSignedReleaseInTheRangeAndRecordsIt(t *testing.T) {
	w := newWorld(t, "v0.1.0", "v0.1.3", "v0.2.0", "v0.1.2")
	got, err := w.install()
	if err != nil {
		t.Fatal(err)
	}
	if got.Tag != "v0.1.3" || got.Version != (Version{0, 1, 3}) || got.Path != w.dest() || got.SHA256 != sum(binaryOf("v0.1.3")) {
		t.Fatalf("got %+v", got)
	}
	if w.installed() != string(binaryOf("v0.1.3")) {
		t.Fatalf("installed %q", w.installed())
	}
	info, err := os.Stat(w.dest())
	if err != nil || info.Mode().Perm() != 0o755 {
		t.Fatalf("mode %v, %v", info.Mode(), err)
	}
	st, err := Status(w.state())
	if err != nil {
		t.Fatal(err)
	}
	want := State{Repo: repoName1, Range: "^0.1", Version: "v0.1.3", AssetSHA256: sum(binaryOf("v0.1.3")), InstalledAtMS: nowMS, History: []string{"v0.1.3"}}
	if st.Repo != want.Repo || st.Range != want.Range || st.Version != want.Version || st.AssetSHA256 != want.AssetSHA256 || st.InstalledAtMS != want.InstalledAtMS || strings.Join(st.History, ",") != "v0.1.3" {
		t.Fatalf("state %+v, want %+v", st, want)
	}
}

func TestInstallingAgainMovesForwardAndKeepsTheHistory(t *testing.T) {
	w := newWorld(t, "v0.1.0")
	if _, err := w.install(); err != nil {
		t.Fatal(err)
	}
	if _, err := w.install(); err != nil {
		t.Fatal(err)
	}
	w.publish("v0.1.1")
	if _, err := w.install(); err != nil {
		t.Fatal(err)
	}
	st, err := Status(w.state())
	if err != nil || strings.Join(st.History, ",") != "v0.1.0,v0.1.1" || st.Version != "v0.1.1" {
		t.Fatalf("state %+v, %v", st, err)
	}
}

// Every refusal leaves the installed file and the state exactly as they were.
func TestInstallRefusesWhatItCannotVerifyAndChangesNothing(t *testing.T) {
	other := newKey(t)
	for name, c := range map[string]struct {
		mutate func(w *world)
		want   error
	}{
		"no signature asset": {func(w *world) {
			w.add("v0.1.5", binaryOf("v0.1.5"), []byte(sum(binaryOf("v0.1.5"))+"  "+assetName+"\n"), nil)
		}, ErrNoSignature},
		"a signature by another key": {func(w *world) {
			sums := []byte(sum(binaryOf("v0.1.5")) + "  " + assetName + "\n")
			w.add("v0.1.5", binaryOf("v0.1.5"), sums, other.sign(t, "file", sums))
		}, ErrBadSignature},
		"a signature over other bytes": {func(w *world) {
			sums := []byte(sum(binaryOf("v0.1.5")) + "  " + assetName + "\n")
			w.add("v0.1.5", binaryOf("v0.1.5"), sums, w.key.sign(t, "file", []byte("something else\n")))
		}, ErrBadSignature},
		"the wrong namespace": {func(w *world) {
			sums := []byte(sum(binaryOf("v0.1.5")) + "  " + assetName + "\n")
			w.add("v0.1.5", binaryOf("v0.1.5"), sums, w.key.sign(t, "git", sums))
		}, ErrBadSignature},
		"an asset the checksums do not list": {func(w *world) {
			sums := []byte(sum(binaryOf("v0.1.5")) + "  another-asset\n")
			w.add("v0.1.5", binaryOf("v0.1.5"), sums, w.key.sign(t, "file", sums))
		}, ErrNotInChecksums},
		"an asset that is not the listed bytes": {func(w *world) {
			sums := []byte(sum(binaryOf("v0.1.5")) + "  " + assetName + "\n")
			w.add("v0.1.5", []byte("tampered\n"), sums, w.key.sign(t, "file", sums))
		}, ErrChecksum},
		"no asset for the platform": {func(w *world) {
			sums := []byte(sum(binaryOf("v0.1.5")) + "  " + assetName + "\n")
			w.add("v0.1.5", nil, sums, w.key.sign(t, "file", sums))
		}, ErrMissingAsset},
		"no checksums file": {func(w *world) {
			w.add("v0.1.5", binaryOf("v0.1.5"), nil, []byte("sig"))
		}, ErrMissingAsset},
	} {
		w := newWorld(t, "v0.1.0")
		if _, err := w.install(); err != nil {
			t.Fatal(err)
		}
		stateBefore, err := os.ReadFile(w.state())
		if err != nil {
			t.Fatal(err)
		}
		c.mutate(w)
		if _, err := w.install(); !errors.Is(err, c.want) {
			t.Errorf("%s: err %v, want %v", name, err, c.want)
		}
		if w.installed() != string(binaryOf("v0.1.0")) {
			t.Errorf("%s: the installed file changed to %q", name, w.installed())
		}
		if after, err := os.ReadFile(w.state()); err != nil || !bytes.Equal(after, stateBefore) {
			t.Errorf("%s: the state changed: %s, %v", name, after, err)
		}
	}
}

func TestInstallRefusesWithNothingInstalledYetAndLeavesNothing(t *testing.T) {
	w := newWorld(t)
	w.add("v0.1.0", binaryOf("v0.1.0"), []byte(sum(binaryOf("v0.1.0"))+"  "+assetName+"\n"), nil)
	if _, err := w.install(); !errors.Is(err, ErrNoSignature) {
		t.Fatalf("err %v", err)
	}
	for _, p := range []string{w.dest(), w.state()} {
		if _, err := os.Stat(p); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s exists: %v", p, err)
		}
	}
}

type brokenRunner struct{}

func (brokenRunner) Run(context.Context, execx.Cmd) (execx.Result, error) {
	return execx.Result{}, errors.New("exec: ssh-keygen: not found")
}

// A verifier that cannot run is not a bad signature and is never a pass.
func TestInstallWithNoSSHKeygenIsAnErrorNotAPass(t *testing.T) {
	w := newWorld(t, "v0.1.0")
	w.in.Runner = brokenRunner{}
	_, err := w.install()
	if err == nil || errors.Is(err, ErrBadSignature) || !strings.Contains(err.Error(), "ssh-keygen") {
		t.Fatalf("err %v", err)
	}
	if _, statErr := os.Stat(w.dest()); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("installed anyway: %v", statErr)
	}
}

func TestInstallWithNoPinnedKeyRefusesBeforeFetching(t *testing.T) {
	for _, signers := range []string{"", "\n", "# only a comment\n"} {
		w := newWorld(t, "v0.1.0")
		w.spec.Signers = []byte(signers)
		w.fake.Files = map[string][]byte{}
		if _, err := w.install(); !errors.Is(err, ErrNoSigners) {
			t.Errorf("%q: err %v", signers, err)
		}
	}
}

// A key list that holds the old key and the new one verifies a release signed by either.
func TestEitherKeyOfAPinnedListVerifies(t *testing.T) {
	w := newWorld(t)
	second := newKey(t)
	w.spec.Signers = []byte(w.key.signer + second.signer)
	sums := []byte(sum(binaryOf("v0.1.0")) + "  " + assetName + "\n")
	w.add("v0.1.0", binaryOf("v0.1.0"), sums, second.sign(t, "file", sums))
	if _, err := w.install(); err != nil {
		t.Fatal(err)
	}
}

func TestInstallRefusesAnIdentityOrNamespaceThatCouldCarryAnOption(t *testing.T) {
	for _, bad := range []string{"", "a b", "-x", "a\nb"} {
		w := newWorld(t, "v0.1.0")
		w.spec.Identity = bad
		if _, err := w.install(); err == nil {
			t.Errorf("identity %q: want an error", bad)
		}
		w = newWorld(t, "v0.1.0")
		w.spec.Namespace = bad
		if _, err := w.install(); err == nil {
			t.Errorf("namespace %q: want an error", bad)
		}
	}
}

func TestInstallWithNoReleaseInTheRangeSaysWhat(t *testing.T) {
	w := newWorld(t, "v0.2.0")
	if _, err := w.install(); !errors.Is(err, ErrNoRelease) || !strings.Contains(err.Error(), "v0.2.0") {
		t.Fatalf("err %v", err)
	}
}

func TestRollbackInstallsAnOlderReleaseInTheRangeThroughTheSameChecks(t *testing.T) {
	w := newWorld(t, "v0.1.0", "v0.1.1", "v0.1.2")
	if _, err := w.install(); err != nil {
		t.Fatal(err)
	}
	got, err := w.in.Rollback(context.Background(), w.spec, "v0.1.0", w.dest(), w.state())
	if err != nil || got.Tag != "v0.1.0" || w.installed() != string(binaryOf("v0.1.0")) {
		t.Fatalf("got %+v, %v, %q", got, err, w.installed())
	}
	st, err := Status(w.state())
	if err != nil || st.Version != "v0.1.0" || strings.Join(st.History, ",") != "v0.1.2,v0.1.0" {
		t.Fatalf("state %+v, %v", st, err)
	}
	if _, err := w.install(); err != nil || w.installed() != string(binaryOf("v0.1.2")) {
		t.Fatalf("installing again must go forward: %v, %q", err, w.installed())
	}
}

func TestRollbackRefusesWhatIsOutsideTheRangeUnlistedOrUnsigned(t *testing.T) {
	w := newWorld(t, "v0.1.0", "v0.1.1", "v0.2.0")
	if _, err := w.install(); err != nil {
		t.Fatal(err)
	}
	sums := []byte(sum(binaryOf("v0.1.0")) + "  " + assetName + "\n")
	w.add("v0.1.0", binaryOf("v0.1.0"), sums, nil)
	for tag, want := range map[string]error{"v0.2.0": ErrOutOfRange, "v0.1.7": ErrNoRelease, "v0.1.0": ErrNoSignature, "v0.1.1-rc1": ErrNotRelease, "nonsense": ErrNotRelease} {
		if _, err := w.in.Rollback(context.Background(), w.spec, tag, w.dest(), w.state()); !errors.Is(err, want) {
			t.Errorf("%s: err %v, want %v", tag, err, want)
		}
	}
	if w.installed() != string(binaryOf("v0.1.1")) {
		t.Fatalf("a refused rollback changed the file to %q", w.installed())
	}
}

// The release list is not signed, so an older release made the newest listed must not slide in
// as an ordinary install: going down is Rollback's explicit route.
func TestInstallRefusesToGoDownAndChangesNothing(t *testing.T) {
	w := newWorld(t, "v0.1.2", "v0.1.3")
	if _, err := w.install(); err != nil {
		t.Fatal(err)
	}
	stateBefore, err := os.ReadFile(w.state())
	if err != nil {
		t.Fatal(err)
	}
	w.fake.Releases[repoName1] = w.fake.Releases[repoName1][:1]
	if _, err := w.install(); !errors.Is(err, ErrDowngrade) || !strings.Contains(err.Error(), "v0.1.3") {
		t.Fatalf("err %v", err)
	}
	if after, err := os.ReadFile(w.state()); err != nil || !bytes.Equal(after, stateBefore) || w.installed() != string(binaryOf("v0.1.3")) {
		t.Fatalf("something changed: %s, %v, %q", after, err, w.installed())
	}
	if _, err := w.in.Rollback(context.Background(), w.spec, "v0.1.2", w.dest(), w.state()); err != nil {
		t.Fatalf("rollback is the way down: %v", err)
	}
}

func TestStatusReadsTheStateAndRefusesWhatIsNotOne(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "none.json")
	if _, err := Status(missing); !errors.Is(err, ErrNotInstalled) {
		t.Fatalf("err %v", err)
	}
	for name, text := range map[string]string{
		"corrupt":          "{not json",
		"unknown field":    `{"repo":"o/r","range":"^0.1","version":"v0.1.0","asset_sha256":"x","installed_at_ms":1,"history":["v0.1.0"],"extra":1}`,
		"trailing data":    `{"repo":"o/r","range":"^0.1","version":"v0.1.0","asset_sha256":"x","installed_at_ms":1,"history":["v0.1.0"]} {}`,
		"trailing brace":   `{"repo":"o/r","range":"^0.1","version":"v0.1.0","asset_sha256":"` + strings.Repeat("a", 64) + `","installed_at_ms":1,"history":["v0.1.0"]}}`,
		"trailing bracket": `{"repo":"o/r","range":"^0.1","version":"v0.1.0","asset_sha256":"` + strings.Repeat("a", 64) + `","installed_at_ms":1,"history":["v0.1.0"]}]`,
		"no checksum":      `{"repo":"o/r","range":"^0.1","version":"v0.1.0","asset_sha256":"","installed_at_ms":1,"history":["v0.1.0"]}`,
		"no time":          `{"repo":"o/r","range":"^0.1","version":"v0.1.0","asset_sha256":"` + strings.Repeat("a", 64) + `","installed_at_ms":0,"history":["v0.1.0"]}`,
		"no version":       `{"repo":"o/r","range":"^0.1","version":"","asset_sha256":"x","installed_at_ms":1,"history":[]}`,
		"not a release":    `{"repo":"o/r","range":"^0.1","version":"main","asset_sha256":"x","installed_at_ms":1,"history":["main"]}`,
	} {
		p := filepath.Join(dir, strings.ReplaceAll(name, " ", "-")+".json")
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Status(p); !errors.Is(err, ErrBadState) {
			t.Errorf("%s: err %v", name, err)
		}
	}
}

func TestInstallRefusesAStateOfAnotherRepository(t *testing.T) {
	w := newWorld(t, "v0.1.0")
	if _, err := w.install(); err != nil {
		t.Fatal(err)
	}
	w.spec.Repo = "o/other"
	w.fake.Releases["o/other"] = w.fake.Releases[repoName1]
	if _, err := w.install(); !errors.Is(err, ErrStateMismatch) {
		t.Fatalf("err %v", err)
	}
}

func TestParseSumsReadsSha256sumOutputStrictly(t *testing.T) {
	a, b := strings.Repeat("a", 64), strings.Repeat("b", 64)
	got, err := parseSums([]byte(a + "  one\n" + b + " *two\n\n"))
	if err != nil || got["one"] != a || got["two"] != b || len(got) != 2 {
		t.Fatalf("got %v, %v", got, err)
	}
	for name, text := range map[string]string{
		"duplicate name": a + "  one\n" + b + "  one\n",
		"short hash":     "abc  one\n",
		"upper hash":     strings.Repeat("A", 64) + "  one\n",
		"no name":        a + "  \n",
		"one field":      a + "\n",
		"a path":         a + "  dir/one\n",
		"empty":          "",
	} {
		if _, err := parseSums([]byte(text)); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}
