package stdinread

import (
	"bytes"
	"io"
	"testing"
)

// notATerminal keeps the fuzz targets off the terminal check, which a byte reader never trips.
func notATerminal(any) bool { return false }

func FuzzReadIsTheInputCutAtTheLimit(f *testing.F) {
	f.Add([]byte("hello\n"), int64(16))
	f.Add([]byte("hello\n"), int64(3))
	f.Add([]byte(""), int64(1))
	f.Fuzz(func(t *testing.T, data []byte, limit int64) {
		limit = 1 + (limit&0x7fffffff)%64
		got, err := Read(bytes.NewReader(data), Options{Prog: "p", Limit: limit, IsTerminal: notATerminal, Err: io.Discard})
		if err != nil {
			return
		}
		want := data[:min(int64(len(data)), limit)]
		if !bytes.Equal(got, want) {
			t.Fatalf("read %q of %q under %d, want %q", got, data, limit, want)
		}
	})
}

func FuzzReadLineSplitsAtTheFirstLineEnd(f *testing.F) {
	f.Add([]byte("first\nsecond\n"))
	f.Add([]byte("only"))
	f.Add([]byte("\n"))
	f.Add([]byte(""))
	f.Add([]byte("a\r\nb"))
	f.Fuzz(func(t *testing.T, data []byte) {
		line, rest, err := ReadLine(bytes.NewReader(data), Options{Prog: "p", IsTerminal: notATerminal, Err: io.Discard})
		if err != nil {
			return
		}
		after, readErr := io.ReadAll(rest)
		if readErr != nil {
			t.Fatal(readErr)
		}
		want, tail, found := bytes.Cut(data, []byte("\n"))
		if !bytes.Equal(line, want) || (found && !bytes.Equal(after, tail)) || (!found && len(after) != 0) {
			t.Fatalf("%q split into %q and %q", data, line, after)
		}
	})
}
