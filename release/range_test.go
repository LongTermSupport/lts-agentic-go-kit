package release

import (
	"errors"
	"testing"
)

func TestParseTagReadsPlainReleaseTagsOnly(t *testing.T) {
	good := map[string]Version{
		"v1.2.3":   {1, 2, 3},
		"1.2.3":    {1, 2, 3},
		"v0.0.0":   {0, 0, 0},
		"v10.20.3": {10, 20, 3},
	}
	for tag, want := range good {
		got, err := ParseTag(tag)
		if err != nil || got != want {
			t.Errorf("%q: got %v, %v", tag, got, err)
		}
	}
	for _, tag := range []string{"", "v1", "v1.2", "v1.2.3-rc1", "v1.2.3+build", "v01.2.3", "v1.2.x", "release-1", "v1.2.3.4", "v-1.2.3", "v1.2.99999999999999999999"} {
		if _, err := ParseTag(tag); !errors.Is(err, ErrNotRelease) {
			t.Errorf("%q: err %v, want ErrNotRelease", tag, err)
		}
	}
}

func TestCompareOrdersByMajorMinorPatch(t *testing.T) {
	ordered := []Version{{0, 0, 1}, {0, 1, 0}, {0, 1, 9}, {0, 2, 0}, {1, 0, 0}, {1, 0, 10}, {2, 0, 0}}
	for i, a := range ordered {
		for j, b := range ordered {
			want := 0
			if i < j {
				want = -1
			} else if i > j {
				want = 1
			}
			if got := Compare(a, b); got != want {
				t.Errorf("Compare(%v, %v) = %d, want %d", a, b, got, want)
			}
		}
	}
}

func TestCaretRangesFollowComposerSemantics(t *testing.T) {
	for _, c := range []struct {
		rng     string
		inside  []string
		outside []string
	}{
		{"^1.2.3", []string{"1.2.3", "1.2.4", "1.9.0", "1.99.99"}, []string{"1.2.2", "1.1.9", "2.0.0", "0.9.0"}},
		{"^1.2", []string{"1.2.0", "1.9.9"}, []string{"1.1.9", "2.0.0"}},
		{"^1", []string{"1.0.0", "1.9.9"}, []string{"0.9.9", "2.0.0"}},
		{"^0.2.3", []string{"0.2.3", "0.2.9"}, []string{"0.2.2", "0.3.0", "1.0.0"}},
		{"^0.1", []string{"0.1.0", "0.1.7"}, []string{"0.0.9", "0.2.0"}},
		{"^0.0.3", []string{"0.0.3"}, []string{"0.0.2", "0.0.4", "0.1.0"}},
		{"^0.0", []string{"0.0.0", "0.0.9"}, []string{"0.1.0"}},
		{"^0", []string{"0.0.0", "0.9.9"}, []string{"1.0.0"}},
		{"1.2.3", []string{"1.2.3"}, []string{"1.2.4", "1.2.2", "1.3.0"}},
		{"v1.2.3", []string{"1.2.3"}, []string{"1.2.4"}},
	} {
		r, err := ParseRange(c.rng)
		if err != nil {
			t.Errorf("%q: %v", c.rng, err)
			continue
		}
		for _, s := range c.inside {
			if v := mustTag(t, s); !r.Contains(v) {
				t.Errorf("%q should contain %s", c.rng, s)
			}
		}
		for _, s := range c.outside {
			if v := mustTag(t, s); r.Contains(v) {
				t.Errorf("%q should not contain %s", c.rng, s)
			}
		}
	}
}

func TestParseRangeRefusesWhatItDoesNotKnow(t *testing.T) {
	for _, s := range []string{"", " ", "~1.2", "*", "1.x", ">=1.0", "^1.2.3 || ^2", "^", "^v", "^1.2.3-rc1", "1.2", "1", "^01.2", "^1.2.3.4", "latest", "^a.b"} {
		if _, err := ParseRange(s); !errors.Is(err, ErrBadRange) {
			t.Errorf("%q: err %v, want ErrBadRange", s, err)
		}
	}
}

func TestARangeSaysItself(t *testing.T) {
	r, err := ParseRange("^0.1")
	if err != nil || r.String() != "^0.1" {
		t.Fatalf("got %q, %v", r.String(), err)
	}
}

func mustTag(t *testing.T, s string) Version {
	t.Helper()
	v, err := ParseTag(s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// Contains agrees with Compare against the range's own bounds, for every version in a grid.
func TestContainsAgreesWithTheBounds(t *testing.T) {
	for _, s := range []string{"^0.0.3", "^0.2", "^1.2.3", "^0", "4.5.6"} {
		r, err := ParseRange(s)
		if err != nil {
			t.Fatal(err)
		}
		for major := uint64(0); major < 3; major++ {
			for minor := uint64(0); minor < 4; minor++ {
				for patch := uint64(0); patch < 7; patch++ {
					v := Version{major, minor, patch}
					want := Compare(v, r.lo) >= 0 && Compare(v, r.hi) < 0
					if got := r.Contains(v); got != want {
						t.Errorf("%s contains %v: %v, want %v", s, v, got, want)
					}
				}
			}
		}
	}
}

func FuzzParseRangeNeverPanicsAndRoundTrips(f *testing.F) {
	for _, s := range []string{"^1.2.3", "^0.1", "1.2.3", "~1", "", "^^1", "^1.2.3.4"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		r, err := ParseRange(s)
		if err != nil {
			if !errors.Is(err, ErrBadRange) {
				t.Fatalf("%q: error %v is not ErrBadRange", s, err)
			}
			return
		}
		again, err := ParseRange(r.String())
		if err != nil || again != r {
			t.Fatalf("%q: %v does not round-trip: %v, %v", s, r, again, err)
		}
	})
}
