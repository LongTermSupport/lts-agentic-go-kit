// Package githard is the one configuration every git this module starts runs under, so that a
// checkout's own config, which whoever can write the checkout writes, starts no program. It covers
// the keys whose names are fixed; a key whose name the repository chooses (a filter, diff or merge
// driver) is not reached by any override.
package githard

import (
	"os"
	"slices"
	"strconv"
	"strings"
)

// refusedProgram is the value of a program key that must start nothing: /usr/bin/false.
const refusedProgram = "false"

// OriginProxy is the proxy key of the remote gitx's verbs name.
const OriginProxy = "remote.origin.proxy"

// pairs is the command-scope configuration: every key with a fixed name that names a program git
// starts, or that makes a verb start one (signing and verifying run gpg.program, a submodule runs
// its own config, gc runs hooks). protocol.allow never with only https and ssh allowed closes
// every remote helper by name (ext::, remote.<name>.vcs, a url rewritten by url.<base>.insteadOf),
// git:// so core.gitProxy (a program per host pattern) has nothing to run for, and file (a local
// path or file://) and plain http, which the checkout's config could name to copy another of the
// host's repositories into it.
var pairs = [][2]string{
	{"core.fsmonitor", "false"},
	{"core.hooksPath", os.DevNull},
	{"core.pager", "cat"},
	{"core.editor", refusedProgram},
	{"sequence.editor", refusedProgram},
	{"core.askPass", ""},
	{"core.alternateRefsCommand", "true"},
	{"gpg.program", refusedProgram},
	{"gpg.openpgp.program", refusedProgram},
	{"gpg.x509.program", refusedProgram},
	{"gpg.ssh.program", refusedProgram},
	{"gpg.ssh.defaultKeyCommand", refusedProgram},
	{"commit.gpgSign", "false"},
	{"tag.gpgSign", "false"},
	{"tag.forceSignAnnotated", "false"},
	{"push.gpgSign", "false"},
	{"log.showSignature", "false"},
	{"merge.verifySignatures", "false"},
	{"protocol.allow", "never"},
	{"protocol.file.allow", "never"},
	{"protocol.http.allow", "never"},
	{"protocol.https.allow", "always"},
	{"protocol.ssh.allow", "always"},
	{"protocol.git.allow", "never"},
	{"protocol.ext.allow", "never"},
	{"remote.origin.uploadpack", "git-upload-pack"},
	{"remote.origin.receivepack", "git-receive-pack"},
	{"submodule.recurse", "false"},
	{"fetch.recurseSubmodules", "false"},
	{"status.submoduleSummary", "false"},
	{"gc.auto", "0"},
	{"maintenance.auto", "false"},
	// https: TLS verified, no proxy (an empty http.proxy also stops curl reading the *_proxy
	// variables) and no address override, unless the host's own config says otherwise (hostHTTP),
	// so a checkout cannot put a man in the middle of a request that carries the host's login.
	{"http.sslVerify", "true"},
	{"http.proxy", ""},
	{"http.curloptResolve", ""},
	// No cookie jar of the checkout's naming: a saved jar is a host file the fetch overwrites.
	{"http.cookieFile", ""},
	{"http.saveCookies", "false"},
	// git ranks remote.<name>.proxy above http.proxy; origin's is pinned here (and to the host's
	// own http.proxy by hostHTTP), any other remote's is refused by checkedRemote (mitmHTTPKey).
	{OriginProxy, ""},
}

// Pairs is the configuration as key and value, in a list the caller may add to.
func Pairs() [][2]string { return slices.Clone(pairs) }

// Env is pairs as git's command scope (GIT_CONFIG_COUNT and its keys and values), followed by the
// variables git ranks above any config for the pager and the editors.
func Env(pairs [][2]string) []string {
	env := []string{"GIT_CONFIG_COUNT=" + strconv.Itoa(len(pairs))}
	for i, p := range pairs {
		n := strconv.Itoa(i)
		env = append(env, "GIT_CONFIG_KEY_"+n+"="+p[0], "GIT_CONFIG_VALUE_"+n+"="+p[1])
	}
	return append(env, "GIT_PAGER=cat", "GIT_EDITOR="+refusedProgram, "GIT_SEQUENCE_EDITOR="+refusedProgram)
}

// Dropped is whether an inherited variable would add to or outrank the configuration Env gives:
// command-scope configuration (GIT_CONFIG_PARAMETERS is read after GIT_CONFIG_COUNT), and the
// variables that choose the ssh command. GIT_CONFIG_GLOBAL and GIT_CONFIG_SYSTEM stay: they name
// the host's own files.
func Dropped(key string) bool {
	switch key {
	case "GIT_CONFIG_PARAMETERS", "GIT_CONFIG_COUNT", "GIT_SSH", "GIT_SSH_COMMAND":
		return true
	}
	return strings.HasPrefix(key, "GIT_CONFIG_KEY_") || strings.HasPrefix(key, "GIT_CONFIG_VALUE_")
}
