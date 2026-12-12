package byzantine

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"github.com/adverax/consensus/internal/app"
	"github.com/adverax/consensus/internal/chain"
	"github.com/adverax/consensus/internal/node"
	"github.com/adverax/consensus/internal/types"
)

const (
	testChain = "byz-test"
	self      = types.ValidatorIndex(3)
	nVals     = 4
)

func testKeys() (types.ValidatorSet, []ed25519.PrivateKey) {
	vs := types.ValidatorSet{Keys: make([]types.PublicKey, nVals)}
	keys := make([]ed25519.PrivateKey, nVals)
	for i := range keys {
		seed := sha256.Sum256([]byte(fmt.Sprintf("byz-test-key-%d", i)))
		keys[i] = ed25519.NewKeyFromSeed(seed[:])
		copy(vs.Keys[i][:], keys[i].Public().(ed25519.PublicKey))
	}
	return vs, keys
}

// call is one call of the fake Network.
type call struct {
	kind  string // send, broadcast, reply
	to    types.ValidatorIndex
	conn  node.ConnID
	frame []byte
}

func (c call) String() string { return fmt.Sprintf("%s %d %d %x", c.kind, c.to, c.conn, c.frame) }

type fakeNet struct{ calls []call }

func (f *fakeNet) Send(to types.ValidatorIndex, frame []byte) {
	f.calls = append(f.calls, call{kind: "send", to: to, frame: frame})
}
func (f *fakeNet) Broadcast(frame []byte) {
	f.calls = append(f.calls, call{kind: "broadcast", frame: frame})
}
func (f *fakeNet) Reply(conn node.ConnID, frame []byte) {
	f.calls = append(f.calls, call{kind: "reply", conn: conn, frame: frame})
}

// testStateHash is the read-only state hash of a block in the tests.
func testStateHash(b types.Block) (types.Hash, error) {
	for _, tx := range b.Txs {
		if _, err := app.DecodeTx(tx); err != nil {
			return types.Hash{}, err
		}
	}
	th := types.TxsHash(b.Txs)
	return types.HashBytes(append([]byte("state"), th[:]...)), nil
}

type rig struct {
	t    *testing.T
	vs   types.ValidatorSet
	keys []ed25519.PrivateKey
	net  *fakeNet
	a    *Actor
}

func newRig(t *testing.T, seed uint64, mod func(*Config)) *rig {
	vs, keys := testKeys()
	cfg := Config{ChainID: testChain, Validators: vs, Self: self, Key: keys[self],
		Rand: rand.New(rand.NewPCG(seed, 7)), StateHash: testStateHash}
	mod(&cfg)
	n := &fakeNet{}
	return &rig{t: t, vs: vs, keys: keys, net: n, a: New(cfg, n)}
}

func (r *rig) block(h types.Height, nonce byte) types.Block {
	txs := [][]byte{}
	tx, _ := app.Tx{Key: []byte("k"), Value: []byte{nonce}}.Encode()
	txs = append(txs, tx)
	b := types.Block{Header: types.Header{ChainID: testChain, Height: h, TxsHash: types.TxsHash(txs)}, Txs: txs}
	b.Header.StateHash, _ = testStateHash(b)
	return b
}

func (r *rig) proposalFrame(h types.Height, round types.Round, b types.Block) []byte {
	sp, err := types.SignProposal(r.keys[self], testChain, types.Proposal{Height: h, Round: round, ValidRound: types.NoRound, Value: b.Hash(), Validator: self})
	if err != nil {
		r.t.Fatal(err)
	}
	body, err := types.ProposalMsg{ChainID: testChain, Proposal: sp, Block: b}.Encode()
	if err != nil {
		r.t.Fatal(err)
	}
	f, err := types.EncodeFrame(types.FrameProposal, body)
	if err != nil {
		r.t.Fatal(err)
	}
	return f
}

