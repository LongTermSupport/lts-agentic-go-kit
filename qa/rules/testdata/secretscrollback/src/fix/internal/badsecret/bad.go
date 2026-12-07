// Package badsecret writes what a person typed at a hidden prompt to the terminal's normal
// screen, where it stays in the scrollback, and shows it the clean ways beside.
package badsecret

import (
	"fmt"
	"os"

	"fix/internal/term"
	"fix/internal/ui"
)

// PrintsIt prints the answer: the defect.
func PrintsIt(l ui.Lines) error {
	answer, err := l.Secret("password")
	if err != nil {
		return err
	}
	fmt.Println(answer) // want `secret from ui.Lines.Secret written to the terminal through fmt.Println`
	return nil
}

// WritesIt writes the answer to stderr.
func WritesIt(l ui.Lines) error {
	answer, err := l.Secret("password")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(os.Stderr, "got %s\n", answer) // want `secret from ui.Lines.Secret written to the terminal through fmt.Fprintf`
	return err
}

// ShowsIt shows the answer on the secret screen, which leaves no copy in the scrollback.
func ShowsIt(l ui.Lines, screen *term.SecretScreen) error {
	answer, err := l.Secret("password")
	if err != nil {
		return err
	}
	screen.Show(answer)
	return nil
}

// ComparesIt only measures the answer.
func ComparesIt(l ui.Lines) (int, error) {
	answer, err := l.Secret("password")
	if err != nil {
		return 0, err
	}
	return len(answer), nil
}
