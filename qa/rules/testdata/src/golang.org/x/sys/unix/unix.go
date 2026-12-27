// Package unix is the fixtures' stand-in for golang.org/x/sys/unix: the calls that change an
// owner and the calls that open, copy, redirect and close a descriptor, with the real signatures.
package unix

// Open opens the file at path and returns its descriptor.
func Open(_ string, _ int, _ uint32) (int, error) { return 3, nil }

// Openat opens the file at path relative to the directory dirfd.
func Openat(_ int, _ string, _ int, _ uint32) (int, error) { return 3, nil }

// Creat creates the file at path and returns its descriptor.
func Creat(_ string, _ uint32) (int, error) { return 3, nil }

// Sockaddr is the address of a socket.
type Sockaddr interface{}

// Accept takes a connection on a listening socket and returns its descriptor.
func Accept(_ int) (int, Sockaddr, error) { return 3, nil, nil }

// Accept4 is Accept with flags.
func Accept4(_, _ int) (int, Sockaddr, error) { return 3, nil, nil }

// Pipe2 is Pipe with flags.
func Pipe2(p []int, _ int) error {
	p[0], p[1] = 3, 4
	return nil
}

// Dup returns a new descriptor for the same open file.
func Dup(oldfd int) (int, error) { return oldfd + 1, nil }

// Dup2 makes newfd refer to the open file of oldfd, closing newfd first.
func Dup2(_, _ int) error { return nil }

// Dup3 is Dup2 with flags.
func Dup3(_, _, _ int) error { return nil }

// Socket opens a socket and returns its descriptor.
func Socket(_, _, _ int) (int, error) { return 3, nil }

// Pipe fills p with the two ends of a new pipe.
func Pipe(p []int) error {
	p[0], p[1] = 3, 4
	return nil
}

// Close closes a descriptor.
func Close(_ int) error { return nil }

// Chown changes the owner of path.
func Chown(_ string, _, _ int) error { return nil }

// Lchown changes the owner of path, never following a link.
func Lchown(_ string, _, _ int) error { return nil }

// Fchown changes the owner of an open descriptor.
func Fchown(_, _, _ int) error { return nil }

// Fchownat changes the owner of path in the directory dirfd.
func Fchownat(_ int, _ string, _, _, _ int) error { return nil }

// The numbers of the system calls the fixtures spell raw.
const (
	SYS_CLOSE = 3
	SYS_DUP   = 32
	SYS_DUP2  = 33
	SYS_DUP3  = 292
)

// Syscall makes the system call trap with three arguments.
func Syscall(_, _, _, _ uintptr) (uintptr, uintptr, error) { return 0, 0, nil }

// Syscall6 makes the system call trap with six arguments.
func Syscall6(_, _, _, _, _, _, _ uintptr) (uintptr, uintptr, error) { return 0, 0, nil }

// RawSyscall is Syscall without telling the scheduler.
func RawSyscall(_, _, _, _ uintptr) (uintptr, uintptr, error) { return 0, 0, nil }

// RawSyscall6 is Syscall6 without telling the scheduler.
func RawSyscall6(_, _, _, _, _, _, _ uintptr) (uintptr, uintptr, error) { return 0, 0, nil }
