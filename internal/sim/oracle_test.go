package sim

// Tests of task invariants (F-13): the oracles on a synthetic chain (input
// seams). A synthetic chain is the same chain of blocks for each honest node,
// built with the run keys and the kv application, each block with a valid
// certificate. A case changes one block (the same for each honest node, with a new
// certificate) or one certificate, so that only the named invariant is broken.

import (
	"crypto/ed25519"
	"fmt"
	"strings"
	"testing"
	"testing/quick"
	"time"

	"github.com/adverax/consensus/internal/app"
	"github.com/adverax/consensus/internal/types"
)

type synth struct {
	vs      types.ValidatorSet
	keys    [nodes]ed25519.PrivateKey
	gen     types.Hash
	kv      *app.KV
	blocks  []types.Block
	commits []types.Commit
}

type chainSpec struct {
	n       int
	round   types.Round                                    // the round of each certificate
	roundAt func(h types.Height) types.Round               // if set, the round of the certificate of height h
	signers func(h types.Height) []int                     // the validators of the certificate of height h (default 0, 1, 2)
	edit    func(s *synth, h types.Height, b *types.Block) // changes the block before it is certified
}

func (s *synth) cert(h types.Height, r types.Round, bh types.Hash, idx []int) types.Commit {
	c := types.Commit{Height: h, Round: r, BlockHash: bh}
	for _, i := range idx {
		sv, err := types.SignVote(s.keys[i], chainID, types.Vote{Kind: types.KindPrecommit, Height: h, Round: r, Value: types.ValueOf(bh), Validator: types.ValidatorIndex(i)})
		if err != nil {
			panic(err)
		}
		c.Sigs = append(c.Sigs, types.CommitSig{Validator: types.ValidatorIndex(i), Sig: sv.Sig})
	}
	return c
}

// setTxs gives the block transactions with the TxsHash and the StateHash that fit them.
func (s *synth) setTxs(b *types.Block, txs [][]byte) {
	b.Txs, b.Header.TxsHash = txs, types.TxsHash(txs)
	if sh, err := s.kv.Execute(*b); err == nil {
		b.Header.StateHash = sh
	}
}

func newSynth(seed uint64, spec chainSpec) *synth {
	s := &synth{kv: app.NewKV()}
	s.vs, s.keys = validators(seed)
	var err error
	if s.gen, err = types.GenesisHash(chainID, s.vs); err != nil {
		panic(err)
	}
	prev := s.gen
	for h := types.Height(1); h <= types.Height(spec.n); h++ {
		b := types.Block{Header: types.Header{ChainID: chainID, Height: h, PrevHash: prev, TxsHash: types.TxsHash(nil), StateHash: s.kv.StateHash()}}
		if h > 1 {
			b.LastCommit = s.commits[h-2]
			b.Header.LastCommitHash, _ = b.LastCommit.Hash()
		}
		if spec.edit != nil {
			spec.edit(s, h, &b)
		}
		idx := []int{0, 1, 2}
		if spec.signers != nil {
			idx = spec.signers(h)
		}
		round := spec.round
		if spec.roundAt != nil {
			round = spec.roundAt(h)
		}
		s.commits = append(s.commits, s.cert(h, round, b.Hash(), idx))
		s.blocks = append(s.blocks, b)
		_ = s.kv.Apply(b) // a block that the application refuses leaves the state as it was
		prev = b.Hash()
	}
	return s
}

const synthStep = 10 * time.Millisecond

// input is the oracle input of a run in which each node commits the chain: the
// commit records in time order and the stored chains (the nodes are up at the end).
func (s *synth) input() oracleInput {
	in := oracleInput{vs: s.vs, chainID: chainID, genesis: s.gen, honest: [nodes]bool{true, true, true, true},
		end: time.Duration(len(s.blocks)+1) * synthStep}
	for k, b := range s.blocks {
		for n := 0; n < nodes; n++ {
			in.commits = append(in.commits, commitRec{node: n, at: time.Duration(k+1) * synthStep, b: b, c: s.commits[k]})
		}
	}
	for n := range in.stored {
		in.stored[n] = &stored{blocks: s.blocks, commits: s.commits}
	}
	return in
}

