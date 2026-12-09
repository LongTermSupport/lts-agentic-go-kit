package ui

import "testing"

func FuzzParsePickedSplitsOutTheKeyAndLosesNothing(f *testing.F) {
	for _, seed := range []string{"", "row", "enter\nrow", "enter\n", "\nrow", "a\nb\nc", "esc\n\n"} {
		f.Add(seed, true)
		f.Add(seed, false)
	}
	f.Fuzz(func(t *testing.T, out string, withKey bool) {
		key, row, err := parsePicked(out, withKey)
		switch {
		case !withKey:
			if err != nil || key != "" || row != out {
				t.Fatalf("without a key: %q %q %v", key, row, err)
			}
		case err != nil:
			if key != "" || row != "" {
				t.Fatalf("refused output carries %q %q", key, row)
			}
		default:
			if key+"\n"+row != out {
				t.Fatalf("%q and %q do not make %q", key, row, out)
			}
		}
	})
}
