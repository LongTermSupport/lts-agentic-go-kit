package gooddescriptor

import "os"

// shutOwn closes the file it is given.
func shutOwn(f *os.File) error { // want shutOwn:`closes parameter 0`
	return f.Close()
}

// report writes to the file it is given and leaves it open.
func report(f *os.File) error {
	_, err := f.WriteString("done")
	return err
}
