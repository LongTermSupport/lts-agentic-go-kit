package procend

import (
	"bufio"
	"errors"
	"io/fs"
	"strings"
	"testing"
)

func TestAStatusThatCannotBeReadForAnotherReasonIsAnErrorNamingTheProcess(t *testing.T) {
	read := func(string) ([]byte, error) { return nil, fs.ErrPermission }
	ended, err := endedBy(read, 7)
	if ended || !errors.Is(err, fs.ErrPermission) || !strings.Contains(err.Error(), "process 7") {
		t.Fatalf("endedBy = %v, %v", ended, err)
	}
}

func TestAStatusThatSaysNothingUsefulIsAnErrorNamingTheProcess(t *testing.T) {
	read := func(string) ([]byte, error) { return []byte("Name:\tx\n"), nil }
	ended, err := endedBy(read, 7)
	if ended || err == nil || !strings.Contains(err.Error(), "process 7") {
		t.Fatalf("endedBy = %v, %v", ended, err)
	}
}

func TestAStatusOfAVanishedProcessHasEnded(t *testing.T) {
	read := func(string) ([]byte, error) { return nil, fs.ErrNotExist }
	if ended, err := endedBy(read, 7); !ended || err != nil {
		t.Fatalf("endedBy = %v, %v", ended, err)
	}
}

func TestAStatusLineLongerThanTheScannerTakesIsAnError(t *testing.T) {
	status := "State:\tZ (zombie)\nThreads:\t1\nNote:\t" + strings.Repeat("x", bufio.MaxScanTokenSize) + "\n"
	if _, err := endedIn([]byte(status)); !errors.Is(err, bufio.ErrTooLong) {
		t.Fatalf("endedIn = %v", err)
	}
}
