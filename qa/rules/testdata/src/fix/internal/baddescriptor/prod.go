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

func identity(f *os.File) *os.File { return f } // want identity:`returns parameter 0`

// shutResult closes the file a call returned the parameter as.
func shutResult(f *os.File) error { // want shutResult:`closes parameter 0`
	g := identity(f)
	return g.Close()
}

// shutCaptured closes the parameter inside a closure it calls.
func shutCaptured(f *os.File) error { // want shutCaptured:`closes parameter 0`
	return func() error { return f.Close() }()
}

// shutLitCopy copies the parameter inside a closure and closes the copy.
func shutLitCopy(f *os.File) error { // want shutLitCopy:`closes parameter 0`
	return func() error {
		g := f
		return g.Close()
	}()
}

// shutLit hands the parameter to a closure that closes its own parameter.
func shutLit(f *os.File) error { // want shutLit:`closes parameter 0`
	return func(g *os.File) error { return g.Close() }(f)
}

// shutHeld calls a closure kept in a variable.
func shutHeld(f *os.File) error { // want shutHeld:`closes parameter 0`
	closeIt := func() error { return f.Close() }
	return closeIt()
}
