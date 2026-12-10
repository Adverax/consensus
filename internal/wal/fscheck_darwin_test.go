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
	var fs syscall.Statfs_t
	var statErr error
	if err := rc.Control(func(fd uintptr) {
		statErr = syscall.Fstatfs(int(fd), &fs)
		ret, _, errno = syscall.Syscall(syscall.SYS_FCNTL, fd, syscall.F_FULLFSYNC, 0)
	}); err != nil {
		t.Fatalf("Control: %v", err)
	}
	if errno != 0 || ret != 0 {
		t.Fatalf("fcntl(directory fd, F_FULLFSYNC) = %d, errno %v", int(ret), errno)
	}
	if statErr != nil {
		t.Fatalf("Fstatfs: %v", statErr)
	}
	var name []byte
	for _, c := range fs.Fstypename {
		if c == 0 {
			break
		}
		name = append(name, byte(c))
	}
	if len(name) == 0 {
		t.Fatal("the file system type is empty")
	}
	t.Logf("file system type of the directory: %s", name)
	t.Logf("fcntl(directory fd, F_FULLFSYNC) returned 0")
}
