package gitx

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// An ssh:// URL with neither a user nor a port is a plain host; a port is split off only after
// the last "@", and an scp-like URL needs a host before its colon.
func TestParseSSHURLShapes(t *testing.T) {
	for url, want := range map[string]sshRemote{
		"ssh://github.com/o/r":         {host: "github.com", path: "/o/r"},
		"ssh://git@github.com/o/r":     {host: "git@github.com", path: "/o/r"},
		"ssh://git@github.com:22/o/r":  {host: "git@github.com", path: "/o/r"},
		"ssh://github.com:2222/~u/r":   {host: "github.com", port: "2222", path: "~u/r"},
		"git@github.com:o/r.git":       {host: "git@github.com", path: "o/r.git"},
		"github.com:o/r":               {host: "github.com", path: "o/r"},
		"ssh://user:pw@github.com/o/r": {host: "user:pw@github.com", path: "/o/r"},
		"ssh://git@github.com:443/o/r": {host: "git@github.com", port: "443", path: "/o/r"},
	} {
		got, err := parseSSHURL(url)
		if err != nil || got.host != want.host || got.port != want.port || got.path != want.path {
			t.Errorf("%q: %+v, %v; want %+v", url, got, err, want)
		}
	}
	for _, url := range []string{":r", "/x:r", "ssh://github.com:ab/o/r", "ssh://github.com", "https://github.com/o/r"} {
		if _, err := parseSSHURL(url); !errors.Is(err, errTrustedShape) {
			t.Errorf("%q: %v, want errTrustedShape", url, err)
		}
	}
}

// GitHub's 443 endpoint is github.com, with or without a user; any other pairing is left alone.
func TestCanonicalSSH(t *testing.T) {
	for _, c := range []struct{ host, port, wantHost, wantPort string }{
		{"ssh.github.com", "443", "github.com", ""},
		{"git@ssh.github.com", "443", "git@github.com", ""},
		{"@ssh.github.com", "443", "@github.com", ""},
		{"ssh.github.com", "22", "ssh.github.com", ""},
		{"ssh.github.com", "2222", "ssh.github.com", "2222"},
		{"ssh.github.com", "", "ssh.github.com", ""},
		{"github.com", "443", "github.com", "443"},
		{"git@example.com", "443", "git@example.com", "443"},
		{"git@github.com", "22", "git@github.com", ""},
	} {
		host, port := canonicalSSH(c.host, c.port)
		if host != c.wantHost || port != c.wantPort {
			t.Errorf("%s:%s: %s:%s, want %s:%s", c.host, c.port, host, port, c.wantHost, c.wantPort)
		}
	}
}

// A value-taking flag with nothing after it names nothing and is not read past the end.
func TestSSHOverridesReadsFlagsWithAndWithoutValues(t *testing.T) {
	for command, want := range map[string]sshTarget{
		"ssh -p":                    {},
		"ssh -l":                    {},
		"ssh -o":                    {},
		"ssh -p 2222":               {port: "2222"},
		"ssh -l bob -p 22":          {user: "bob", port: "22"},
		"ssh -o Port=2200 -p 22":    {port: "2200"},
		"ssh -oHostName=h -p":       {host: "h"},
		"ssh -o User=u -o Port=1":   {user: "u", port: "1"},
		"ssh -o HostName=a -p 3 -x": {host: "a", port: "3"},
	} {
		if got := sshOverrides(command); got != want {
			t.Errorf("%q: %+v, want %+v", command, got, want)
		}
	}
}

// An insteadOf with an empty value would match every URL, so it rewrites none.
func TestRewriteURLIgnoresAnEmptyPrefix(t *testing.T) {
	entries := []configEntry{{"global", "url.ssh://x/.insteadof", ""}}
	if got := rewriteURL(entries, "https://a/b"); got != "https://a/b" {
		t.Errorf("rewritten to %q", got)
	}
}

// A gitfile of exactly gitfileMax bytes is read; one byte more, or one holding a NUL (even as its
// first byte), is not text git wrote.
func TestReadSmallLimits(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("exact", strings.Repeat("a", gitfileMax))
	write("over", strings.Repeat("a", gitfileMax+1))
	write("nul-first", "\x00abc")
	write("nul-last", "abc\x00")
	write("plain", "gitdir: /x\n")
	if got, err := readSmall(dir, "exact"); err != nil || len(got) != gitfileMax {
		t.Errorf("exact: %d bytes, %v", len(got), err)
	}
	if got, err := readSmall(dir, "plain"); err != nil || got != "gitdir: /x\n" {
		t.Errorf("plain: %q, %v", got, err)
	}
	for _, name := range []string{"over", "nul-first", "nul-last"} {
		if _, err := readSmall(dir, name); err == nil {
			t.Errorf("%s was read", name)
		}
	}
}
