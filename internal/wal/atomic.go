package wal

import (
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strconv"
	"strings"

	"github.com/adverax/consensus/internal/types"
)

// ErrBadName is wrapped by the error for an entry of wal/ or blocks/ that is
// neither a canonical name (A-08) nor a *.tmp file.
var ErrBadName = errors.New("wal: entry with a name that is not canonical")

const (
	walDir    = "wal"
	blocksDir = "blocks"
	walExt    = ".wal"
	blockExt  = ".blk"
	tmpExt    = ".tmp"
)

// writeAtomic is C5 WriteAtomic(dir, name, content), steps 1-7. Any error is
// returned at once. After an error of Write or Sync, nothing syncs the same
// file again, and the function closes the handle before it returns: the caller
// stops the node.
func writeAtomic(d Disk, dir, name string, content []byte) error {
	tmp := name + tmpExt
	if err := d.Remove(dir, tmp); err != nil && !errors.Is(err, fs.ErrNotExist) { // step 1
		return err
	}
	f, err := d.CreateExcl(dir, tmp) // step 2
	if err != nil {
		return err
	}
	if _, err := f.Write(content); err != nil { // step 3
		_ = f.Close() // best effort: no handle leaks; the temp is never used again
		return err
	}
	if err := f.Sync(); err != nil { // step 4
		_ = f.Close() // never a second Sync
		return err
	}
	if err := f.Close(); err != nil { // step 5
		return err
	}
	if err := d.Rename(dir, tmp, name); err != nil { // step 6
		return err
	}
	return syncDir(d, dir) // step 7
}

// syncDir opens the directory, syncs it and closes it (three port calls).
func syncDir(d Disk, dir string) error {
	h, err := d.OpenDir(dir)
	if err != nil {
		return err
	}
	if err := h.Sync(); err != nil {
		_ = h.Close() // never a second Sync; no handle leaks
		return err
	}
	return h.Close()
}

// fileName is the canonical name of the file of height h.
func fileName(h types.Height, ext string) string { return strconv.FormatUint(uint64(h), 10) + ext }

// parseName returns the height of a canonical name `<H><ext>`: H in decimal,
// at least 1, no leading zero, no sign (A-08).
func parseName(name, ext string) (types.Height, bool) {
	digits, ok := strings.CutSuffix(name, ext)
	if !ok || digits == "" || digits[0] < '1' || digits[0] > '9' {
		return 0, false
	}
	for _, c := range []byte(digits) {
		if c < '0' || c > '9' {
			return 0, false
		}
	}
	h, err := strconv.ParseUint(digits, 10, 64)
	if err != nil {
		return 0, false
	}
	return types.Height(h), true
}

// listHeights lists the heights of the canonical files of dir in ascending
// order. A *.tmp entry is skipped; any other entry is an error (A-08).
func listHeights(d Disk, dir, ext string) ([]types.Height, error) {
	names, err := d.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var hs []types.Height
	for _, n := range names {
		if strings.HasSuffix(n, tmpExt) {
			continue
		}
		h, ok := parseName(n, ext)
		if !ok {
			return nil, fmt.Errorf("%w: %s/%s", ErrBadName, dir, n)
		}
		hs = append(hs, h)
	}
	slices.Sort(hs)
	return hs, nil
}

// cleanTemps removes each *.tmp entry of dir.
func cleanTemps(d Disk, dir string) error {
	names, err := d.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, n := range names {
		if strings.HasSuffix(n, tmpExt) {
			if err := d.Remove(dir, n); err != nil {
				return err
			}
		}
	}
	return nil
}
