package release

import (
	"context"
	"math"
	"testing"
)

// The largest bound bounds nothing, and must not wrap into reading nothing.
func TestFetchWithTheLargestBoundReadsEverything(t *testing.T) {
	fake := githubServer(t, nil, 0)
	g := &GitHub{APIBase: fake.srv.URL}
	data, err := g.Fetch(context.Background(), fake.srv.URL+"/file", math.MaxInt64)
	if err != nil || string(data) != "0123456789" {
		t.Fatalf("got %q, %v", data, err)
	}
}