func (r *rig) voteFrameOf(signer types.ValidatorIndex, kind types.Kind, h types.Height, round types.Round, val types.Value) []byte {
	sv, err := types.SignVote(r.keys[signer], testChain, types.Vote{Kind: kind, Height: h, Round: round, Value: val, Validator: signer})
	if err != nil {
		r.t.Fatal(err)
	}
	body, err := types.VoteMsg{ChainID: testChain, Vote: sv}.Encode()
	if err != nil {
		r.t.Fatal(err)
	}
	f, err := types.EncodeFrame(types.FrameVote, body)
	if err != nil {
		r.t.Fatal(err)
	}
	return f
}

func (r *rig) txFrame() []byte {
	body, _ := types.TxMsg{Tx: []byte("tx")}.Encode()
	f, _ := types.EncodeFrame(types.FrameTx, body)
	return f
}

func (r *rig) requestFrame(h types.Height) []byte {
	body, _ := types.BlockRequestMsg{Height: h}.Encode()
	f, _ := types.EncodeFrame(types.FrameBlockRequest, body)
	return f
}

// commitOf is a commit of block b at round 0 signed by validators 0, 1, 2.
func (r *rig) commitOf(b types.Block) types.Commit {
	c := types.Commit{Height: b.Header.Height, Round: 0, BlockHash: b.Hash()}
	for _, i := range []types.ValidatorIndex{0, 1, 3} {
		sv, _ := types.SignVote(r.keys[i], testChain, types.Vote{Kind: types.KindPrecommit, Height: c.Height, Round: 0, Value: types.ValueOf(c.BlockHash), Validator: i})
		c.Sigs = append(c.Sigs, types.CommitSig{Validator: i, Sig: sv.Sig})
	}
	return c
}

func (r *rig) responseFrame(b types.Block) []byte {
	body, err := types.BlockResponseMsg{Height: b.Header.Height, Found: true, Block: b, Commit: r.commitOf(b)}.Encode()
	if err != nil {
		r.t.Fatal(err)
	}
	f, _ := types.EncodeFrame(types.FrameBlockResponse, body)
	return f
}

func (r *rig) notFoundFrame() []byte {
	body, _ := types.BlockResponseMsg{Height: 5}.Encode()
	f, _ := types.EncodeFrame(types.FrameBlockResponse, body)
	return f
}

// input is the fixed input sequence of the determinism tests: two own proposals,
// own votes for a block and for nil, a relayed vote, other frames and a Reply.
// Each own message goes two times (a retransmission).
func (r *rig) input() {
	b0, b1 := r.block(1, 1), r.block(1, 2)
	p0, p1 := r.proposalFrame(1, 0, b0), r.proposalFrame(1, 1, b1)
	pv := r.voteFrameOf(self, types.KindPrevote, 1, 0, types.ValueOf(b0.Hash()))
	pc := r.voteFrameOf(self, types.KindPrecommit, 1, 0, types.Value{})
	rel := r.voteFrameOf(0, types.KindPrevote, 1, 0, types.ValueOf(b0.Hash()))
	for i := 0; i < 2; i++ {
		for _, f := range [][]byte{p0, p1, pv, pc, rel, r.txFrame()} {
			r.a.Broadcast(f)
		}
	}
	r.a.Send(1, r.requestFrame(4))
	r.a.Send(2, pv)
	r.a.Reply(9, r.responseFrame(b0))
	r.a.Reply(9, r.notFoundFrame())
}

