package chain

// Tests of the Valid rules (CheckBlock) of task chain-commit: AC-04, T-11
// "unit tests per field". Each case changes one field of a valid block.

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/adverax/consensus/internal/types"
)

var testState = types.Hash{9}

// fixture is a stored chain of valid blocks with valid commits, and the Expect
// of the next block. The commit of block h is made by the validators 0..2f
// (at n = 7: 0..4) at the round h mod 3.
type fixture struct {
	s     *vset
	store *MemStore
	gen   types.Hash
}

func newFixture(t *testing.T, s *vset, stored int) *fixture {
	t.Helper()
	f := &fixture{s: s, gen: hashOf("genesis")}
	f.store = NewMemStore(f.gen)
	for h := types.Height(1); h <= types.Height(stored); h++ {
		b := f.block(t, h, [][]byte{{byte(h)}})
		c := s.commit(cid, h, types.Round(h%3), b.Hash(), seq(0, s.quorum())...)
		if err := f.store.Append(b, c); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

// block is the valid block of height h on the stored chain (h = stored+1 for
// the block under test).
func (f *fixture) block(t *testing.T, h types.Height, txs [][]byte) types.Block {
	t.Helper()
	b := types.Block{
		Header: types.Header{ChainID: cid, Height: h, PrevHash: f.store.LastHash(), TxsHash: types.TxsHash(txs), StateHash: testState},
		Txs:    txs,
	}
	if h > 1 {
		_, c, ok := f.store.Load(h - 1)
		if !ok {
			t.Fatalf("no stored commit of height %d", h-1)
		}
		b.LastCommit = c
		bindLC(t, &b)
	}
	return b
}

func bindLC(t *testing.T, b *types.Block) {
	t.Helper()
	h, err := b.LastCommit.Hash()
	if err != nil {
		t.Fatal(err)
	}
	b.Header.LastCommitHash = h
}

func (f *fixture) expect() Expect {
	h, _ := f.store.Height()
	return Expect{ChainID: cid, Height: h + 1, PrevHash: f.store.LastHash(), StateHash: testState, Validators: f.s.vs}
}

func mustBeInvalid(t *testing.T, name string, b types.Block, e Expect) {
	t.Helper()
	var err error
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("%s: CheckBlock panicked: %v", name, r)
			}
		}()
		err = CheckBlock(b, e)
	}()
	if !errors.Is(err, ErrInvalidBlock) {
		t.Errorf("H=%d %s: err %v, want ErrInvalidBlock", e.Height, name, err)
	}
}

