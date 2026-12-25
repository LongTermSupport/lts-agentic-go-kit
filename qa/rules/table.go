// Package rules holds the kit's project rules (Defence Before Fix): go/analysis analyzers for
// defect classes that guard code any Go module can write: one process seam, owned programs, no
// wall clock in tests, no real-time bound a test can shorten, directory listings sorted, and
// the rest of the catalogue. Each is proven alone on a fixture reproducing the defect (testdata)
// and run over this module by go-qa, which loads the driver that registers All (qa/go-qa.toml,
// [analyzers]).
//
// The tables below are the rules' data: which package owns which seam, and the narrow,
// reasoned exceptions. Nothing is suppressed in the code under check. An owner is a package
// path suffix on a whole element, so the kit's root packages (execx, term, ui) and a fixture's
// (fix/internal/execx) share the table.
package rules

import (
	"go/ast"
	"go/types"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// execOwners are the only packages that may start a process: every external command goes
// through the runner of one of them so a fake sees it. The kit's is execx; the nested qa module
// (a separate module, which cannot import the kit's packages) has its own seam, qa/internal/proc.
var execOwners = []string{execxPkg, "qa/internal/proc"}

// execOwnerNames is the owners as a message says them.
var execOwnerNames = strings.Join(execOwners, " or ")

// homeOwners may abbreviate the home directory: the term package, and the rules package, whose
// own source has to name the "~" it forbids everywhere else.
var homeOwners = []string{termPkg, rulesPkg}

// rulesPkg is this package, whose own source names what several rules forbid.
const rulesPkg = "qa/rules"

const (
	sudoPkg    = "sudo"
	execxPkg   = "execx"
	systemdPkg = "systemd"
)

// The functions and the reason the realtime-bound tables repeat.
const (
	newFn    = "New"
	newEnvFn = "NewEnv"
)

// commandOwners maps a program to the packages that own every use of it, so its flags and
// target forms are decided once (the gum and fzf prompts, the sudo argument form, systemctl, git).
// A program absent from the table is unowned: any package may run it.
var commandOwners = map[string][]string{
	"sudo":      {sudoPkg},
	"gum":       {uiPkg},
	"fzf":       {uiPkg},
	"systemctl": {systemdPkg},
	"busctl":    {systemdPkg},
	"git":       {gitxPkg},
}

// programRunner is a function or method that runs the program named by its arguments from
// argIndex on (the program, then its arguments) without the caller building an execx.Cmd, so
// the call is judged as the Cmd would be. recv is the receiver type name, "" for a package
// function.
type programRunner struct {
	pkg      string
	recv     string
	method   string
	argIndex int
}

// sudoType is the receiver type of the sudo seam.
const sudoType = "Sudo"

// programRunners are the entry points that run a program from their arguments: sudo's three run
// any program as root, so their callers are judged as the Cmd would be.
var programRunners = []programRunner{
	{pkg: sudoPkg, recv: sudoType, method: "Capture", argIndex: 1},
	{pkg: sudoPkg, recv: sudoType, method: "AsRoot", argIndex: 1},
	{pkg: sudoPkg, recv: sudoType, method: "Run", argIndex: 1},
}

// shells are interpreters that run a string given with -c; handing one to the runner is the
// sh -c route round the argv the runner and its fake exist to show.
var shells = map[string]bool{"sh": true, "bash": true, "dash": true, "zsh": true}

// allowance excuses one function of one package from a rule. It is data, with the reason,
// never a comment in the code. pkg is a package path suffix, as for an owner.
type allowance struct {
	pkg    string
	fn     string // the enclosing function; "" is a package-level declaration
	reason string
}

// dynamicNames are the functions that may build an execx.Cmd whose Name is not a constant,
// because the program is chosen at run time. Every other Name is a constant, so the owner
// table can judge it. A dynamic Name is not judged against the owner table, so each row says
// what it can be. fn is "func" or "Type.method".
var dynamicNames = []allowance{
	{
		pkg:    "reexec",
		fn:     "command",
		reason: "the test binary itself, re-run as a second process",
	},
	{
		pkg:    "qakit/proc",
		fn:     "OS.Run",
		reason: "the runner of a QA gate's commands: the gate names the program, and the argv is what a test's fake sees",
	},
	{
		pkg:    "qakit/proc",
		fn:     "execSelf",
		reason: "this program's own executable, re-run at low priority",
	},
}

// shellStrings are the functions that may hand a shell a string with -c, because the program's
// own specification is a command line a user wrote for a shell to run. Every other shell -c is
// the route round the argv the runner shows. fn is "func" or "Type.method". The kit has none.
var shellStrings = []allowance{}

// bindingSubjects are not judged by project_hidden_bindings: the rules package and the
// shell gate of the same rule name the fzf flags as the text they look for and build no fzf
// argv (neither starts fzf).
var bindingSubjects = []string{rulesPkg, "qa/hiddenbindings"}

// expectBuilders are the only functions that may build fzf's --expect: the keys fzf hands
// back for the caller to act on. Each takes its keys from ui.Action values, whose Label ui
// shows as a row or a menu line, so no key is the only way to its action.
var expectBuilders = []allowance{
	{
		pkg:    uiPkg,
		fn:     "expectArg",
		reason: "the keys are the Key fields of the screen's Actions and row Menus, each listed by ui with its Label",
	},
}

// clockAllowance excuses one test function from the fixed-clock rule.
type clockAllowance = allowance

// No test reads the wall clock: a real sleep is shown by a timer that fires first.
var clockAllowances = []clockAllowance{}

// realClocks are the real side of a clock seam: each is handed its duration by a caller whose
// tests replace the seam whole, so no test shortens the real one. fn is "func" or "Type.method".
var realClocks = []allowance{
	{pkg: "qa/internal/stdinread", fn: "systemClock.Hold", reason: "the real side of stdinread.Clock in the qa module (the twin of the kit's stdinread): the stdin notice and the bound on silence; every test of a wait replaces the clock whole with stdinreadtest's"},
	{pkg: "qa/internal/qalock", fn: "RealClock.Sleep", reason: "the real side of qalock.Clock, the QA lock's one-second poll; its tests replace the clock whole, and the one that keeps RealClock asserts only that a cancelled context ends it"},
	{pkg: clockPkg, fn: "system.Sleep", reason: "the real side of clock.Clock's Sleep, the kit's one real wait; the tests that wait on a bound replace the clock whole with clock.Fake, and the ones that keep System assert only that a sleep ends and that a cancelled context ends it"},
	{pkg: clockPkg, fn: "system.AfterFunc", reason: "the real side of clock.Clock's AfterFunc, the timer of every time limit; the tests that reach a limit replace the clock whole, and the ones that keep System assert only that a timer fires and that stop disarms one"},
	{pkg: clockPkg, fn: "system.Hold", reason: "the real side of clock.Clock's Hold; the tests that reach a hold's end replace it with clock.Fake's, and the ones that keep System assert only that a hold fires and that stop ends it"},
}

// clockPkg is the clock, the one home of the kit's real timers.
const clockPkg = "clock"

// processBounds bound a real child process or real I/O. No test shortens one so that it races
// a step: their tests fake the process and report the timeout, leave the production constant,
// or shorten it only where its passing is the outcome asserted. fn is "func" or "Type.method".
var processBounds = []allowance{
	{pkg: execxPkg, fn: "OS.Run", reason: "Grace as exec.Cmd.WaitDelay, the wait for a finished run's pipes; the one test that shortens it has a child hold the pipe for 30 s, so the wait running out is the outcome asserted"},
	{pkg: execxPkg, fn: "OS.session", reason: "the grace for a killed run's pipes to drain; the tests that shorten Grace assert only what holds whichever of the drain and the grace ends first"},
}

// realTimeAllowances are the functions project_realtime_bound does not judge.
func realTimeAllowances() []allowance {
	return slices.Concat(realClocks, processBounds)
}

// methodRead is io.Reader's one method, which several rules look for by name.
const methodRead = "Read"

// noResult is what every rule hands the analysis framework: the rules only report.
type noResult struct{}

var noResultType = reflect.TypeFor[noResult]()

// perPass adapts a reporting function to an analyzer's Run.
func perPass(run func(*analysis.Pass)) func(*analysis.Pass) (any, error) {
	return func(pass *analysis.Pass) (any, error) {
		run(pass)
		return noResult{}, nil
	}
}

// All is every rule, in the order the driver registers them; layout is what the repository says
// of its launchers.
func All(layout Layout) []*analysis.Analyzer {
	return []*analysis.Analyzer{
		SeamExec, NewSeamCommands(layout), TestClock, HomeAbbrev, WaitDelay, HiddenBindings, PackageTests, RealTimeBound,
		EscJoined, DurationOverflow, CommandFailureDropped, SelfErasingClipboard, LivenessWord, GoroutineEnd,
		RawConnProbe, LeakcheckOnce, TestChown, ListingOrder, TestSpin, PollPure, FakeRestart, WalkOpen,
		ZombieExit, ChildExit, SharedDue, SemgrepTestRunner, SelfChildStderr, UnitNoInstall, SecretScrollback,
		StdinSeam, DeferAssignLost, WalkEntryType, WriterSeamInPlace, TempNotExclusive, RootCreateFollowsLink,
		GitHarden, RootReadBlocks, EmptyPageEnd, StatErrorDropped, QakitGitTree, ExitAnswer, ExitFoldedToAbsence,
	}
}

// ownedBy is whether the package path (the test variants of it included) is owner, matched
// as a path suffix on a whole element so the fixtures and the real module share the table.
func ownedBy(pkgPath, owner string) bool {
	path := pkgPath
	if i := strings.IndexByte(path, ' '); i >= 0 {
		path = path[:i]
	}
	path = strings.TrimSuffix(path, "_test")
	return path == owner || strings.HasSuffix(path, "/"+owner)
}

// ownedByAny is whether the package path is any of the owners.
func ownedByAny(pkgPath string, owners []string) bool {
	return slices.ContainsFunc(owners, func(o string) bool { return ownedBy(pkgPath, o) })
}

// funcName is the name an allowance row uses for a declaration: "func" or "Type.method",
// and "" for a package-level declaration that is not a function.
func funcName(decl ast.Decl) string {
	fd, ok := decl.(*ast.FuncDecl)
	if !ok {
		return ""
	}
	if fd.Recv == nil || len(fd.Recv.List) == 0 {
		return fd.Name.Name
	}
	recv := fd.Recv.List[0].Type
	if star, isStar := recv.(*ast.StarExpr); isStar {
		recv = star.X
	}
	if idx, isIdx := recv.(*ast.IndexExpr); isIdx {
		recv = idx.X
	}
	if id, isIdent := recv.(*ast.Ident); isIdent {
		return id.Name + "." + fd.Name.Name
	}
	return fd.Name.Name
}

// isTestFile is whether the file is a _test.go file.
func isTestFile(pass *analysis.Pass, f *ast.File) bool {
	return strings.HasSuffix(filepath.Base(pass.Fset.Position(f.Pos()).Filename), "_test.go")
}

// calledFunc is the function a call expression calls, or nil for a conversion, a builtin or
// a call through a value.
func calledFunc(pass *analysis.Pass, call *ast.CallExpr) *types.Func {
	var id *ast.Ident
	switch fn := call.Fun.(type) {
	case *ast.SelectorExpr:
		id = fn.Sel
	case *ast.Ident:
		id = fn
	default:
		return nil
	}
	f, ok := pass.TypesInfo.Uses[id].(*types.Func)
	if !ok {
		return nil
	}
	return f
}

// isPkgFunc is whether f is the package-level function pkgPath.name (not a method).
func isPkgFunc(f *types.Func, pkgPath, name string) bool {
	if f == nil || f.Pkg() == nil || f.Pkg().Path() != pkgPath || f.Name() != name {
		return false
	}
	sig, ok := f.Type().(*types.Signature)
	return ok && sig.Recv() == nil
}
