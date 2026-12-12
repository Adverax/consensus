package wal

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/adverax/consensus/internal/consensus"
	"github.com/adverax/consensus/internal/types"
)

// FileWAL is the WAL of contract C5 on the disk port: one segment file
// wal/<H>.wal per height. The constructor reads nothing. The caller serializes
// all calls (C11).
type FileWAL struct {
	d Disk
	// recorded holds the intents of each height that the object persisted or
	// loaded: Persist writes all of them again with the new one as the last.
	recorded map[types.Height][]Intent
}

// NewFileWAL returns a WAL on d. The directory wal/ must exist (C11).
func NewFileWAL(d Disk) *FileWAL {
	return &FileWAL{d: d, recorded: map[types.Height][]Intent{}}
}

// Persist writes the segment of i.H: the recorded intents of i.H, with i as the
// last, the Snap of i and the trailer (C5 WriteAtomic steps 1-7). The intent is
// durable only when Persist returns nil. An error leaves the recorded state
// unchanged; the caller stops the node.
func (w *FileWAL) Persist(i Intent) error {
	prior, err := w.priorIntents(i.H)
	if err != nil {
		return err
	}
	all := append(append(make([]Intent, 0, len(prior)+1), prior...), i)
	content, err := encodeSegment(i.H, all, i.Snap)
	if err != nil {
		return err
	}
	if err := writeAtomic(w.d, walDir, fileName(i.H, walExt), content); err != nil {
		return err
	}
	w.recorded[i.H] = all
	return nil
}

// priorIntents returns the intents of height h that a new segment must keep.
// A height that this object did not see is read from its file, if there is one,
// so that a write never drops a recorded intent.
func (w *FileWAL) priorIntents(h types.Height) ([]Intent, error) {
	if p, ok := w.recorded[h]; ok {
		return p, nil
	}
	intents, _, err := w.Load(h)
	switch {
	case err == nil:
		return intents, nil
	case errors.Is(err, fs.ErrNotExist):
		return nil, nil
	default:
		return nil, err
	}
}

// Load reads and validates segment h (C5 "Validation at Load"). It returns the
// intents in segment order (H, SignBytes and ProposalBlock set) and the Snap of
// the last intent. It never changes the file. A damaged file gives an error
// that wraps ErrCorrupt; an absent file gives an error that wraps
// fs.ErrNotExist.
func (w *FileWAL) Load(h types.Height) ([]Intent, consensus.Snapshot, error) {
	data, err := w.d.ReadFile(walDir, fileName(h, walExt))
	if err != nil {
		return nil, consensus.Snapshot{}, err
	}
	hh, intents, snap, err := decodeSegment(data)
	if err != nil {
		return nil, consensus.Snapshot{}, fmt.Errorf("%s: %w", fileName(h, walExt), err)
	}
	if hh != h {
		return nil, consensus.Snapshot{}, fmt.Errorf("%s: %w", fileName(h, walExt), corrupt("header height %d", hh))
	}
	w.recorded[h] = intents
	return intents, snap, nil
}

// Segments lists the heights of the segment files in ascending order. An entry
// that is not a *.tmp file and not a canonical name (A-08) gives an error that
// wraps ErrBadName.
func (w *FileWAL) Segments() ([]types.Height, error) { return listHeights(w.d, walDir, walExt) }

// CleanTemps removes each *.tmp file of wal/.
func (w *FileWAL) CleanTemps() error { return cleanTemps(w.d, walDir) }

// SyncDir syncs the wal/ directory (restart step 1).
func (w *FileWAL) SyncDir() error { return syncDir(w.d, walDir) }

// DropBelow removes the segments of heights below h, with no directory sync
// (C5). It tries each file and returns the first error.
func (w *FileWAL) DropBelow(h types.Height) error {
	for k := range w.recorded {
		if k < h {
			delete(w.recorded, k)
		}
	}
	names, err := w.d.ReadDir(walDir)
	if err != nil {
		return err
	}
	var first error
	for _, n := range names {
		if k, ok := parseName(n, walExt); ok && k < h {
			if err := w.d.Remove(walDir, n); err != nil && first == nil {
				first = err
			}
		}
	}
	return first
}
