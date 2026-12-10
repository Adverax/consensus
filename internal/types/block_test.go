package types

import (
	"bytes"
	"errors"
	"math/rand/v2"
	"reflect"
	"testing"
)

func TestBlockRoundTripAndCanonical(t *testing.T) {
	check(t, func(r *rand.Rand) bool {
		b := genBlock(r)
		enc, err := b.Encode()
		if err != nil {
			t.Logf("encode: %v", err)
			return false
		}
		got, err := DecodeBlock(enc)
		if err != nil || !reflect.DeepEqual(got, b) {
			t.Logf("round trip: err %v", err)
			return false
		}
		if got.Hash() != b.Hash() {
			return false
		}
		for i := 0; i < 8; i++ {
			m := mutate(r, enc)
			blk, err := DecodeBlock(m)
			if err != nil {
				continue
			}
			again, err := blk.Encode()
			if err != nil || !bytes.Equal(again, m) {
				t.Logf("non-canonical block: %x", m)
				return false
			}
		}
		return true
	})
}

func TestCommitRoundTripAndCanonical(t *testing.T) {
	check(t, func(r *rand.Rand) bool {
		c := genCommit(r, genHeight(r))
		enc, err := c.Encode()
		if err != nil {
			return false
		}
		got, err := DecodeCommit(enc)
		if err != nil || !reflect.DeepEqual(got, c) {
			t.Logf("round trip: err %v", err)
			return false
		}
		for i := 0; i < 8; i++ {
			m := mutate(r, enc)
			cm, err := DecodeCommit(m)
			if err != nil {
				continue
			}
			again, err := cm.Encode()
			if err != nil || !bytes.Equal(again, m) {
				t.Logf("non-canonical commit: %x", m)
				return false
			}
		}
		return true
	})
}

func block2() Block {
	return Block{
		Header: Header{ChainID: testChain, Height: 2, PrevHash: Hash{1}, TxsHash: TxsHash([][]byte{{1, 2}}), LastCommitHash: Hash{3}, StateHash: Hash{4}},
		Txs:    [][]byte{{1, 2}},
		LastCommit: Commit{Height: 1, Round: 0, BlockHash: Hash{1},
			Sigs: []CommitSig{{Validator: 0}, {Validator: 2}, {Validator: 3}}},
	}
}

func TestBlockDecodeRejects(t *testing.T) {
	good := block2()
	enc := mustBytes(t, mustSignBytes(good.Encode()), nil)
	if _, err := DecodeBlock(enc); err != nil {
		t.Fatal(err)
	}
	// Offsets: domain 0..15, chain len 16..17, chain 18..27, height 28..35,
	// four hashes 36..163, tx count 164..167, tx 168..173 (len 4 + 2 bytes),
	// commit: height 174..181, round 182..185, hash 186..217, count 218..219,
	// entries from 220, each u16 index + 64-byte signature (66 bytes).
	with := func(off int, v ...byte) []byte {
		c := append([]byte(nil), enc...)
		copy(c[off:], v)
		return c
	}
	cases := []struct {
		name string
		in   []byte
		want error
	}{
		{"trailing", append(append([]byte(nil), enc...), 0), ErrTrailing},
		{"bad domain", with(0, 'x'), ErrDomain},
		{"tx count larger than the input", with(164, 0xFF, 0xFF, 0xFF, 0xFF), ErrTruncated},
		{"tx length larger than the input", with(168, 0xFF, 0xFF, 0xFF, 0xFF), ErrTruncated},
		{"commit height 0 at height 2", with(174, 0, 0, 0, 0, 0, 0, 0, 0), ErrRange},
		{"commit round above 2^31-1", with(182, 0x80, 0, 0, 0), ErrRange},
		{"commit count larger than the input", with(218, 0xFF, 0xFF), ErrTruncated},
		{"commit entries equal", with(220+2*66, 0, 2), ErrRange}, // entries 0, 2, 2
		{"commit entries descending", with(220+2*66, 0, 1), ErrRange},
		{"block height 0", with(28, 0, 0, 0, 0, 0, 0, 0, 0), ErrRange},
	}
	for _, c := range cases {
		if _, err := DecodeBlock(c.in); !errors.Is(err, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, err, c.want)
		}
	}
	for i := range enc {
		if _, err := DecodeBlock(enc[:i]); err == nil {
			t.Fatalf("prefix %d decodes", i)
		}
	}

	// Block 1 carries only the empty LastCommit; block 2 and above never do.
	b1 := good
	b1.Header.Height = 1
	if _, err := b1.Encode(); !errors.Is(err, ErrRange) {
		t.Errorf("block 1 with a commit: %v", err)
	}
	b1.LastCommit = Commit{}
	b1.Header.LastCommitHash = Hash{}
	if enc1, err := b1.Encode(); err != nil {
		t.Error(err)
	} else if _, err := DecodeBlock(enc1); err != nil {
		t.Errorf("block 1 with the empty commit: %v", err)
	}
	b2 := good
	b2.LastCommit = Commit{}
	if _, err := b2.Encode(); !errors.Is(err, ErrRange) {
		t.Errorf("block 2 with the empty commit: %v", err)
	}
	if _, err := (Commit{Height: 1, Sigs: []CommitSig{{Validator: 2}, {Validator: 2}}}).Encode(); !errors.Is(err, ErrRange) {
		t.Errorf("equal indexes: %v", err)
	}
	if _, err := DecodeCommit(mustBytes(t, mustSignBytes((Commit{}).Encode()), nil)); !errors.Is(err, ErrRange) {
		t.Errorf("standalone commit of height 0: %v", err)
	}
}

// A huge count in a small input must not allocate: the count is bounded by the input size.
func TestDecodeBlockAllocationBound(t *testing.T) {
	enc := mustBytes(t, mustSignBytes(block2().Encode()), nil)
	bad := append([]byte(nil), enc...)
	copy(bad[164:], []byte{0xFF, 0xFF, 0xFF, 0xFF})
	allocs := testing.AllocsPerRun(10, func() { _, _ = DecodeBlock(bad) })
	if allocs > 5 {
		t.Fatalf("%v allocations for a rejected block", allocs)
	}
}

func TestBlockHashCoversHeaderOnly(t *testing.T) {
	a, b := block2(), block2()
	b.Txs = [][]byte{{9}}
	if a.Hash() != b.Hash() {
		t.Error("block hash depends on the body")
	}
	b.Header.StateHash = Hash{5}
	if a.Hash() == b.Hash() {
		t.Error("block hash ignores the state hash")
	}
}

func TestGenesisHash(t *testing.T) {
	vs := testSet(4)
	h, err := GenesisHash(testChain, vs)
	if err != nil {
		t.Fatal(err)
	}
	if h2, _ := GenesisHash("other", vs); h2 == h {
		t.Error("genesis hash ignores the chain id")
	}
	vs2 := testSet(4)
	vs2.Keys[1][0] ^= 1
	if h2, _ := GenesisHash(testChain, vs2); h2 == h {
		t.Error("genesis hash ignores a key")
	}
	if _, err := GenesisHash("", vs); !errors.Is(err, ErrRange) {
		t.Errorf("empty chain id: %v", err)
	}
	if _, err := GenesisHash(testChain, ValidatorSet{}); !errors.Is(err, ErrRange) {
		t.Errorf("empty set: %v", err)
	}
}
