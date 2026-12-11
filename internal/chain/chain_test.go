package chain

import (
	"errors"
	"testing"

	"github.com/adverax/consensus/internal/types"
)

// valid2 returns a block at height 2 and the Expect that it satisfies.
func valid2(t *testing.T) (types.Block, Expect) {
	t.Helper()
	prev := types.Hash{0xAA}
	// C-02: the commit holds real signatures now, because CheckBlock verifies them.
	s := newVSet(4)
	c := s.commit("c", 1, 0, prev, 0, 1, 2)
	lch, err := c.Hash()
	if err != nil {
		t.Fatal(err)
	}
	txs := [][]byte{{1}, {2, 3}}
	b := types.Block{
		Header:     types.Header{ChainID: "c", Height: 2, PrevHash: prev, TxsHash: types.TxsHash(txs), LastCommitHash: lch, StateHash: types.Hash{9}},
		Txs:        txs,
		LastCommit: c,
	}
	return b, Expect{ChainID: "c", Height: 2, PrevHash: prev, StateHash: types.Hash{9}, Validators: s.vs}
}

// relink recomputes LastCommitHash after a change of the commit, so that only
// the commit rule under test can reject the block.
func relink(t *testing.T, b *types.Block) {
	t.Helper()
	h, err := b.LastCommit.Hash()
	if err != nil {
		t.Fatal(err)
	}
	b.Header.LastCommitHash = h
}

// WS-R1-07: each check of the minimal Valid has a mutant that must fail.
func TestCheckBlockHeightAbove1(t *testing.T) {
	b, e := valid2(t)
	if err := CheckBlock(b, e); err != nil {
		t.Fatalf("valid block at height 2: %v", err)
	}
	for name, mut := range map[string]func(b *types.Block){
		"chain id":                   func(b *types.Block) { b.Header.ChainID = "x" },
		"height":                     func(b *types.Block) { b.Header.Height = 3 },
		"prev hash":                  func(b *types.Block) { b.Header.PrevHash = types.Hash{1} },
		"txs hash":                   func(b *types.Block) { b.Txs = append(b.Txs, []byte{4}) },
		"state hash":                 func(b *types.Block) { b.Header.StateHash = types.Hash{8} },
		"last commit hash":           func(b *types.Block) { b.Header.LastCommitHash[0] ^= 1 },
		"last commit hash is zero":   func(b *types.Block) { b.Header.LastCommitHash = types.Hash{} },
		"last commit changed":        func(b *types.Block) { b.LastCommit.Round = 1 },
		"last commit height":         func(b *types.Block) { b.LastCommit.Height = 2; relink(t, b) },
		"last commit height zero":    func(b *types.Block) { b.LastCommit.Height = 0; relink(t, b) },
		"last commit block hash":     func(b *types.Block) { b.LastCommit.BlockHash = types.Hash{0xBB}; relink(t, b) },
		"last commit empty at h > 1": func(b *types.Block) { b.LastCommit = types.Commit{}; relink(t, b) },
	} {
		m, _ := valid2(t)
		mut(&m)
		if err := CheckBlock(m, e); !errors.Is(err, ErrInvalidBlock) {
			t.Errorf("%s: err %v, want ErrInvalidBlock", name, err)
		}
	}
}

func TestCheckBlockHeight1(t *testing.T) {
	gen := types.Hash{0x77}
	b := types.Block{Header: types.Header{ChainID: "c", Height: 1, PrevHash: gen, TxsHash: types.TxsHash(nil), StateHash: types.Hash{9}}}
	e := Expect{ChainID: "c", Height: 1, PrevHash: gen, StateHash: types.Hash{9}}
	if err := CheckBlock(b, e); err != nil {
		t.Fatalf("valid block at height 1: %v", err)
	}
	nonEmpty := b
	nonEmpty.LastCommit = types.Commit{Height: 1}
	nonZero := b
	nonZero.Header.LastCommitHash = types.Hash{1}
	empty := types.Commit{}
	emptyHash, _ := empty.Hash() // intended: the empty commit hash is not the LastCommitHash of block 1
	hashed := b
	hashed.Header.LastCommitHash = emptyHash
	for name, m := range map[string]types.Block{"non-empty last commit": nonEmpty, "non-zero last commit hash": nonZero, "hash of the empty encoding": hashed} {
		if err := CheckBlock(m, e); !errors.Is(err, ErrInvalidBlock) {
			t.Errorf("%s: err %v, want ErrInvalidBlock", name, err)
		}
	}
}
