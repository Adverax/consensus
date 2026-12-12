package wal_test

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/adverax/consensus/internal/wal"
)

// The C11 conformance suite: one set of rule checks that runs on the sim disk
// and on the OS adapter (AC-11). Both disks have the directory "wal".

func simDisk(t *testing.T) wal.Disk { return newWalDisk(t) }

func osDisk(t *testing.T) wal.Disk {
	d, err := wal.NewOSDisk(filepath.Join(t.TempDir(), "data"))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestWS_AC11_Conformance(t *testing.T) {
	for name, mk := range map[string]func(*testing.T) wal.Disk{"sim": simDisk, "os": osDisk} {
		t.Run(name, func(t *testing.T) { conformance(t, mk) })
	}
}

func isErr(t *testing.T, what string, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Errorf("%s: error %v, want %v", what, err, want)
	}
}

func wr(t *testing.T, d wal.Disk, dir, name, content string) {
	t.Helper()
	put(t, d, dir, name, []byte(content))
}

func conformance(t *testing.T, mk func(*testing.T) wal.Disk) {
	t.Run("CreateExcl", func(t *testing.T) {
		d := mk(t)
		wr(t, d, "wal", "a", "x")
		_, err := d.CreateExcl("wal", "a")
		isErr(t, "CreateExcl of an existing name", err, fs.ErrExist)
		_, err = d.CreateExcl("nodir", "a")
		isErr(t, "CreateExcl in an absent dir", err, fs.ErrNotExist)
		if got := read(t, d, "wal", "a"); string(got) != "x" {
			t.Errorf("the existing file changed: %q", got)
		}
	})
	t.Run("absent", func(t *testing.T) {
		d := mk(t)
		isErr(t, "Rename of an absent from", d.Rename("wal", "nope", "b"), fs.ErrNotExist)
		isErr(t, "Remove of an absent name", d.Remove("wal", "nope"), fs.ErrNotExist)
		_, err := d.ReadFile("wal", "nope")
		isErr(t, "ReadFile of an absent name", err, fs.ErrNotExist)
		_, err = d.OpenWrite("nodir", "a", false)
		isErr(t, "OpenWrite in an absent dir", err, fs.ErrNotExist)
		isErr(t, "Rename in an absent dir", d.Rename("nodir", "a", "b"), fs.ErrNotExist)
		isErr(t, "Remove in an absent dir", d.Remove("nodir", "a"), fs.ErrNotExist)
		_, err = d.ReadFile("nodir", "a")
		isErr(t, "ReadFile in an absent dir", err, fs.ErrNotExist)
		_, err = d.ReadDir("nodir")
		isErr(t, "ReadDir of an absent dir", err, fs.ErrNotExist)
		_, err = d.OpenDir("nodir")
		isErr(t, "OpenDir of an absent dir", err, fs.ErrNotExist)
	})
	t.Run("invalid names", func(t *testing.T) {
		d := mk(t)
		wr(t, d, "wal", "a", "x")
		for _, bad := range []string{"", ".", "..", "a/b"} {
			_, err := d.CreateExcl("wal", bad)
			isErr(t, fmt.Sprintf("CreateExcl(%q)", bad), err, fs.ErrInvalid)
			_, err = d.OpenWrite("wal", bad, true)
			isErr(t, fmt.Sprintf("OpenWrite(%q)", bad), err, fs.ErrInvalid)
			isErr(t, fmt.Sprintf("Remove(%q)", bad), d.Remove("wal", bad), fs.ErrInvalid)
			_, err = d.ReadFile("wal", bad)
			isErr(t, fmt.Sprintf("ReadFile(%q)", bad), err, fs.ErrInvalid)
			isErr(t, fmt.Sprintf("Rename from %q", bad), d.Rename("wal", bad, "b"), fs.ErrInvalid)
			isErr(t, fmt.Sprintf("Rename to %q", bad), d.Rename("wal", "a", bad), fs.ErrInvalid)
		}
		if got := read(t, d, "wal", "a"); string(got) != "x" {
			t.Errorf("file a changed: %q", got)
		}
	})
	t.Run("closed handles", func(t *testing.T) {
		d := mk(t)
		f, err := d.CreateExcl("wal", "a")
		if err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
		_, err = f.Write([]byte("x"))
		isErr(t, "Write after Close", err, fs.ErrClosed)
		isErr(t, "Sync after Close", f.Sync(), fs.ErrClosed)
		isErr(t, "second Close", f.Close(), fs.ErrClosed)
		h, err := d.OpenDir("wal")
		if err != nil {
			t.Fatal(err)
		}
		if err := h.Sync(); err != nil {
			t.Fatal(err)
		}
		if err := h.Close(); err != nil {
			t.Fatal(err)
		}
		isErr(t, "Dir.Sync after Close", h.Sync(), fs.ErrClosed)
		isErr(t, "second Dir.Close", h.Close(), fs.ErrClosed)
	})
	t.Run("Rename", func(t *testing.T) {
		d := mk(t)
		wr(t, d, "wal", "from", "new")
		wr(t, d, "wal", "to", "old")
		if err := d.Rename("wal", "from", "to"); err != nil {
			t.Fatal(err)
		}
		if got := read(t, d, "wal", "to"); string(got) != "new" {
			t.Errorf("to = %q, want new", got)
		}
		_, err := d.ReadFile("wal", "from")
		isErr(t, "from after Rename", err, fs.ErrNotExist)
		if err := d.Rename("wal", "to", "to"); err != nil {
			t.Errorf("Rename(x, x) with x present: %v", err)
		}
		if got := read(t, d, "wal", "to"); string(got) != "new" {
			t.Errorf("Rename(x, x) changed x: %q", got)
		}
		isErr(t, "Rename(x, x) with x absent", d.Rename("wal", "none", "none"), fs.ErrNotExist)
	})
	t.Run("ReadDir order", func(t *testing.T) {
		d := mk(t)
		// No two names differ only by case: the default macOS file system folds case.
		names := []string{"b", "a", "Z", "a.tmp", "10", "2", "_", "é"}
		for _, n := range names {
			wr(t, d, "wal", n, "")
		}
		got, err := d.ReadDir("wal")
		if err != nil {
			t.Fatal(err)
		}
		want := slices.Clone(names)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("ReadDir = %q, want byte order %q", got, want)
		}
	})
	t.Run("content and Remove", func(t *testing.T) {
		d := mk(t)
		f, err := d.CreateExcl("wal", "a")
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range []string{"hello ", "world"} {
			if n, err := f.Write([]byte(p)); err != nil || n != len(p) {
				t.Fatalf("Write = %d, %v", n, err)
			}
		}
		if err := f.Sync(); err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
		if got := read(t, d, "wal", "a"); string(got) != "hello world" {
			t.Errorf("ReadFile = %q", got)
		}
		if err := d.Remove("wal", "a"); err != nil {
			t.Fatal(err)
		}
		_, err = d.ReadFile("wal", "a")
		isErr(t, "ReadFile after Remove", err, fs.ErrNotExist)
	})
	t.Run("OpenWrite", func(t *testing.T) {
		d := mk(t)
		wr(t, d, "wal", "a", "abcdef")
		write := func(truncate bool) string {
			f, err := d.OpenWrite("wal", "a", truncate)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := f.Write([]byte("XY")); err != nil {
				t.Fatal(err)
			}
			if err := f.Close(); err != nil {
				t.Fatal(err)
			}
			return string(read(t, d, "wal", "a"))
		}
		if got := write(false); got != "XYcdef" {
			t.Errorf("OpenWrite without truncate: %q, want XYcdef", got)
		}
		if got := write(true); got != "XY" {
			t.Errorf("OpenWrite with truncate: %q, want XY", got)
		}
		f, err := d.OpenWrite("wal", "new", false)
		if err != nil {
			t.Fatal(err)
		}
		f.Close()
		if got := read(t, d, "wal", "new"); len(got) != 0 {
			t.Errorf("new file holds %q", got)
		}
	})
	t.Run("directory sync", func(t *testing.T) {
		d := mk(t)
		h, err := d.OpenDir("wal")
		if err != nil {
			t.Fatal(err)
		}
		if err := h.Sync(); err != nil {
			t.Fatal(err)
		}
		if err := h.Close(); err != nil {
			t.Fatal(err)
		}
	})
}

