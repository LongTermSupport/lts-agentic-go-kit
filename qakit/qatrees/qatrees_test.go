package qatrees

import (
	"strings"
	"testing"
	"testing/fstest"
)

const file = "qa/trees.tsv"

const table = "# a comment\n\nshell\t.claude/hooks\nshell\tCLAUDE/Plan/mkplan.bash\nshell\tboth\npython\tboth\npython\tpyonly\n"

func parsed(t *testing.T) Table {
	t.Helper()
	tab, err := Parse(strings.NewReader(table), file)
	if err != nil {
		t.Fatal(err)
	}
	return tab
}

func TestTheTableIsReadByList(t *testing.T) {
	tab := parsed(t)
	if strings.Join(tab.Shell, ",") != ".claude/hooks,CLAUDE/Plan/mkplan.bash,both" || strings.Join(tab.Python, ",") != "both,pyonly" {
		t.Fatalf("%+v", tab)
	}
	if tab.Source != file {
		t.Fatalf("source %q", tab.Source)
	}
}

func TestABadTableIsAnError(t *testing.T) {
	for name, text := range map[string]string{
		"one field":     "shell\n",
		"empty dir":     "shell\t\npython\tx\n",
		"unknown list":  "shell\tx\npython\tx\nruby\tx\n",
		"no shell row":  "python\tx\n",
		"no python row": "shell\tx\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse(strings.NewReader(text), file); err == nil || !strings.Contains(err.Error(), file) {
				t.Fatalf("got %v", err)
			}
		})
	}
}

func TestLoadReadsTheFileAndNamesOneThatIsMissing(t *testing.T) {
	if _, err := Load(fstest.MapFS{}, file); err == nil || !strings.Contains(err.Error(), "excluded trees") {
		t.Fatalf("a missing table loaded: %v", err)
	}
	if tab, err := Load(fstest.MapFS{file: {Data: []byte(table)}}, file); err != nil || len(tab.Shell) != 3 {
		t.Fatalf("%+v %v", tab, err)
	}
}

func TestAPathIsExcludedByWholeSegmentsAtAnyDepth(t *testing.T) {
	tab := parsed(t)
	for rel, want := range map[string]bool{
		"CLAUDE/Plan/mkplan.bash":         true,
		"sub/CLAUDE/Plan/mkplan.bash":     true,
		"CLAUDE/Plan/mkplan.bash.orig":    false,
		".claude/hooks/pre-tool-use":      true,
		".claude/hooksx/pre-tool-use":     false,
		"both/x.txt":                      true,
		"notboth/x.txt":                   false,
		"CLAUDE/Plan/00001-x/mkplan.bash": false,
	} {
		if got := Excluded(rel, tab.Shell); got != want {
			t.Errorf("%s: %v, want %v", rel, got, want)
		}
	}
}

