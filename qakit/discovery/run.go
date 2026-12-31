// Package discovery is the one definition of which files a repository's QA gates read: the
// repo-owned shell scripts, Python files and templates, YAML, JavaScript and Markdown files git
// would publish, and the tracked ones a gate measures its own coverage against. A repository whose gates read other lists adds
// them through Env.Extra, which judges each path through the same Finder, so every list agrees on
// what git publishes and what a symlink is.
package discovery

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/LongTermSupport/lts-agentic-go-kit/qakit/proc"
	"github.com/LongTermSupport/lts-agentic-go-kit/qakit/qatrees"
	"github.com/LongTermSupport/lts-agentic-go-kit/qakit/rootpath"
)

// ExitCode is the status qa-discovery exits with.
type ExitCode int

// The statuses callers read: 0 the list is on stdout, 2 bad usage or the list could not be made.
const (
	ExitOK        ExitCode = 0
	ExitCannotRun ExitCode = 2
)

// Env is everything the command touches outside the repository tree.
type Env struct {
	Stdout, Stderr io.Writer
	// Cwd is the default root when --root is not given.
	Cwd string
	// Runner starts git.
	Runner proc.Runner
	// TreesFile is the repository's table of excluded trees (see package qatrees): a slash path
	// relative to the root. It is required; a run without one cannot say what to leave out.
	TreesFile string
	// Extra adds lists beyond the built-in ones, by name. A name that is a built-in list is
	// refused.
	Extra map[string]Listing
	// ExtraUsage is the usage lines that describe the Extra lists, one per list, each ended by a
	// newline and indented as the built-in ones are.
	ExtraUsage string
	// MayBeEmpty names the lists, built-in or Extra, that may be empty in this repository: those of
	// a language it has none of. A name that is no list is refused.
	MayBeEmpty []string
}

const usageHead = `usage: qa-discovery [--root DIR] LIST

Prints one list of files, each ended by NUL, sorted. LIST is one of:

  shell               scripts for the shell that git would publish (tracked, or untracked and not
                      ignored); absolute
  python              Python files, likewise; absolute
  python-templates    .j2 templates with a Python shebang, likewise; absolute; may be empty
  yaml                .yml/.yaml files, likewise, outside the shell trees; absolute
  js                  .js and .mjs files, likewise (by name only); absolute
  markdown            .md files, likewise, outside the shell trees; absolute; may be empty
  tracked-files       every tracked file; repository-relative
  tracked-shell       tracked shell scripts; repository-relative
  tracked-python      tracked Python files; repository-relative
`

const usageTail = `
  --root DIR      the repository root, which holds the table of excluded trees (default: the
                  current directory)
  -h, --help      this text

Exit codes: 0 the list, 2 bad usage or the list could not be made (including an empty one, except
a list that may be empty). stdout is the list; diagnostics go to stderr.
`

// usage is the usage text with the caller's own lists in it.
func (e Env) usage() string { return usageHead + e.ExtraUsage + usageTail }

// options is the parsed command line.
type options struct {
	help bool
	root string
	list string
}

// parseArgs reads the command line; anything unknown is a usage error.
func parseArgs(args []string) (options, error) {
	var opts options
	for i := 0; i < len(args); i++ {
		switch arg := args[i]; {
		case arg == "-h" || arg == "--help":
			opts.help = true
		case arg == "--root":
			if i+1 >= len(args) || args[i+1] == "" || args[i+1][0] == '-' {
				return opts, fmt.Errorf("%s needs a directory", arg)
			}
			i++
			opts.root = args[i]
		case strings.HasPrefix(arg, "-"):
			return opts, fmt.Errorf("unknown argument '%s'", arg)
		case opts.list != "":
			return opts, fmt.Errorf("one list at a time: got '%s' and '%s'", opts.list, arg)
		default:
			opts.list = arg
		}
	}
	if !opts.help && opts.list == "" {
		return opts, errors.New("a list is needed")
	}
	return opts, nil
}

