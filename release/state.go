package release

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"

	"github.com/LongTermSupport/lts-agentic-go-kit/fsx"
)

// ErrNotInstalled is a state file that is not there: nothing has been installed through it.
var ErrNotInstalled = errors.New("nothing is recorded as installed")

// ErrBadState is a state file that cannot be trusted: not JSON, an unknown field, trailing data,
// or a record that names no release.
var ErrBadState = errors.New("the state file is not one this package wrote")

// ErrStateMismatch is a state file that records another repository.
var ErrStateMismatch = errors.New("the state file records another repository")

var sha256Hex = regexp.MustCompile(`^[0-9a-f]{64}$`)

// stateLimit is the most of a state file that is read.
const stateLimit = 1 << 20

// State is what an install records: what was resolved, what the asset hashed to, when, and every
// version installed through it, oldest first (the last is Version).
type State struct {
	Repo          string   `json:"repo"`
	Range         string   `json:"range"`
	Version       string   `json:"version"`
	AssetSHA256   string   `json:"asset_sha256"`
	InstalledAtMS int64    `json:"installed_at_ms"`
	History       []string `json:"history"`
}

// Status reads the state file at path. A file that is not there is ErrNotInstalled.
func Status(path string) (State, error) {
	f, err := os.Open(filepath.Clean(path))
	if fsx.Absent(err) {
		return State{}, fmt.Errorf("%w: no state file at %s", ErrNotInstalled, path)
	}
	if err != nil {
		return State{}, err
	}
	data, readErr := io.ReadAll(io.LimitReader(f, stateLimit+1))
	if err := errors.Join(readErr, f.Close()); err != nil {
		return State{}, fmt.Errorf("reading %s: %w", path, err)
	}
	if len(data) > stateLimit {
		return State{}, fmt.Errorf("%w: %s is over %d bytes", ErrBadState, path, stateLimit)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var st State
	if err := dec.Decode(&st); err != nil {
		return State{}, fmt.Errorf("%w: %s: %w", ErrBadState, path, err)
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return State{}, fmt.Errorf("%w: %s has data after the record", ErrBadState, path)
	}
	if err := st.check(); err != nil {
		return State{}, fmt.Errorf("%w: %s: %w", ErrBadState, path, err)
	}
	return st, nil
}

// check is whether the record names real releases, its last history entry being its version.
func (s State) check() error {
	if s.Repo == "" {
		return errors.New("no repository")
	}
	if _, err := ParseRange(s.Range); err != nil {
		return err
	}
	if _, err := ParseTag(s.Version); err != nil {
		return err
	}
	if !sha256Hex.MatchString(s.AssetSHA256) {
		return errors.New("the asset checksum is not 64 hex digits")
	}
	if s.InstalledAtMS <= 0 {
		return errors.New("no install time")
	}
	if len(s.History) == 0 || s.History[len(s.History)-1] != s.Version {
		return errors.New("the history does not end at the version")
	}
	for _, h := range s.History {
		if _, err := ParseTag(h); err != nil {
			return err
		}
	}
	return nil
}

// write stores the state at path, atomically.
func (s State) write(path string) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return fsx.WriteAtomic(path, "release state", append(data, '\n'), 0o644)
}

// then is the state after installing tag: history grown unless tag is already the last.
func (s State) then(repo, rng, tag, sha string, atMS int64) State {
	next := State{Repo: repo, Range: rng, Version: tag, AssetSHA256: sha, InstalledAtMS: atMS, History: append([]string(nil), s.History...)}
	if len(next.History) == 0 || next.History[len(next.History)-1] != tag {
		next.History = append(next.History, tag)
	}
	return next
}