// rec is the commit record of node n at height h.
func (in *oracleInput) rec(n int, h types.Height) *commitRec {
	for i := range in.commits {
		if in.commits[i].node == n && in.commits[i].b.Header.Height == h {
			return &in.commits[i]
		}
	}
	panic(fmt.Sprintf("no commit record of node %d height %d", n, h))
}

func cloneCommit(c types.Commit) types.Commit {
	c.Sigs = append([]types.CommitSig(nil), c.Sigs...)
	return c
}

// wantVerdict runs the oracles and requires the failure name and the parts of its detail.
func wantVerdict(t *testing.T, in oracleInput, name string, parts ...string) verdict {
	t.Helper()
	v := in.check()
	got, detail := v.first()
	if got != name {
		t.Errorf("failure %q (%s), want %q", got, detail, name)
	}
	for _, p := range parts {
		if !strings.Contains(detail, p) {
			t.Errorf("detail %q does not name %q", detail, p)
		}
	}
	return v
}

// wantOnly is wantVerdict, and requires that each other name holds (INV-R1-06):
// a changed certificate is signed in a round that the honest precommits of the
// synthetic chain do not use, so it does not set `equivocation`.
func wantOnly(t *testing.T, in oracleInput, name string, parts ...string) verdict {
	t.Helper()
	v := wantVerdict(t, in, name, parts...)
	for i, d := range v.detail {
		if d != "" && invOrder[i] != name {
			t.Errorf("name %q also fails: %s", invOrder[i], d)
		}
	}
	return v
}

// altRound is the round of the certificates of the changed chain from height at on
// (the honest chain uses round 0; the changed chain has other sign bytes).
func altRound(at types.Height) func(types.Height) types.Round {
	return func(h types.Height) types.Round {
		if h >= at {
			return 1
		}
		return 0
	}
}

// altBlock is an edit that gives block h one transaction that the normal chain does not have.
func altBlock(at types.Height) func(*synth, types.Height, *types.Block) {
	return func(s *synth, h types.Height, b *types.Block) {
		if h == at {
			s.setTxs(b, [][]byte{setTx("alt", "1")})
		}
	}
}

// AC-02 (a)-(d): Agreement on a synthetic chain.
func TestINV_AC02_Agreement(t *testing.T) {
	const seed = 5
	base := newSynth(seed, chainSpec{n: 3})
	// The node 1 chain that differs from height `at`: the changed block has a valid certificate.
	alt := func(at types.Height) *synth {
		return newSynth(seed, chainSpec{n: 3, edit: altBlock(at), roundAt: altRound(at)})
	}
	swap := func(in *oracleInput, n int, a *synth, from types.Height) {
		for h := from; h <= 3; h++ {
			r := in.rec(n, h)
			r.b, r.c = a.blocks[h-1], a.commits[h-1]
			in.stored[n].blocks, in.stored[n].commits = a.blocks, a.commits
		}
	}
	in := base.input()
	if v := in.check(); v.detail != [len(invOrder)]string{} {
		t.Fatalf("the synthetic chain fails: %v", v.detail)
	}
	t.Run("a: a height in 1..target", func(t *testing.T) {
		in := base.input()
		swap(&in, 1, alt(2), 2)
		wantOnly(t, in, InvAgreement, "height 2", "node 0", "node 1")
	})
	t.Run("b: a height above the target", func(t *testing.T) {
		in := base.input() // the target of the run is 2; the oracle looks at height 3 too
		swap(&in, 1, alt(3), 3)
		wantOnly(t, in, InvAgreement, "height 3")
	})
	t.Run("c: two instances of one node, the final stores are equal", func(t *testing.T) {
		in := base.input()
		a := alt(3)
		bad := commitRec{node: 1, at: 3*synthStep - 1, b: a.blocks[2], c: a.commits[2]} // the first instance
		in.commits = append(in.commits[:8], append([]commitRec{bad}, in.commits[8:]...)...)
		wantOnly(t, in, InvAgreement, "height 3")
	})
	t.Run("d: a node that is down at the end", func(t *testing.T) {
		in := base.input()
		swap(&in, 1, alt(2), 2)
		in.stored[1] = nil
		wantOnly(t, in, InvAgreement, "height 2")
	})
	t.Run("e: the changed node is not honest", func(t *testing.T) {
		in := base.input()
		swap(&in, 1, alt(2), 2)
		in.honest[1] = false
		if v := in.check(); v.detail != [len(invOrder)]string{} {
			t.Errorf("a non-honest node fails the oracles: %v", v.detail)
		}
	})
}

