package node

import (
	"bytes"
	"crypto/ed25519"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/app"
	"github.com/adverax/consensus/internal/chain"
	"github.com/adverax/consensus/internal/consensus"
	"github.com/adverax/consensus/internal/types"
	"github.com/adverax/consensus/internal/wal"
)

const chainID = "test-chain"

func key(i int) ed25519.PrivateKey {
	return ed25519.NewKeyFromSeed(bytes.Repeat([]byte{byte(i + 1)}, ed25519.SeedSize))
}

func validators(n int) types.ValidatorSet {
	vs := types.ValidatorSet{Keys: make([]types.PublicKey, n)}
	for i := range vs.Keys {
		copy(vs.Keys[i][:], key(i).Public().(ed25519.PublicKey))
	}
	return vs
}

// recorder is the test-double core: it records its inputs and returns scripted actions.
type recorder struct {
	inputs  []consensus.Input
	actions []consensus.Action // returned by the next Handle, then cleared
	votes   []types.SignedVote // returned by KnownVotes (retransmission task, C-04 (b))
}

func (r *recorder) KnownVotes() []types.SignedVote { return r.votes }

func (r *recorder) Handle(in consensus.Input) []consensus.Action {
	r.inputs = append(r.inputs, in)
	a := r.actions
	r.actions = nil
	return a
}

type fakeNet struct{ frames [][]byte }

func (f *fakeNet) Send(types.ValidatorIndex, []byte) {}
func (f *fakeNet) Broadcast(fr []byte)               { f.frames = append(f.frames, fr) }
func (f *fakeNet) Reply(ConnID, []byte)              {}

// fakeTimers records each scheduled event and its delay (the delay is for the
// retransmission task, C-04 (b)). Ticks are in evs like other events.
type fakeTimers struct {
	evs    []TimerEvent
	delays []time.Duration
}

func (f *fakeTimers) After(d time.Duration, ev TimerEvent) {
	f.evs = append(f.evs, ev)
	f.delays = append(f.delays, d)
}

type fixedClock struct{}

func (fixedClock) Now() time.Time { return time.Unix(0, 0) }

type signer struct{ k ed25519.PrivateKey }

func (s signer) Sign(sb []byte) types.Signature { return types.Sign(s.k, sb) }

type failingWAL struct{ wal.Mem }

func (failingWAL) Persist(wal.Intent) error { return errors.New("disk full") }

type rig struct {
	n     *Node
	core  *recorder
	net   *fakeNet
	tm    *fakeTimers
	store *chain.MemStore
}

func newRig(t *testing.T, w WAL) *rig {
	t.Helper()
	vs := validators(4)
	gen, err := types.GenesisHash(chainID, vs)
	if err != nil {
		t.Fatal(err)
	}
	r := &rig{core: &recorder{}, net: &fakeNet{}, tm: &fakeTimers{}, store: chain.NewMemStore(gen)}
	if w == nil {
		w = wal.NewMem()
	}
	r.n = New(Config{ChainID: chainID, Self: 1, BufferRounds: 2, Validators: vs, Consensus: consensus.Config{ProposeBase: time.Second}},
		Deps{Net: r.net, Timers: r.tm, Clock: fixedClock{}, WAL: w, Store: &wal.MemBlocks{MemStore: r.store}, App: app.Stub{}, Signer: signer{key(1)},
			Log: slog.New(slog.NewTextHandler(io.Discard, nil))})
	r.n.core = r.core
	return r
}

func blk(h types.Height, tag byte) types.Block {
	b := types.Block{Header: types.Header{ChainID: chainID, Height: h, TxsHash: types.TxsHash(nil), StateHash: types.Hash{tag}}}
	if h > 1 { // structurally valid; the skeleton's tests do not verify it
		b.LastCommit = types.Commit{Height: h - 1}
	}
	return b
}

