package chain

// Tests of VerifyCommit (task chain-commit): AC-01, AC-02, AC-03. The
// signatures are made with ed25519 directly over sign bytes that this file
// builds from the C3 text, so that the tests do not depend on the helpers of
// the code under test.

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	mrand "math/rand"
	"math/rand/v2"
	"os"
	"strconv"
	"testing"
	"testing/quick"
	"time"

	"github.com/adverax/consensus/internal/types"
)

const cid = "cc-chain"

// vset is a validator set with its keys. The keys come from fixed seeds (C-05).
type vset struct {
	n    int
	keys []ed25519.PrivateKey
	vs   types.ValidatorSet
}

func newVSet(n int) *vset {
	s := &vset{n: n, vs: types.ValidatorSet{Keys: make([]types.PublicKey, n)}}
	for i := range n {
		seed := sha256.Sum256(fmt.Appendf(nil, "chain-commit-test-key/%d/%d", n, i))
		k := ed25519.NewKeyFromSeed(seed[:])
		s.keys = append(s.keys, k)
		copy(s.vs.Keys[i][:], k.Public().(ed25519.PublicKey))
	}
	return s
}

func (s *vset) quorum() int { return 2*((s.n-1)/3) + 1 }

// extraKey is a key outside the set (index n and above).
func extraKey() ed25519.PrivateKey {
	seed := sha256.Sum256([]byte("chain-commit-test-key/extra"))
	return ed25519.NewKeyFromSeed(seed[:])
}

const (
	kindPrevote   = 2
	kindPrecommit = 3
)

// rawSign builds C3 sign bytes from the C3 text: domain, u16 chain ID length,
// chain ID, kind, u64 height, u32 round, value (flag and hash), u16 index.
func rawSign(chainID string, kind byte, h uint64, round uint32, value *types.Hash, idx uint16) []byte {
	b := []byte("consensus.sig.v1")
	b = binary.BigEndian.AppendUint16(b, uint16(len(chainID)))
	b = append(b, chainID...)
	b = append(b, kind)
	b = binary.BigEndian.AppendUint64(b, h)
	b = binary.BigEndian.AppendUint32(b, round)
	if value == nil {
		b = append(b, 0)
	} else {
		b = append(b, 1)
		b = append(b, value[:]...)
	}
	return binary.BigEndian.AppendUint16(b, idx)
}

func sign(k ed25519.PrivateKey, sb []byte) (s types.Signature) {
	copy(s[:], ed25519.Sign(k, sb))
	return s
}

// precommit is the real signature of validator i for a precommit of (h, round, x).
func (s *vset) precommit(i int, chainID string, h types.Height, round types.Round, x types.Hash) types.CommitSig {
	return types.CommitSig{Validator: types.ValidatorIndex(i),
		Sig: sign(s.keys[i], rawSign(chainID, kindPrecommit, uint64(h), uint32(round), &x, uint16(i)))}
}

// commit is a valid commit of (h, round, x) with the entries of idxs.
func (s *vset) commit(chainID string, h types.Height, round types.Round, x types.Hash, idxs ...int) types.Commit {
	c := types.Commit{Height: h, Round: round, BlockHash: x}
	for _, i := range idxs {
		c.Sigs = append(c.Sigs, s.precommit(i, chainID, h, round, x))
	}
	return c
}

func seq(from, to int) []int {
	var out []int
	for i := from; i < to; i++ {
		out = append(out, i)
	}
	return out
}

func cloneCommit(c types.Commit) types.Commit {
	c.Sigs = append([]types.CommitSig(nil), c.Sigs...)
	return c
}

func hashOf(tag string) types.Hash { return sha256.Sum256([]byte(tag)) }

// safeVerify calls VerifyCommit and reports a panic as a test failure.
func safeVerify(t testing.TB, vs types.ValidatorSet, chainID string, h types.Height, x types.Hash, c types.Commit) (ok bool) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("VerifyCommit panicked: %v", r)
		}
	}()
	return VerifyCommit(vs, chainID, h, x, c)
}

