package wal

import (
	"os"
	"syscall"
	"testing"
)

// fullFsync calls fcntl(fd, F_FULLFSYNC) on the directory descriptor. Go's
// File.Sync falls back to fsync when fcntl returns ENOTSUP (see
// internal/poll/fd_fsync_darwin.go), so this call checks what Sync hides.
func fullFsync(t *testing.T, d *os.File) {
	t.Helper()
	rc, err := d.SyscallConn()
	if err != nil {
		t.Fatalf("SyscallConn: %v", err)
	}
	var errno syscall.Errno
	var ret uintptr
	if err := rc.Control(func(fd uintptr) {
		ret, _, errno = syscall.Syscall(syscall.SYS_FCNTL, fd, syscall.F_FULLFSYNC, 0)
	}); err != nil {
		t.Fatalf("Control: %v", err)
	}
	if errno != 0 || ret != 0 {
		t.Fatalf("fcntl(directory fd, F_FULLFSYNC) = %d, errno %v", int(ret), errno)
	}
	t.Logf("fcntl(directory fd, F_FULLFSYNC) returned 0")
}
