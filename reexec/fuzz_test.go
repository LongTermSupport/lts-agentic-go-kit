package reexec

import (
	"strings"
	"testing"
)

func FuzzParseReadyAcceptsOnlyAReadyLineWithAPositivePid(f *testing.F) {
	for _, seed := range []string{"ready 42\n", "ready 42", "ready 0\n", "ready -1\n", "ready +7\n", "ready 007\n", "ready \n", "ready 99999999999999999999\n", "", "go 1\n", "ready 1\nready 2\n"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, line string) {
		pid, err := parseReady(line)
		if err != nil {
			if pid != 0 {
				t.Fatalf("a refused line gave pid %d", pid)
			}
			return
		}
		if pid <= 0 || !strings.HasPrefix(line, readyWord+" ") || !strings.HasSuffix(line, "\n") {
			t.Fatalf("accepted %q as pid %d", line, pid)
		}
	})
}
