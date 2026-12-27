// Package closehelp holds a function of another package that closes the file it is given.
package closehelp

import "os"

// Shut closes the file.
func Shut(f *os.File) error {
	return f.Close()
}
