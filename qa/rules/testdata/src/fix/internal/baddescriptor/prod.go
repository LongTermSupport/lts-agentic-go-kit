// Package baddescriptor holds tests that take over a descriptor of the whole test process.
package baddescriptor

import "os"

// shutdown closes the file it is given.
func shutdown(f *os.File) error { // want shutdown:`closes parameter 0`
	return f.Close()
}

// shutdownVia closes the file by passing it on.
func shutdownVia(f *os.File) error { // want shutdownVia:`closes parameter 0`
	return shutdown(f)
}

// shutCopy closes a copy of the file it is given.
func shutCopy(f *os.File) error { // want shutCopy:`closes parameter 0`
	g := f
	return g.Close()
}

// shutDeclared closes a copy of the file it is given, declared with an initial value.
func shutDeclared(f *os.File) error { // want shutDeclared:`closes parameter 0`
	var g = f
	return g.Close()
}

// shutPair closes one of two copies of the file it is given, made by one assignment.
func shutPair(f *os.File) error { // want shutPair:`closes parameter 0`
	g, h := f, f
	_ = h
	return g.Close()
}

// shutLater declares a variable without a value, then gives it the file it is given and closes it.
func shutLater(f *os.File) error { // want shutLater:`closes parameter 0`
	var g *os.File
	g = f
	return g.Close()
}