// AC-03 (i)-(vi): a fault in the certificate of one honest node (the block is unchanged).
func TestINV_AC03_CertificateFaults(t *testing.T) {
	base := newSynth(3, chainSpec{n: 3})
	other := types.HashBytes([]byte("another block"))
	cases := []struct {
		name  string
		fault func(s *synth, c *types.Commit)
	}{
		{"i: 2f entries", func(s *synth, c *types.Commit) { c.Sigs = c.Sigs[:2] }},
		{"ii: an invalid signature", func(s *synth, c *types.Commit) { c.Sigs[1].Sig[7] ^= 1 }},
		{"iii: an index that is not in the set", func(s *synth, c *types.Commit) { c.Sigs[2].Validator = 7 }},
		{"iv: indexes not ascending", func(s *synth, c *types.Commit) { c.Sigs[2] = c.Sigs[1] }},
		{"v: a certificate of another block hash", func(s *synth, c *types.Commit) { *c = s.cert(c.Height, c.Round+1, other, []int{0, 1, 2}) }},
		{"vi: a certificate height that is not H", func(s *synth, c *types.Commit) { c.Height++ }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := base.input()
			r := in.rec(1, 2)
			r.c = cloneCommit(r.c)
			tc.fault(base, &r.c)
			wantOnly(t, in, InvIntegrity, "node 1", "height 2")
		})
	}
	t.Run("xi: a sync commit, the final store is correct", func(t *testing.T) {
		in := base.input()
		r := in.rec(1, 2)
		r.sync, r.c = true, cloneCommit(r.c)
		r.c.Sigs = r.c.Sigs[:2]
		v := wantOnly(t, in, InvIntegrity, "node 1", "height 2", "sync commit")
		if v.checks.Nodes[1].SyncCommits != 1 {
			t.Errorf("%d sync commits counted, want 1", v.checks.Nodes[1].SyncCommits)
		}
	})
	t.Run("xiii: a stored commit, the commit record is correct", func(t *testing.T) {
		in := base.input()
		cs := append([]types.Commit(nil), base.commits...)
		cs[1] = cloneCommit(cs[1])
		cs[1].Sigs = cs[1].Sigs[:2]
		in.stored[2] = &stored{blocks: base.blocks, commits: cs}
		wantOnly(t, in, InvIntegrity, "node 2", "height 2", "stored block")
	})
}

