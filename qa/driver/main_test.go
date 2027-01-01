package main

import (
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/LongTermSupport/lts-agentic-go-kit/qa/rules"
)

func TestDriverRegistersEveryRule(t *testing.T) {
	as := analyzers(rules.Layout{})
	if err := analysis.Validate(as); err != nil {
		t.Fatal(err)
	}
	if len(as) != 44 {
		t.Fatalf("want 44 rules, got %d", len(as))
	}
	want := map[string]bool{
		"project_child_exit":               true,
		"project_command_failure_dropped":  true,
		"project_defer_assign_lost":        true,
		"project_descriptorswap":           true,
		"project_duration_overflow":        true,
		"project_empty_page_end":           true,
		"project_esc_joined":               true,
		"project_exit_answer":              true,
		"project_exit_folded_to_absence":   true,
		"project_fake_restart":             true,
		"project_git_unhardened":           true,
		"project_goroutine_end":            true,
		"project_hidden_bindings":          true,
		"project_homeabbrev":               true,
		"project_leakcheck_once":           true,
		"project_listing_order":            true,
		"project_liveness_word":            true,
		"project_package_tests":            true,
		"project_poll_pure":                true,
		"project_rawconn_probe":            true,
		"project_realtime_bound":           true,
		"project_root_create_follows_link": true,
		"project_root_read_blocks":         true,
		"project_seam_commands":            true,
		"project_seam_exec":                true,
		"project_secret_scrollback":        true,
		"project_self_child_stderr":        true,
		"project_self_erasing_clipboard":   true,
		"project_semgrep_test_runner":      true,
		"project_planpointer":              true,
		"project_shared_due":               true,
		"project_stat_error_dropped":       true,
		"project_stdin_seam":               true,
		"project_temp_not_exclusive":       true,
		"project_test_chown":               true,
		"project_test_spin":                true,
		"project_testclock":                true,
		"project_unit_no_install":          true,
		"project_waitdelay":                true,
		"project_walk_entry_type":          true,
		"project_walk_open":                true,
		"project_writer_seam_in_place":     true,
		"project_zombie_exit":              true,
		"qakit_git_tree":                   true,
	}
	var unnamed []string
	for _, a := range as {
		if !want[a.Name] {
			unnamed = append(unnamed, a.Name)
		}
		delete(want, a.Name)
	}
	if len(want) != 0 {
		t.Fatalf("rules not registered: %v", want)
	}
	if len(unnamed) != 0 {
		t.Fatalf("rules registered but not named here: %v", unnamed)
	}
}

func TestLoadLayoutReadsEveryKey(t *testing.T) {
	got, err := loadLayout([]byte(`{"shellAliases": ["launch", "cc"], "aliasAdvice": "run it by its path"}`))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got.ShellAliases, []string{"launch", "cc"}) || got.AliasAdvice != "run it by its path" {
		t.Fatalf("layout %+v", got)
	}
}

func TestLoadLayoutRefusesWhatItDoesNotKnow(t *testing.T) {
	for name, data := range map[string]string{
		"an unknown key":  `{"shellAlias": ["launch"]}`,
		"not JSON":        `shellAliases = ["launch"]`,
		"trailing text":   `{} {}`,
		"a stray brace":   `{} }`,
		"a stray bracket": `{} ]`,
	} {
		if _, err := loadLayout([]byte(data)); err == nil || !strings.Contains(err.Error(), "layout.json") {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

func TestTheLayoutTheDriverCarriesLoads(t *testing.T) {
	if _, err := loadLayout(layoutJSON); err != nil {
		t.Fatal(err)
	}
}