// oracle is VerifyCommit written again from the C10 text, with its own sign
// bytes and ed25519 directly. The height range of C3 (height 1 and above) and
// the chain ID length (1..64) are part of "valid over the C3 sign bytes".
func oracle(vs types.ValidatorSet, chainID string, h types.Height, x types.Hash, c types.Commit) bool {
	if c.Height != h || c.BlockHash != x || c.Round < 0 || h < 1 || len(chainID) < 1 || len(chainID) > 64 {
		return false
	}
	n := len(vs.Keys)
	prev := -1
	for _, e := range c.Sigs {
		idx := int(e.Validator)
		if idx <= prev || idx >= n {
			return false
		}
		prev = idx
		sb := rawSign(chainID, kindPrecommit, uint64(h), uint32(c.Round), &x, uint16(e.Validator))
		if !ed25519.Verify(vs.Keys[idx][:], sb, e.Sig[:]) {
			return false
		}
	}
	return len(c.Sigs) >= 2*((n-1)/3)+1
}

// ---- forged commits (AC-02, reused by AC-04) ---------------------------------

type forged struct {
	name string
	c    types.Commit // a commit that VerifyCommit(vs, cid, h, x, c) must refuse
}

// forgeries returns the AC-02 (a)-(n) forms for the arguments (h, x). The
// commit of each form is wrong in one way only.
func forgeries(s *vset, h types.Height, x types.Hash) []forged {
	const round = types.Round(3)
	q := s.quorum()
	base := func() types.Commit { return s.commit(cid, h, round, x, seq(0, q)...) }
	var out []forged
	add := func(name string, c types.Commit) { out = append(out, forged{name, c}) }

	add("a 2f valid entries", s.commit(cid, h, round, x, seq(0, q-1)...))

	dup := s.commit(cid, h, round, x, seq(0, q)...) // entries 0..q-1, then entry 1 again
	dup.Sigs = append(dup.Sigs[:2:2], append([]types.CommitSig{dup.Sigs[1]}, dup.Sigs[2:]...)...)
	add("b same index twice", dup)

	desc := s.commit(cid, h, round, x, seq(0, s.n)...)
	desc.Sigs[0], desc.Sigs[1] = desc.Sigs[1], desc.Sigs[0]
	add("c descending pair", desc)
	rev := s.commit(cid, h, round, x, seq(0, s.n)...)
	for i, j := 0, len(rev.Sigs)-1; i < j; i, j = i+1, j-1 {
		rev.Sigs[i], rev.Sigs[j] = rev.Sigs[j], rev.Sigs[i]
	}
	add("c descending all", rev)

	for _, idx := range []int{s.n, 0xFFFF} {
		d := base()
		d.Sigs = append(d.Sigs, types.CommitSig{Validator: types.ValidatorIndex(idx),
			Sig: sign(extraKey(), rawSign(cid, kindPrecommit, uint64(h), uint32(round), &x, uint16(idx)))})
		add(fmt.Sprintf("d index %d with %d valid entries", idx, q), d)
	}

	add("e height + 1", s.commit(cid, h+1, round, x, seq(0, q)...))
	eh := base()
	eh.Height = h + 1 // field changed, signatures for h
	add("e height field only", eh)
	eh0 := base()
	eh0.Height = 0
	add("e height zero", eh0)

	y := hashOf("other block")
	add("f commit for another hash", s.commit(cid, h, round, y, seq(0, q)...))
	fh := base()
	fh.BlockHash = y // field changed, signatures for x
	add("f block hash field only", fh)

	for _, other := range []types.Round{0, 2, 4, 1 << 20} {
		for _, which := range []string{"first", "last", "all but one"} {
			c := base()
			for i := range c.Sigs {
				if which == "first" && i != 0 || which == "last" && i != len(c.Sigs)-1 || which == "all but one" && i == 0 {
					continue
				}
				c.Sigs[i] = s.precommit(int(c.Sigs[i].Validator), cid, h, other, x)
			}
			add(fmt.Sprintf("g mixed rounds, %s entry at round %d", which, other), c)
		}
	}

	bad := base()
	bad.Sigs[1].Sig = sign(s.keys[1], rawSign(cid, kindPrevote, uint64(h), uint32(round), &x, 1))
	add("h prevote signature", bad)

	nilc := base()
	nilc.Sigs[q-1].Sig = sign(s.keys[q-1], rawSign(cid, kindPrecommit, uint64(h), uint32(round), nil, uint16(q-1)))
	add("i nil precommit", nilc)

	wrong := base()
	wrong.Sigs[1].Sig = s.precommit(2, cid, h, round, x).Sig // the signature of validator 2 in the entry of 1
	add("j signature of another validator", wrong)
	wrong2 := base()
	wrong2.Sigs[1].Sig = sign(s.keys[2], rawSign(cid, kindPrecommit, uint64(h), uint32(round), &x, 1))
	add("j key of another validator over own sign bytes", wrong2)

	add("k other chain ID", s.commit("other-chain", h, round, x, seq(0, q)...))

	l := s.commit(cid, h, round, x, seq(0, s.n)...)
	l.Sigs[s.n/2].Sig[10] ^= 0x01
	add("l n entries, one signature changed", l)

	add("m zero entries", types.Commit{Height: h, Round: round, BlockHash: x})
	add("m nil entries and zero round", types.Commit{Height: h, BlockHash: x})
	return out
}

