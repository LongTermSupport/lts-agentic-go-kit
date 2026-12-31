package release

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

// Asset is one downloadable file of a release.
type Asset struct{ Name, URL string }

// Release is a published release: its tag and its assets.
type Release struct {
	Tag    string
	Assets []Asset
}

// asset is the release's asset of that name.
func (r Release) asset(name string) (Asset, bool) {
	for _, a := range r.Assets {
		if a.Name == name {
			return a, true
		}
	}
	return Asset{}, false
}

// Source is where releases come from: the list of a repository's releases, and the bytes of an
// asset, never more than limit of them.
type Source interface {
	List(ctx context.Context, repo string) ([]Release, error)
	Fetch(ctx context.Context, url string, limit int64) ([]byte, error)
}

// ErrNoRelease is a repository with no release inside the range.
var ErrNoRelease = errors.New("no release inside the range")

// ErrTooLarge is a download over its limit.
var ErrTooLarge = errors.New("the download is larger than its limit")

// ErrBadRepo is a repository name that is not owner/name.
var ErrBadRepo = errors.New("not an owner/name repository")

// ErrTooManyPages is a release list that runs past the page cap: nothing is chosen from a part.
var ErrTooManyPages = errors.New("the release list is longer than the page cap")

// Pick is the newest release of the list inside the range, and its version. A tag that is not a
// plain release version is not a candidate. With none inside, the error names the newest release
// outside the range, so a caller can say that a change of range is needed.
func Pick(releases []Release, rng Range) (Release, Version, error) {
	var best, newest Release
	var bestV, newestV Version
	found, seen := false, false
	for _, r := range releases {
		v, err := ParseTag(r.Tag)
		if err != nil {
			continue
		}
		if !seen || Compare(v, newestV) > 0 {
			newest, newestV, seen = r, v, true
		}
		if rng.Contains(v) && (!found || Compare(v, bestV) > 0) {
			best, bestV, found = r, v, true
		}
	}
	switch {
	case found:
		return best, bestV, nil
	case seen:
		return Release{}, Version{}, fmt.Errorf("%w %s; the newest release is %s", ErrNoRelease, rng, newest.Tag)
	}
	return Release{}, Version{}, fmt.Errorf("%w %s; the repository has no release", ErrNoRelease, rng)
}

// Fake is a Source for tests: releases by repository and file bytes by URL.
type Fake struct {
	Releases map[string][]Release
	Files    map[string][]byte
}

// List is the repository's releases; a repository the fake does not hold is an error.
func (f *Fake) List(_ context.Context, repo string) ([]Release, error) {
	r, ok := f.Releases[repo]
	if !ok {
		return nil, fmt.Errorf("the fake holds no repository %s", repo)
	}
	return r, nil
}

// Fetch is the file's bytes; a URL the fake does not hold is an error.
func (f *Fake) Fetch(_ context.Context, url string, limit int64) ([]byte, error) {
	data, ok := f.Files[url]
	if !ok {
		return nil, fmt.Errorf("the fake holds no file %s", url)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%w: %s", ErrTooLarge, url)
	}
	return data, nil
}

// perPage is how many releases one page of the GitHub API asks for, its most.
const perPage = 100

// defaultMaxPages bounds a list: past it the list is refused, never cut.
const defaultMaxPages = 20

// listBodyLimit is the most of one page of the list that is read.
const listBodyLimit = 16 << 20

// repoName is an owner/name that cannot reach another API path.
var repoName = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)

// repoValid is whether repo is an owner/name that cannot reach another API path: no segment
// starts with a dot.
func repoValid(repo string) bool {
	return repoName.MatchString(repo) && !strings.HasPrefix(repo, ".") && !strings.Contains(repo, "/.")
}

// GitHub is a Source over the GitHub releases API of public repositories. Drafts and
// pre-releases are not listed. Token, when set, is sent to the API host alone, and only over https.
type GitHub struct {
	// Client is the HTTP client; nil is http.DefaultClient.
	Client *http.Client
	// APIBase is the API's address; "" is https://api.github.com.
	APIBase string
	Token   string
	// MaxPages is the page cap; 0 is 20.
	MaxPages int
}

func (g *GitHub) client() *http.Client {
	if g.Client != nil {
		return g.Client
	}
	return http.DefaultClient
}

func (g *GitHub) base() string {
	if g.APIBase != "" {
		return strings.TrimSuffix(g.APIBase, "/")
	}
	return "https://api.github.com"
}

// List is every release of repo, page by page. A page that is full and then the cap is an error.
func (g *GitHub) List(ctx context.Context, repo string) ([]Release, error) {
	if !repoValid(repo) {
		return nil, fmt.Errorf("%w: %q", ErrBadRepo, repo)
	}
	most := g.MaxPages
	if most == 0 {
		most = defaultMaxPages
	}
	var out []Release
	for page := 1; page <= most; page++ {
		body, err := g.get(ctx, fmt.Sprintf("%s/repos/%s/releases?per_page=%d&page=%d", g.base(), repo, perPage, page), listBodyLimit)
		if err != nil {
			return nil, err
		}
		var wire []struct {
			Tag        string `json:"tag_name"`
			Draft      bool   `json:"draft"`
			Prerelease bool   `json:"prerelease"`
			Assets     []struct {
				Name string `json:"name"`
				URL  string `json:"browser_download_url"`
			} `json:"assets"`
		}
		if err := json.Unmarshal(body, &wire); err != nil {
			return nil, fmt.Errorf("the release list of %s is not a list of releases: %w", repo, err)
		}
		for _, w := range wire {
			if w.Draft || w.Prerelease {
				continue
			}
			r := Release{Tag: w.Tag}
			for _, a := range w.Assets {
				r.Assets = append(r.Assets, Asset{Name: a.Name, URL: a.URL})
			}
			out = append(out, r)
		}
		if len(wire) < perPage {
			return out, nil
		}
	}
	return nil, fmt.Errorf("%w: %s has more than %d pages", ErrTooManyPages, repo, most)
}

// Fetch is the body at rawURL (http or https), at most limit bytes.
func (g *GitHub) Fetch(ctx context.Context, rawURL string, limit int64) ([]byte, error) {
	return g.get(ctx, rawURL, limit)
}

func (g *GitHub) get(ctx context.Context, rawURL string, limit int64) ([]byte, error) {
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return nil, fmt.Errorf("%q is not an http or https address", rawURL)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, http.NoBody)
	if err != nil {
		return nil, err
	}
	if base, err := url.Parse(g.base()); err == nil && g.Token != "" && u.Scheme == "https" && u.Host == base.Host {
		req.Header.Set("Authorization", "Bearer "+g.Token)
	}
	resp, err := g.client().Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching %s: %w", rawURL, err)
	}
	body, readErr := io.ReadAll(io.LimitReader(resp.Body, min(limit, math.MaxInt64-1)+1))
	if err := errors.Join(readErr, resp.Body.Close()); err != nil {
		return nil, fmt.Errorf("reading %s: %w", rawURL, err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s answered %d", rawURL, resp.StatusCode)
	}
	if int64(len(body)) > limit {
		return nil, fmt.Errorf("%w: %s", ErrTooLarge, rawURL)
	}
	return body, nil
}