// TestWS_AC11_OSAdapterOnly: rules of the OS adapter that the sim disk model
// does not have.
func TestWS_AC11_OSAdapterOnly(t *testing.T) {
	d := osDisk(t)
	for _, bad := range []string{"../x", "/abs", "a/../b", ""} {
		_, err := d.ReadDir(bad)
		isErr(t, fmt.Sprintf("ReadDir(%q)", bad), err, fs.ErrInvalid)
	}
	// Remove removes files only (os.Remove would also remove an empty directory).
	isErr(t, "Remove of a directory", d.Remove(".", "wal"), fs.ErrInvalid)
	if _, err := d.ReadDir("wal"); err != nil {
		t.Errorf("wal/ is gone: %v", err)
	}
	wr(t, d, "wal", "f", "x")
	_, err := d.OpenDir("wal/f")
	isErr(t, "OpenDir of a file", err, fs.ErrInvalid)
}

// TestWS_AC11_Constructor: the constructor cases of A-02.
func TestWS_AC11_Constructor(t *testing.T) {
	type recorder struct{ paths []string }
	rec := func(r *recorder, failAt int) func(string) error {
		return func(p string) error {
			r.paths = append(r.paths, p)
			if len(r.paths) == failAt {
				return errors.New("injected sync fault")
			}
			return nil
		}
	}
	t.Run("absent dir", func(t *testing.T) {
		parent := t.TempDir()
		dir := filepath.Join(parent, "data")
		var r recorder
		if _, err := wal.NewOSDiskHook(dir, rec(&r, 0)); err != nil {
			t.Fatal(err)
		}
		for _, sub := range []string{"", "wal", "blocks"} {
			fi, err := os.Stat(filepath.Join(dir, sub))
			if err != nil || !fi.IsDir() {
				t.Errorf("%q: %v", sub, err)
			}
		}
		if want := []string{parent, dir}; !slices.Equal(r.paths, want) {
			t.Errorf("syncs %q, want the parent of dir and dir: %q", r.paths, want)
		}
	})
	t.Run("present dir", func(t *testing.T) {
		parent := t.TempDir()
		dir := filepath.Join(parent, "data")
		if _, err := wal.NewOSDisk(dir); err != nil {
			t.Fatal(err)
		}
		var r recorder
		if _, err := wal.NewOSDiskHook(dir, rec(&r, 0)); err != nil {
			t.Fatal(err)
		}
		if want := []string{parent, dir}; !slices.Equal(r.paths, want) {
			t.Errorf("syncs %q, want %q (also when nothing was created)", r.paths, want)
		}
	})
	t.Run("a missing subdirectory is created", func(t *testing.T) {
		parent := t.TempDir()
		dir := filepath.Join(parent, "data")
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		var r recorder
		if _, err := wal.NewOSDiskHook(dir, rec(&r, 0)); err != nil {
			t.Fatal(err)
		}
		for _, sub := range []string{"wal", "blocks"} {
			if fi, err := os.Stat(filepath.Join(dir, sub)); err != nil || !fi.IsDir() {
				t.Errorf("%s: %v", sub, err)
			}
		}
		if want := []string{parent, dir}; !slices.Equal(r.paths, want) {
			t.Errorf("syncs %q, want %q", r.paths, want)
		}
	})
	t.Run("absent parent", func(t *testing.T) {
		var r recorder
		_, err := wal.NewOSDiskHook(filepath.Join(t.TempDir(), "no", "data"), rec(&r, 0))
		if err == nil {
			t.Fatal("no error for an absent parent")
		}
		if len(r.paths) != 0 {
			t.Errorf("syncs %q", r.paths)
		}
	})
	t.Run("sync fault", func(t *testing.T) {
		for failAt := 1; failAt <= 2; failAt++ {
			var r recorder
			if _, err := wal.NewOSDiskHook(filepath.Join(t.TempDir(), "data"), rec(&r, failAt)); err == nil {
				t.Errorf("no error for a fault at sync %d", failAt)
			}
		}
	})
	t.Run("creation fault", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root ignores directory permissions")
		}
		parent := t.TempDir()
		if err := os.Chmod(parent, 0o500); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { os.Chmod(parent, 0o700) })
		if _, err := wal.NewOSDisk(filepath.Join(parent, "data")); err == nil {
			t.Fatal("no error for a parent that cannot be written")
		}
	})
	t.Run("not a directory and empty", func(t *testing.T) {
		parent := t.TempDir()
		file := filepath.Join(parent, "f")
		if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := wal.NewOSDisk(file); err == nil {
			t.Error("no error for a regular file as data directory")
		}
		if _, err := wal.NewOSDisk(filepath.Join(file, "data")); err == nil {
			t.Error("no error for a parent that is a regular file")
		}
		if _, err := wal.NewOSDisk(""); err == nil {
			t.Error("no error for an empty data directory")
		}
	})
}