func modes() map[string]func(*Config) {
	return map[string]func(*Config){
		"equivocating-proposer": func(c *Config) { c.Behaviors = EquivocatingProposer },
		"equivocating-split-x":  func(c *Config) { c.Behaviors = EquivocatingProposer; c.Split = SplitToX },
		"double-vote":           func(c *Config) { c.Behaviors = DoubleVote },
		"double-vote-split": func(c *Config) {
			c.Behaviors = DoubleVote | EquivocatingProposer
			c.Split = SplitToX
			c.VoteDelivery = VotesSplitToX
		},
		"silent":        func(c *Config) { c.Behaviors = Silent },
		"bad-signature": func(c *Config) { c.Behaviors = BadSignature },
		"sync-mixed":    func(c *Config) { c.Behaviors = SyncServer; c.SyncKind = SyncMixedRound },
		"sync-mismatch": func(c *Config) { c.Behaviors = SyncServer; c.SyncKind = SyncBodyMismatch },
		"sync-none":     func(c *Config) { c.Behaviors = SyncServer; c.SyncKind = SyncNoAnswer },
		"invalid-state": func(c *Config) { c.Behaviors = InvalidProposal; c.InvalidKind = InvalidStateHash },
		"invalid-tx":    func(c *Config) { c.Behaviors = InvalidProposal; c.InvalidKind = InvalidTx },
		"invalid-seed":  func(c *Config) { c.Behaviors = InvalidProposal },
	}
}

func dump(calls []call) []string {
	var s []string
	for _, c := range calls {
		s = append(s, c.String())
	}
	return s
}

// AC-02 (b): the same input and seed give the same frames in two runs.
func TestDeterministic(t *testing.T) {
	for name, mod := range modes() {
		t.Run(name, func(t *testing.T) {
			var runs [2][]string
			var counts [2]Counts
			for i := range runs {
				r := newRig(t, 11, mod)
				r.input()
				runs[i], counts[i] = dump(r.net.calls), r.a.Counts()
			}
			if !slices.Equal(runs[0], runs[1]) || counts[0] != counts[1] {
				t.Errorf("two runs differ")
			}
			// A far-future vote and a conflicting pair are deterministic too.
			var extra [2][]string
			for i := range extra {
				r := newRig(t, 11, mod)
				r.a.SendFarFuture(3)
				r.a.SendConflictingPrevotes(1, 4, 0)
				extra[i] = dump(r.net.calls)
			}
			if !slices.Equal(extra[0], extra[1]) {
				t.Errorf("two runs of the direct sends differ")
			}
		})
	}
}

// A copy of one signed message (a retransmission) gets the same treatment.
func TestRetransmissionSameTreatment(t *testing.T) {
	for name, mod := range modes() {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, 5, mod)
			b := r.block(1, 1)
			for _, f := range [][]byte{r.proposalFrame(1, 0, b), r.voteFrameOf(self, types.KindPrevote, 1, 0, types.ValueOf(b.Hash())),
				r.voteFrameOf(self, types.KindPrecommit, 1, 0, types.Value{})} {
				before := len(r.net.calls)
				r.a.Broadcast(f)
				mid := len(r.net.calls)
				r.a.Broadcast(f)
				first, second := dump(r.net.calls[before:mid]), dump(r.net.calls[mid:])
				if !slices.Equal(first, second) {
					t.Errorf("the copies got different treatment:\n%v\n%v", first, second)
				}
			}
		})
	}
}

// decoded is a frame of a call as the receiver decodes it.
type decoded struct {
	to   types.ValidatorIndex
	typ  types.FrameType
	prop *types.ProposalMsg
	vote *types.VoteMsg
}

func decode(t *testing.T, c call) decoded {
	t.Helper()
	typ, body, err := types.DecodeFrame(c.frame)
	if err != nil {
		t.Fatalf("frame: %v", err)
	}
	d := decoded{to: c.to, typ: typ}
	switch typ {
	case types.FrameProposal:
		m, err := types.DecodeProposal(body)
		if err != nil {
			t.Fatal(err)
		}
		d.prop = &m
	case types.FrameVote:
		m, err := types.DecodeVote(body)
		if err != nil {
			t.Fatal(err)
		}
		d.vote = &m
	}
	return d
}

