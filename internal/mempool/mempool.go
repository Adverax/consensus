// Package mempool keeps the pending transactions of a node (task mempool). The
// pool is in memory, in arrival order, with a count limit and a byte limit and
// no eviction. A window of the last WindowBlocks committed blocks keeps the
// hashes of their transactions, so that a late copy of a committed transaction
// is not added again. The pool has no goroutine, no clock and no I/O (ADR-0002);
// maps are used only for membership, so no order depends on map iteration.
//
// The pool does not check the application rules: the node does that before Add.
package mempool

import "github.com/adverax/consensus/internal/types"

// Limits of the pool and of the committed window (task mempool, A-01, A-03).
const (
	// MaxCount is the most transactions that the pool keeps.
	MaxCount = 5000
	// MaxBytes is the most transaction bytes (the sum of the lengths) that the pool keeps.
	MaxBytes = 4 << 20
	// WindowBlocks is the number of committed blocks whose transactions the window keeps.
	WindowBlocks = 100
)

// Result is the outcome of Add.
type Result int

const (
	// Added: the transaction is new and is now in the pool.
	Added Result = iota + 1
	// Pending: the transaction is already in the pool.
	Pending
	// Committed: the transaction is in the committed window.
	Committed
	// Full: the transaction is new, but a limit forbids it.
	Full
)

// Hash is the transaction hash (A-06): SHA-256 of the transaction bytes.
func Hash(tx []byte) types.Hash { return types.HashBytes(tx) }

// Pool is the pending transactions and the committed window. It has no lock:
// the node calls it on one goroutine.
type Pool struct {
	txs   [][]byte            // arrival order
	set   map[types.Hash]bool // hashes of txs
	bytes int                 // sum of the lengths of txs

	window    [][]types.Hash     // hashes of the last WindowBlocks blocks, oldest first
	committed map[types.Hash]int // for each hash, the number of window blocks that have it
}

// New returns an empty pool.
func New() *Pool {
	return &Pool{set: map[types.Hash]bool{}, committed: map[types.Hash]int{}}
}

// Add adds tx (its own copy) if it is new and the limits permit. The check order
// is: pool, window, limits.
func (p *Pool) Add(tx []byte) (types.Hash, Result) {
	h := Hash(tx)
	switch {
	case p.set[h]:
		return h, Pending
	case p.committed[h] > 0:
		return h, Committed
	case len(p.txs) >= MaxCount || p.bytes+len(tx) > MaxBytes:
		return h, Full
	}
	p.txs = append(p.txs, append([]byte(nil), tx...))
	p.set[h] = true
	p.bytes += len(tx)
	return h, Added
}

// First returns the first n pending transactions in arrival order (fewer if the
// pool has fewer). It does not remove them.
func (p *Pool) First(n int) [][]byte {
	n = min(n, len(p.txs))
	return append([][]byte(nil), p.txs[:n]...)
}

// Remove takes the transactions out of the pool. The others keep their order.
func (p *Pool) Remove(txs [][]byte) {
	gone := map[types.Hash]bool{}
	for _, tx := range txs {
		if h := Hash(tx); p.set[h] {
			gone[h] = true
		}
	}
	if len(gone) == 0 {
		return
	}
	kept := p.txs[:0]
	for _, tx := range p.txs {
		if h := Hash(tx); gone[h] {
			delete(p.set, h)
			p.bytes -= len(tx)
		} else {
			kept = append(kept, tx)
		}
	}
	clear(p.txs[len(kept):]) // let the removed bytes go
	p.txs = kept
}

// Commit is called for each committed block (also for each replayed block that
// is in the window at start): the transactions of the block leave the pool and
// their hashes go into the window. A block that goes out of the window takes its
// hashes with it.
func (p *Pool) Commit(txs [][]byte) {
	p.Remove(txs)
	hs := make([]types.Hash, len(txs))
	for i, tx := range txs {
		hs[i] = Hash(tx)
		p.committed[hs[i]]++
	}
	p.window = append(p.window, hs)
	if len(p.window) > WindowBlocks {
		for _, h := range p.window[0] {
			if p.committed[h]--; p.committed[h] == 0 {
				delete(p.committed, h)
			}
		}
		p.window[0] = nil
		p.window = p.window[1:]
	}
}

// Len is the number of pending transactions.
func (p *Pool) Len() int { return len(p.txs) }

// Bytes is the sum of the lengths of the pending transactions.
func (p *Pool) Bytes() int { return p.bytes }
