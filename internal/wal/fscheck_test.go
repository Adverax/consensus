package wal

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// fscheckEnv names the directory for the Linux run. When it points at a Docker
// named volume, the test checks that volume (ADR-0005 walking-skeleton check).
const fscheckEnv = "FSCHECK_DIR"

// TestFilesystemAtomicReplace runs the file calls of the C5 atomic procedure on
// the real file system: create x.tmp with O_EXCL, write, Sync, Close, Rename
// over an existing x, then Sync the directory. Each call must return nil.
func TestFilesystemAtomicReplace(t *testing.T) {
	dir := t.TempDir()
	if d := os.Getenv(fscheckEnv); d != "" {
		var err error
		if dir, err = os.MkdirTemp(d, "fscheck-"); err != nil {
			t.Fatalf("MkdirTemp in %s=%s: %v", fscheckEnv, d, err)
		}
		t.Cleanup(func() { os.RemoveAll(dir) })
	} else if runtime.GOOS != "darwin" {
		t.Logf("%s is not set: using the test temp directory, not a named volume", fscheckEnv)
	}
	t.Logf("directory %s, file system: %s", dir, fsType(dir))

	x, tmp := filepath.Join(dir, "x"), filepath.Join(dir, "x.tmp")
	if err := os.WriteFile(x, []byte("old"), 0o600); err != nil {
		t.Fatalf("create the existing target: %v", err)
	}
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatalf("OpenFile O_EXCL: %v", err)
	}
	if _, err := f.Write([]byte("new content")); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if err := f.Sync(); err != nil {
		t.Fatalf("file Sync: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("file Close: %v", err)
	}
	if err := os.Rename(tmp, x); err != nil {
		t.Fatalf("Rename over an existing target: %v", err)
	}
	d, err := os.Open(dir)
	if err != nil {
		t.Fatalf("open directory: %v", err)
	}
	if err := d.Sync(); err != nil {
		t.Fatalf("directory Sync: %v", err)
	}
	fullFsync(t, d) // darwin only: direct F_FULLFSYNC, no Go fallback
	if err := d.Close(); err != nil {
		t.Fatalf("directory Close: %v", err)
	}
	got, err := os.ReadFile(x)
	if err != nil || string(got) != "new content" {
		t.Fatalf("x after the rename: %q, %v", got, err)
	}
	if _, err := os.Stat(tmp); !os.IsNotExist(err) {
		t.Fatalf("x.tmp still exists after the rename: %v", err)
	}
}

// fsType returns the file system type of the mount that holds dir, from
// /proc/mounts (Linux). Other systems report their GOOS.
func fsType(dir string) string {
	b, err := os.ReadFile("/proc/mounts")
	if err != nil {
		return runtime.GOOS + " (no /proc/mounts)"
	}
	best, typ := "", "unknown"
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.Fields(line)
		if len(f) < 3 {
			continue
		}
		m := f[1]
		if (dir == m || strings.HasPrefix(dir, strings.TrimSuffix(m, "/")+"/")) && len(m) > len(best) {
			best, typ = m, f[2]+" on "+m+" (device "+f[0]+")"
		}
	}
	return typ
}