// sentTo gives the decoded frames of type typ that went to peer p. A Broadcast
// goes to each peer.
func sentTo(t *testing.T, calls []call, p types.ValidatorIndex, typ types.FrameType) []decoded {
	var out []decoded
	for _, c := range calls {
		if c.kind == "send" && c.to != p {
			continue
		}
		if d := decode(t, c); d.typ == typ {
			out = append(out, d)
		}
	}
	return out
}

func TestEquivocatingProposerGroups(t *testing.T) {
	for seed := uint64(1); seed <= 10; seed++ {
		r := newRig(t, seed, func(c *Config) { c.Behaviors = EquivocatingProposer })
		b := r.block(1, 1)
		r.a.Broadcast(r.proposalFrame(1, 0, b))
		hashes := map[types.Hash]bool{}
		groups := map[types.Hash][]types.ValidatorIndex{}
		var both []types.ValidatorIndex
		for _, p := range []types.ValidatorIndex{0, 1, 2} {
			ps := sentTo(t, r.net.calls, p, types.FrameProposal)
			if len(ps) == 0 || len(ps) > 2 {
				t.Fatalf("seed %d: peer %d got %d proposals", seed, p, len(ps))
			}
			if len(ps) == 2 {
				both = append(both, p)
			}
			for _, d := range ps {
				m := d.prop
				hashes[m.Block.Hash()] = true
				groups[m.Block.Hash()] = append(groups[m.Block.Hash()], p)
				// Each frame is valid for ingress: signature, hash binding, own index.
				if !m.Proposal.Verify(testChain, r.vs) || m.Block.Hash() != m.Proposal.Proposal.Value || m.Proposal.Proposal.Validator != self {
					t.Errorf("seed %d: peer %d: proposal does not pass the C3 check", seed, p)
				}
			}
		}
		if len(hashes) != 2 {
			t.Errorf("seed %d: %d block hashes, want 2", seed, len(hashes))
		}
		if len(both) != 1 || both[0] != r.a.X() {
			t.Errorf("seed %d: peers with both proposals %v, want only X = %d", seed, both, r.a.X())
		}
		for h, g := range groups {
			if len(g) == 0 {
				t.Errorf("seed %d: block %x has an empty group", seed, h[:4])
			}
		}
		// The second block is valid: TxsHash and StateHash match, the rest is the original.
		alts := r.a.Alterations()
		if len(alts) != 1 || alts[0].Kind != "second" || alts[0].Original != b.Hash() {
			t.Fatalf("seed %d: alterations %+v", seed, alts)
		}
		for h := range hashes {
			if h == b.Hash() {
				continue
			}
			var second types.Block
			for _, d := range sentTo(t, r.net.calls, 0, types.FrameProposal) {
				if d.prop.Block.Hash() == h {
					second = d.prop.Block
				}
			}
			for _, d := range sentTo(t, r.net.calls, 1, types.FrameProposal) {
				if d.prop.Block.Hash() == h {
					second = d.prop.Block
				}
			}
			if second.Header.TxsHash != types.TxsHash(second.Txs) || second.Header.PrevHash != b.Header.PrevHash || second.Header.Height != 1 {
				t.Errorf("seed %d: second block header does not match its body", seed)
			}
			if sh, err := testStateHash(second); err != nil || sh != second.Header.StateHash {
				t.Errorf("seed %d: second block StateHash does not match", seed)
			}
			if len(second.Txs) != len(b.Txs)+1 {
				t.Errorf("seed %d: %d transactions, want %d", seed, len(second.Txs), len(b.Txs)+1)
			}
		}
	}
}

func TestEquivocatingProposerSplitToX(t *testing.T) {
	r := newRig(t, 3, func(c *Config) { c.Behaviors = EquivocatingProposer; c.Split = SplitToX })
	b := r.block(1, 1)
	r.a.Broadcast(r.proposalFrame(1, 0, b))
	for _, p := range []types.ValidatorIndex{0, 1, 2} {
		ps := sentTo(t, r.net.calls, p, types.FrameProposal)
		if len(ps) != 1 {
			t.Fatalf("peer %d got %d proposals, want 1", p, len(ps))
		}
		if isV := ps[0].prop.Block.Hash() == b.Hash(); isV != (p == r.a.X()) {
			t.Errorf("peer %d: original block %v, X = %d", p, isV, r.a.X())
		}
	}
}

