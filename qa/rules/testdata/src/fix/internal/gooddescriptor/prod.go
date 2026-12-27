// Package gooddescriptor holds what a test may do with descriptors, and the production code a
// rule about tests does not judge.
package gooddescriptor

import "syscall"

// Redirect points descriptor target at the file of source. A non-test file is production code:
// it is given the descriptors, and the rule judges only test files.
func Redirect(source, target int) error { // want Redirect:`closes parameter 0`
	if err := syscall.Dup3(source, target, 0); err != nil {
		return err
	}
	return syscall.Close(source)
}
