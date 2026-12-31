package ui

import "testing"

// A password is what was typed: only the line ending is not part of it.
func TestSecretKeepsTheSpacesOfAPassword(t *testing.T) {
	for typed, want := range map[string]string{"  pa ss \n": "  pa ss ", "pa\r\n": "pa"} {
		l, _ := lines(typed)
		l.EchoOff = (&echoSwitch{}).turnOff
		got, err := l.Secret(t.Context(), here, "Password", nil)
		if err != nil || got != want {
			t.Errorf("typed %q: got %q, %v; want %q", typed, got, err, want)
		}
	}
}