// negRound is the AC-02 (n) form: round -1, signatures over the u32 form
// 0xFFFFFFFF of that round, made with ed25519.Sign directly, so that only the
// range rule of the round can refuse the commit.
func negRound(s *vset, h types.Height, x types.Hash) types.Commit {
	c := types.Commit{Height: h, Round: -1, BlockHash: x}
	for i := range s.quorum() {
		c.Sigs = append(c.Sigs, types.CommitSig{Validator: types.ValidatorIndex(i),
			Sig: sign(s.keys[i], rawSign(cid, kindPrecommit, uint64(h), 0xFFFFFFFF, &x, uint16(i)))})
	}
	return c
}

func sets() []*vset { return []*vset{newVSet(4), newVSet(7)} }

// ---- AC-01 -------------------------------------------------------------------

func subsets(n, k int) [][]int {
	var out [][]int
	var rec func(from int, cur []int)
	rec = func(from int, cur []int) {
		if len(cur) == k {
			out = append(out, append([]int(nil), cur...))
			return
		}
		for i := from; i < n; i++ {
			rec(i+1, append(cur, i))
		}
	}
	rec(0, nil)
	return out
}

func TestCC_AC01_ValidCommitsAreAccepted(t *testing.T) {
	x := hashOf("block")
	for _, s := range sets() {
		subs := subsets(s.n, s.quorum())
		if want := map[int]int{4: 4, 7: 21}[s.n]; len(subs) != want {
			t.Fatalf("n=%d: %d subsets, want %d", s.n, len(subs), want)
		}
		subs = append(subs, seq(0, s.n)) // all n validators
		for _, idxs := range subs {
			for _, hr := range [][2]int{{1, 0}, {9, 4}, {1 << 40, int(types.MaxRound)}} {
				h, r := types.Height(hr[0]), types.Round(hr[1])
				if c := s.commit(cid, h, r, x, idxs...); !safeVerify(t, s.vs, cid, h, x, c) {
					t.Errorf("n=%d entries %v height %d round %d: refused", s.n, idxs, h, r)
				}
			}
		}
	}
}

// ---- AC-02 -------------------------------------------------------------------

