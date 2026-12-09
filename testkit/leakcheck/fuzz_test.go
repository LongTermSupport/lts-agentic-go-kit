package leakcheck

import "testing"

func FuzzParseOfAStackDump(f *testing.F) {
	f.Add("goroutine 1 [running]:\nmain.main()\n\ngoroutine 7 [chan receive]:\nx.y()\n")
	f.Add("goroutine x [running]:\n")
	f.Add("goroutine")
	f.Add("")
	f.Add("\n\n\n\n")
	f.Fuzz(func(t *testing.T, dump string) {
		for _, g := range parse(dump) {
			if g.id <= 0 {
				t.Fatalf("goroutine %+v", g)
			}
		}
	})
}