func TestCC_AC04_ValidRulesPerField(t *testing.T) {
	for _, n := range []int{4, 7} {
		s := newVSet(n)
		for _, stored := range []int{0, 1, 3} { // next height 1, 2, 4
			f := newFixture(t, s, stored)
			e := f.expect()
			good := f.block(t, e.Height, [][]byte{{1}, {2, 3}})
			if err := CheckBlock(good, e); err != nil {
				t.Fatalf("n=%d H=%d: the valid block is refused: %v", n, e.Height, err)
			}
			clone := func() types.Block {
				b := good
				b.Txs = append([][]byte(nil), good.Txs...)
				b.LastCommit = cloneCommit(good.LastCommit)
				return b
			}
			cases := map[string]func(*types.Block){
				"chain id":                  func(b *types.Block) { b.Header.ChainID = "x" },
				"height":                    func(b *types.Block) { b.Header.Height++ },
				"height zero":               func(b *types.Block) { b.Header.Height = 0 },
				"prev hash":                 func(b *types.Block) { b.Header.PrevHash[0] ^= 1 },
				"transactions only":         func(b *types.Block) { b.Txs = append(b.Txs, []byte{4}) },
				"transactions removed":      func(b *types.Block) { b.Txs = b.Txs[:1] },
				"txs hash":                  func(b *types.Block) { b.Header.TxsHash[0] ^= 1 },
				"state hash":                func(b *types.Block) { b.Header.StateHash[0] ^= 1 },
				"last commit hash flipped":  func(b *types.Block) { b.Header.LastCommitHash[0] ^= 1 },
				"last commit hash of empty": func(b *types.Block) { b.Header.LastCommitHash, _ = types.Commit{}.Hash() },
			}
			if e.Height == 1 {
				cases["non-empty last commit"] = func(b *types.Block) { b.LastCommit = types.Commit{Height: 1} }
				cases["valid commit as last commit"] = func(b *types.Block) {
					b.LastCommit = s.commit(cid, 1, 0, hashOf("x"), seq(0, s.quorum())...)
				}
				cases["non-zero last commit hash"] = func(b *types.Block) { b.Header.LastCommitHash = types.Hash{1} }
			} else {
				cases["last commit hash is zero"] = func(b *types.Block) { b.Header.LastCommitHash = types.Hash{} }
				cases["last commit changed, hash kept"] = func(b *types.Block) { b.LastCommit.Round++ }
				cases["last commit empty"] = func(b *types.Block) { b.LastCommit = types.Commit{}; bindLC(t, b) }
				cases["last commit height"] = func(b *types.Block) { b.LastCommit.Height++; bindLC(t, b) }
				cases["last commit block hash"] = func(b *types.Block) { b.LastCommit.BlockHash[0] ^= 1; bindLC(t, b) }
			}
			for name, mut := range cases {
				b := clone()
				mut(&b)
				mustBeInvalid(t, fmt.Sprintf("n=%d %s", n, name), b, e)
			}
			if e.Height == 1 {
				continue
			}
			// The validator set is part of the rule: another set refuses the same block.
			other := e
			other.Validators = newVSet(n + 3).vs
			mustBeInvalid(t, fmt.Sprintf("n=%d another validator set", n), good, other)
			other.Validators = types.ValidatorSet{}
			mustBeInvalid(t, fmt.Sprintf("n=%d empty validator set", n), good, other)

			// A LastCommit that VerifyCommit refuses, with LastCommitHash bound to it.
			prev := f.store.LastHash()
			var unbound []string
			for _, form := range forgeries(s, e.Height-1, prev) {
				b := clone()
				b.LastCommit = form.c
				lch, err := form.c.Hash()
				if err != nil { // the C10 encoding refuses it: no LastCommitHash can be bound
					unbound = append(unbound, form.name)
					b.Header.LastCommitHash, _ = good.LastCommit.Hash()
					mustBeInvalid(t, fmt.Sprintf("n=%d %s (unbound)", n, form.name), b, e)
					if _, err := b.Encode(); err == nil {
						t.Errorf("n=%d %s: the block encodes", n, form.name)
					}
					continue
				}
				b.Header.LastCommitHash = lch
				mustBeInvalid(t, fmt.Sprintf("n=%d %s", n, form.name), b, e)
			}
			if len(unbound) != 3 || !strings.HasPrefix(unbound[0], "b ") || !strings.HasPrefix(unbound[1], "c ") || !strings.HasPrefix(unbound[2], "c ") {
				t.Errorf("n=%d: forms that the encoding refuses: %v, want the forms b and c", n, unbound)
			}
		}
	}
}

// The checks of the block agree with VerifyCommit on a stored chain: the valid
// block of each height passes, and one of its LastCommit forms that the
// certificate rule refuses (2f entries) does not.
func TestCC_AC04_LastCommitCountIsTheCertificateRule(t *testing.T) {
	s := newVSet(7)
	f := newFixture(t, s, 2)
	e := f.expect()
	b := f.block(t, e.Height, nil)
	b.LastCommit.Sigs = b.LastCommit.Sigs[:len(b.LastCommit.Sigs)-1] // 2f entries
	bindLC(t, &b)
	mustBeInvalid(t, "2f entries", b, e)
}