// Listing is one list the command can print.
type Listing struct {
	// What names the list, for the message when it is empty.
	What string
	// Published is that the source is the files git would publish, else the tracked ones.
	Published bool
	// Absolute is that paths are printed under the root, else relative to it.
	Absolute bool
	// MayBeEmpty is that an empty list is a list.
	MayBeEmpty bool
	// Dirs picks the excluded trees; nil excludes nothing.
	Dirs func(qatrees.Table) []string
	// Keep decides one path, given as a slash path relative to the root.
	Keep func(f Finder, rel string) (bool, error)
}

func shellDirs(t qatrees.Table) []string  { return t.Shell }
func pythonDirs(t qatrees.Table) []string { return t.Python }

func ofKind(lang language) func(Finder, string) (bool, error) {
	return func(f Finder, rel string) (bool, error) { return f.isOfKind(rel, lang) }
}

// FileUnder keeps the regular files under a directory (a prefix of the path, so it ends in a
// slash; "" is the whole tree) that pass the test on their base name. A directory without its
// trailing slash would also match a sibling that starts with the same letters, so the list it
// serves fails instead of widening.
func FileUnder(dir string, name func(base string) bool) func(Finder, string) (bool, error) {
	if dir != "" && !strings.HasSuffix(dir, "/") {
		return func(Finder, string) (bool, error) {
			return false, fmt.Errorf("FileUnder(%q): the directory needs a trailing slash", dir)
		}
	}
	return func(f Finder, rel string) (bool, error) {
		if !strings.HasPrefix(rel, dir) || !name(path.Base(rel)) {
			return false, nil
		}
		return f.Regular(rel, true)
	}
}

// scriptFile keeps the published regular files whose name ends .js or .mjs, under any directory.
func scriptFile(f Finder, rel string) (bool, error) {
	if ext := path.Ext(rel); ext != ".js" && ext != ".mjs" {
		return false, nil
	}
	return f.Regular(rel, true)
}

var listings = map[string]Listing{
	"shell":            {What: "shell scripts", Published: true, Absolute: true, Dirs: shellDirs, Keep: ofKind(shellLang)},
	"python":           {What: "Python files", Published: true, Absolute: true, Dirs: pythonDirs, Keep: ofKind(pythonLang)},
	"python-templates": {What: "Python templates", Published: true, Absolute: true, MayBeEmpty: true, Dirs: pythonDirs, Keep: ofKind(templateLang)},
	"yaml":             {What: "YAML files", Published: true, Absolute: true, Dirs: shellDirs, Keep: FileUnder("", func(b string) bool { return path.Ext(b) == ".yml" || path.Ext(b) == ".yaml" })},
	"markdown":         {What: "Markdown files", Published: true, Absolute: true, MayBeEmpty: true, Dirs: shellDirs, Keep: FileUnder("", func(b string) bool { return path.Ext(b) == ".md" })},
	"js":               {What: "JavaScript files", Published: true, Absolute: true, Dirs: shellDirs, Keep: scriptFile},
	"tracked-files":    {What: "tracked files", Keep: func(Finder, string) (bool, error) { return true, nil }},
	"tracked-shell":    {What: "tracked shell scripts", Dirs: shellDirs, Keep: ofKind(shellLang)},
	"tracked-python":   {What: "tracked Python files", Dirs: pythonDirs, Keep: ofKind(pythonLang)},
}

// listing is the list a name stands for: a built-in one, else one the caller added.
func (e Env) listing(name string) (Listing, error) {
	if l, ok := listings[name]; ok {
		return l, nil
	}
	if l, ok := e.Extra[name]; ok {
		return l, nil
	}
	return Listing{}, fmt.Errorf("unknown list '%s'", name)
}

// checkExtra refuses an Extra list that would shadow a built-in one, or that cannot decide a path.
func (e Env) checkExtra() error {
	for name, l := range e.Extra {
		if _, builtin := listings[name]; builtin {
			return fmt.Errorf("the list '%s' is built in and cannot be replaced", name)
		}
		if l.Keep == nil {
			return fmt.Errorf("the list '%s' has no Keep", name)
		}
	}
	return nil
}

