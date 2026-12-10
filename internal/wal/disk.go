package wal

// Disk is the disk port (contract C11, revision 15). Implementations: the sim
// disk model (internal/sim) and, in the wal-signguard task, an OS adapter.
//
// dir: slash path relative to the disk root; fs.ValidPath(dir) is true; dir is an existing directory.
// name, from, to: one path element ("", ".", ".." or a '/' give fs.ErrInvalid).
// Rename takes one dir: "inside one directory" holds by the signature.
//
// Callers examine errors only with errors.Is, against fs.ErrExist,
// fs.ErrNotExist, fs.ErrInvalid and fs.ErrClosed. An absent dir gives
// fs.ErrNotExist for each operation. A call on a handle after its Close gives
// fs.ErrClosed. Callers serialize all calls on one goroutine.
type Disk interface {
	CreateExcl(dir, name string) (File, error)               // O_CREATE|O_EXCL|O_WRONLY, mode 0600; existing name: fs.ErrExist
	OpenWrite(dir, name string, truncate bool) (File, error) // O_CREATE|O_WRONLY[|O_TRUNC], mode 0600; writes start at offset 0; test mutants only (W3, W5)
	Rename(dir, from, to string) error                       // replaces an existing `to` in one atomic directory operation; absent `from`: fs.ErrNotExist
	Remove(dir, name string) error                           // absent name: fs.ErrNotExist
	ReadFile(dir, name string) ([]byte, error)               // whole current content; absent name: fs.ErrNotExist
	ReadDir(dir string) ([]string, error)                    // entry names in byte order (as os.ReadDir)
	OpenDir(dir string) (Dir, error)
}

// File is an open file handle of the disk port.
type File interface {
	Write(p []byte) (n int, err error) // io.Writer rules: n < len(p) only with err != nil
	Sync() error
	Close() error
}

// Dir is an open directory handle of the disk port.
type Dir interface {
	Sync() error
	Close() error
}
