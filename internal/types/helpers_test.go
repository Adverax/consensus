package types

import (
	"bytes"
	"crypto/ed25519"
	"encoding/binary"
	mrand "math/rand"
	"math/rand/v2"
	"os"
	"strconv"
	"testing"
	"testing/quick"
	"time"
)

const testChain = "test-chain"

// testKey returns the key of validator i. The seed is a repeated byte pattern.
func testKey(i int) ed25519.PrivateKey {
	return ed25519.NewKeyFromSeed(bytes.Repeat([]byte{byte(i + 1)}, ed25519.SeedSize))
}

func testSet(n int) ValidatorSet {
	vs := ValidatorSet{Keys: make([]PublicKey, n)}
	for i := range vs.Keys {
		copy(vs.Keys[i][:], testKey(i).Public().(ed25519.PublicKey))
	}
	return vs
}

// quickConfig returns a testing/quick configuration. The seed comes from the
// clock, or from QUICK_SEED to repeat a run. It is logged, so a failure shows it.
func quickConfig(t testing.TB) *quick.Config {
	seed := time.Now().UnixNano()
	if s := os.Getenv("QUICK_SEED"); s != "" {
		v, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			t.Fatalf("bad QUICK_SEED: %v", err)
		}
		seed = v
	}
	t.Logf("testing/quick seed=%d (repeat with QUICK_SEED=%d); a failing input is a generator seed", seed, seed)
	return &quick.Config{MaxCount: 300, Rand: mrand.New(mrand.NewSource(seed))}
}

// check runs f over random generator seeds.
func check(t *testing.T, f func(r *rand.Rand) bool) {
	t.Helper()
	err := quick.Check(func(seed uint64) bool {
		return f(rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15)))
	}, quickConfig(t))
	if err != nil {
		t.Fatal(err)
	}
}

func genBytes(r *rand.Rand, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(r.Uint32())
	}
	return b
}

func genHash(r *rand.Rand) (h Hash) { copy(h[:], genBytes(r, 32)); return }

func genSig(r *rand.Rand) (s Signature) { copy(s[:], genBytes(r, 64)); return }

func genChainID(r *rand.Rand) string { return string(genBytes(r, 1+r.IntN(MaxChainIDLen))) }

func genHeight(r *rand.Rand) Height {
	if r.IntN(4) == 0 {
		return Height(1 + r.IntN(3))
	}
	return Height(1 + r.Uint64N(1<<63))
}

func genRound(r *rand.Rand) Round {
	if r.IntN(4) == 0 {
		return MaxRound - Round(r.IntN(2))
	}
	return Round(r.Int64N(int64(MaxRound) + 1))
}

func genProposal(r *rand.Rand) Proposal {
	round := genRound(r)
	vr := NoRound
	if round > 0 && r.IntN(2) == 0 {
		vr = Round(r.Int32N(int32(round)))
	}
	return Proposal{Height: genHeight(r), Round: round, ValidRound: vr, Value: genHash(r), Validator: ValidatorIndex(r.Uint32())}
}

func genVote(r *rand.Rand) Vote {
	v := Vote{Kind: KindPrevote + Kind(r.IntN(2)), Height: genHeight(r), Round: genRound(r), Validator: ValidatorIndex(r.Uint32())}
	if r.IntN(3) != 0 {
		v.Value = ValueOf(genHash(r))
	}
	return v
}

func genCommit(r *rand.Rand, h Height) Commit {
	c := Commit{Height: h, Round: genRound(r), BlockHash: genHash(r)}
	next := 0
	for n := r.IntN(6); n > 0 && next < 0xFFFF; n-- {
		next += 1 + r.IntN(3)
		c.Sigs = append(c.Sigs, CommitSig{Validator: ValidatorIndex(next), Sig: genSig(r)})
	}
	return c
}

func genBlock(r *rand.Rand) Block {
	b := Block{Header: Header{
		ChainID: string(genBytes(r, r.IntN(70))), Height: genHeight(r),
		PrevHash: genHash(r), TxsHash: genHash(r), LastCommitHash: genHash(r), StateHash: genHash(r),
	}}
	for n := r.IntN(4); n > 0; n-- {
		b.Txs = append(b.Txs, genBytes(r, r.IntN(20)))
	}
	if b.Header.Height > 1 {
		b.LastCommit = genCommit(r, b.Header.Height-1)
	}
	return b
}

// mutate returns a copy of b with one to three random byte edits, or a
// truncation or an extension.
func mutate(r *rand.Rand, b []byte) []byte {
	out := append([]byte(nil), b...)
	switch r.IntN(5) {
	case 0:
		if len(out) > 0 {
			out = out[:r.IntN(len(out))]
		}
	case 1:
		out = append(out, genBytes(r, 1+r.IntN(3))...)
	default:
		for n := 1 + r.IntN(3); n > 0 && len(out) > 0; n-- {
			out[r.IntN(len(out))] = byte(r.Uint32())
		}
	}
	return out
}

func mustBytes(t testing.TB, b []byte, err error) []byte {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func be32(v uint32) []byte { return binary.BigEndian.AppendUint32(nil, v) }
