// Package chain holds the block store and the block checks: VerifyCommit and
// the Valid rules of C10 (CheckBlock). The storage task adds block files.
package chain

import (
	"errors"
	"fmt"

	"github.com/adverax/consensus/internal/types"
)

// ErrInvalidBlock is wrapped by the errors of CheckBlock.
var ErrInvalidBlock = errors.New("chain: invalid block")

// VerifyCommit is the C10 VerifyCommit. It is true only if c.Height = h,
// c.BlockHash = blockHash, c.Round is in 0..MaxRound, the entry indexes are
// strictly ascending and each is in the set, the count is at least 2f+1, and
// each signature is valid with the key of its index over the C3 precommit sign
// bytes (chainID, kind 3, h, c.Round, Value = blockHash, index). It is pure
// and does not panic.
func VerifyCommit(vs types.ValidatorSet, chainID string, h types.Height, blockHash types.Hash, c types.Commit) bool {
	if c.Height != h || c.BlockHash != blockHash || c.Round < 0 || c.Round > types.MaxRound ||
		len(c.Sigs) < vs.Quorum() {
		return false
	}
	for i, s := range c.Sigs { // the cheap checks come before the signatures
		if int(s.Validator) >= vs.N() || (i > 0 && s.Validator <= c.Sigs[i-1].Validator) {
			return false
		}
	}
	for _, s := range c.Sigs {
		key, _ := vs.Key(s.Validator)
		sb, err := types.Vote{Kind: types.KindPrecommit, Height: h, Round: c.Round,
			Value: types.ValueOf(blockHash), Validator: s.Validator}.SignBytes(chainID)
		if err != nil || !types.VerifySig(key, sb, s.Sig) {
			return false
		}
	}
	return true
}

// Expect holds what a block at the next height must match.
type Expect struct {
	ChainID    string
	Height     types.Height
	PrevHash   types.Hash // hash of block Height-1, or the genesis hash at height 1
	StateHash  types.Hash // application state hash after the transactions
	Validators types.ValidatorSet
}

// CheckBlock is the Valid of C10 for the next height: the header fields, the
// body bound to the header (TxsHash, LastCommitHash), and at height 2 and
// above VerifyCommit of LastCommit for the previous block. The StateHash is
// compared with the application state hash (kv-app executes the transactions
// first).
func CheckBlock(b types.Block, e Expect) error {
	bad := func(what string) error { return fmt.Errorf("%w: %s", ErrInvalidBlock, what) }
	h := b.Header
	switch {
	case h.ChainID != e.ChainID:
		return bad("chain id")
	case h.Height != e.Height:
		return bad("height")
	case h.PrevHash != e.PrevHash:
		return bad("prev hash")
	case h.TxsHash != types.TxsHash(b.Txs):
		return bad("txs hash")
	case h.StateHash != e.StateHash:
		return bad("state hash")
	}
	if e.Height == 1 {
		if !b.LastCommit.IsEmpty() || h.LastCommitHash != (types.Hash{}) {
			return bad("last commit of block 1")
		}
		return nil
	}
	lch, err := b.LastCommit.Hash()
	if err != nil || h.LastCommitHash != lch {
		return bad("last commit hash")
	}
	if b.LastCommit.Height != e.Height-1 || b.LastCommit.BlockHash != e.PrevHash {
		return bad("last commit does not match the previous block")
	}
	if !VerifyCommit(e.Validators, e.ChainID, e.Height-1, e.PrevHash, b.LastCommit) {
		return bad("last commit certificate")
	}
	return nil
}

type entry struct {
	block  types.Block
	commit types.Commit
}

// MemStore is an in-memory block store.
type MemStore struct {
	genesis types.Hash
	blocks  []entry // blocks[i] is height i+1
}

// NewMemStore returns an empty store; genesis is the PrevHash of block 1.
func NewMemStore(genesis types.Hash) *MemStore { return &MemStore{genesis: genesis} }

// Append stores the next block with its commit.
func (s *MemStore) Append(b types.Block, c types.Commit) error {
	if b.Header.Height != types.Height(len(s.blocks))+1 {
		return fmt.Errorf("chain: append of height %d after %d", b.Header.Height, len(s.blocks))
	}
	s.blocks = append(s.blocks, entry{b, c})
	return nil
}

// Height is the last stored height (0 when empty). The error is for stores
// that read files.
func (s *MemStore) Height() (types.Height, error) { return types.Height(len(s.blocks)), nil }

// LastHash is the hash of the last block, or the genesis hash when empty.
func (s *MemStore) LastHash() types.Hash {
	if len(s.blocks) == 0 {
		return s.genesis
	}
	return s.blocks[len(s.blocks)-1].block.Hash()
}

// Load returns the block and the commit stored at height h.
func (s *MemStore) Load(h types.Height) (types.Block, types.Commit, bool) {
	if h < 1 || h > types.Height(len(s.blocks)) {
		return types.Block{}, types.Commit{}, false
	}
	e := s.blocks[h-1]
	return e.block, e.commit, true
}