// TestWS_AC15a_FileModes: files from Persist and Append have mode 0600; the
// directories that the adapter created have mode 0700.
func TestWS_AC15a_FileModes(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	d, err := wal.NewOSDisk(dir)
	if err != nil {
		t.Fatal(err)
	}
	g := golden(t)
	w := wal.NewFileWAL(d)
	for _, i := range g.intents {
		if err := w.Persist(i); err != nil {
			t.Fatal(err)
		}
	}
	bs, cs := chainOf(t, 2)
	s := wal.NewFileBlocks(d, genesisHash())
	for k := range bs {
		if err := s.Append(bs[k], cs[k]); err != nil {
			t.Fatal(err)
		}
	}
	for path, want := range map[string]fs.FileMode{
		dir: 0o700, filepath.Join(dir, "wal"): 0o700, filepath.Join(dir, "blocks"): 0o700,
		filepath.Join(dir, "wal", "3.wal"):    0o600,
		filepath.Join(dir, "blocks", "1.blk"): 0o600,
		filepath.Join(dir, "blocks", "2.blk"): 0o600,
	} {
		fi, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := fi.Mode().Perm(); got != want {
			t.Errorf("%s: mode %v, want %v", path, got, want)
		}
	}
}

// TestWS_AC11_OSStores: the file stores on the OS adapter give the golden
// bytes and survive a new adapter on the same directory.
func TestWS_AC11_OSStores(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	d, err := wal.NewOSDisk(dir)
	if err != nil {
		t.Fatal(err)
	}
	g := golden(t)
	w := wal.NewFileWAL(d)
	for _, i := range g.intents {
		if err := w.Persist(i); err != nil {
			t.Fatal(err)
		}
	}
	bs, cs := chainOf(t, 3)
	s := wal.NewFileBlocks(d, genesisHash())
	for k := range bs {
		if err := s.Append(bs[k], cs[k]); err != nil {
			t.Fatal(err)
		}
	}
	d2, err := wal.NewOSDisk(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "wal", "3.wal")); !bytes.Equal(got, goldenSpec(t, g, 3).build()) {
		t.Error("segment differs from the golden segment")
	}
	if intents, _, err := wal.NewFileWAL(d2).Load(goldenH); err != nil || len(intents) != 3 {
		t.Errorf("Load: %d intents, %v", len(intents), err)
	}
	s2 := wal.NewFileBlocks(d2, genesisHash())
	if h, err := s2.Height(); err != nil || h != 3 {
		t.Errorf("Height = %d, %v", h, err)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "blocks", "2.blk")); !bytes.Equal(got, goldenBlockFile(t, bs, cs, 2)) {
		t.Error("block file 2 differs from the golden file")
	}
	if err := s2.CleanTemps(); err != nil {
		t.Error(err)
	}
	if err := s2.SyncDir(); err != nil {
		t.Error(err)
	}
	if err := wal.NewFileWAL(d2).SyncDir(); err != nil {
		t.Error(err)
	}
}
