package release

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func rel(tag string) Release { return Release{Tag: tag} }

func mustRange(t *testing.T, s string) Range {
	t.Helper()
	r, err := ParseRange(s)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestPickTakesTheNewestInsideTheRange(t *testing.T) {
	got, v, err := Pick([]Release{rel("v0.1.2"), rel("v0.1.10"), rel("v0.2.0"), rel("v0.1.9"), rel("v0.0.9")}, mustRange(t, "^0.1"))
	if err != nil || got.Tag != "v0.1.10" || v != (Version{0, 1, 10}) {
		t.Fatalf("got %v %v, %v", got.Tag, v, err)
	}
}

func TestPickSkipsTagsThatAreNotReleases(t *testing.T) {
	got, v, err := Pick([]Release{rel("v1.5.0-rc1"), rel("nightly"), rel("v1.4.0"), rel("v1.5.0+x")}, mustRange(t, "^1"))
	if err != nil || got.Tag != "v1.4.0" || v != (Version{1, 4, 0}) {
		t.Fatalf("got %v, %v", got.Tag, err)
	}
}

func TestPickNamesTheNewestOutsideTheRangeWhenNothingIsInside(t *testing.T) {
	rng := mustRange(t, "^0.1")
	none, at, err := Pick([]Release{rel("v0.2.0"), rel("v0.3.1"), rel("v0.0.9")}, rng)
	if !errors.Is(err, ErrNoRelease) || !strings.Contains(err.Error(), "v0.3.1") || !strings.Contains(err.Error(), "^0.1") || none.Tag != "" || at != (Version{}) {
		t.Fatalf("err %v", err)
	}
	if _, _, err := Pick(nil, rng); !errors.Is(err, ErrNoRelease) {
		t.Fatalf("err %v", err)
	}
}

func TestTheFakeAnswersFromItsTables(t *testing.T) {
	f := &Fake{Releases: map[string][]Release{"o/r": {rel("v1.0.0")}}, Files: map[string][]byte{"https://dl.test/a": []byte("abc")}}
	got, err := f.List(context.Background(), "o/r")
	if err != nil || len(got) != 1 {
		t.Fatalf("got %v, %v", got, err)
	}
	if _, err := f.List(context.Background(), "o/none"); err == nil {
		t.Fatal("an unknown repository must be an error")
	}
	data, err := f.Fetch(context.Background(), "https://dl.test/a", 10)
	if err != nil || string(data) != "abc" {
		t.Fatalf("got %q, %v", data, err)
	}
	if _, err := f.Fetch(context.Background(), "https://dl.test/a", 2); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("err %v", err)
	}
	if _, err := f.Fetch(context.Background(), "https://dl.test/none", 10); err == nil {
		t.Fatal("an unknown file must be an error")
	}
}

func writeText(t *testing.T, w http.ResponseWriter, text string) {
	t.Helper()
	if _, err := w.Write([]byte(text)); err != nil {
		t.Error(err)
	}
}

// gh is a fake GitHub: pages of releases from the API path, and one file.
type gh struct {
	srv  *httptest.Server
	seen []string
}

func githubServer(t *testing.T, pages [][]map[string]any, status int) *gh {
	t.Helper()
	g := &gh{}
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/o/r/releases", func(w http.ResponseWriter, r *http.Request) {
		g.seen = append(g.seen, r.URL.RawQuery+" auth="+r.Header.Get("Authorization"))
		if status != 0 {
			http.Error(w, "nope", status)
			return
		}
		var n int
		if _, err := fmt.Sscanf(r.URL.Query().Get("page"), "%d", &n); err != nil || n < 1 {
			http.Error(w, "bad page", http.StatusBadRequest)
			return
		}
		page := []map[string]any{}
		if n <= len(pages) {
			page = pages[n-1]
		}
		if err := json.NewEncoder(w).Encode(page); err != nil {
			t.Error(err)
		}
	})
	mux.HandleFunc("/file", func(w http.ResponseWriter, r *http.Request) {
		g.seen = append(g.seen, "file auth="+r.Header.Get("Authorization"))
		writeText(t, w, "0123456789")
	})
	g.srv = httptest.NewServer(mux)
	t.Cleanup(g.srv.Close)
	return g
}

func ghRelease(tag string, draft, pre bool, assets ...string) map[string]any {
	var as []map[string]any
	for _, a := range assets {
		as = append(as, map[string]any{"name": a, "browser_download_url": "https://dl.test/" + tag + "/" + a})
	}
	return map[string]any{"tag_name": tag, "draft": draft, "prerelease": pre, "assets": as}
}

