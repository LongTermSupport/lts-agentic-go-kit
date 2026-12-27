package rules

import (
	"go/token"
	"slices"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

// Each analyzer is proven alone against a fixture: every line the rule must flag carries a
// want comment, and the clean constructs beside them carry none, so a rule that fires too
// much or too little fails here. The fixtures reproduce the defects the tools actually hit.

func TestSeamExec(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), SeamExec, "fix/internal/execx", "fix/qa/internal/proc", "fix/internal/badexec")
}

// aliasLayout is what a repository says of its launchers, as the fixture's package uses them.
var aliasLayout = Layout{ShellAliases: []string{"launch", "cc"}, AliasAdvice: "run the installed launcher by its path"}

func TestSeamCommands(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), NewSeamCommands(aliasLayout),
		"fix/internal/execx", "fix/internal/sudo", "fix/internal/badcmd", "fix/internal/badrun")
}

func TestSeamCommandsDynamicNames(t *testing.T) {
	allow := []allowance{
		{pkg: "internal/dynamic", fn: "Launch", reason: "the program is chosen at run time"},
		{pkg: "internal/dynamic", fn: "Runner.Run", reason: "the program is chosen at run time"},
	}
	analysistest.Run(t, analysistest.TestData(), newSeamCommands(allow, nil, Layout{}), "fix/internal/dynamic")
}

// A shellStrings row excuses its function's shell string and nothing else: the neighbour is
// flagged, and an owned program in the excused function still is.
func TestSeamCommandsShellStrings(t *testing.T) {
	allow := []allowance{
		{pkg: "internal/shellstring", fn: "Configured", reason: "a command line the user configured"},
		{pkg: "internal/shellstring", fn: "Runner.Run", reason: "a command line the user configured"},
		{pkg: "internal/shellstring", fn: "OwnedInside", reason: "a command line the user configured"},
	}
	analysistest.Run(t, analysistest.TestData(), newSeamCommands(nil, allow, Layout{}), "fix/internal/shellstring")
}

func TestEveryShellStringHasAReason(t *testing.T) {
	for _, a := range shellStrings {
		if a.reason == "" || a.pkg == "" || a.fn == "" {
			t.Errorf("allowance %+v needs a package, a function and a reason", a)
		}
	}
}

func TestTestClock(t *testing.T) {
	allow := []clockAllowance{{pkg: "internal/allowedclock", fn: "TestRealWait", reason: "proves the real sleep ran"}}
	analysistest.Run(t, analysistest.TestData(), newTestClock(allow), "fix/internal/badclock", "fix/internal/allowedclock")
}

func TestHomeAbbrev(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), HomeAbbrev, "fix/internal/term", "fix/qa/rules", "fix/internal/badhome")
}

func TestSelfErasingClipboard(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), SelfErasingClipboard, "fix/qa/rules", "fix/internal/badclip")
}

func TestGoroutineEnd(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), GoroutineEnd, "fix/internal/badgo", "fix/internal/checkedgo")
}

func TestLeakcheckOnce(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), LeakcheckOnce, "fix/internal/twicecheck")
}

func TestSelfChildStderr(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), SelfChildStderr, "fix/internal/selfchild", "fix/internal/argschild", "fix/internal/fileschild", "fix/internal/otherchild")
}

func TestTestSpin(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), TestSpin, "fix/internal/spin")
}

// A condition handed to leakcheck.Poll or Drive is read twice around the idle reading, so it must
// not act: the fixture has the clock moves, sends and closes in it (a select's, a nested
// function literal's) and the reads, receives, steps and conditions held in a variable beside them.
func TestFakeRestart(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), FakeRestart, "fix/internal/badrestart")
}

func TestPollPure(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), PollPure, "fix/internal/pollpure")
}

func TestSemgrepTestRunner(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), SemgrepTestRunner, "fix/internal/badsemgreptest")
}

func TestWaitDelay(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), WaitDelay, "fix/internal/badwait")
}

func TestCommandFailureDropped(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), CommandFailureDropped, "fix/internal/execx", "fix/internal/wrapper", "fix/internal/badfailure")
}

func TestHiddenBindings(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), HiddenBindings, "fix/internal/ui", "fix/internal/ui/notab", "fix/internal/badbind", "fix/qa/rules",
		"fix/qa/hiddenbindings", "fix/internal/badtea", "fix/internal/ui/frame")
}

// A package with no test file is flagged; a test file of its own package or of an external test
// package (x_test) satisfies the rule.
func TestPackageTests(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), PackageTests, "fix/internal/notests", "fix/internal/withtests", "fix/internal/externaltests")
}

// A test that gives a file to another user fails for an unprivileged user: the fixture has each
// way of writing the call, and the clean forms (the caller's own uid, -1, a branch or a skip on
// the user being root) beside them.
func TestTestChown(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), TestChown, "fix/internal/badchown", "fix/internal/guardedchown")
}

