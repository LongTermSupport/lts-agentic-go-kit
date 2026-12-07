// Package ui is the prompt seam: Lines.Secret is what a person typed at a hidden prompt.
package ui

// Lines asks the person questions on the terminal.
type Lines struct{}

// Secret is the answer typed with the echo off.
func (Lines) Secret(_ string) (string, error) { return "typed", nil }