func TestDoubleVotePairs(t *testing.T) {
	for _, delivery := range []VoteDelivery{VotesToAll, VotesSplitToX} {
		r := newRig(t, 8, func(c *Config) { c.Behaviors = DoubleVote; c.VoteDelivery = delivery })
		b := r.block(1, 1)
		pv := r.voteFrameOf(self, types.KindPrevote, 1, 0, types.ValueOf(b.Hash()))
		pn := r.voteFrameOf(self, types.KindPrecommit, 1, 2, types.Value{})
		r.a.Broadcast(pv)
		mid := len(r.net.calls)
		r.a.Broadcast(pn)
		for k, calls := range [][]call{r.net.calls[:mid], r.net.calls[mid:]} {
			for _, p := range []types.ValidatorIndex{0, 1, 2} {
				vs := sentTo(t, calls, p, types.FrameVote)
				wantN := 2
				if delivery == VotesSplitToX {
					wantN = 1
				}
				if len(vs) != wantN {
					t.Fatalf("delivery %d peer %d vote %d: %d frames, want %d", delivery, p, k, len(vs), wantN)
				}
				seen := map[types.Hash]bool{}
				for _, d := range vs {
					v := d.vote.Vote
					if !v.Verify(testChain, r.vs) || v.Vote.Validator != self || !v.Vote.Value.Present {
						t.Errorf("vote %d: not a signed vote of b for a block hash: %+v", k, v.Vote)
					}
					seen[v.Vote.Value.Hash] = true
				}
				if delivery == VotesToAll && len(seen) != 2 {
					t.Errorf("vote %d peer %d: %d different hashes, want 2", k, p, len(seen))
				}
				if delivery == VotesSplitToX {
					first := vs[0].vote.Vote.Vote.Value.Hash
					// X gets the first vote, id(v) for a vote for v; the others get the second.
					if k == 0 && (first == b.Hash()) != (p == r.a.X()) {
						t.Errorf("peer %d got the first vote: %v, X = %d", p, first == b.Hash(), r.a.X())
					}
				}
			}
		}
	}
}

// The pair of a round of b (equivocating proposer on) uses the second block hash.
func TestDoubleVoteUsesSecondBlock(t *testing.T) {
	r := newRig(t, 2, func(c *Config) {
		c.Behaviors = DoubleVote | EquivocatingProposer
		c.Split = SplitToX
		c.VoteDelivery = VotesSplitToX
	})
	b := r.block(1, 1)
	r.a.Broadcast(r.proposalFrame(1, 0, b))
	second := r.a.Alterations()[0].Hash
	r.a.Broadcast(r.voteFrameOf(self, types.KindPrevote, 1, 0, types.ValueOf(b.Hash())))
	for _, p := range []types.ValidatorIndex{0, 1, 2} {
		vs := sentTo(t, r.net.calls[3:], p, types.FrameVote)
		if len(vs) != 1 {
			t.Fatalf("peer %d: %d votes", p, len(vs))
		}
		want := second
		if p == r.a.X() {
			want = b.Hash()
		}
		if got := vs[0].vote.Vote.Vote.Value.Hash; got != want {
			t.Errorf("peer %d: vote for %x, want %x", p, got[:4], want[:4])
		}
	}
}

func TestSilent(t *testing.T) {
	r := newRig(t, 1, func(c *Config) { c.Behaviors = Silent })
	r.input()
	if len(r.net.calls) != 0 {
		t.Errorf("silent actor sent %d calls", len(r.net.calls))
	}
	c := r.a.Counts()
	var sent uint64
	for _, n := range c.Sent {
		sent += n
	}
	if sent != 0 || c.Dropped[types.FrameProposal] == 0 || c.Dropped[types.FrameBlockResponse] != 2 || c.Forged != 0 || c.Answered != 0 {
		t.Errorf("counts %+v", c)
	}
}