func TestGitHubListsEveryPageAndSkipsDraftsAndPrereleases(t *testing.T) {
	full := make([]map[string]any, perPage)
	for i := range full {
		full[i] = ghRelease(fmt.Sprintf("v1.0.%d", i), false, false, "sha256sums.txt")
	}
	last := []map[string]any{ghRelease("v1.1.0", false, false, "x"), ghRelease("v1.2.0", true, false), ghRelease("v1.3.0-rc1", false, true)}
	fake := githubServer(t, [][]map[string]any{full, last}, 0)
	got, err := (&GitHub{APIBase: fake.srv.URL, Token: "tok"}).List(context.Background(), "o/r")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != perPage+1 || got[len(got)-1].Tag != "v1.1.0" || got[0].Assets[0].Name != "sha256sums.txt" {
		t.Fatalf("got %d releases, last %v", len(got), got[len(got)-1])
	}
	if len(fake.seen) != 2 || !strings.HasSuffix(fake.seen[0], "auth=") || !strings.Contains(fake.seen[1], "page=2") {
		t.Fatalf("requests %v", fake.seen)
	}
}

func TestGitHubRefusesWhatItCannotTrust(t *testing.T) {
	ctx := context.Background()
	for _, status := range []int{http.StatusForbidden, http.StatusTooManyRequests, http.StatusNotFound, http.StatusInternalServerError} {
		fake := githubServer(t, nil, status)
		if got, err := (&GitHub{APIBase: fake.srv.URL}).List(ctx, "o/r"); err == nil || !strings.Contains(err.Error(), fmt.Sprint(status)) {
			t.Errorf("status %d: got %v, %v", status, got, err)
		}
	}
	fake := githubServer(t, nil, 0)
	for _, repo := range []string{"", "o", "a/..", "./r", "o/.", "o/r/x", "../etc", "o/r?x=1", "o/ r", "/r"} {
		if _, err := (&GitHub{APIBase: fake.srv.URL}).List(ctx, repo); !errors.Is(err, ErrBadRepo) {
			t.Errorf("repo %q: err %v", repo, err)
		}
	}
}

func TestGitHubStopsAtThePageCapWithATypedError(t *testing.T) {
	full := make([]map[string]any, perPage)
	for i := range full {
		full[i] = ghRelease(fmt.Sprintf("v2.0.%d", i), false, false)
	}
	fake := githubServer(t, [][]map[string]any{full, full, full}, 0)
	if _, err := (&GitHub{APIBase: fake.srv.URL, MaxPages: 2}).List(context.Background(), "o/r"); !errors.Is(err, ErrTooManyPages) {
		t.Fatalf("err %v", err)
	}
}

func TestGitHubReadsABodyThatIsNotAListAsAnError(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/o/r/releases", func(w http.ResponseWriter, _ *http.Request) { writeText(t, w, `{"message":"x"}`) })
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	if _, err := (&GitHub{APIBase: srv.URL}).List(context.Background(), "o/r"); err == nil {
		t.Fatal("want an error")
	}
}

func TestTheTokenGoesOverHTTPSToTheAPIHostAlone(t *testing.T) {
	var auth string
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		writeText(t, w, "[]")
	}))
	t.Cleanup(srv.Close)
	g := &GitHub{Client: srv.Client(), APIBase: srv.URL, Token: "tok"}
	if _, err := g.List(context.Background(), "o/r"); err != nil || auth != "Bearer tok" {
		t.Fatalf("auth %q, %v", auth, err)
	}
}

func TestFetchBoundsTheBodyAndKeepsTheTokenToTheAPIHost(t *testing.T) {
	fake := githubServer(t, nil, 0)
	g := &GitHub{APIBase: fake.srv.URL, Token: "tok"}
	data, err := g.Fetch(context.Background(), fake.srv.URL+"/file", 10)
	if err != nil || string(data) != "0123456789" {
		t.Fatalf("got %q, %v", data, err)
	}
	if _, err := g.Fetch(context.Background(), fake.srv.URL+"/file", 9); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("err %v", err)
	}
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("the token went to another host")
		}
		writeText(t, w, "x")
	}))
	t.Cleanup(other.Close)
	if _, err := g.Fetch(context.Background(), other.URL+"/f", 10); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(fake.seen[0], "auth=") {
		t.Fatalf("the token went over plain http: %v", fake.seen)
	}
	for _, bad := range []string{"file:///etc/passwd", "ftp://x/y", "/relative", ""} {
		if _, err := g.Fetch(context.Background(), bad, 10); err == nil {
			t.Errorf("%q: want an error", bad)
		}
	}
	if _, err := g.Fetch(context.Background(), fake.srv.URL+"/missing", 10); err == nil {
		t.Error("a 404 must be an error")
	}
}