// checkMayBeEmpty refuses a name in MayBeEmpty that is no list: a misspelling would leave the
// list it means required.
func (e Env) checkMayBeEmpty() error {
	for _, name := range e.MayBeEmpty {
		if _, err := e.listing(name); err != nil {
			return fmt.Errorf("MayBeEmpty: %w", err)
		}
	}
	return nil
}

// Main runs the command and returns the exit status.
func Main(args []string, env Env) ExitCode {
	if env.TreesFile == "" {
		return fail(env, errors.New("discovery has no table of excluded trees to read (Env.TreesFile)"), false)
	}
	if err := errors.Join(env.checkExtra(), env.checkMayBeEmpty()); err != nil {
		return fail(env, err, false)
	}
	opts, err := parseArgs(args)
	if err != nil {
		return fail(env, err, true)
	}
	if opts.help {
		return write(env, env.usage())
	}
	chosen, err := env.listing(opts.list)
	if err != nil {
		return fail(env, err, true)
	}
	chosen.MayBeEmpty = chosen.MayBeEmpty || slices.Contains(env.MayBeEmpty, opts.list)
	root, err := rootpath.Resolve(env.Cwd, cmp.Or(opts.root, env.Cwd))
	if err != nil {
		return fail(env, err, false)
	}
	paths, err := list(context.Background(), env, root, chosen)
	if err != nil {
		return fail(env, err, false)
	}
	var out strings.Builder
	for _, rel := range paths {
		if chosen.Absolute {
			rel = root + "/" + rel
		}
		out.WriteString(rel + "\x00")
	}
	return write(env, out.String())
}

// list makes one list: the source, less the excluded trees, the kept paths; sorted.
func list(ctx context.Context, env Env, root string, l Listing) ([]string, error) {
	t, err := qatrees.Load(os.DirFS(root), env.TreesFile)
	if err != nil {
		return nil, err
	}
	f, err := openFinder(ctx, env.Runner, root)
	if err != nil {
		return nil, err
	}
	files, err := f.files(ctx, l.Published)
	if err != nil {
		return nil, err
	}
	if l.Dirs != nil {
		dirs := l.Dirs(t)
		files = slices.DeleteFunc(files, func(rel string) bool { return qatrees.Excluded(rel, dirs) })
	}
	if i := slices.IndexFunc(files, func(rel string) bool { return strings.HasSuffix(rel, "/") }); i >= 0 {
		return nil, fmt.Errorf("%s is a nested repository git will not look into, so none of its files can be read: add it to %s if it is not ours, else remove or ignore it", files[i], env.TreesFile)
	}
	paths, err := pick(files, func(rel string) (bool, error) { return l.Keep(f, rel) })
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 && !l.MayBeEmpty {
		return nil, fmt.Errorf("found 0 %s under %s: discovery is broken, and a pass here would vouch for code nothing had read (a repository that has none names the list in Env.MayBeEmpty)", l.What, root)
	}
	return paths, nil
}

// write sends text to stdout; the status is that of the write.
func write(env Env, text string) ExitCode {
	if _, err := io.WriteString(env.Stdout, text); err != nil {
		return fail(env, fmt.Errorf("cannot write to stdout: %w", err), false)
	}
	return ExitOK
}

// Fail reports an error the command could not run for, before Main could be called.
func Fail(stderr io.Writer, err error) ExitCode {
	return fail(Env{Stderr: stderr}, err, false)
}

// fail prints an ERROR line (and the usage, for a usage error) on stderr. A stderr that cannot
// be written to has nowhere left to say so; the status is the same either way.
func fail(env Env, err error, usage bool) ExitCode {
	text := "ERROR: " + err.Error() + "\n"
	if usage {
		text += env.usage()
	}
	return statusAfter(io.WriteString(env.Stderr, text))
}

// statusAfter is the status of a run that could not complete, whether or not its explanation
// could be written.
func statusAfter(int, error) ExitCode { return ExitCannotRun }
