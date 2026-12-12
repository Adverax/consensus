// Package wal holds the write-ahead log of signed intents (contract C5): the
// segment files (FileWAL), the block files (FileBlocks), the disk port (C11)
// and its OS adapter. Mem and MemBlocks are test doubles that keep the same
// data in memory.
package wal

import (
	"fmt"
	"io/fs"
	"slices"

	"github.com/adverax/consensus/internal/chain"
	"github.com/adverax/consensus/internal/consensus"
	"github.com/adverax/consensus/internal/types"
)

// Intent is what the node records before it signs a message.
type Intent struct {
	H             types.Height
	SignBytes     []byte
	ProposalBlock *types.Block // proposals only
	Snap          consensus.Snapshot
}

// Mem is an in-memory log. It keeps the intents of each height.
type Mem struct {
	segments map[types.Height][]Intent
}

// NewMem returns an empty log.
func NewMem() *Mem { return &Mem{segments: map[types.Height][]Intent{}} }

// Persist records the intent. It never fails in memory.
func (w *Mem) Persist(i Intent) error {
	if w.segments == nil {
		w.segments = map[types.Height][]Intent{}
	}
	w.segments[i.H] = append(w.segments[i.H], i)
	return nil
}

// Load returns the intents of segment h and the Snap of the last one. An absent
// segment gives an error that wraps fs.ErrNotExist.
func (w *Mem) Load(h types.Height) ([]Intent, consensus.Snapshot, error) {
	in := w.segments[h]
	if len(in) == 0 {
		return nil, consensus.Snapshot{}, fmt.Errorf("wal: no segment %d: %w", h, fs.ErrNotExist)
	}
	return slices.Clone(in), in[len(in)-1].Snap, nil
}

// Segments lists the heights that have a segment, in ascending order.
func (w *Mem) Segments() ([]types.Height, error) {
	hs := make([]types.Height, 0, len(w.segments))
	for h := range w.segments {
		hs = append(hs, h)
	}
	slices.Sort(hs)
	return hs, nil
}

// CleanTemps has nothing to do in memory.
func (w *Mem) CleanTemps() error { return nil }

// SyncDir has nothing to do in memory.
func (w *Mem) SyncDir() error { return nil }

// DropBelow removes the segments of heights below h.
func (w *Mem) DropBelow(h types.Height) error {
	for k := range w.segments {
		if k < h {
			delete(w.segments, k)
		}
	}
	return nil
}

// Intents returns the recorded intents of height h.
func (w *Mem) Intents(h types.Height) []Intent { return w.segments[h] }

// MemBlocks adapts the in-memory chain.MemStore to the block store port of the
// node (a test double; the file store is FileBlocks). It cannot fail.
type MemBlocks struct{ *chain.MemStore }

// LastHash is the hash of the last block, or the genesis hash when empty.
func (m *MemBlocks) LastHash() (types.Hash, error) { return m.MemStore.LastHash(), nil }

// Load returns the stored block and commit of height h; an absent height gives
// an error that wraps fs.ErrNotExist.
func (m *MemBlocks) Load(h types.Height) (types.Block, types.Commit, error) {
	b, c, ok := m.MemStore.Load(h)
	if !ok {
		return types.Block{}, types.Commit{}, fmt.Errorf("wal: no block %d: %w", h, fs.ErrNotExist)
	}
	return b, c, nil
}

// CleanTemps has nothing to do in memory.
func (m *MemBlocks) CleanTemps() error { return nil }

// SyncDir has nothing to do in memory.
func (m *MemBlocks) SyncDir() error { return nil }