// AC-03 (vii)-(x): a changed last block, the same for each honest node.
func TestINV_AC03_BlockFaults(t *testing.T) {
	other := types.HashBytes([]byte("another block"))
	// last changes block 3; the LastCommitHash is the hash of the LastCommit again after the change.
	last := func(f func(s *synth, b *types.Block)) chainSpec {
		return chainSpec{n: 3, edit: func(s *synth, h types.Height, b *types.Block) {
			if h == 3 {
				f(s, b)
				b.Header.LastCommitHash, _ = b.LastCommit.Hash()
			}
		}}
	}
	cases := []struct {
		name string
		spec chainSpec
	}{
		{"vii: a LastCommit with 2f entries for the correct PrevHash", last(func(s *synth, b *types.Block) {
			b.LastCommit = cloneCommit(b.LastCommit)
			b.LastCommit.Sigs = b.LastCommit.Sigs[:2]
		})},
		{"viii: a PrevHash and a LastCommit of a block other than block 2", last(func(s *synth, b *types.Block) {
			b.Header.PrevHash = other
			b.LastCommit = s.cert(2, 1, other, []int{0, 1, 2})
		})},
		{"ix: a LastCommitHash that is not the hash of the LastCommit", chainSpec{n: 3, edit: func(s *synth, h types.Height, b *types.Block) {
			if h == 3 {
				b.Header.LastCommitHash[0] ^= 1
			}
		}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wantOnly(t, newSynth(3, tc.spec).input(), InvIntegrity, "height 3")
		})
	}
	t.Run("x: height 1, a LastCommit that is not empty", func(t *testing.T) {
		s := newSynth(3, chainSpec{n: 1, edit: func(s *synth, h types.Height, b *types.Block) { b.LastCommit = types.Commit{Round: 1} }})
		wantOnly(t, s.input(), InvIntegrity, "height 1")
	})
	t.Run("xii: certificates with 3 and with 4 entries of a round other than 0", func(t *testing.T) {
		for _, signers := range [][]int{{0, 1, 2}, {0, 1, 2, 3}, {1, 2, 3}} {
			s := newSynth(3, chainSpec{n: 3, round: 2, signers: func(types.Height) []int { return signers }})
			in := s.input()
			v := in.check()
			if name, d := v.first(); name != "" {
				t.Errorf("signers %v: %s: %s", signers, name, d)
			}
			if v.checks.Messages == 0 || v.checks.Nodes[0].Integrity < 3 {
				t.Errorf("signers %v: vacuous counts %+v", signers, v.checks)
			}
		}
	})
}

// AC-03 (xiv), PC-14: a random chain passes; one changed byte of one signature of
// one certificate gives integrity.
func TestINV_AC03_Property(t *testing.T) {
	prop := func(seed uint64, nodeSel, heightSel, sigSel, byteSel uint8) bool {
		s := newSynth(seed, chainSpec{n: 3})
		in := s.input()
		if name, _ := in.check().first(); name != "" {
			return false
		}
		r := in.rec(int(nodeSel)%nodes, types.Height(heightSel)%3+1)
		r.c = cloneCommit(r.c)
		r.c.Sigs[int(sigSel)%len(r.c.Sigs)].Sig[int(byteSel)%64] ^= 1 << (byteSel % 8)
		name, _ := in.check().first()
		return name == InvIntegrity
	}
	if err := quick.Check(prop, &quick.Config{MaxCount: 25}); err != nil {
		t.Error(err)
	}
}