func frame(t *testing.T, typ types.FrameType, m bodyEncoder) []byte {
	t.Helper()
	body, err := m.Encode()
	if err != nil {
		t.Fatal(err)
	}
	f, err := types.EncodeFrame(typ, body)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func proposalFrame(t *testing.T, from int, p types.Proposal, b types.Block) []byte {
	t.Helper()
	sp, err := types.SignProposal(key(from), chainID, p)
	if err != nil {
		t.Fatal(err)
	}
	return frame(t, types.FrameProposal, types.ProposalMsg{ChainID: chainID, Proposal: sp, Block: b})
}

func voteFrame(t *testing.T, from int, v types.Vote) []byte {
	t.Helper()
	sv, err := types.SignVote(key(from), chainID, v)
	if err != nil {
		t.Fatal(err)
	}
	return frame(t, types.FrameVote, types.VoteMsg{ChainID: chainID, Vote: sv})
}

func goodVote(t *testing.T, h types.Height) []byte {
	return voteFrame(t, 2, types.Vote{Kind: types.KindPrevote, Height: h, Round: 0, Value: types.ValueOf(blk(h, 0).Hash()), Validator: 2})
}

func goodProposal(t *testing.T, h types.Height) []byte {
	b := blk(h, 0)
	return proposalFrame(t, 0, types.Proposal{Height: h, Round: 0, ValidRound: types.NoRound, Value: b.Hash(), Validator: 0}, b)
}

// T-01, T-33 (AC-07): a frame that fails a check gives the core no input.
func TestIngressDiscardsBadFrames(t *testing.T) {
	r := newRig(t, nil)
	// Height 1 is current. One block makes height 2 current for the "lower height" case.
	flip := func(f []byte, i int) []byte { c := append([]byte(nil), f...); c[i] ^= 1; return c }
	good := goodVote(t, 1)

	sv, _ := types.SignVote(key(2), "other", types.Vote{Kind: types.KindPrevote, Height: 1, Value: types.ValueOf(types.Hash{1}), Validator: 2})
	badChain := frame(t, types.FrameVote, types.VoteMsg{ChainID: "other", Vote: sv})

	b1 := blk(1, 0)
	b2 := blk(2, 0)

	// WS-R1-06: flip a byte of the signed Value. The frame still decodes, the
	// chain ID is right, and only the signature check can reject it.
	vh := b1.Hash()
	at := bytes.Index(good, vh[:])
	if at < 0 {
		t.Fatal("value not found in the vote frame")
	}
	flipped := flip(good, at)
	_, body, err := types.DecodeFrame(flipped)
	if err != nil {
		t.Fatal(err)
	}
	m, err := types.DecodeVote(body)
	if err != nil || m.ChainID != chainID {
		t.Fatalf("flipped frame must decode with the right chain ID: %v", err)
	}
	if m.Vote.Verify(chainID, r.n.cfg.Validators) {
		t.Fatal("flipped vote verifies")
	}
	_, gbody, _ := types.DecodeFrame(good)
	if gm, err := types.DecodeVote(gbody); err != nil || !gm.Vote.Verify(chainID, r.n.cfg.Validators) {
		t.Fatal("the unflipped vote does not verify")
	}
	cases := map[string][]byte{
		"bad signature":                flip(good, len(good)-1),
		"bit flip in the signed value": flipped,
		"index outside the set":        voteFrame(t, 2, types.Vote{Kind: types.KindPrevote, Height: 1, Round: 0, Value: types.ValueOf(b1.Hash()), Validator: 9}),
		"other chain ID":               badChain,
		"hash(block) != Value":         proposalFrame(t, 0, types.Proposal{Height: 1, ValidRound: types.NoRound, Value: types.Hash{7}, Validator: 0}, b1),
		"block height != H":            proposalFrame(t, 0, types.Proposal{Height: 1, ValidRound: types.NoRound, Value: b2.Hash(), Validator: 0}, b2),
		"truncated frame":              good[:len(good)-1],
		"trailing byte":                append(append([]byte(nil), good...), 0),
		"empty":                        nil,
		"unknown frame type":           append(append([]byte(nil), good[:4]...), append([]byte{99}, good[5:]...)...),
		"vote of a higher height":      goodVote(t, 2),
	}
	for name, f := range cases {
		if err := r.n.OnMessage(Unknown, 1, f); err != nil {
			t.Fatal(err)
		}
		if len(r.core.inputs) != 0 {
			t.Errorf("%s: core got %+v", name, r.core.inputs)
			r.core.inputs = nil
		}
	}

	// A vote of a lower height: append block 1, so that height 2 is current.
	if err := r.store.Append(b1, types.Commit{Height: 1}); err != nil {
		t.Fatal(err)
	}
	if err := r.n.OnMessage(Unknown, 1, goodVote(t, 1)); err != nil || len(r.core.inputs) != 0 {
		t.Errorf("vote of a lower height: %v, inputs %+v", err, r.core.inputs)
	}

	// Valid frames of the current height reach the core.
	if err := r.n.OnMessage(Unknown, 1, goodVote(t, 2)); err != nil {
		t.Fatal(err)
	}
	if err := r.n.OnMessage(Unknown, 1, goodProposal(t, 2)); err != nil {
		t.Fatal(err)
	}
	if len(r.core.inputs) != 2 {
		t.Fatalf("valid frames: core got %+v", r.core.inputs)
	}
	if _, ok := r.core.inputs[0].(consensus.VoteIn); !ok {
		t.Errorf("first input %T", r.core.inputs[0])
	}
	if _, ok := r.core.inputs[1].(consensus.ProposalIn); !ok {
		t.Errorf("second input %T", r.core.inputs[1])
	}
}

func TestStartSendsStartHeightAfterLastBlock(t *testing.T) {
	r := newRig(t, nil)
	if err := r.n.Start(); err != nil {
		t.Fatal(err)
	}
	if len(r.core.inputs) != 1 || r.core.inputs[0] != (consensus.StartHeight{H: 1}) {
		t.Fatalf("%+v", r.core.inputs)
	}
}

func TestTimeoutAndScheduleTimeout(t *testing.T) {
	r := newRig(t, nil)
	r.core.actions = []consensus.Action{consensus.ScheduleTimeout{H: 1, R: 0, Step: consensus.StepPropose, Delay: time.Second}}
	r.n.Start()
	want := ConsensusTimeout{In: consensus.TimeoutIn{H: 1, R: 0, Step: consensus.StepPropose}}
	// Start also schedules the first RetransmitTick (retransmission task, C-04 (a)).
	if len(r.tm.evs) != 2 || r.tm.evs[0] != want || r.tm.evs[1] != (RetransmitTick{}) {
		t.Fatalf("timers %+v", r.tm.evs)
	}
	r.n.OnTimer(r.tm.evs[0])
	if last := r.core.inputs[len(r.core.inputs)-1]; last != want.In {
		t.Errorf("core got %+v", last)
	}
}

// Action processing: sign after persist, own message back to Q, broadcast.
func TestSendVoteSignsPersistsBroadcastsAndFeedsBack(t *testing.T) {
	w := wal.NewMem()
	r := newRig(t, w)
	v := types.Vote{Kind: types.KindPrevote, Height: 1, Round: 0, Value: types.ValueOf(blk(1, 0).Hash()), Validator: 1}
	r.core.actions = []consensus.Action{consensus.SendVote{Vote: v, Snap: consensus.Snapshot{H: 1}}}
	if err := r.n.Start(); err != nil {
		t.Fatal(err)
	}
	if len(w.Intents(1)) != 1 || len(r.net.frames) != 1 {
		t.Fatalf("intents %d, frames %d", len(w.Intents(1)), len(r.net.frames))
	}
	_, body, err := types.DecodeFrame(r.net.frames[0])
	if err != nil {
		t.Fatal(err)
	}
	m, err := types.DecodeVote(body)
	if err != nil || !m.Vote.Verify(chainID, validators(4)) || m.Vote.Vote != v {
		t.Fatalf("broadcast frame: %v", err)
	}
	if len(r.core.inputs) != 2 { // StartHeight, then the own vote
		t.Fatalf("inputs %+v", r.core.inputs)
	}
	if in, ok := r.core.inputs[1].(consensus.VoteIn); !ok || in.Vote != m.Vote {
		t.Errorf("own vote not fed back: %+v", r.core.inputs[1])
	}
}

// Step 0: an intent for another height than BlockStore.Height()+1 gets no signature.
func TestStep0RefusesWrongHeight(t *testing.T) {
	w := wal.NewMem()
	r := newRig(t, w)
	v := types.Vote{Kind: types.KindPrevote, Height: 3, Round: 0, Validator: 1}
	r.core.actions = []consensus.Action{
		consensus.SendVote{Vote: v, Snap: consensus.Snapshot{H: 3}},
		consensus.SendVote{Vote: types.Vote{Kind: types.KindPrevote, Height: 1, Validator: 1}, Snap: consensus.Snapshot{H: 2}},
	}
	r.n.Start()
	if len(w.Intents(1))+len(w.Intents(3)) != 0 || len(r.net.frames) != 0 || len(r.core.inputs) != 1 {
		t.Fatalf("refused intents were processed: frames %d inputs %+v", len(r.net.frames), r.core.inputs)
	}
}

// A WAL error stops the node before the signature: nothing is broadcast.
func TestWALErrorStopsNodeWithoutSigning(t *testing.T) {
	r := newRig(t, &failingWAL{})
	v := types.Vote{Kind: types.KindPrevote, Height: 1, Round: 0, Validator: 1}
	r.core.actions = []consensus.Action{consensus.SendVote{Vote: v, Snap: consensus.Snapshot{H: 1}}}
	err := r.n.Start()
	if !errors.Is(err, ErrStopped) || len(r.net.frames) != 0 {
		t.Fatalf("err %v, frames %d", err, len(r.net.frames))
	}
	if err := r.n.OnMessage(Unknown, 1, goodVote(t, 1)); !errors.Is(err, ErrStopped) || len(r.core.inputs) != 1 {
		t.Errorf("stopped node accepted input: %v", err)
	}
}

// Commit path: append, apply, drop WAL, StartHeight(H+1) at the front of Q.
func TestCommitPath(t *testing.T) {
	w := wal.NewMem()
	r := newRig(t, w)
	b := blk(1, 0)
	c := types.Commit{Height: 1, BlockHash: b.Hash(), Sigs: []types.CommitSig{{Validator: 0}}}
	r.core.actions = []consensus.Action{consensus.Decide{H: 1, R: 0, Block: b, Commit: c}}
	r.n.Start()
	if h, _ := r.store.Height(); h != 1 || r.n.Height() != 1 {
		t.Fatalf("store height %d", h)
	}
	if last := r.core.inputs[len(r.core.inputs)-1]; last != (consensus.StartHeight{H: 2}) {
		t.Errorf("last input %+v", last)
	}
	// A Decide for a height that is already stored is ignored.
	r.core.actions = []consensus.Action{consensus.Decide{H: 1, R: 0, Block: b, Commit: c}}
	r.n.OnTimer(ConsensusTimeout{})
	if h, _ := r.store.Height(); h != 1 {
		t.Errorf("duplicate decide changed the store: %d", h)
	}
}

func TestMinimalValid(t *testing.T) {
	r := newRig(t, nil)
	p := ports{r.n}
	b := p.GetValue(1)
	if !p.Valid(b) {
		t.Fatal("own block of height 1 is invalid")
	}
	for name, mut := range map[string]func(*types.Block){
		"chain id":   func(b *types.Block) { b.Header.ChainID = "x" },
		"height":     func(b *types.Block) { b.Header.Height = 2 },
		"prev hash":  func(b *types.Block) { b.Header.PrevHash[0] ^= 1 },
		"txs hash":   func(b *types.Block) { b.Txs = [][]byte{{1}} },
		"state hash": func(b *types.Block) { b.Header.StateHash[0] ^= 1 },
		"commit":     func(b *types.Block) { b.Header.LastCommitHash[0] ^= 1 },
	} {
		c := b
		mut(&c)
		if p.Valid(c) {
			t.Errorf("%s: mutated block is valid", name)
		}
	}
}

// Messages of the next height wait in the buffer and reach the core after
// StartHeight(h+1), in round, kind, validator order (C2 step 5 and commit path step 6).
func TestFutureMessagesReplayAfterCommit(t *testing.T) {
	r := newRig(t, nil)
	v := func(from int, kind types.Kind) []byte {
		return voteFrame(t, from, types.Vote{Kind: kind, Height: 2, Round: 0, Value: types.ValueOf(blk(2, 0).Hash()), Validator: types.ValidatorIndex(from)})
	}
	for _, f := range [][]byte{v(3, types.KindPrecommit), v(2, types.KindPrevote), v(2, types.KindPrevote), v(0, types.KindPrevote)} {
		r.n.OnMessage(Unknown, 1, f)
	}
	if len(r.core.inputs) != 0 || len(r.n.future) != 3 {
		t.Fatalf("inputs %d, buffered %d (a duplicate counts once)", len(r.core.inputs), len(r.n.future))
	}
	b := blk(1, 0)
	r.core.actions = []consensus.Action{consensus.Decide{H: 1, Block: b, Commit: types.Commit{Height: 1, BlockHash: b.Hash()}}}
	r.n.Start()
	got := r.core.inputs[1:] // after the first StartHeight{1}
	if len(got) != 4 || got[0] != (consensus.StartHeight{H: 2}) {
		t.Fatalf("%+v", got)
	}
	var order []types.ValidatorIndex
	for _, in := range got[1:] {
		order = append(order, in.(consensus.VoteIn).Vote.Vote.Validator)
	}
	if order[0] != 0 || order[1] != 2 || order[2] != 3 || len(r.n.future) != 0 {
		t.Errorf("replay order %v, buffered %d", order, len(r.n.future))
	}
}

// C2 step 5: one message per validator per (round, kind), and the M lowest
// rounds per validator (the rig sets M = 2).
func TestBufferLimits(t *testing.T) {
	r := newRig(t, nil)
	send := func(from int, kind types.Kind, round types.Round) {
		r.n.OnMessage(Unknown, 1, voteFrame(t, from, types.Vote{Kind: kind, Height: 2, Round: round, Value: types.ValueOf(blk(2, 0).Hash()), Validator: types.ValidatorIndex(from)}))
	}
	has := func(from int, kind types.Kind, round types.Round) bool {
		_, ok := r.n.future[futureKey{2, round, kind, types.ValidatorIndex(from)}]
		return ok
	}
	send(2, types.KindPrevote, 5)
	send(2, types.KindPrevote, 5) // duplicate
	send(2, types.KindPrecommit, 5)
	send(2, types.KindPrevote, 7)
	if len(r.n.future) != 3 {
		t.Fatalf("buffered %d, want 3", len(r.n.future))
	}
	send(2, types.KindPrevote, 9) // a third round, higher than the two kept: dropped
	if has(2, types.KindPrevote, 9) || len(r.n.future) != 3 {
		t.Error("a round above the M lowest was buffered")
	}
	send(2, types.KindPrevote, 3) // lower than the highest kept round: evicts round 7
	if !has(2, types.KindPrevote, 3) || has(2, types.KindPrevote, 7) || !has(2, types.KindPrevote, 5) || !has(2, types.KindPrecommit, 5) {
		t.Errorf("eviction wrong: %v", r.n.future)
	}
	send(1, types.KindPrevote, 8) // another validator has its own M rounds
	send(1, types.KindPrevote, 9)
	if !has(1, types.KindPrevote, 8) || !has(1, types.KindPrevote, 9) {
		t.Error("validator 1 lost its rounds")
	}
	// A frame that fails ingress steps 1-2 never enters the buffer.
	bad := voteFrame(t, 2, types.Vote{Kind: types.KindPrevote, Height: 2, Round: 0, Value: types.ValueOf(blk(2, 0).Hash()), Validator: 2})
	bad[len(bad)-1] ^= 1
	n := len(r.n.future)
	r.n.OnMessage(Unknown, 1, bad)
	if len(r.n.future) != n {
		t.Error("an unauthenticated message was buffered")
	}
}

// C2 step 6: height h+2 or more is sync trigger (a); the skeleton counts and discards.
func TestHeightTwoAheadIsDiscardedAndCounted(t *testing.T) {
	r := newRig(t, nil)
	r.n.OnMessage(Unknown, 1, goodVote(t, 3))
	r.n.OnMessage(Unknown, 1, goodVote(t, 9))
	if r.n.SyncDiscards() != 2 || len(r.n.future) != 0 || len(r.core.inputs) != 0 {
		t.Errorf("discards %d, buffered %d, inputs %d", r.n.SyncDiscards(), len(r.n.future), len(r.core.inputs))
	}
}