func TestCC_AC02_ForgedCommitsAreRefused(t *testing.T) {
	x, h := hashOf("block"), types.Height(7)
	for _, s := range sets() {
		if !safeVerify(t, s.vs, cid, h, x, s.commit(cid, h, 3, x, seq(0, s.quorum())...)) {
			t.Fatalf("n=%d: the base commit of the forged forms is refused", s.n)
		}
		forms := forgeries(s, h, x)
		if len(forms) < 25 {
			t.Fatalf("n=%d: %d forms", s.n, len(forms))
		}
		for _, f := range forms {
			if safeVerify(t, s.vs, cid, h, x, f.c) {
				t.Errorf("n=%d, %s: accepted", s.n, f.name)
			}
		}
		// (f), the second form: a correct c.blockHash and another blockHash argument.
		good := s.commit(cid, h, 3, x, seq(0, s.quorum())...)
		if safeVerify(t, s.vs, cid, h, hashOf("other block"), good) {
			t.Errorf("n=%d, f block hash argument: accepted", s.n)
		}
		// (e), the argument form: a commit of height h for the argument h+1.
		if safeVerify(t, s.vs, cid, h+1, x, good) {
			t.Errorf("n=%d, e height argument: accepted", s.n)
		}
		// (k), the argument form: another chain ID in the argument.
		if safeVerify(t, s.vs, "other-chain", h, x, good) {
			t.Errorf("n=%d, k chain ID argument: accepted", s.n)
		}
		// (n) round -1.
		if safeVerify(t, s.vs, cid, h, x, negRound(s, h, x)) {
			t.Errorf("n=%d, n round -1: accepted", s.n)
		}
		// (o) control: the largest round.
		if !safeVerify(t, s.vs, cid, h, x, s.commit(cid, h, types.MaxRound, x, seq(0, s.quorum())...)) {
			t.Errorf("n=%d, o MaxRound: refused", s.n)
		}
	}
}

// (n) must be refused only by the round range rule: the same commit with the
// round 0 and signatures over round 0 is accepted, so the signatures of the
// negative round are well formed.
func TestCC_AC02n_OnlyTheRoundRangeRefuses(t *testing.T) {
	x, h := hashOf("block"), types.Height(7)
	for _, s := range sets() {
		neg := negRound(s, h, x)
		for _, e := range neg.Sigs {
			sb := rawSign(cid, kindPrecommit, uint64(h), 0xFFFFFFFF, &x, uint16(e.Validator))
			if !ed25519.Verify(s.vs.Keys[e.Validator][:], sb, e.Sig[:]) {
				t.Fatalf("n=%d: signature of entry %d is not valid over the u32 form", s.n, e.Validator)
			}
		}
		if safeVerify(t, s.vs, cid, h, x, neg) {
			t.Errorf("n=%d: round -1 accepted", s.n)
		}
	}
}

// An empty and a one-key set, a negative height and an empty chain ID: no panic.
func TestCC_AC02_DegenerateInputsDoNotPanic(t *testing.T) {
	x := hashOf("block")
	s := newVSet(4)
	c := s.commit(cid, 7, 3, x, 0, 1, 2)
	for name, vs := range map[string]types.ValidatorSet{"empty set": {}, "nil keys": {Keys: nil}, "one key": newVSet(1).vs} {
		if safeVerify(t, vs, cid, 7, x, c) {
			t.Errorf("%s: accepted", name)
		}
	}
	if safeVerify(t, s.vs, "", 7, x, s.commit("", 7, 3, x, 0, 1, 2)) {
		t.Error("empty chain ID: accepted")
	}
	if safeVerify(t, s.vs, cid, 0, x, s.commit(cid, 0, 3, x, 0, 1, 2)) {
		t.Error("height 0: accepted")
	}
	var zero types.Commit
	if safeVerify(t, s.vs, cid, 0, types.Hash{}, zero) {
		t.Error("zero commit: accepted")
	}
}

// ---- AC-03 -------------------------------------------------------------------

