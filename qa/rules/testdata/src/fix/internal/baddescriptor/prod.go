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
