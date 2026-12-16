package release

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/LongTermSupport/lts-agentic-go-kit/execx"
)

// ErrNoSigners is a pinned key list with no key in it.
var ErrNoSigners = errors.New("no signing key is pinned")

// ErrBadSignature is a checksums file whose signature does not verify against the pinned keys,
// in the namespace and for the identity the caller named.
var ErrBadSignature = errors.New("the checksums file's signature does not verify")

// ErrNoSignature is a release that carries no signature for its checksums file.
var ErrNoSignature = errors.New("the release has no signature for its checksums")

// ErrMissingAsset is a release without a file the install needs.
var ErrMissingAsset = errors.New("the release lacks an asset")

// ErrNotInChecksums is an asset that the signed checksums file does not list.
var ErrNotInChecksums = errors.New("the signed checksums do not list the asset")

// ErrChecksum is an asset whose bytes are not the ones the signed checksums list.
var ErrChecksum = errors.New("the asset does not match its signed checksum")

const (
	sumsAsset = "sha256sums.txt"
	sigAsset  = "sha256sums.txt.sig"
	// sumsLimit is the most of a checksums file or its signature that is read.
	sumsLimit = 1 << 20
	// keygenProgram is the verifier: the tool the releases are signed with.
	keygenProgram = "ssh-keygen"
)

// token is a word that cannot be read by ssh-keygen as an option or split into two arguments.
var token = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.@:-]*$`)

// hasSigner is whether the list holds a key line: one that is not blank or a comment.
func hasSigner(signers []byte) bool {
	for line := range strings.SplitSeq(string(signers), "\n") {
		if t := strings.TrimSpace(line); t != "" && !strings.HasPrefix(t, "#") {
			return true
		}
	}
	return false
}

// verifySums is nil when sig is a signature of sums by a key of signers, for identity and in
// namespace, as ssh-keygen -Y verify says it. A verifier that cannot run is an error that is not
// ErrBadSignature, and never a pass.
func verifySums(ctx context.Context, runner execx.Runner, signers []byte, identity, namespace string, sums, sig []byte) (err error) {
	dir, err := os.MkdirTemp("", "release-verify-")
	if err != nil {
		return fmt.Errorf("cannot make a place to verify in: %w", err)
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	signersFile, sigFile := filepath.Join(dir, "signers"), filepath.Join(dir, "sums.sig")
	if err := os.WriteFile(signersFile, signers, 0o600); err != nil {
		return err
	}
	if err := os.WriteFile(sigFile, sig, 0o600); err != nil {
		return err
	}
	_, err = runner.Run(ctx, execx.Cmd{
		Name:  keygenProgram,
		Args:  []string{"-Y", "verify", "-f", signersFile, "-I", identity, "-n", namespace, "-s", sigFile},
		Stdin: bytes.NewReader(sums),
	})
	switch {
	case err == nil:
		return nil
	case execx.ExitedNonZero(err):
		return fmt.Errorf("%w: %w", ErrBadSignature, err)
	}
	return fmt.Errorf("cannot run %s to verify the signature: %w", keygenProgram, err)
}

// sumLine is one line of sha256sum's output: 64 lower-case hex digits, a space, a space or the
// binary marker, and a file name with no directory.
var sumLine = regexp.MustCompile(`^([0-9a-f]{64}) [ *]([^/\x00 ][^/\x00]*)$`)

// parseSums reads a checksums file strictly: every non-blank line must be a checksum line, a name
// may appear once, and a file with none is an error.
func parseSums(data []byte) (map[string]string, error) {
	out := map[string]string{}
	for line := range strings.SplitSeq(string(data), "\n") {
		if line == "" {
			continue
		}
		m := sumLine.FindStringSubmatch(line)
		if m == nil {
			return nil, fmt.Errorf("the checksums file has a line that is not a checksum line: %q", line)
		}
		if _, dup := out[m[2]]; dup {
			return nil, fmt.Errorf("the checksums file lists %s twice", m[2])
		}
		out[m[2]] = m[1]
	}
	if len(out) == 0 {
		return nil, errors.New("the checksums file lists nothing")
	}
	return out, nil
}