func quickCfg(t testing.TB, count int) *quick.Config {
	seed := time.Now().UnixNano()
	if v := os.Getenv("QUICK_SEED"); v != "" {
		p, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			t.Fatalf("bad QUICK_SEED: %v", err)
		}
		seed = p
	}
	t.Logf("testing/quick seed=%d (repeat with QUICK_SEED=%d); a failing input is a generator seed", seed, seed)
	return &quick.Config{MaxCount: count, Rand: mrand.New(mrand.NewSource(seed))}
}

func checkSeeds(t *testing.T, count int, f func(r *rand.Rand) bool) {
	t.Helper()
	err := quick.Check(func(seed uint64) bool {
		return f(rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15)))
	}, quickCfg(t, count))
	if err != nil {
		t.Fatal(err)
	}
}

func randHash(r *rand.Rand) (h types.Hash) {
	for i := range h {
		h[i] = byte(r.Uint32())
	}
	return h
}

func randSig(r *rand.Rand) (s types.Signature) {
	for i := range s {
		s[i] = byte(r.Uint32())
	}
	return s
}

// randHeight is a height of 1 and above, with the edges over-represented.
func randHeight(r *rand.Rand) types.Height {
	switch r.IntN(8) {
	case 0:
		return 1
	case 1:
		return types.Height(1<<64 - 1)
	}
	return types.Height(1 + r.Uint64N(1<<63))
}

// randRound is a round in 0..MaxRound, with the edges over-represented.
func randRound(r *rand.Rand) types.Round {
	switch r.IntN(8) {
	case 0:
		return 0
	case 1:
		return types.MaxRound
	}
	return types.Round(r.Uint32() >> 1)
}

// randSubset returns a sorted subset of 0..n-1 with at least k entries.
func randSubset(r *rand.Rand, n, k int) []int {
	size := k + r.IntN(n-k+1)
	perm := r.Perm(n)[:size]
	in := make([]bool, n)
	for _, i := range perm {
		in[i] = true
	}
	var out []int
	for i, ok := range in {
		if ok {
			out = append(out, i)
		}
	}
	return out
}

func randValid(r *rand.Rand, s *vset) (types.Height, types.Hash, types.Commit) {
	h, x := randHeight(r), randHash(r)
	return h, x, s.commit(cid, h, randRound(r), x, randSubset(r, s.n, s.quorum())...)
}

const (
	ac03aCount = 1000 // A-03: commits per validator set in (a) and (c)
	// A-03: commits per validator set in (b). The goal asks for 16; the 60 s
	// budget of all AC-03 tests under -race (RISK-23) lowers it (floor 4, A-03):
	// 16 commits took about 90 s, 8 took 54 s for all AC-03 tests (too near
	// the limit when other packages run at the same time).
	ac03bCount = 6
)

func TestCC_AC03a_RandomValidCommitsAreAccepted(t *testing.T) {
	for _, s := range sets() {
		checkSeeds(t, ac03aCount, func(r *rand.Rand) bool {
			h, x, c := randValid(r, s)
			return safeVerify(t, s.vs, cid, h, x, c)
		})
	}
}

func flipHash(h types.Hash, bit int) types.Hash { h[bit/8] ^= 1 << (bit % 8); return h }

