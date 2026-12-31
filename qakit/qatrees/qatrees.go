// Package qatrees reads a repository's table of the trees no QA gate opens: files a tool deploys,
// vendored and generated trees, and the fixtures of other linters. A gate that chooses its own
// files reads the table through this package instead of carrying a second list, which would
// drift from it. The table is a tab-separated file of `<list><TAB><dir>` rows, where the list is
// shell or python; the repository says where it lives. Those two lists are the vocabulary, and
// each must have a row: the gates this serves read shell and Python, and a list with no row would
// open trees that are not the repository's. A repository with no Python trees names one that
// does not exist.
package qatrees

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"path"
	"slices"
	"strings"
)

// headBytes is how much of a file is read to see its shebang.
const headBytes = 256

// Table is the two lists: Shell serves shell, YAML, JavaScript and Markdown, Python serves
// Python.
type Table struct {
	Shell, Python []string
	// Source names where the table was read from, for the messages that cite it.
	Source string
}

// Load reads the table at file (a slash path relative to the root of fsys) from the repository
// tree fsys.
func Load(fsys fs.FS, file string) (Table, error) {
	data, err := fs.ReadFile(fsys, file)
	if err != nil {
		return Table{}, fmt.Errorf("cannot read the excluded trees: %w", err)
	}
	return Parse(bytes.NewReader(data), file)
}

// Parse reads `<list><TAB><dir>` rows; comments and blank lines are skipped. An unknown list, a
// malformed row or a list with no row is an error, because an empty list would open trees that
// are not ours. The name is what the errors call the table.
func Parse(r io.Reader, name string) (Table, error) {
	t := Table{Source: name}
	scanner := bufio.NewScanner(r)
	for n := 1; scanner.Scan(); n++ {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) != 2 || fields[0] == "" || fields[1] == "" {
			return Table{}, fmt.Errorf("%s:%d: expected '<list><TAB><dir>', got %q", name, n, line)
		}
		switch fields[0] {
		case "shell":
			t.Shell = append(t.Shell, fields[1])
		case "python":
			t.Python = append(t.Python, fields[1])
		default:
			return Table{}, fmt.Errorf("%s:%d: unknown list '%s' (want shell or python)", name, n, fields[0])
		}
	}
	if err := scanner.Err(); err != nil {
		return Table{}, fmt.Errorf("%s: %w", name, err)
	}
	if len(t.Shell) == 0 || len(t.Python) == 0 {
		return Table{}, fmt.Errorf("%s needs a 'shell' row and a 'python' row: with no excluded trees a gate would read trees that are not ours", name)
	}
	return t, nil
}

// Without is the table less the rows naming dirs, from both lists: for a gate that still reads
// a tree the table keeps out of the others. A dir that is no row is an error, since a stale
// exception would hide that the row it meant has gone.
func (t Table) Without(dirs ...string) (Table, error) {
	for _, dir := range dirs {
		if !slices.Contains(t.Shell, dir) && !slices.Contains(t.Python, dir) {
			return Table{}, fmt.Errorf("%s has no row '%s' to leave out", t.Source, dir)
		}
	}
	keep := func(list []string) []string {
		return slices.DeleteFunc(slices.Clone(list), func(dir string) bool { return slices.Contains(dirs, dir) })
	}
	return Table{Shell: keep(t.Shell), Python: keep(t.Python), Source: t.Source}, nil
}

// ExcludesFile is whether the table keeps the file at rel out of every gate. A gate that reads
// files of any language judges each by the list of its language, as the discovery gates do:
// Python (a .py name or a python shebang) by the Python list, anything else by the shell list.
// The file is read only when the two lists disagree about it.
func (t Table) ExcludesFile(fsys fs.FS, rel string) (bool, error) {
	shell, python := Excluded(rel, t.Shell), Excluded(rel, t.Python)
	if shell == python {
		return shell, nil
	}
	isPy, err := isPython(fsys, rel)
	if err != nil {
		return false, err
	}
	if isPy {
		return python, nil
	}
	return shell, nil
}

// Excluded is whether the path lies inside one of dirs (a list of the table): /dir/ occurs as
// whole segments anywhere in /path/.
func Excluded(rel string, dirs []string) bool {
	within := "/" + rel + "/"
	return slices.ContainsFunc(dirs, func(dir string) bool { return strings.Contains(within, "/"+dir+"/") })
}

// isPython is a .py name or a first line that runs python.
func isPython(fsys fs.FS, rel string) (bool, error) {
	if path.Ext(rel) == ".py" {
		return true, nil
	}
	f, err := fsys.Open(rel)
	if err != nil {
		return false, fmt.Errorf("cannot tell the language of %s: %w", rel, err)
	}
	head, err := io.ReadAll(io.LimitReader(f, headBytes))
	if closeErr := f.Close(); err == nil && closeErr != nil {
		err = closeErr
	}
	if err != nil {
		return false, fmt.Errorf("cannot tell the language of %s: %w", rel, err)
	}
	first, _, found := strings.Cut(string(head), "\n")
	if !found {
		first = string(head)
	}
	rest, ok := strings.CutPrefix(first, "#!")
	if !ok {
		return false, nil
	}
	program, _ := ShebangProgram(strings.Fields(rest))
	return program != "" && strings.HasPrefix(path.Base(program), "python"), nil
}

// envOptionArgs are the env options that take the next word as their argument.
var envOptionArgs = []string{"-u", "--unset", "-C", "--chdir", "-P", "-a", "--argv0"}

// ShebangProgram is the program a shebang's words run, and the words after it: the first word, or, behind env, the first
// word that is not an env option, an option's argument or a NAME=value assignment (so
// "env -S python3 -u" and "env -u HOME python3" both run python3). "" is none. A group of short
// options that ends in one taking an argument ("-iu HOME") is not followed, and neither is
// "--split-string=...", whose program is inside the one word; "-Spython3" is, as the one attached
// form: the rest of the word is read as the next word. It is the one reader of a shebang's words.
func ShebangProgram(fields []string) (program string, args []string) {
	if len(fields) == 0 {
		return "", nil
	}
	if path.Base(fields[0]) != "env" {
		return fields[0], fields[1:]
	}
	words := slices.Clone(fields)
	for i := 1; i < len(words); i++ {
		word := words[i]
		switch {
		case slices.Contains(envOptionArgs, word):
			i++
		case strings.HasPrefix(word, "-S") && len(word) > len("-S"):
			words[i] = word[len("-S"):]
			i--
		case strings.HasPrefix(word, "-"), strings.Contains(word, "="):
		default:
			return word, words[i+1:]
		}
	}
	return "", nil
}
