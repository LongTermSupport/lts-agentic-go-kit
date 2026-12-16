package release

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/LongTermSupport/lts-agentic-go-kit/clock"
	"github.com/LongTermSupport/lts-agentic-go-kit/execx"
	"github.com/LongTermSupport/lts-agentic-go-kit/fsx"
)

// ErrOutOfRange is a rollback to a version the range does not allow.
var ErrOutOfRange = errors.New("the version is outside the pinned range")

// ErrDowngrade is an install whose newest release in the range is older than the one recorded.
// The release list is not signed, so a deleted or re-tagged release could otherwise walk a
// consumer down unseen; going down is Rollback, named.
var ErrDowngrade = errors.New("the newest release in the range is older than the installed one")

// assetLimit is the most of one asset that is downloaded. The asset is held in memory, so this
// package suits command-line tools, not large archives.
const assetLimit = 512 << 20

// Spec is what a caller pins: which repository, which versions, which asset, and which keys.
type Spec struct {
	Repo  string
	Range Range
	// Asset names the file to install from a release (its platform's binary).
	Asset func(Release) string
	// Signers is the pinned key list, in ssh-keygen's allowed-signers format. This package fetches
	// no key: rotating is the caller adding the new key beside the old, then dropping the old.
	Signers []byte
	// Identity and Namespace are what the checksums file is signed for (the signers file's
	// principal, and ssh-keygen -n).
	Identity, Namespace string
}

// Installed is what an install put in place.
type Installed struct {
	Tag     string
	Version Version
	SHA256  string
	Path    string
}

// Installer installs through a Source, verifying with a Runner (ssh-keygen), stamping the state
// with a Clock.
type Installer struct {
	Source Source
	Runner execx.Runner
	Clock  clock.Clock
}

// check refuses a Spec that could install something unverified.
func (s Spec) check() error {
	switch {
	case !repoValid(s.Repo):
		return fmt.Errorf("%w: %q", ErrBadRepo, s.Repo)
	case s.Range.text == "":
		return fmt.Errorf("%w: the spec has no range", ErrBadRange)
	case s.Asset == nil:
		return errors.New("the spec names no asset")
	case !hasSigner(s.Signers):
		return ErrNoSigners
	case !token.MatchString(s.Identity):
		return fmt.Errorf("the identity %q is not a plain word", s.Identity)
	case !token.MatchString(s.Namespace):
		return fmt.Errorf("the namespace %q is not a plain word", s.Namespace)
	}
	return nil
}

// Install puts the newest release inside the range at dest, after the signed checksums vouch for
// it, and records it in the state file at statePath. Any refusal before dest is written leaves
// dest and the state as they were; a state that cannot then be written is an error naming the
// file already installed. A release older than the recorded one is ErrDowngrade. The signature
// covers the checksums file, which binds a tag to its bytes only when the asset name carries the
// version.
func (in Installer) Install(ctx context.Context, spec Spec, dest, statePath string) (Installed, error) {
	if err := spec.check(); err != nil {
		return Installed{}, err
	}
	prior, err := in.prior(spec, statePath)
	if err != nil {
		return Installed{}, err
	}
	releases, err := in.Source.List(ctx, spec.Repo)
	if err != nil {
		return Installed{}, err
	}
	chosen, picked, err := Pick(releases, spec.Range)
	if err != nil {
		return Installed{}, err
	}
	if prior.Version != "" {
		have, err := ParseTag(prior.Version)
		if err != nil {
			return Installed{}, err
		}
		if Compare(picked, have) < 0 {
			return Installed{}, fmt.Errorf("%w: %s is listed, %s is installed; Rollback goes down", ErrDowngrade, chosen.Tag, prior.Version)
		}
	}
	return in.put(ctx, spec, chosen, prior, dest, statePath)
}

