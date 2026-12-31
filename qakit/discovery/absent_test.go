package discovery

import (
	"bytes"
	"testing"
)

// absent runs one list in a world whose repository declares the named lists empty.
func absent(w *world, list string, mayBeEmpty ...string) (ExitCode, string, string) {
	var stdout, stderr bytes.Buffer
	code := Main([]string{list}, Env{Stdout: &stdout, Stderr: &stderr, Cwd: w.root, Runner: w, TreesFile: treesFile, MayBeEmpty: mayBeEmpty})
	return code, stdout.String(), stderr.String()
}

// A repository with no JavaScript says so, and only the lists it names may come up empty.
func TestAListTheRepositoryNamesMayBeEmpty(t *testing.T) {
	w := newWorld(t)
	w.track("a.bash", "")
	if code, out, errs := absent(w, "js", "js"); code != ExitOK || out != "" {
		t.Errorf("js named: exit %d, stdout %q, stderr %s", code, out, errs)
	}
	if code, _, _ := absent(w, "yaml", "js"); code != ExitCannotRun {
		t.Errorf("yaml unnamed: exit %d", code)
	}
	if code, _, errs := absent(w, "js", "javascript"); code != ExitCannotRun || !bytes.Contains([]byte(errs), []byte("'javascript'")) {
		t.Errorf("unknown name: exit %d, stderr %s", code, errs)
	}
}

// One reader finds the program a shebang runs, whatever options env is given.
func TestShebangPredicatesLookThroughEnvOptions(t *testing.T) {
	for _, line := range []string{"#!/usr/bin/env -u HOME python3", "#!/usr/bin/env -Spython3 -u", "#!/usr/bin/env -SPYTHONUTF8=1 python3", "#!/usr/bin/env -S-i python3", "#!/usr/bin/env -S-u HOME python3"} {
		if !PythonShebang(line) {
			t.Errorf("PythonShebang(%q) is false", line)
		}
	}
	for _, line := range []string{"#!/usr/bin/env -u HOME bash", "#!/usr/bin/env -SLC_ALL=C bash", "#!/usr/bin/env -S-i bash"} {
		if !ShellShebang(line) {
			t.Errorf("ShellShebang(%q) is false", line)
		}
	}
}
