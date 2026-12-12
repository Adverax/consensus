package wal

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// OSDisk is the OS adapter of the disk port (contract C11): the port on the
// real file system under one root directory. The caller serializes all calls.
// Durability on real hardware after a power loss is a residual risk (RISK-16);
// Go's File.Sync uses F_FULLFSYNC on darwin.
type OSDisk struct {
	root string
}

var _ Disk = (*OSDisk)(nil)

// osHooks are test hooks of the constructor.
type osHooks struct {
	// syncDir is called with the absolute path before each directory sync of
	// the constructor; an error from it is the result of that sync.
	syncDir func(path string) error
}

// NewOSDisk makes the data directories of the adapter and returns the adapter
// (A-02). It creates dir, dir/wal and dir/blocks with mode 0700 if they are
// absent; the parent of dir must exist, and no other ancestor is created. Then
// it syncs the parent of dir and dir itself, at each start and also when it
// created nothing, so that each new directory entry is durable before the
// first port call. Any error is returned; the program stops.
func NewOSDisk(dir string) (*OSDisk, error) { return newOSDisk(dir, osHooks{}) }

func newOSDisk(dir string, hooks osHooks) (*OSDisk, error) {
	if dir == "" {
		return nil, errors.New("wal: empty data directory")
	}
	root, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	parent := filepath.Dir(root)
	if fi, err := os.Stat(parent); err != nil {
		return nil, err
	} else if !fi.IsDir() {
		return nil, fmt.Errorf("wal: %s is not a directory", parent)
	}
	for _, p := range []string{root, filepath.Join(root, walDir), filepath.Join(root, blocksDir)} {
		if err := mkdirIfAbsent(p); err != nil {
			return nil, err
		}
	}
	// The parents of the entries that the constructor can have created: the
	// parent of root (entry root) and root (entries wal and blocks).
	for _, p := range []string{parent, root} {
		if hooks.syncDir != nil {
			if err := hooks.syncDir(p); err != nil {
				return nil, err
			}
		}
		if err := syncPath(p); err != nil {
			return nil, err
		}
	}
	return &OSDisk{root: root}, nil
}

func mkdirIfAbsent(p string) error {
	err := os.Mkdir(p, 0o700)
	if err == nil {
		return nil
	}
	if !errors.Is(err, fs.ErrExist) {
		return err
	}
	if fi, serr := os.Stat(p); serr != nil {
		return serr
	} else if !fi.IsDir() {
		return fmt.Errorf("wal: %s is not a directory", p)
	}
	return nil
}

func syncPath(p string) error {
	f, err := os.Open(p)
	if err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func validElem(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.ContainsAny(name, "/\x00")
}

// dirPath returns the path of dir under the root.
func (d *OSDisk) dirPath(op, dir string) (string, error) {
	if !fs.ValidPath(dir) || strings.Contains(dir, "\x00") {
		return "", &fs.PathError{Op: op, Path: dir, Err: fs.ErrInvalid}
	}
	return filepath.Join(d.root, filepath.FromSlash(dir)), nil
}

// filePath returns the path of dir/name under the root.
func (d *OSDisk) filePath(op, dir, name string) (string, error) {
	p, err := d.dirPath(op, dir)
	if err != nil {
		return "", err
	}
	if !validElem(name) {
		return "", &fs.PathError{Op: op, Path: name, Err: fs.ErrInvalid}
	}
	return filepath.Join(p, name), nil
}

func (d *OSDisk) open(op, dir, name string, flag int) (File, error) {
	p, err := d.filePath(op, dir, name)
	if err != nil {
		return nil, err
	}
	f, err := os.OpenFile(p, flag, 0o600)
	if err != nil {
		return nil, err
	}
	return f, nil
}

func (d *OSDisk) CreateExcl(dir, name string) (File, error) {
	return d.open("create", dir, name, os.O_CREATE|os.O_EXCL|os.O_WRONLY)
}

func (d *OSDisk) OpenWrite(dir, name string, truncate bool) (File, error) {
	flag := os.O_CREATE | os.O_WRONLY
	if truncate {
		flag |= os.O_TRUNC
	}
	return d.open("openwrite", dir, name, flag)
}

func (d *OSDisk) Rename(dir, from, to string) error {
	pf, err := d.filePath("rename", dir, from)
	if err != nil {
		return err
	}
	pt, err := d.filePath("rename", dir, to)
	if err != nil {
		return err
	}
	return os.Rename(pf, pt)
}

func (d *OSDisk) Remove(dir, name string) error {
	p, err := d.filePath("remove", dir, name)
	if err != nil {
		return err
	}
	// os.Remove also removes an empty directory; the port removes files only.
	if fi, err := os.Lstat(p); err != nil {
		return err
	} else if fi.IsDir() {
		return &fs.PathError{Op: "remove", Path: p, Err: fs.ErrInvalid}
	}
	return os.Remove(p)
}

func (d *OSDisk) ReadFile(dir, name string) ([]byte, error) {
	p, err := d.filePath("read", dir, name)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(p)
}

func (d *OSDisk) ReadDir(dir string) ([]string, error) {
	p, err := d.dirPath("readdir", dir)
	if err != nil {
		return nil, err
	}
	es, err := os.ReadDir(p) // sorted by file name, in byte order
	if err != nil {
		return nil, err
	}
	names := make([]string, len(es))
	for i, e := range es {
		names[i] = e.Name()
	}
	return names, nil
}

func (d *OSDisk) OpenDir(dir string) (Dir, error) {
	p, err := d.dirPath("opendir", dir)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	if fi, err := f.Stat(); err != nil || !fi.IsDir() {
		f.Close()
		if err == nil {
			err = &fs.PathError{Op: "opendir", Path: p, Err: fs.ErrInvalid}
		}
		return nil, err
	}
	return f, nil
}