// A Send to a validator that is not a peer (the actor itself) is dropped too.
func TestSilentSendToNonPeer(t *testing.T) {
	r := newRig(t, 1, func(c *Config) { c.Behaviors = Silent })
	r.a.Send(self, r.txFrame())
	if len(r.net.calls) != 0 {
		t.Errorf("silent actor passed %d calls to a non-peer", len(r.net.calls))
	}
}

func TestBadSignature(t *testing.T) {
	for seed := uint64(1); seed <= 5; seed++ {
		r := newRig(t, seed, func(c *Config) { c.Behaviors = BadSignature })
		b := r.block(1, 1)
		pf := r.proposalFrame(1, 0, b)
		vf := r.voteFrameOf(self, types.KindPrevote, 1, 0, types.ValueOf(b.Hash()))
		rel := r.voteFrameOf(0, types.KindPrevote, 1, 0, types.ValueOf(b.Hash()))
		r.a.Broadcast(pf)
		r.a.Broadcast(vf)
		r.a.Broadcast(rel)
		r.a.Broadcast(r.txFrame())
		for _, p := range []types.ValidatorIndex{0, 1, 2} {
			props := sentTo(t, r.net.calls, p, types.FrameProposal)
			if len(props) != 1 || props[0].prop.Proposal.Verify(testChain, r.vs) {
				t.Errorf("seed %d peer %d: want one proposal that fails the signature check", seed, p)
			}
			var own, claimed, outside, relayed int
			for _, d := range sentTo(t, r.net.calls, p, types.FrameVote) {
				v := d.vote.Vote
				switch {
				case v.Vote.Validator == 0 && v.Verify(testChain, r.vs):
					relayed++ // the relayed vote of an honest validator passes unchanged
				case v.Vote.Validator == self && !v.Verify(testChain, r.vs):
					own++
					if diff := bitDiff(vf, voteBytes(t, d)); diff != 1 {
						t.Errorf("seed %d: own vote differs in %d bits, want 1", seed, diff)
					}
				case v.Vote.Validator != self && int(v.Vote.Validator) < nVals && !v.Verify(testChain, r.vs):
					claimed++
				case int(v.Vote.Validator) >= nVals && !v.Verify(testChain, r.vs):
					outside++
				default:
					t.Errorf("seed %d peer %d: unexpected vote %+v", seed, p, v.Vote)
				}
			}
			if own != 1 || claimed != 1 || outside != 1 || relayed != 1 {
				t.Errorf("seed %d peer %d: own %d, claimed %d, outside %d, relayed %d; want 1 each", seed, p, own, claimed, outside, relayed)
			}
		}
		c := r.a.Counts()
		if c.Added[types.FrameVote] != 6 || c.Changed[types.FrameProposal] != 3 || c.Changed[types.FrameVote] != 3 {
			t.Errorf("seed %d: counts %+v", seed, c)
		}
	}
}

func voteBytes(t *testing.T, d decoded) []byte {
	body, err := d.vote.Encode()
	if err != nil {
		t.Fatal(err)
	}
	f, _ := types.EncodeFrame(types.FrameVote, body)
	return f
}

func bitDiff(a, b []byte) int {
	if len(a) != len(b) {
		return -1
	}
	n := 0
	for i := range a {
		for x := a[i] ^ b[i]; x != 0; x &= x - 1 {
			n++
		}
	}
	return n
}

