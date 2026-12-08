package fsx

import (
	"errors"
	"io"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func openTestRoot(t *testing.T) (string, *os.Root) {
	t.Helper()
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	})
	return dir, root
}

func TestOpenRegularInReadsAPlainFile(t *testing.T) {
	dir, root := openTestRoot(t)
	if err := os.WriteFile(filepath.Join(dir, "f"), []byte("text"), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := OpenRegularIn(root, "f")
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(f)
	if err = errors.Join(err, f.Close()); err != nil {
		t.Fatal(err)
	}
	if string(data) != "text" {
		t.Fatalf("read %q", data)
	}
}

// A FIFO at the name is refused at once: a read-only open of one would wait for a writer that
// never comes.
func TestOpenRegularInRefusesAFIFOWithoutWaiting(t *testing.T) {
	dir, root := openTestRoot(t)
	if err := syscall.Mkfifo(filepath.Join(dir, "f"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := OpenRegularIn(root, "f")
	if !errors.Is(err, ErrNotPlain) {
		t.Fatalf("want ErrNotPlain, got %v", err)
	}
}

func TestOpenRegularInRefusesALink(t *testing.T) {
	dir, root := openTestRoot(t)
	if err := os.WriteFile(filepath.Join(dir, "target"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("target", filepath.Join(dir, "f")); err != nil {
		t.Fatal(err)
	}
	_, err := OpenRegularIn(root, "f")
	if !errors.Is(err, ErrNotPlain) {
		t.Fatalf("want ErrNotPlain, got %v", err)
	}
}

func TestOpenRegularInRefusesADirectory(t *testing.T) {
	dir, root := openTestRoot(t)
	if err := os.Mkdir(filepath.Join(dir, "d"), 0o700); err != nil {
		t.Fatal(err)
	}
	_, err := OpenRegularIn(root, "d")
	if !errors.Is(err, ErrNotPlain) {
		t.Fatalf("want ErrNotPlain, got %v", err)
	}
}

func TestOpenRegularInAbsentIsNotExist(t *testing.T) {
	_, root := openTestRoot(t)
	_, err := OpenRegularIn(root, "f")
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("want fs.ErrNotExist, got %v", err)
	}
}

func TestOpenDirInOpensADirectoryAndRefusesAFIFO(t *testing.T) {
	dir, root := openTestRoot(t)
	if err := os.Mkdir(filepath.Join(dir, "d"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(filepath.Join(dir, "p"), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := OpenDirIn(root, "d")
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenDirIn(root, "p"); !errors.Is(err, ErrNotPlain) {
		t.Fatalf("want ErrNotPlain, got %v", err)
	}
}

func TestReadRegularInReadsAndRefusesAFIFO(t *testing.T) {
	dir, root := openTestRoot(t)
	if err := os.WriteFile(filepath.Join(dir, "f"), []byte("text"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(filepath.Join(dir, "p"), 0o600); err != nil {
		t.Fatal(err)
	}
	data, err := ReadRegularIn(root, "f", 4)
	if err != nil || string(data) != "text" {
		t.Fatalf("read %q, %v", data, err)
	}
	if _, err := ReadRegularIn(root, "p", 4); !errors.Is(err, ErrNotPlain) {
		t.Fatalf("want ErrNotPlain, got %v", err)
	}
}

// A container can plant a sparse file of any apparent size, which costs it no disk; a
// read of it is refused one byte past the bound instead of filling the host's memory.
func TestReadRegularInRefusesAFileOverItsBound(t *testing.T) {
	dir, root := openTestRoot(t)
	if err := os.WriteFile(filepath.Join(dir, "f"), []byte("texts"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadRegularIn(root, "f", 4); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("a 5-byte file under a 4-byte bound: %v, want ErrTooLarge", err)
	}
	sparse, err := root.Create("sparse")
	if err != nil {
		t.Fatal(err)
	}
	if err := sparse.Truncate(1 << 40); err != nil {
		t.Fatal(err)
	}
	if err := sparse.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadRegularIn(root, "sparse", 1<<20); !errors.Is(err, ErrTooLarge) || !strings.Contains(err.Error(), "sparse") {
		t.Fatalf("a 1 TiB sparse file: %v, want ErrTooLarge naming it", err)
	}
}

func TestReadUpToReadsNoFurtherThanOnePastTheBound(t *testing.T) {
	r := strings.NewReader("abcdefgh")
	if _, err := ReadUpTo(r, "r", 3); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("got %v, want ErrTooLarge", err)
	}
	if rest := r.Len(); rest != 4 {
		t.Fatalf("%d bytes left unread, want 4 (bound 3, plus the one that proves it over)", rest)
	}
	data, err := ReadUpTo(strings.NewReader("abc"), "r", 3)
	if err != nil || string(data) != "abc" {
		t.Fatalf("read %q, %v", data, err)
	}
	if _, err := ReadUpTo(strings.NewReader(""), "r", -1); err == nil {
		t.Fatal("a negative bound was taken")
	}
}

// The refusal says which name it refused, what the name was, and what was wanted: it is what a
// consumer shows the person whose checkout holds the odd file.
func TestTheRefusalNamesTheFileWhatItWasAndWhatWasWanted(t *testing.T) {
	dir, root := openTestRoot(t)
	if err := syscall.Mkfifo(filepath.Join(dir, "f"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "target"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("target", filepath.Join(dir, "l")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "d"), 0o700); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{
		"f": "f is a FIFO, not a regular file",
		"l": "l is a link, not a regular file",
		"d": "d is a directory, not a regular file",
	} {
		_, err := OpenRegularIn(root, name)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err %v, want it to say %q", name, err, want)
		}
	}
	if _, err := OpenDirIn(root, "target"); err == nil || !strings.Contains(err.Error(), "target is a regular file, not a directory") {
		t.Errorf("a plain file as a directory: err %v", err)
	}
}

// A name that is neither a link, a FIFO, a directory nor a regular file (here a socket) is refused,
// and the refusal says what it found.
func TestASocketIsRefusedAndNamed(t *testing.T) {
	dir, root := openTestRoot(t)
	l, err := net.Listen("unix", filepath.Join(dir, "s"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := l.Close(); err != nil {
			t.Error(err)
		}
	})
	_, err = OpenRegularIn(root, "s")
	if !errors.Is(err, ErrNotPlain) || !strings.Contains(err.Error(), "s is a socket, not a regular file") {
		t.Fatalf("err %v", err)
	}
}

// failingReader is a file whose read fails part way.
type failingReader struct{ err error }

func (r failingReader) Read([]byte) (int, error) { return 0, r.err }

// A read that fails is the caller's error, never an empty file or a bound exceeded.
func TestReadUpToReturnsTheReadersFailure(t *testing.T) {
	broken := errors.New("input/output error")
	data, err := ReadUpTo(failingReader{err: broken}, "record", 10)
	if !errors.Is(err, broken) || data != nil {
		t.Fatalf("data %q err %v", data, err)
	}
}

// A device node is named as one: /dev/null is the device every Linux has.
func TestADeviceIsRefusedAndNamed(t *testing.T) {
	root, err := os.OpenRoot("/dev")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	})
	_, err = OpenRegularIn(root, "null")
	if !errors.Is(err, ErrNotPlain) || !strings.Contains(err.Error(), "null is a device, not a regular file") {
		t.Fatalf("err %v", err)
	}
}
