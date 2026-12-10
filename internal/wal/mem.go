// Package wal holds the write-ahead log of signed intents (contract C5). The
// walking skeleton has an in-memory log only; the wal-signguard task adds the
// segment files, the sign guard and restart.
package wal

import (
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
	w.segments[i.H] = append(w.segments[i.H], i)
	return nil
}

// DropBelow removes the segments of heights below h.
func (w *Mem) DropBelow(h types.Height) {
	for k := range w.segments {
		if k < h {
			delete(w.segments, k)
		}
	}
}

// Intents returns the recorded intents of height h.
func (w *Mem) Intents(h types.Height) []Intent { return w.segments[h] }