func TestSyncServer(t *testing.T) {
	for kind, name := range map[SyncKind]string{SyncMixedRound: "mixed", SyncBodyMismatch: "mismatch", SyncNoAnswer: "none"} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, 4, func(c *Config) { c.Behaviors = SyncServer; c.SyncKind = kind })
			b := r.block(1, 1)
			r.a.Reply(7, r.responseFrame(b))
			r.a.Reply(7, r.notFoundFrame())
			r.a.Broadcast(r.proposalFrame(1, 0, b)) // consensus frames are not changed
			if kind == SyncNoAnswer {
				if len(r.net.calls) != 1 || r.net.calls[0].kind != "broadcast" || r.a.Counts().Dropped[types.FrameBlockResponse] != 2 {
					t.Errorf("calls %v, counts %+v", dump(r.net.calls), r.a.Counts())
				}
				return
			}
			if len(r.net.calls) != 3 || r.net.calls[0].kind != "reply" || r.net.calls[0].conn != 7 || !bytes.Equal(r.net.calls[1].frame, r.notFoundFrame()) {
				t.Fatalf("calls %v", dump(r.net.calls))
			}
			if !bytes.Equal(r.net.calls[2].frame, r.proposalFrame(1, 0, b)) {
				t.Errorf("the proposal changed")
			}
			_, body, _ := types.DecodeFrame(r.net.calls[0].frame)
			m, err := types.DecodeBlockResponse(body)
			if err != nil || !m.Found {
				t.Fatalf("answer: %v", err)
			}
			if m.Block.Hash() != b.Hash() || m.Commit.BlockHash != b.Hash() {
				t.Errorf("the block hash changed")
			}
			if c := r.a.Counts(); c.Forged != 1 || c.Answered != 2 {
				t.Errorf("counts %+v", c)
			}
			switch kind {
			case SyncMixedRound:
				if len(m.Commit.Sigs) != r.vs.Quorum() || chain.VerifyCommit(r.vs, testChain, 1, b.Hash(), m.Commit) {
					t.Fatalf("%d entries; the certificate must fail VerifyCommit", len(m.Commit.Sigs))
				}
				rounds := map[types.Round]int{}
				for _, s := range m.Commit.Sigs {
					for _, round := range []types.Round{0, 1} {
						sb, _ := types.Vote{Kind: types.KindPrecommit, Height: 1, Round: round, Value: types.ValueOf(b.Hash()), Validator: s.Validator}.SignBytes(testChain)
						if types.VerifySig(r.vs.Keys[s.Validator], sb, s.Sig) {
							rounds[round]++
							if (s.Validator == self) != (round != m.Commit.Round) {
								t.Errorf("entry %d is for round %d", s.Validator, round)
							}
						}
					}
				}
				if rounds[m.Commit.Round] != 2 || rounds[m.Commit.Round+1] != 1 {
					t.Errorf("entries by round %v, want 2 honest in round %d and 1 of b in another round", rounds, m.Commit.Round)
				}
			case SyncBodyMismatch:
				if !chain.VerifyCommit(r.vs, testChain, 1, b.Hash(), m.Commit) {
					t.Errorf("the certificate must be the stored one")
				}
				if m.Block.Header.TxsHash == types.TxsHash(m.Block.Txs) {
					t.Errorf("the body must not match TxsHash")
				}
			}
		})
	}
}

func TestFarFuture(t *testing.T) {
	r := newRig(t, 6, func(c *Config) {})
	r.a.SendFarFuture(7)
	if len(r.net.calls) != 3 {
		t.Fatalf("%d calls, want one for each peer", len(r.net.calls))
	}
	for i, c := range r.net.calls {
		d := decode(t, c)
		v := d.vote.Vote
		if c.kind != "send" || c.to != types.ValidatorIndex(i) || v.Vote.Height != 7+FarFutureOffset || v.Vote.Kind != types.KindPrevote || !v.Verify(testChain, r.vs) {
			t.Errorf("call %d: %v %+v", i, c.kind, v.Vote)
		}
	}
	if r.a.Counts().Added[types.FrameVote] != 3 {
		t.Errorf("counts %+v", r.a.Counts())
	}
}