// TestCC_AC03b: each single-bit change of one commit field or argument is refused.
func TestCC_AC03b_EverySingleBitFlipIsRefused(t *testing.T) {
	for _, s := range sets() {
		flips := 0
		checkSeeds(t, ac03bCount, func(r *rand.Rand) bool {
			h, x, c := randValid(r, s)
			if !safeVerify(t, s.vs, cid, h, x, c) {
				t.Errorf("n=%d: the unchanged commit is refused", s.n)
				return false
			}
			ok := true
			check := func(what string, h types.Height, x types.Hash, c types.Commit) {
				flips++
				if safeVerify(t, s.vs, cid, h, x, c) {
					t.Errorf("n=%d: accepted after a flip of %s", s.n, what)
					ok = false
				}
			}
			for b := range 64 {
				m := cloneCommit(c)
				m.Height ^= 1 << b
				check(fmt.Sprintf("height bit %d", b), h, x, m)
				check(fmt.Sprintf("height argument bit %d", b), h^(1<<b), x, c)
			}
			for b := range 32 {
				m := cloneCommit(c)
				m.Round ^= 1 << b
				check(fmt.Sprintf("round bit %d", b), h, x, m)
			}
			for b := range 256 {
				m := cloneCommit(c)
				m.BlockHash = flipHash(m.BlockHash, b)
				check(fmt.Sprintf("block hash bit %d", b), h, x, m)
				check(fmt.Sprintf("block hash argument bit %d", b), h, flipHash(x, b), c)
			}
			for i := range c.Sigs {
				for b := range 16 {
					m := cloneCommit(c)
					m.Sigs[i].Validator ^= 1 << b
					check(fmt.Sprintf("entry %d index bit %d", i, b), h, x, m)
				}
				for b := range 512 {
					m := cloneCommit(c)
					m.Sigs[i].Sig[b/8] ^= 1 << (b % 8)
					check(fmt.Sprintf("entry %d signature bit %d", i, b), h, x, m)
				}
			}
			return ok
		})
		t.Logf("n=%d: %d single-bit flips refused", s.n, flips)
	}
}

// mutate changes a valid commit (and the arguments) in one random way.
func mutate(r *rand.Rand, s *vset, h *types.Height, x *types.Hash, c *types.Commit) {
	pick := func() int { return r.IntN(len(c.Sigs)) }
	resign := func(i int, chainID string, kind byte, hh uint64, round uint32, value *types.Hash) {
		idx := c.Sigs[i].Validator
		c.Sigs[i].Sig = sign(s.keys[int(idx)%s.n], rawSign(chainID, kind, hh, round, value, uint16(idx)))
	}
	other := randHash(r)
	switch op := r.IntN(14); {
	case op == 0 && len(c.Sigs) > 0: // drop an entry
		i := pick()
		c.Sigs = append(c.Sigs[:i:i], c.Sigs[i+1:]...)
	case op == 1: // add an entry that is valid, if an index is free
		have := map[int]bool{}
		for _, e := range c.Sigs {
			have[int(e.Validator)] = true
		}
		for i := range s.n {
			if !have[i] {
				c.Sigs = append(c.Sigs, s.precommit(i, cid, *h, c.Round, *x))
				for j := len(c.Sigs) - 1; j > 0 && c.Sigs[j].Validator < c.Sigs[j-1].Validator; j-- {
					c.Sigs[j], c.Sigs[j-1] = c.Sigs[j-1], c.Sigs[j]
				}
				return
			}
		}
	case op == 2 && len(c.Sigs) > 0: // duplicate an entry
		i := pick()
		c.Sigs = append(c.Sigs[:i+1:i+1], append([]types.CommitSig{c.Sigs[i]}, c.Sigs[i+1:]...)...)
	case op == 3 && len(c.Sigs) > 1: // swap two neighbours
		i := r.IntN(len(c.Sigs) - 1)
		c.Sigs[i], c.Sigs[i+1] = c.Sigs[i+1], c.Sigs[i]
	case op == 4 && len(c.Sigs) > 0: // entry for another round
		resign(pick(), cid, kindPrecommit, uint64(*h), uint32(randRound(r)), x)
	case op == 5 && len(c.Sigs) > 0: // entry of another kind
		if r.IntN(2) == 0 {
			resign(pick(), cid, kindPrevote, uint64(*h), uint32(c.Round), x)
		} else {
			resign(pick(), cid, kindPrecommit, uint64(*h), uint32(c.Round), nil)
		}
	case op == 6 && len(c.Sigs) > 0: // entry for another hash
		resign(pick(), cid, kindPrecommit, uint64(*h), uint32(c.Round), &other)
	case op == 7 && len(c.Sigs) > 0: // entry for another chain ID
		resign(pick(), "other-chain", kindPrecommit, uint64(*h), uint32(c.Round), x)
	case op == 8 && len(c.Sigs) > 0: // another index
		c.Sigs[pick()].Validator = types.ValidatorIndex(r.IntN(s.n + 3))
	case op == 9 && len(c.Sigs) > 0: // another signature
		if r.IntN(2) == 0 {
			c.Sigs[pick()].Sig = randSig(r)
		} else {
			c.Sigs[pick()].Sig[r.IntN(64)] ^= byte(1 + r.IntN(255))
		}
	case op == 10: // other commit fields
		switch r.IntN(3) {
		case 0:
			c.Height = randHeight(r)
		case 1:
			c.Round = types.Round(int32(r.Uint32()))
		default:
			c.BlockHash = other
		}
	case op == 11: // other arguments
		if r.IntN(2) == 0 {
			*h = randHeight(r)
		} else {
			*x = other
		}
	case op == 12: // an entry with an index outside the set
		c.Sigs = append(c.Sigs, types.CommitSig{Validator: types.ValidatorIndex(s.n + r.IntN(0x10000-s.n)), Sig: randSig(r)})
	}
}