// A test that asserts the order of a directory listing nothing sorted fails on a runner whose
// filesystem lists the names another way: the fixture has the listing calls compared in order,
// and the sorted and order-free forms beside them.
func TestListingOrder(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), ListingOrder, "fix/internal/badlisting", "fix/internal/badlistingx")
}

// A directory walk lists named pipes, sockets and devices as well as files, and opening a named
// pipe blocks for ever: the fixture opens walked entries every way the sweep found, with the
// checks that do not guard and the ones that do beside them.
func TestWalkOpen(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), WalkOpen, "fix/internal/badwalk")
}

func TestZombieExit(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), ZombieExit, "fix/internal/badzombie")
}

func TestChildExit(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), ChildExit, "fix/internal/term", "fix/internal/badexit", "fix/internal/promptgit")
}

func TestRawConnProbe(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), RawConnProbe, "fix/internal/badraw")
}

// TestAllIsValid holds the count only; the driver's test names every rule.
func TestAllIsValid(t *testing.T) {
	if err := analysis.Validate(All(Layout{})); err != nil {
		t.Fatal(err)
	}
	if got := len(All(Layout{})); got != 43 {
		t.Fatalf("want 43 rules, got %d", got)
	}
}

func TestEveryExpectBuilderHasAReason(t *testing.T) {
	if len(expectBuilders) == 0 {
		t.Fatal("no function may build --expect: the ui seam has nowhere to declare its keys")
	}
	for _, a := range expectBuilders {
		if a.reason == "" || a.pkg == "" || a.fn == "" {
			t.Errorf("allowance %+v needs a package, a function and a reason", a)
		}
	}
}

func TestEveryDynamicNameHasAReason(t *testing.T) {
	for _, a := range dynamicNames {
		if a.reason == "" || a.pkg == "" || a.fn == "" {
			t.Errorf("allowance %+v needs a package, a function and a reason", a)
		}
	}
}

func TestEveryClockAllowanceHasAReason(t *testing.T) {
	for _, a := range clockAllowances {
		if a.reason == "" || a.pkg == "" || a.fn == "" {
			t.Errorf("allowance %+v needs a package, a function and a reason", a)
		}
	}
}

// The tokens a comparison of the exit code is read by: the answer of each comparison operator, and
// of a token that is not a comparison, is stated here and not left to what a table lacks.
func TestEachComparisonTokenHasItsAnswer(t *testing.T) {
	cases := []struct {
		op       token.Token
		compares bool
		floor    int64
		passes   bool
		mirror   token.Token
	}{
		{token.EQL, true, 1, true, token.EQL},
		{token.NEQ, true, 0, false, token.NEQ},
		{token.LSS, true, 0, false, token.GTR},
		{token.GTR, true, -1, true, token.LSS},
		{token.LEQ, true, 0, false, token.GEQ},
		{token.GEQ, true, 0, true, token.LEQ},
		{token.ADD, false, 0, false, token.ADD},
	}
	for _, c := range cases {
		if got := slices.Contains(comparisons, c.op); got != c.compares {
			t.Errorf("%v: compares is %v, want %v", c.op, got, c.compares)
		}
		floor, passes := codeComparisonFloors[c.op]
		if passes != c.passes || (passes && floor != c.floor) {
			t.Errorf("%v: floor %d (%v), want %d (%v)", c.op, floor, passes, c.floor, c.passes)
		}
		if got := flipComparison(c.op); got != c.mirror {
			t.Errorf("%v: mirrored is %v, want %v", c.op, got, c.mirror)
		}
	}
}

func TestEveryLivenessAllowanceHasAReason(t *testing.T) {
	for _, a := range livenessAllowances {
		if a.reason == "" || a.pkg == "" || a.word == "" {
			t.Errorf("liveness allowance %+v needs a package, a word and a reason", a)
		}
	}
}

func TestEverySecretFieldHasAReason(t *testing.T) {
	for _, a := range secretFields {
		if a.reason == "" || a.pkg == "" || a.typ == "" || a.field == "" {
			t.Errorf("secret field %+v needs a package, a type, a field and a reason", a)
		}
	}
}

func TestOwnedBy(t *testing.T) {
	cases := []struct {
		pkg, owner string
		want       bool
	}{
		{"github.com/x/execx", "execx", true},
		{"execx", "execx", true},
		{"github.com/x/execx_test", "execx", true},
		{"github.com/x/execx [github.com/x/execx.test]", "execx", true},
		{"github.com/x/notexecx", "execx", false},
		{"github.com/x/execx/sub", "execx", false},
	}
	for _, c := range cases {
		if got := ownedBy(c.pkg, c.owner); got != c.want {
			t.Errorf("ownedBy(%q, %q) = %v, want %v", c.pkg, c.owner, got, c.want)
		}
	}
}
