package main

import (
	"encoding/json"
	"testing"
)

func FuzzLoadLayoutAcceptsOnlyOneKnownDocument(f *testing.F) {
	for _, seed := range []string{
		`{"shellAliases": [], "aliasAdvice": ""}`,
		`{"shellAliases": ["launch"], "aliasAdvice": "use the launcher"}`,
		`{}`,
		`{} {}`,
		`{} }`,
		`{} ]`,
		`{"unknown": 1}`,
		`[]`,
		`null`,
		``,
	} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if _, err := loadLayout(data); err == nil && !json.Valid(data) {
			t.Fatalf("accepted %q, which is not one JSON document", data)
		}
	})
}