// randomCommit has random field values, with indexes mostly in the set.
func randomCommit(r *rand.Rand, s *vset) (types.Height, types.Hash, types.Commit) {
	h, x := randHeight(r), randHash(r)
	c := types.Commit{Height: randHeight(r), Round: types.Round(int32(r.Uint32())), BlockHash: randHash(r)}
	if r.IntN(2) == 0 {
		c.Height, c.BlockHash = h, x
	}
	for range r.IntN(s.n + 3) {
		idx := r.IntN(s.n + 2)
		if r.IntN(10) == 0 {
			idx = r.IntN(0x10000)
		}
		c.Sigs = append(c.Sigs, types.CommitSig{Validator: types.ValidatorIndex(idx), Sig: randSig(r)})
	}
	return h, x, c
}

func TestCC_AC03c_MixedGeneratorMatchesTheOracle(t *testing.T) {
	for _, s := range sets() {
		var yes, no int
		checkSeeds(t, ac03aCount, func(r *rand.Rand) bool {
			var h types.Height
			var x types.Hash
			var c types.Commit
			if r.IntN(6) == 0 {
				h, x, c = randomCommit(r, s)
			} else {
				h, x, c = randValid(r, s)
				for range r.IntN(4) { // 0 changes: a valid commit
					mutate(r, s, &h, &x, &c)
				}
			}
			got, want := safeVerify(t, s.vs, cid, h, x, c), oracle(s.vs, cid, h, x, c)
			if got {
				yes++
			} else {
				no++
			}
			if got != want {
				t.Errorf("n=%d: VerifyCommit %v, oracle %v (height %d round %d entries %d)", s.n, got, want, c.Height, c.Round, len(c.Sigs))
			}
			return got == want
		})
		t.Logf("n=%d: %d true, %d false", s.n, yes, no)
		if yes < 1 || no < 1 {
			t.Errorf("n=%d: vacuous generator (%d true, %d false)", s.n, yes, no)
		}
	}
}

// The oracle agrees with VerifyCommit on the AC-02 forms.
func TestCC_AC03_OracleRefusesTheForgeries(t *testing.T) {
	x, h := hashOf("block"), types.Height(7)
	for _, s := range sets() {
		for _, f := range forgeries(s, h, x) {
			if oracle(s.vs, cid, h, x, f.c) {
				t.Errorf("n=%d, %s: the oracle accepts", s.n, f.name)
			}
		}
		if oracle(s.vs, cid, h, x, negRound(s, h, x)) {
			t.Errorf("n=%d: the oracle accepts round -1", s.n)
		}
		if !oracle(s.vs, cid, h, x, s.commit(cid, h, 3, x, seq(0, s.quorum())...)) {
			t.Errorf("n=%d: the oracle refuses a valid commit", s.n)
		}
	}
}