// A file's language picks its list: Python by its .py name or a python shebang, anything else
// by the shell list (which also serves YAML, JavaScript and Markdown discovery).
func TestAFileIsJudgedByTheListOfItsLanguage(t *testing.T) {
	tab := parsed(t)
	fsys := fstest.MapFS{
		".claude/hooks/pre-tool-use":         {Data: []byte("#!/bin/bash\n")},
		".claude/hooks/handlers/h.py":        {Data: []byte("x = 1\n")},
		".claude/hooks/handlers/tool":        {Data: []byte("#!/usr/bin/env python3\n")},
		".claude/hooks/handlers/README.md":   {Data: []byte("# r\n")},
		"pyonly/tool.bash":                   {Data: []byte("echo\n")},
		"pyonly/tool.py":                     {Data: []byte("x = 1\n")},
		"both/anything":                      {Data: []byte("x\n")},
		"elsewhere/file":                     {Data: []byte("x\n")},
		".claude/hooks/handlers/python3-ish": {Data: []byte("#!/usr/bin/python3.14 -u\n")},
		".claude/hooks/handlers/env-s":       {Data: []byte("#!/usr/bin/env -S python3 -u\n")},
		".claude/hooks/handlers/env-assign":  {Data: []byte("#!/usr/bin/env PYTHONUNBUFFERED=1 python3\n")},
		".claude/hooks/handlers/env-unset":   {Data: []byte("#!/usr/bin/env -u HOME python3\n")},
		".claude/hooks/handlers/env-bash":    {Data: []byte("#!/usr/bin/env -S bash -e\n")},
		".claude/hooks/handlers/env-alone":   {Data: []byte("#!/usr/bin/env\n")},
	}
	for rel, want := range map[string]bool{
		".claude/hooks/pre-tool-use":         true,
		".claude/hooks/handlers/h.py":        false,
		".claude/hooks/handlers/tool":        false,
		".claude/hooks/handlers/python3-ish": false,
		".claude/hooks/handlers/env-s":       false,
		".claude/hooks/handlers/env-assign":  false,
		".claude/hooks/handlers/env-unset":   false,
		".claude/hooks/handlers/env-bash":    true,
		".claude/hooks/handlers/env-alone":   true,
		".claude/hooks/handlers/README.md":   true,
		"pyonly/tool.bash":                   false,
		"pyonly/tool.py":                     true,
		"both/anything":                      true,
		"elsewhere/file":                     false,
	} {
		got, err := tab.ExcludesFile(fsys, rel)
		if err != nil || got != want {
			t.Errorf("%s: %v %v, want %v", rel, got, err, want)
		}
	}
}

// What each shebang's words run, one case per form env takes, the misses written down.
func TestShebangProgramIsTheWordEnvRuns(t *testing.T) {
	for words, want := range map[string]string{
		"":                                "",
		"/usr/bin/python3.14 -u":          "/usr/bin/python3.14",
		"/usr/bin/env":                    "",
		"/usr/bin/env python3":            "python3",
		"/usr/bin/env -S python3 -u":      "python3",
		"/usr/bin/env -S -i python3":      "python3",
		"/usr/bin/env -Spython3":          "python3",
		"/usr/bin/env -u HOME python3":    "python3",
		"/usr/bin/env --unset HOME bash":  "bash",
		"/usr/bin/env -C /tmp python3":    "python3",
		"/usr/bin/env --chdir /tmp bash":  "bash",
		"/usr/bin/env -a x python3":       "python3",
		"/usr/bin/env --argv0 x python3":  "python3",
		"/usr/bin/env -- python3":         "python3",
		"/usr/bin/env -i python3":         "python3",
		"/usr/bin/env -u HOME A=1 python": "python",
		"/usr/bin/env -iu HOME python3":   "HOME", // a group of short options is not followed
		"/usr/bin/env --split-string=x y": "y",    // the program inside the one word is not read
	} {
		if got, _ := ShebangProgram(strings.Fields(words)); got != want {
			t.Errorf("%q: %q, want %q", words, got, want)
		}
	}
}

func TestAFileThatCannotBeReadWhenItsLanguageDecidesIsAnError(t *testing.T) {
	if _, err := parsed(t).ExcludesFile(fstest.MapFS{}, ".claude/hooks/gone"); err == nil {
		t.Fatal("an unreadable file was judged")
	}
}

func TestWithoutDropsTheNamedRowsFromBothLists(t *testing.T) {
	got, err := parsed(t).Without("both")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(got.Shell, ",") != ".claude/hooks,CLAUDE/Plan/mkplan.bash" || strings.Join(got.Python, ",") != "pyonly" {
		t.Fatalf("%+v", got)
	}
	if got.Source != file {
		t.Fatalf("Without lost the source: %q", got.Source)
	}
	if strings.Join(parsed(t).Shell, ",") != ".claude/hooks,CLAUDE/Plan/mkplan.bash,both" {
		t.Fatal("Without changed the table it was called on")
	}
}

// A name that is no row is a stale exception: it would hide that the row it meant has gone.
func TestWithoutARowTheTableDoesNotHaveIsAnErrorNamingTheTable(t *testing.T) {
	if _, err := parsed(t).Without("gone"); err == nil || !strings.Contains(err.Error(), "gone") || !strings.Contains(err.Error(), file) {
		t.Fatalf("got %v", err)
	}
}