// AC-04 (b)-(f): Validity on a changed last block that is the same for each honest node.
func TestINV_AC04_Validity(t *testing.T) {
	many := make([][]byte, app.MaxTxsPerBlock+1)
	for i := range many {
		many[i] = setTx(fmt.Sprintf("k%d", i), "v")
	}
	cases := []struct {
		name string
		edit func(s *synth, b *types.Block)
	}{
		{"b: StateHash is not the state after the execution", func(s *synth, b *types.Block) { s.setTxs(b, [][]byte{setTx("a", "1")}); b.Header.StateHash[0] ^= 1 }},
		// The StateHash of (c) and (d) is the zero hash, which is also what an ignored Execute error gives.
		{"c: a transaction that is not in the A-01 form", func(s *synth, b *types.Block) {
			b.Txs, b.Header.TxsHash, b.Header.StateHash = [][]byte{{9}}, types.TxsHash([][]byte{{9}}), types.Hash{}
		}},
		{"d: 1001 transactions", func(s *synth, b *types.Block) {
			b.Txs, b.Header.TxsHash, b.Header.StateHash = many, types.TxsHash(many), types.Hash{}
		}},
		{"e: TxsHash is not the hash of the transactions", func(s *synth, b *types.Block) { s.setTxs(b, nil); b.Header.TxsHash[0] ^= 1 }},
		{"f: another chain ID in the header", func(s *synth, b *types.Block) { b.Header.ChainID = "other" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := newSynth(3, chainSpec{n: 3, edit: func(s *synth, h types.Height, b *types.Block) {
				if h == 3 {
					tc.edit(s, b)
				}
			}})
			wantOnly(t, s.input(), InvValidity, "node 0", "height 3")
		})
	}
	t.Run("a chain with transactions passes", func(t *testing.T) {
		s := newSynth(3, chainSpec{n: 3, edit: altBlock(2)})
		v := wantVerdict(t, s.input(), "")
		if v.checks.Nodes[0].Executed != 3 || v.checks.Nodes[0].NonEmpty != 1 {
			t.Errorf("counts %+v", v.checks.Nodes[0])
		}
	})
}

// AC-08 (b): an Integrity fault at height 2 and a Validity fault at height 3: integrity.
func TestINV_AC08_OrderOfNames(t *testing.T) {
	s := newSynth(3, chainSpec{n: 3,
		signers: func(h types.Height) []int {
			if h == 2 {
				return []int{0, 1}
			}
			return []int{0, 1, 2}
		},
		edit: func(s *synth, h types.Height, b *types.Block) {
			if h == 3 {
				b.Header.StateHash[0] ^= 1
			}
		}})
	v := wantVerdict(t, s.input(), InvIntegrity, "height 2")
	if v.detail[slot(InvValidity)] == "" {
		t.Error("the validity fault is not found: the case does not show the order")
	}
}

// AC-05 (f): a precommit entry of a committed certificate conflicts with a
// precommit that the same honest validator sent.
func TestINV_AC05_CertificateEntryConflict(t *testing.T) {
	s := newSynth(3, chainSpec{n: 3})
	in := s.input()
	sv, err := types.SignVote(s.keys[1], chainID, types.Vote{Kind: types.KindPrecommit, Height: 2, Round: 0, Validator: 1}) // nil
	if err != nil {
		t.Fatal(err)
	}
	m := signedMsg{kind: types.KindPrecommit, h: 2, r: 0, validator: 1, sig: sv.Sig}
	in.msgs = []signedMsg{m}
	wantVerdict(t, in, InvEquivocation, "validator 1", "precommit", "height 2", "round 0")
	in.honest[1] = false
	wantVerdict(t, in, "")
}

// AC-06 (j): the open gap. Each node reaches the target and all gaps are within B1,
// but one checked node committed 1.5 B1 before the end of the run.
func TestINV_AC06_OpenGap(t *testing.T) {
	s := newSynth(3, chainSpec{n: 8})
	_, b1 := bounds(defaultDelay.Max, 1, 0)
	in := s.input()
	in.end = 3*10*time.Second + b1*3/2
	in.commits = in.commits[:0]
	for k, b := range s.blocks {
		for n := 0; n < nodes; n++ {
			at := time.Duration(k+1) * 10 * time.Second
			if n == 3 && k >= 3 { // node 3 stops after height 3
				continue
			}
			if k >= 3 && at > in.end { // the others go on to the end
				continue
			}
			in.commits = append(in.commits, commitRec{node: n, at: at, b: b, c: s.commits[k]})
		}
	}
	in.stored = [nodes]*stored{}
	v := wantVerdict(t, in, InvLiveness, "node 3", "open gap")
	if v.checks.Bound.Status != BoundChecked {
		t.Errorf("status %q, want %q", v.checks.Bound.Status, BoundChecked)
	}
}
