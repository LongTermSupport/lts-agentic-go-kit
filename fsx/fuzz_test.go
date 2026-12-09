package fsx

import (
	"bytes"
	"errors"
	"testing"
)

func FuzzReadUpToReturnsAllOfWhatFitsAndRefusesTheRest(f *testing.F) {
	f.Add([]byte("hello"), int64(5))
	f.Add([]byte("hello"), int64(4))
	f.Add([]byte(""), int64(0))
	f.Add([]byte("x"), int64(0))
	f.Add([]byte("x"), int64(-1))
	f.Fuzz(func(t *testing.T, data []byte, limit int64) {
		got, err := ReadUpTo(bytes.NewReader(data), "name", limit)
		switch {
		case limit < 0:
			if err == nil || errors.Is(err, ErrTooLarge) {
				t.Fatalf("negative bound %d: %v", limit, err)
			}
		case int64(len(data)) <= limit:
			if err != nil || !bytes.Equal(got, data) {
				t.Fatalf("%d bytes under %d: %q, %v", len(data), limit, got, err)
			}
		default:
			if !errors.Is(err, ErrTooLarge) || got != nil {
				t.Fatalf("%d bytes over %d: %q, %v", len(data), limit, got, err)
			}
		}
	})
}
