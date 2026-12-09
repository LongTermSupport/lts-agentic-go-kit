package ghlogin

import (
	"slices"
	"testing"
)

func FuzzParseNeverNamesAnActiveLoginThatIsNotWorking(f *testing.F) {
	f.Add([]byte(`{"hosts":{"github.com":[{"login":"a","active":true,"state":"success"},{"login":"b","active":false,"state":"success"}]}}`))
	f.Add([]byte(`{"hosts":{"github.com":[{"login":"a","active":true,"state":"error"}]}}`))
	f.Add([]byte(`{"hosts":{}}`))
	f.Add([]byte(`{}`))
	f.Add([]byte(`not json`))
	f.Add([]byte(``))
	f.Fuzz(func(t *testing.T, out []byte) {
		st, err := Parse(out)
		if err != nil {
			if st.Active != "" || len(st.Working) != 0 {
				t.Fatalf("a refused status carries %+v", st)
			}
			return
		}
		if st.Active != "" && !slices.Contains(st.Working, st.Active) {
			t.Fatalf("active %q is not among the working logins %q", st.Active, st.Working)
		}
	})
}
