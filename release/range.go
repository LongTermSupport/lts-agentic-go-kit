// Package release resolves the newest signed release of a repository inside a version range, and
// installs it: the range is Composer's caret (^1.2, ^0.1) or one exact version, the release list
// comes from a Source (GitHub, or a fake in tests), and the asset is installed only when the
// checksums file that lists it carries a signature by a key the caller pinned. The package fetches
// no key, signs nothing, and never updates by itself: a caller decides when to run it, and
// records what it installed in a state file it can roll back from.
package release

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Version is a release's major, minor and patch. Pre-releases and build metadata are not
// releases here: ParseTag refuses them, so a range never selects one.
type Version struct{ Major, Minor, Patch uint64 }

// String is the version as a tag without its v.
func (v Version) String() string { return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch) }

// ErrNotRelease is a tag that is not a plain release version (v1.2.3 or 1.2.3).
var ErrNotRelease = errors.New("not a release version")

// ErrBadRange is a range this package does not read.
var ErrBadRange = errors.New("not a version range this package reads")

// ParseTag reads a release tag: an optional v, then major.minor.patch, each a decimal number with
// no leading zero. Anything else, a pre-release or build metadata included, is ErrNotRelease.
func ParseTag(tag string) (Version, error) {
	parts, err := numbers(strings.TrimPrefix(tag, "v"), 3)
	if err != nil || len(parts) != 3 {
		return Version{}, fmt.Errorf("%w: %q", ErrNotRelease, tag)
	}
	return Version{parts[0], parts[1], parts[2]}, nil
}

// Compare is -1, 0 or 1 as a is older than, equal to or newer than b.
func Compare(a, b Version) int {
	for _, d := range [3][2]uint64{{a.Major, b.Major}, {a.Minor, b.Minor}, {a.Patch, b.Patch}} {
		switch {
		case d[0] < d[1]:
			return -1
		case d[0] > d[1]:
			return 1
		}
	}
	return 0
}

// Range is the versions a caller accepts: from lo up to, not including, hi.
type Range struct {
	text   string
	lo, hi Version
}

// String is the range as written, normalised (no v).
func (r Range) String() string { return r.text }

// Contains is whether v is inside the range.
func (r Range) Contains(v Version) bool { return Compare(v, r.lo) >= 0 && Compare(v, r.hi) < 0 }

// ParseRange reads ^M, ^M.m or ^M.m.p (the caret: the version, and everything up to the next
// change of the leftmost non-zero part) or an exact M.m.p. An optional v is allowed before the
// numbers. Nothing else is read: no ~, no wildcard, no pre-release, no alternatives.
func ParseRange(s string) (Range, error) {
	bad := fmt.Errorf("%w: %q", ErrBadRange, s)
	body, caret := strings.CutPrefix(s, "^")
	parts, err := numbers(strings.TrimPrefix(body, "v"), 3)
	if err != nil || len(parts) == 0 || (!caret && len(parts) != 3) {
		return Range{}, bad
	}
	if !caret {
		v := Version{parts[0], parts[1], parts[2]}
		return Range{text: v.String(), lo: v, hi: Version{v.Major, v.Minor, v.Patch + 1}}, nil
	}
	lo := Version{parts[0], 0, 0}
	if len(parts) > 1 {
		lo.Minor = parts[1]
	}
	if len(parts) > 2 {
		lo.Patch = parts[2]
	}
	text := "^" + strings.Join(strings.Split(lo.String(), ".")[:len(parts)], ".")
	return Range{text: text, lo: lo, hi: caretCeiling(lo, len(parts))}, nil
}

// caretCeiling is the first version the caret on lo, written with given parts, does not reach:
// the next change of the leftmost non-zero part, where a part not written counts as the end.
func caretCeiling(lo Version, given int) Version {
	switch {
	case lo.Major > 0 || given == 1:
		return Version{lo.Major + 1, 0, 0}
	case lo.Minor > 0 || given == 2:
		return Version{0, lo.Minor + 1, 0}
	}
	return Version{0, 0, lo.Patch + 1}
}

// numbers reads up to most dot-separated decimal numbers, none with a leading zero or a sign,
// none past 63 bits, so a ceiling made by adding one cannot wrap.
func numbers(s string, most int) ([]uint64, error) {
	if s == "" {
		return nil, ErrBadRange
	}
	fields := strings.Split(s, ".")
	if len(fields) > most {
		return nil, ErrBadRange
	}
	out := make([]uint64, 0, len(fields))
	for _, f := range fields {
		if f == "" || (len(f) > 1 && f[0] == '0') || strings.TrimLeft(f, "0123456789") != "" {
			return nil, ErrBadRange
		}
		n, err := strconv.ParseUint(f, 10, 63)
		if err != nil {
			return nil, ErrBadRange
		}
		out = append(out, n)
	}
	return out, nil
}