func TestConflictingPrevotes(t *testing.T) {
	r := newRig(t, 6, func(c *Config) {})
	r.a.SendConflictingPrevotes(2, 9, 1)
	if len(r.net.calls) != 2 {
		t.Fatalf("%d calls", len(r.net.calls))
	}
	var hs []types.Hash
	for _, c := range r.net.calls {
		v := decode(t, c).vote.Vote
		if c.to != 2 || v.Vote.Height != 9 || v.Vote.Round != 1 || !v.Verify(testChain, r.vs) {
			t.Errorf("bad call %v", c)
		}
		hs = append(hs, v.Vote.Value.Hash)
	}
	if hs[0] == hs[1] {
		t.Errorf("the two prevotes name the same block")
	}
}

func TestInvalidProposal(t *testing.T) {
	kinds := map[string]bool{}
	for seed := uint64(1); seed <= 12; seed++ {
		r := newRig(t, seed, func(c *Config) { c.Behaviors = InvalidProposal })
		b := r.block(1, 1)
		r.a.Broadcast(r.proposalFrame(1, 0, b))
		alts := r.a.Alterations()
		if len(alts) != 1 {
			t.Fatalf("alterations %+v", alts)
		}
		kinds[alts[0].Kind] = true
		for _, p := range []types.ValidatorIndex{0, 1, 2} {
			ps := sentTo(t, r.net.calls, p, types.FrameProposal)
			if len(ps) != 1 {
				t.Fatalf("peer %d: %d proposals", p, len(ps))
			}
			m := ps[0].prop
			// It passes ingress step 2 and the header binding.
			if !m.Proposal.Verify(testChain, r.vs) || m.Block.Hash() != m.Proposal.Proposal.Value || m.Block.Hash() == b.Hash() || m.Block.Header.TxsHash != types.TxsHash(m.Block.Txs) {
				t.Errorf("seed %d: the invalid proposal does not pass ingress", seed)
			}
			_, err := testStateHash(m.Block)
			switch alts[0].Kind {
			case "state-hash":
				if err != nil || m.Block.Header.StateHash == b.Header.StateHash {
					t.Errorf("seed %d: StateHash is not wrong", seed)
				}
			case "tx":
				if err == nil || m.Block.Header.StateHash != b.Header.StateHash {
					t.Errorf("seed %d: the block must fail execution and keep the StateHash", seed)
				}
			}
		}
	}
	if !kinds["state-hash"] || !kinds["tx"] {
		t.Errorf("kinds over the seeds: %v, want both", kinds)
	}
}

// Relayed votes of other validators and other frame types pass unchanged, as a
// Broadcast (except under Silent).
func TestPassThrough(t *testing.T) {
	for name, mod := range modes() {
		if name == "silent" {
			continue
		}
		t.Run(name, func(t *testing.T) {
			r := newRig(t, 9, mod)
			b := r.block(1, 1)
			rel := r.voteFrameOf(1, types.KindPrecommit, 1, 0, types.ValueOf(b.Hash()))
			other := r.txFrame()
			req := r.requestFrame(3)
			r.a.Broadcast(rel)
			r.a.Broadcast(other)
			r.a.Send(2, req)
			want := []call{{kind: "broadcast", frame: rel}, {kind: "broadcast", frame: other}, {kind: "send", to: 2, frame: req}}
			if !reflect.DeepEqual(r.net.calls, want) {
				t.Errorf("calls %v", dump(r.net.calls))
			}
		})
	}
}

// Each frame of an own message goes only to the peers of A-03: never to Self.
func TestNeverToSelf(t *testing.T) {
	for name, mod := range modes() {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, 12, mod)
			r.input()
			for _, c := range r.net.calls {
				if c.kind == "send" && c.to == self {
					t.Errorf("frame to self: %v", c)
				}
				if c.kind == "send" && int(c.to) >= nVals {
					t.Errorf("frame to %d", c.to)
				}
			}
		})
	}
}
