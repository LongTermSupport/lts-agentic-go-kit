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

// closeOpened closes the file it opened from a call with two results, then holds the file it is
// given in the same variable and leaves that one open.
func closeOpened(f *os.File, name string) error {
	var g, err = os.Open(name)
	if err != nil {
		return err
	}
	if err = g.Close(); err != nil {
		return err
	}
	g = f
	_ = g.Name()
	return nil
}
