// Package githard is the one configuration every git this module starts runs under, against a
// checkout's own config, which whoever can write the checkout writes and which names programs git
// starts. Command-scope pairs answer the keys whose names are fixed. Which transports may run and
// whether a missing object is fetched are set in the environment, which git ranks above any key.
// A key whose name the repository chooses (a filter, diff or merge driver) is reached by neither.
// A config hook has such a name too, and is switched off by its event instead (hookEvents).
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
// its own config, gc runs hooks). The protocol keys say the same as GIT_ALLOW_PROTOCOL (Env),
// which is what holds: a checkout can allow a protocol of its own naming, which no pair foresees.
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

// hookEvents are the hooks githooks(5) names. A config hook (hook.<name>.command) has a name the
// repository chooses, but git 2.55 has a switch per event, whose name is fixed.
var hookEvents = strings.Fields(`applypatch-msg pre-applypatch post-applypatch pre-commit
	pre-merge-commit prepare-commit-msg commit-msg post-commit pre-rebase post-checkout post-merge
	pre-push pre-receive update proc-receive post-receive post-update reference-transaction
	receive-report push-to-checkout pre-auto-gc post-rewrite sendemail-validate fsmonitor-watchman
	p4-changelist p4-prepare-changelist p4-post-changelist p4-pre-submit post-index-change`)

// Pairs is the configuration as key and value, in a list the caller may add to.
func Pairs() [][2]string {
	all := slices.Clone(pairs)
	for _, event := range hookEvents {
		all = append(all, [2]string{"hook." + event + ".enabled", "false"})
	}
	return all
}

// Env is pairs as git's command scope (GIT_CONFIG_COUNT and its keys and values), followed by the
// variables git ranks above any config: the pager and the editors; protocols, the colon-separated
// transports that may run (GIT_ALLOW_PROTOCOL, none when empty), so that no remote helper the
// checkout names starts and git:// and local paths are closed with it; and no lazy fetch of a
// partial clone's missing objects (GIT_NO_LAZY_FETCH, which git before 2.45 does not know).
func Env(pairs [][2]string, protocols string) []string {
	env := []string{"GIT_CONFIG_COUNT=" + strconv.Itoa(len(pairs))}
	for i, p := range pairs {
		n := strconv.Itoa(i)
		env = append(env, "GIT_CONFIG_KEY_"+n+"="+p[0], "GIT_CONFIG_VALUE_"+n+"="+p[1])
	}
	return append(env, "GIT_PAGER=cat", "GIT_EDITOR="+refusedProgram, "GIT_SEQUENCE_EDITOR="+refusedProgram,
		"GIT_ALLOW_PROTOCOL="+protocols, "GIT_NO_LAZY_FETCH=1")
}

// ReadOnlyEnv is the environment of a git that only reads what is there: Env with no ssh, no
// credential helper and no transport, and no optional lock, so that status writes no index and
// fires no hook for having written one.
func ReadOnlyEnv() []string {
	all := append(Pairs(), [2]string{"core.sshCommand", refusedProgram}, [2]string{"credential.helper", ""})
	return append(Env(all, ""), "GIT_OPTIONAL_LOCKS=0")
}

// httpEnv are the variables git ranks above the config that turn TLS verification off, replace
// its CA, or write the https exchange (credentials included) to a file; a checkout's .envrc can
// set them in the host's shell.
var httpEnv = []string{"GIT_SSL_NO_VERIFY", "GIT_SSL_CAINFO", "GIT_SSL_CAPATH", "GIT_CURL_VERBOSE", "GIT_TRACE_CURL"}

// HTTPEnv is the names of the inherited variables that weaken or record an https exchange.
func HTTPEnv() []string { return slices.Clone(httpEnv) }

// Dropped is whether an inherited variable would add to or outrank what Env gives: command-scope
// configuration (GIT_CONFIG_PARAMETERS is read after GIT_CONFIG_COUNT), the variables that choose
// the ssh command, and HTTPEnv. GIT_CONFIG_GLOBAL and GIT_CONFIG_SYSTEM stay: they name the
// host's own files.
func Dropped(key string) bool {
	switch key {
	case "GIT_CONFIG_PARAMETERS", "GIT_CONFIG_COUNT", "GIT_SSH", "GIT_SSH_COMMAND":
		return true
	}
	return slices.Contains(httpEnv, key) || strings.HasPrefix(key, "GIT_CONFIG_KEY_") || strings.HasPrefix(key, "GIT_CONFIG_VALUE_")
}