// Rollback installs the named version, which the range must allow and the repository must list,
// through the same checks as Install.
func (in Installer) Rollback(ctx context.Context, spec Spec, tag, dest, statePath string) (Installed, error) {
	if err := spec.check(); err != nil {
		return Installed{}, err
	}
	want, err := ParseTag(tag)
	if err != nil {
		return Installed{}, err
	}
	if !spec.Range.Contains(want) {
		return Installed{}, fmt.Errorf("%w: %s is not in %s", ErrOutOfRange, tag, spec.Range)
	}
	prior, err := in.prior(spec, statePath)
	if err != nil {
		return Installed{}, err
	}
	releases, err := in.Source.List(ctx, spec.Repo)
	if err != nil {
		return Installed{}, err
	}
	for _, r := range releases {
		if v, err := ParseTag(r.Tag); err == nil && v == want {
			return in.put(ctx, spec, r, prior, dest, statePath)
		}
	}
	return Installed{}, fmt.Errorf("%w: %s lists no release %s", ErrNoRelease, spec.Repo, tag)
}

// prior is the state already recorded at statePath: none when there is no file, an error when
// the file is not trustworthy or records another repository.
func (in Installer) prior(spec Spec, statePath string) (State, error) {
	st, err := Status(statePath)
	switch {
	case errors.Is(err, ErrNotInstalled):
		return State{}, nil
	case err != nil:
		return State{}, err
	case st.Repo != spec.Repo:
		return State{}, fmt.Errorf("%w: %s records %s, not %s", ErrStateMismatch, statePath, st.Repo, spec.Repo)
	}
	return st, nil
}

// put downloads a release's checksums, signature and asset, verifies them in that order, then
// writes the asset and the state. Each step runs only when the one before it passed.
func (in Installer) put(ctx context.Context, spec Spec, r Release, prior State, dest, statePath string) (Installed, error) {
	assetName := spec.Asset(r)
	sumsA, ok := r.asset(sumsAsset)
	if !ok {
		return Installed{}, fmt.Errorf("%w: %s has no %s", ErrMissingAsset, r.Tag, sumsAsset)
	}
	sigA, ok := r.asset(sigAsset)
	if !ok {
		return Installed{}, fmt.Errorf("%w: %s has no %s", ErrNoSignature, r.Tag, sigAsset)
	}
	binA, ok := r.asset(assetName)
	if !ok {
		return Installed{}, fmt.Errorf("%w: %s has no %s", ErrMissingAsset, r.Tag, assetName)
	}
	sums, err := in.Source.Fetch(ctx, sumsA.URL, sumsLimit)
	if err != nil {
		return Installed{}, err
	}
	sig, err := in.Source.Fetch(ctx, sigA.URL, sumsLimit)
	if err != nil {
		return Installed{}, err
	}
	if err := verifySums(ctx, in.Runner, spec.Signers, spec.Identity, spec.Namespace, sums, sig); err != nil {
		return Installed{}, fmt.Errorf("%s: %w", r.Tag, err)
	}
	listed, err := parseSums(sums)
	if err != nil {
		return Installed{}, fmt.Errorf("%s: %w", r.Tag, err)
	}
	want, ok := listed[assetName]
	if !ok {
		return Installed{}, fmt.Errorf("%w: %s lists no %s", ErrNotInChecksums, r.Tag, assetName)
	}
	bin, err := in.Source.Fetch(ctx, binA.URL, assetLimit)
	if err != nil {
		return Installed{}, err
	}
	h := sha256.Sum256(bin)
	got := hex.EncodeToString(h[:])
	if got != want {
		return Installed{}, fmt.Errorf("%w: %s %s is %s, the signed checksums say %s", ErrChecksum, r.Tag, assetName, got, want)
	}
	v, err := ParseTag(r.Tag)
	if err != nil {
		return Installed{}, err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o750); err != nil {
		return Installed{}, err
	}
	if err := fsx.WriteAtomic(dest, "installed "+assetName, bin, 0o755); err != nil {
		return Installed{}, err
	}
	next := prior.then(spec.Repo, spec.Range.String(), r.Tag, got, in.Clock.WallMS())
	if err := next.write(statePath); err != nil {
		return Installed{}, fmt.Errorf("installed %s at %s but could not record it: %w", r.Tag, dest, err)
	}
	return Installed{Tag: r.Tag, Version: v, SHA256: got, Path: dest}, nil
}
