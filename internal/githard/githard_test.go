package githard

import (
	"slices"
	"testing"
)

func TestEnvNumbersEveryPairAndAddsWhatOutranksTheConfig(t *testing.T) {
	got := Env([][2]string{{"a.b", "1"}, {"c.d", ""}}, "https:ssh")
	want := []string{
		"GIT_CONFIG_COUNT=2",
		"GIT_CONFIG_KEY_0=a.b", "GIT_CONFIG_VALUE_0=1",
		"GIT_CONFIG_KEY_1=c.d", "GIT_CONFIG_VALUE_1=",
		"GIT_PAGER=cat", "GIT_EDITOR=false", "GIT_SEQUENCE_EDITOR=false",
		"GIT_ALLOW_PROTOCOL=https:ssh", "GIT_NO_LAZY_FETCH=1",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("Env = %q", got)
	}
}

func TestReadOnlyEnvAllowsNoTransportAndNoLock(t *testing.T) {
	got := ReadOnlyEnv()
	for _, want := range []string{"GIT_ALLOW_PROTOCOL=", "GIT_NO_LAZY_FETCH=1", "GIT_OPTIONAL_LOCKS=0"} {
		if !slices.Contains(got, want) {
			t.Errorf("no %q in %q", want, got)
		}
	}
}

func TestHTTPEnvIsACopyAndDropped(t *testing.T) {
	names := HTTPEnv()
	for _, key := range names {
		if !Dropped(key) {
			t.Errorf("%s is kept", key)
		}
	}
	names[0] = "changed"
	if HTTPEnv()[0] == "changed" {
		t.Fatal("a caller's change reached the list")
	}
}

func TestPairsIsACopy(t *testing.T) {
	first := Pairs()
	first[0] = [2]string{"changed", "changed"}
	if Pairs()[0] == first[0] {
		t.Fatal("a caller's change reached the list")
	}
}

func TestDroppedIsInheritedConfigurationAndSSH(t *testing.T) {
	for _, key := range []string{"GIT_CONFIG_PARAMETERS", "GIT_CONFIG_COUNT", "GIT_CONFIG_KEY_0", "GIT_CONFIG_VALUE_12", "GIT_SSH", "GIT_SSH_COMMAND"} {
		if !Dropped(key) {
			t.Errorf("%s is kept", key)
		}
	}
	for _, key := range []string{"PATH", "HOME", "GIT_CONFIG_GLOBAL", "GIT_CONFIG_SYSTEM", "GIT_CONFIG_NOSYSTEM", "GIT_INDEX_FILE"} {
		if Dropped(key) {
			t.Errorf("%s is dropped", key)
		}
	}
}
