package node

// Tests of the ingress rule (C2 steps 1-6) for task message-validation:
// AC-04 .. AC-10.

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	mrand "math/rand"
	"math/rand/v2"
	"os"
	"reflect"
	"slices"
	"strconv"
	"testing"
	"testing/quick"
	"time"

	"github.com/adverax/consensus/internal/app"
	"github.com/adverax/consensus/internal/chain"
	"github.com/adverax/consensus/internal/consensus"
	"github.com/adverax/consensus/internal/types"
	"github.com/adverax/consensus/internal/wal"
)

// ---- helpers ----------------------------------------------------------------

// capLog is a logger handler that keeps the records.
type capLog struct{ recs []slog.Record }

func (c *capLog) Enabled(context.Context, slog.Level) bool { return true }
func (c *capLog) Handle(_ context.Context, r slog.Record) error {
	c.recs = append(c.recs, r.Clone())
	return nil
}
func (c *capLog) WithAttrs([]slog.Attr) slog.Handler { return c }
func (c *capLog) WithGroup(string) slog.Handler      { return c }

// invalid returns the reasons of the invalid_message events.
func (c *capLog) invalid() []string {
	var out []string
	for _, r := range c.recs {
		var event, reason string
		r.Attrs(func(a slog.Attr) bool {
			switch a.Key {
			case "event":
				event = a.Value.String()
			case "reason":
				reason = a.Value.String()
			}
			return true
		})
		if event == "invalid_message" {
			out = append(out, reason)
		}
	}
	return out
}

// testChain is a chain of valid blocks with commits (precommits of validators
// 1, 2, 3), independent of the node under test. Block h has the same content
// as the block that the node builds for h on top of the same chain.
type testChain struct {
	blocks  []types.Block
	commits []types.Commit
}

func buildChain(t testing.TB, upto int) *testChain {
	t.Helper()
	gen, err := types.GenesisHash(chainID, validators(4))
	if err != nil {
		t.Fatal(err)
	}
	tc := &testChain{}
	prev := gen
	for h := types.Height(1); h <= types.Height(upto); h++ {
		b := types.Block{Header: types.Header{ChainID: chainID, Height: h, PrevHash: prev,
			TxsHash: types.TxsHash(nil), StateHash: app.Stub{}.StateHash()}}
		if h > 1 {
			b.LastCommit = tc.commits[h-2]
			b.Header.LastCommitHash, err = b.LastCommit.Hash()
			if err != nil {
				t.Fatal(err)
			}
		}
		c := types.Commit{Height: h, Round: 0, BlockHash: b.Hash()}
		for v := 1; v <= 3; v++ {
			sv, err := types.SignVote(key(v), chainID, types.Vote{Kind: types.KindPrecommit, Height: h, Value: types.ValueOf(b.Hash()), Validator: types.ValidatorIndex(v)})
			if err != nil {
				t.Fatal(err)
			}
			c.Sigs = append(c.Sigs, types.CommitSig{Validator: types.ValidatorIndex(v), Sig: sv.Sig})
		}
		tc.blocks, tc.commits = append(tc.blocks, b), append(tc.commits, c)
		prev = b.Hash()
	}
	return tc
}

func (tc *testChain) hash(h types.Height) types.Hash { return tc.blocks[h-1].Hash() }

func vote(t *testing.T, from int, kind types.Kind, h types.Height, round types.Round, val types.Value) []byte {
	t.Helper()
	return voteFrame(t, from, types.Vote{Kind: kind, Height: h, Round: round, Value: val, Validator: types.ValidatorIndex(from)})
}

func prop(t *testing.T, from int, round types.Round, b types.Block) []byte {
	t.Helper()
	return proposalFrame(t, from, types.Proposal{Height: b.Header.Height, Round: round, ValidRound: types.NoRound, Value: b.Hash(), Validator: types.ValidatorIndex(from)}, b)
}

// call is one input of the core and the actions that it returned.
type call struct {
	In  consensus.Input
	Out []consensus.Action
}

// recCore is the recording wrapper on the real core, through the core seam.
type recCore struct {
	inner core
	calls []call
}

func (r *recCore) Handle(in consensus.Input) []consensus.Action {
	out := r.inner.Handle(in)
	r.calls = append(r.calls, call{in, out})
	return out
}

// KnownVotes passes through to the real core (retransmission task, C-04 (b)).
func (r *recCore) KnownVotes() []types.SignedVote { return r.inner.KnownVotes() }

// rrig is a node with the real core (and the recording wrapper), the in-memory
// block store and WAL.
type rrig struct {
	n     *Node
	rec   *recCore
	net   *fakeNet
	tm    *fakeTimers
	store *chain.MemStore
	log   *capLog
}

func newRealRig(t *testing.T, self, m int) *rrig {
	t.Helper()
	vs := validators(4)
	gen, err := types.GenesisHash(chainID, vs)
	if err != nil {
		t.Fatal(err)
	}
	r := &rrig{net: &fakeNet{}, tm: &fakeTimers{}, store: chain.NewMemStore(gen), log: &capLog{}}
	r.n = New(Config{ChainID: chainID, Self: types.ValidatorIndex(self), BufferRounds: m, Validators: vs,
		Consensus: consensus.Config{ProposeBase: time.Second, PrevoteBase: time.Second, PrecommitBase: time.Second}},
		Deps{Net: r.net, Timers: r.tm, Clock: fixedClock{}, WAL: wal.NewMem(), Store: &wal.MemBlocks{MemStore: r.store}, App: app.Stub{},
			Signer: signer{key(self)}, Log: slog.New(r.log)})
	r.rec = &recCore{inner: r.n.core}
	r.n.core = r.rec
	return r
}

func (r *rrig) send(t *testing.T, f []byte) {
	t.Helper()
	if err := r.n.OnMessage(Unknown, 1, f); err != nil {
		t.Fatal(err)
	}
}

// commitFirst starts node 0 (the proposer of height 1) and commits height 1
// with the votes of validators 1 and 2.
func (r *rrig) commitFirst(t *testing.T, tc *testChain) {
	t.Helper()
	if err := r.n.Start(); err != nil {
		t.Fatal(err)
	}
	for _, f := range firstHeightFrames(t, tc) {
		r.send(t, f)
	}
	if r.n.Height() != 1 {
		t.Fatalf("height %d, want 1 (own proposal + votes of 1, 2)", r.n.Height())
	}
}

// firstHeightFrames are the frames that make node 0 commit height 1.
func firstHeightFrames(t *testing.T, tc *testChain) [][]byte {
	v := types.ValueOf(tc.hash(1))
	return [][]byte{
		vote(t, 1, types.KindPrevote, 1, 0, v), vote(t, 2, types.KindPrevote, 1, 0, v),
		vote(t, 1, types.KindPrecommit, 1, 0, v), vote(t, 2, types.KindPrecommit, 1, 0, v),
	}
}

func actionHeight(a consensus.Action) types.Height {
	switch a := a.(type) {
	case consensus.SendProposal:
		return a.Proposal.Height
	case consensus.SendVote:
		return a.Vote.Height
	case consensus.ScheduleTimeout:
		return a.H
	case consensus.Decide:
		return a.H
	}
	return 0
}

// quickCfg is a testing/quick configuration with a printed seed. QUICK_SEED
// repeats a run.
func quickCfg(t testing.TB, count int) *quick.Config {
	seed := time.Now().UnixNano()
	if s := os.Getenv("QUICK_SEED"); s != "" {
		v, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			t.Fatalf("bad QUICK_SEED: %v", err)
		}
		seed = v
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

// ---- AC-04 -------------------------------------------------------------------

type namedFrame struct {
	name  string
	frame []byte
}

// badFrames returns frames of height hh that fail ingress step 1 or 2.
func badFrames(t *testing.T, tc *testChain, hh types.Height) []namedFrame {
	t.Helper()
	// A block with height hh and the right hash binding (the chain has blocks 1..4).
	b := tc.blocks[hh-1]
	val := types.ValueOf(b.Hash())
	goodV := vote(t, 2, types.KindPrevote, hh, 0, val)
	goodP := prop(t, 1, 0, b)
	flipLast := func(f []byte) []byte { c := append([]byte(nil), f...); c[len(c)-1] ^= 1; return c }

	sbVote := mustBytes(types.Vote{Kind: types.KindPrevote, Height: hh, Value: val, Validator: 2}.SignBytes(chainID))
	sbVote2 := mustBytes(types.Vote{Kind: types.KindPrecommit, Height: hh, Value: val, Validator: 2}.SignBytes(chainID))
	sbProp := mustBytes(types.Proposal{Height: hh, ValidRound: types.NoRound, Value: b.Hash(), Validator: 1}.SignBytes(chainID))
	blockEnc := mustBytes(b.Encode())
	wrap := func(typ types.FrameType, parts ...[]byte) []byte {
		f, err := types.EncodeFrame(typ, bytes.Join(parts, nil))
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	sigV := types.Sign(key(2), sbVote)
	sigV2 := types.Sign(key(2), sbVote2)
	sigP := types.Sign(key(1), sbProp)

	other := func(m interface{ Encode() ([]byte, error) }, typ types.FrameType) []byte { return frame(t, typ, m) }
	svOther, _ := types.SignVote(key(2), "other", types.Vote{Kind: types.KindPrevote, Height: hh, Value: val, Validator: 2})
	spOther, _ := types.SignProposal(key(1), "other", types.Proposal{Height: hh, ValidRound: types.NoRound, Value: b.Hash(), Validator: 1})
	svReuse := types.SignedVote{Vote: types.Vote{Kind: types.KindPrecommit, Height: hh, Value: val, Validator: 2}, Sig: types.Sign(key(2), sbVote)}
	svReuse2 := types.SignedVote{Vote: types.Vote{Kind: types.KindPrevote, Height: hh, Value: val, Validator: 2}, Sig: types.Sign(key(2), sbVote2)}
	wrongBlock := tc.blocks[(int(hh)+1)%4] // a block of another height

	return []namedFrame{
		{"frame length 0", be32(0)},
		{"frame length above MaxFrameSize", append(be32(types.MaxFrameSize+1), 1)},
		{"frame type 0", append(be32(1), 0)},
		{"frame type 7", append(be32(1), 7)},
		{"truncated vote frame", goodV[:len(goodV)-1]},
		{"truncated proposal frame", goodP[:len(goodP)-1]},
		{"vote body truncated", wrap(types.FrameVote, sbVote)},
		{"vote body with a trailing byte", wrap(types.FrameVote, sbVote, sigV[:], []byte{0})},
		{"vote body garbage", wrap(types.FrameVote, bytes.Repeat([]byte{0xAB}, 90))},
		{"proposal body truncated", wrap(types.FrameProposal, sbProp, blockEnc[:10])},
		{"proposal body garbage", wrap(types.FrameProposal, bytes.Repeat([]byte{0xAB}, 300))},
		{"vote bad signature", flipLast(goodV)},
		{"proposal bad signature", flipLast(goodP)},
		{"vote sender index 4", voteFrame(t, 2, types.Vote{Kind: types.KindPrevote, Height: hh, Value: val, Validator: 4})},
		{"proposal sender index 9", proposalFrame(t, 1, types.Proposal{Height: hh, ValidRound: types.NoRound, Value: b.Hash(), Validator: 9}, b)},
		{"vote signed for another chain ID", other(types.VoteMsg{ChainID: "other", Vote: svOther}, types.FrameVote)},
		{"proposal signed for another chain ID", other(types.ProposalMsg{ChainID: "other", Proposal: spOther, Block: b}, types.FrameProposal)},
		{"prevote signature on a precommit (T-03)", other(types.VoteMsg{ChainID: chainID, Vote: svReuse}, types.FrameVote)},
		{"precommit signature on a prevote (T-03)", other(types.VoteMsg{ChainID: chainID, Vote: svReuse2}, types.FrameVote)},
		{"proposal frame with prevote sign bytes (T-03)", wrap(types.FrameProposal, sbVote, blockEnc, sigV[:])},
		{"proposal frame with precommit sign bytes (T-03)", wrap(types.FrameProposal, sbVote2, blockEnc, sigV2[:])},
		{"vote frame with proposal sign bytes (T-03)", wrap(types.FrameVote, sbProp, sigP[:])},
		{"hash(block) != Value (T-33)", proposalFrame(t, 1, types.Proposal{Height: hh, ValidRound: types.NoRound, Value: types.Hash{7}, Validator: 1}, b)},
		{"block height != H", proposalFrame(t, 1, types.Proposal{Height: hh, ValidRound: types.NoRound, Value: wrongBlock.Hash(), Validator: 1}, wrongBlock)},
	}
}

func TestAC04_BadFramesGiveNothingAndGoodFrameStillPasses(t *testing.T) {
	tc := buildChain(t, 5)
	r := newRig(t, nil)
	if err := r.store.Append(tc.blocks[0], tc.commits[0]); err != nil { // current height h = 2
		t.Fatal(err)
	}
	const h = types.Height(2)
	good := vote(t, 2, types.KindPrevote, h, 0, types.ValueOf(tc.hash(h)))
	var bad []namedFrame
	for hh := h; hh <= h+2; hh++ {
		for _, nf := range badFrames(t, tc, hh) {
			nf.name = fmt.Sprintf("height %d: %s", hh, nf.name)
			bad = append(bad, nf)
		}
	}
	if len(bad) < 3*20 {
		t.Fatalf("only %d bad frames", len(bad))
	}
	for _, nf := range bad {
		discards, buffered := r.n.SyncDiscards(), len(r.n.future)
		if err := r.n.OnMessage(Unknown, 1, nf.frame); err != nil {
			t.Fatalf("%s: %v", nf.name, err)
		}
		if len(r.core.inputs) != 0 || len(r.n.future) != buffered || r.n.SyncDiscards() != discards || r.n.Err() != nil {
			t.Errorf("%s: core inputs %d, buffer %d -> %d, discards %d -> %d, err %v", nf.name,
				len(r.core.inputs), buffered, len(r.n.future), discards, r.n.SyncDiscards(), r.n.Err())
		}
		r.core.inputs = nil
		if err := r.n.OnMessage(Unknown, 1, good); err != nil {
			t.Fatal(err)
		}
		if len(r.core.inputs) != 1 {
			t.Fatalf("%s: the valid frame after it gave %d core inputs, want 1", nf.name, len(r.core.inputs))
		}
		if _, ok := r.core.inputs[0].(consensus.VoteIn); !ok {
			t.Fatalf("%s: valid frame gave %T", nf.name, r.core.inputs[0])
		}
		r.core.inputs = nil
	}

	// Controls: the valid frames of h+1 and h+2 are seen by the same instruments.
	r.n.OnMessage(Unknown, 1, vote(t, 2, types.KindPrevote, h+1, 0, types.ValueOf(tc.hash(h+1))))
	r.n.OnMessage(Unknown, 1, vote(t, 2, types.KindPrevote, h+2, 0, types.ValueOf(tc.hash(h+2))))
	if len(r.n.future) != 1 || r.n.SyncDiscards() != 1 || len(r.core.inputs) != 0 {
		t.Errorf("control: buffer %d, discards %d, core inputs %d", len(r.n.future), r.n.SyncDiscards(), len(r.core.inputs))
	}
}

// ---- AC-05 -------------------------------------------------------------------

func TestAC05_UnhandledTypesGiveNoInputAndLogMalformedBodies(t *testing.T) {
	tc := buildChain(t, 2)
	r := newRig(t, nil)
	lg := &capLog{}
	r.n.d.Log = slog.New(lg)
	hello := func(id string) []byte {
		body, err := types.Hello{ChainID: id}.Encode()
		if err != nil {
			t.Fatal(err)
		}
		return mustFrame(t, types.FrameHello, body)
	}
	u32 := func(v uint32) []byte { return be32(v) }
	u64 := func(v uint64) []byte { return append(be32(uint32(v>>32)), be32(uint32(v))...) }
	resp := func(h uint64, found byte, parts ...[]byte) []byte {
		return mustFrame(t, types.FrameBlockResponse, bytes.Join(append([][]byte{u64(h), {found}}, parts...), nil))
	}
	b1, c1 := mustBytes(tc.blocks[0].Encode()), mustBytes(tc.commits[0].Encode())
	b2, c2 := mustBytes(tc.blocks[1].Encode()), mustBytes(tc.commits[1].Encode())
	tx := func(b []byte) []byte { return mustFrame(t, types.FrameTx, b) }
	req := func(b []byte) []byte { return mustFrame(t, types.FrameBlockRequest, b) }

	valid := []namedFrame{
		{"tx", tx(append(u32(3), 'a', 'b', 'c'))},
		{"block request", req(u64(7))},
		{"block request height 0", req(u64(0))},
		{"block response found 0", resp(9, 0)},
		{"block response found 1", resp(1, 1, b1, c1)},
		{"hello", hello(chainID)},
		{"hello of another chain", hello("other")},
	}
	malformed := []namedFrame{
		{"tx empty body", tx(nil)},
		{"tx len 0", tx(u32(0))},
		{"tx len above body", tx(append(u32(3), 1, 2))},
		{"tx len below body", tx(append(u32(1), 1, 2))},
		{"tx len 2^32-1", tx(append(u32(0xFFFFFFFF), 1))},
		{"request 0 bytes", req(nil)},
		{"request 7 bytes", req(make([]byte, 7))},
		{"request 9 bytes", req(make([]byte, 9))},
		{"request 16 bytes", req(make([]byte, 16))},
		{"response found 2", resp(2, 2)},
		{"response found 0 with a trailing byte", resp(2, 0, []byte{0})},
		{"response block height differs", resp(1, 1, b2, c1)},
		{"response commit height differs", resp(1, 1, b1, c2)},
		{"response truncated block", resp(1, 1, b1[:30])},
		{"response truncated commit", resp(1, 1, b1, c1[:len(c1)-1])},
		{"response byte after commit", resp(1, 1, b1, c1, []byte{0})},
		{"hello chain ID length 0", mustFrame(t, types.FrameHello, append([]byte{0, 0}, make([]byte, 32)...))},
		{"hello truncated", mustFrame(t, types.FrameHello, []byte{0, 4, 'a'})},
		{"hello trailing byte", mustFrame(t, types.FrameHello, append(mustBytes(types.Hello{ChainID: chainID}.Encode()), 0))},
	}
	for _, nf := range valid {
		lg.recs = nil
		if err := r.n.OnMessage(Unknown, 1, nf.frame); err != nil {
			t.Fatalf("%s: %v", nf.name, err)
		}
		if got := lg.invalid(); len(got) != 0 {
			t.Errorf("valid %s: invalid_message events %v", nf.name, got)
		}
	}
	for _, nf := range malformed {
		lg.recs = nil
		if err := r.n.OnMessage(Unknown, 1, nf.frame); err != nil {
			t.Fatalf("%s: %v", nf.name, err)
		}
		if got := lg.invalid(); len(got) != 1 || got[0] == "" {
			t.Errorf("malformed %s: invalid_message reasons %q, want exactly one with a reason", nf.name, got)
		}
	}
	if len(r.core.inputs) != 0 || len(r.n.future) != 0 || r.n.SyncDiscards() != 0 || r.n.Height() != 0 || r.n.Err() != nil {
		t.Errorf("state changed: inputs %d, buffer %d, discards %d, height %d, err %v",
			len(r.core.inputs), len(r.n.future), r.n.SyncDiscards(), r.n.Height(), r.n.Err())
	}
}

func mustFrame(t testing.TB, typ types.FrameType, body []byte) []byte {
	t.Helper()
	f, err := types.EncodeFrame(typ, body)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func be32(v uint32) []byte { return []byte{byte(v >> 24), byte(v >> 16), byte(v >> 8), byte(v)} }

func mustBytes(b []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return b
}

// ---- AC-06 -------------------------------------------------------------------

// scriptStep is a frame, or the delivery of the last scheduled timer event.
type scriptStep struct {
	frame []byte
	timer bool
}

// foreignKey makes the frame again with the same fields, signed with a key that
// is not in the validator set.
func foreignKey(t *testing.T, f []byte) []byte {
	t.Helper()
	typ, body, err := types.DecodeFrame(f)
	if err != nil {
		t.Fatal(err)
	}
	k := key(99)
	switch typ {
	case types.FrameVote:
		m, err := types.DecodeVote(body)
		if err != nil {
			t.Fatal(err)
		}
		m.Vote.Sig = types.Sign(k, mustBytes(m.Vote.Vote.SignBytes(m.ChainID)))
		return frame(t, typ, m)
	default:
		m, err := types.DecodeProposal(body)
		if err != nil {
			t.Fatal(err)
		}
		m.Proposal.Sig = types.Sign(k, mustBytes(m.Proposal.Proposal.SignBytes(m.ChainID)))
		return frame(t, typ, m)
	}
}

type trace struct {
	calls  []call
	frames [][]byte
	blocks []types.Block
	commit []types.Commit
	height types.Height
}

func runScript(t *testing.T, tc *testChain, script []scriptStep) trace {
	t.Helper()
	r := newRealRig(t, 0, 4)
	if err := r.n.Start(); err != nil {
		t.Fatal(err)
	}
	for _, s := range script {
		switch {
		case s.timer:
			if len(r.tm.evs) == 0 {
				t.Fatal("no timer event")
			}
			if err := r.n.OnTimer(r.tm.evs[len(r.tm.evs)-1]); err != nil {
				t.Fatal(err)
			}
		default:
			r.send(t, s.frame)
		}
	}
	tr := trace{calls: r.rec.calls, frames: r.net.frames, height: r.n.Height()}
	for h := types.Height(1); h <= tr.height; h++ {
		b, c, _ := r.store.Load(h)
		tr.blocks, tr.commit = append(tr.blocks, b), append(tr.commit, c)
	}
	return tr
}

func TestAC06_BadSignaturesDoNotChangeTheState(t *testing.T) {
	tc := buildChain(t, 2)
	v1, v2 := types.ValueOf(tc.hash(1)), types.ValueOf(tc.hash(2))
	valid := []scriptStep{ // node 0 proposes height 1 itself
		{frame: vote(t, 1, types.KindPrevote, 1, 0, v1)}, {frame: vote(t, 2, types.KindPrevote, 1, 0, v1)},
		{frame: vote(t, 1, types.KindPrecommit, 1, 0, v1)}, {frame: vote(t, 2, types.KindPrecommit, 1, 0, v1)},
		{frame: prop(t, 1, 0, tc.blocks[1])},
		{timer: true}, // timeoutPropose of height 2 after the prevote: no effect (Algorithm 1 line 58); before the proposal it gives a nil prevote (line 59)
		{frame: vote(t, 2, types.KindPrevote, 2, 0, v2)}, {frame: vote(t, 3, types.KindPrevote, 2, 0, v2)},
		{frame: vote(t, 2, types.KindPrecommit, 2, 0, v2)}, {frame: vote(t, 3, types.KindPrecommit, 2, 0, v2)},
	}
	var withBad []scriptStep
	nbad := 0
	for _, s := range valid {
		if s.timer {
			withBad = append(withBad, s)
			continue
		}
		flipped := append([]byte(nil), s.frame...)
		flipped[len(flipped)-1] ^= 1 // one signature bit
		bad := []scriptStep{{frame: flipped}, {frame: foreignKey(t, s.frame)}}
		withBad = append(append(append(withBad, bad...), s), bad...)
		nbad += 2 * len(bad)
	}
	a, b := runScript(t, tc, valid), runScript(t, tc, withBad)
	if a.height != 2 {
		t.Fatalf("run A committed height %d, want 2", a.height)
	}
	if nbad != 4*(len(valid)-1) {
		t.Fatalf("bad frames %d", nbad)
	}
	if len(a.calls) != len(b.calls) {
		t.Fatalf("core inputs: run A %d, run B %d", len(a.calls), len(b.calls))
	}
	for i := range a.calls {
		if !reflect.DeepEqual(a.calls[i], b.calls[i]) {
			t.Fatalf("core call %d differs:\n A %+v\n B %+v", i, a.calls[i], b.calls[i])
		}
	}
	if !reflect.DeepEqual(a.frames, b.frames) || !reflect.DeepEqual(a.blocks, b.blocks) || !reflect.DeepEqual(a.commit, b.commit) || a.height != b.height {
		t.Errorf("sent frames or committed blocks differ between run A and run B")
	}
	// The own actions of run A: a prevote and a precommit for each height, and
	// the decisions, so that the comparison is not empty.
	var sends, decides int
	for _, c := range a.calls {
		for _, act := range c.Out {
			switch act.(type) {
			case consensus.SendVote, consensus.SendProposal:
				sends++
			case consensus.Decide:
				decides++
			}
		}
	}
	if sends < 5 || decides != 2 {
		t.Errorf("run A has %d sends and %d decisions", sends, decides)
	}
}

// ---- AC-07 -------------------------------------------------------------------

func TestAC07_SingleBitFlipsGiveNoInput(t *testing.T) {
	tc := buildChain(t, 2)
	const h = types.Height(2)
	checkSeeds(t, 3, func(rnd *rand.Rand) bool {
		r := newRig(t, nil)
		if err := r.store.Append(tc.blocks[0], tc.commits[0]); err != nil {
			t.Fatal(err)
		}
		hash := func() (x types.Hash) {
			for i := range x {
				x[i] = byte(rnd.Uint32())
			}
			return
		}
		blk := tc.blocks[1]
		blk.Header.StateHash = hash()
		for n := rnd.IntN(3); n > 0; n-- {
			blk.Txs = append(blk.Txs, []byte{byte(rnd.Uint32()), byte(rnd.Uint32())})
		}
		pv := types.ValidatorIndex(rnd.IntN(4))
		pf := proposalFrame(t, int(pv), types.Proposal{Height: h, Round: types.Round(rnd.IntN(50)), ValidRound: types.NoRound, Value: blk.Hash(), Validator: pv}, blk)
		val := types.ValueOf(hash())
		if rnd.IntN(3) == 0 {
			val = types.Value{}
		}
		vv := types.ValidatorIndex(rnd.IntN(4))
		vf := voteFrame(t, int(vv), types.Vote{Kind: types.KindPrevote + types.Kind(rnd.IntN(2)), Height: h, Round: types.Round(rnd.IntN(50)), Value: val, Validator: vv})

		pSB := len(mustBytes(types.Proposal{Height: h, ValidRound: types.NoRound, Value: blk.Hash(), Validator: pv}.SignBytes(chainID)))
		vSB := len(vf) - 5 - 64
		hdrLen := 16 + 2 + len(chainID) + 8 + 4*32
		cases := []struct {
			name   string
			f      []byte
			ranges [][2]int // byte ranges whose bits are flipped
		}{
			{"proposal", pf, [][2]int{{0, 5}, {5, 5 + pSB}, {5 + pSB, 5 + pSB + hdrLen}, {len(pf) - 64, len(pf)}}},
			{"vote", vf, [][2]int{{0, 5}, {5, 5 + vSB}, {len(vf) - 64, len(vf)}}},
		}
		for _, c := range cases {
			if c.name == "proposal" && !bytes.HasPrefix(c.f[5+pSB:], []byte("consensus.blk.v1")) {
				t.Fatal("the block header is not at the expected offset")
			}
			// Control: the unchanged frame reaches the core.
			r.core.inputs = nil
			if err := r.n.OnMessage(Unknown, 1, c.f); err != nil || len(r.core.inputs) != 1 {
				t.Fatalf("%s: unchanged frame: err %v, core inputs %d", c.name, err, len(r.core.inputs))
			}
			r.core.inputs = nil
			flipped := append([]byte(nil), c.f...)
			for _, rg := range c.ranges {
				for i := rg[0]; i < rg[1]; i++ {
					for bit := 0; bit < 8; bit++ {
						flipped[i] ^= 1 << bit
						if err := r.n.OnMessage(Unknown, 1, flipped); err != nil {
							t.Fatalf("%s: byte %d bit %d: %v", c.name, i, bit, err)
						}
						flipped[i] ^= 1 << bit
						if len(r.core.inputs) != 0 || len(r.n.future) != 0 || r.n.SyncDiscards() != 0 {
							t.Errorf("%s: byte %d bit %d: core inputs %d, buffer %d, discards %d", c.name, i, bit,
								len(r.core.inputs), len(r.n.future), r.n.SyncDiscards())
							return false
						}
					}
				}
			}
		}
		return true
	})
}

// ---- AC-08 -------------------------------------------------------------------

func TestAC08a_VoteOfALowerHeightGivesNoCoreInput(t *testing.T) {
	tc := buildChain(t, 2)
	r := newRealRig(t, 0, 4)
	r.commitFirst(t, tc)
	calls, discards := len(r.rec.calls), r.n.SyncDiscards()
	r.send(t, vote(t, 3, types.KindPrevote, 1, 0, types.ValueOf(tc.hash(1))))
	if len(r.rec.calls) != calls || r.n.SyncDiscards() != discards || len(r.n.future) != 0 {
		t.Errorf("core inputs %d -> %d, discards %d -> %d, buffer %d", calls, len(r.rec.calls), discards, r.n.SyncDiscards(), len(r.n.future))
	}
}

// genSequence makes a sequence of valid frames of heights 2 and 3 with one value
// for each (validator, height, round, kind) and not more than 4 rounds of
// height 3 for each validator. It uses node 0 at height 2, and the frames come
// from validators 1, 2 and 3.
func genSequence(t *testing.T, tc *testChain, rnd *rand.Rand) [][]byte {
	used := map[futureKey]bool{}
	var out [][]byte
	add := func(k futureKey, f []byte) bool {
		if used[k] {
			return false
		}
		used[k] = true
		out = append(out, f)
		return true
	}
	val := func(h types.Height) types.Value {
		switch rnd.IntN(3) {
		case 0:
			return types.Value{}
		case 1:
			return types.ValueOf(tc.hash(h))
		}
		return types.ValueOf(types.Hash{byte(rnd.Uint32()), 1})
	}
	if rnd.IntN(2) == 0 { // the full decision of height 2, so that the buffer replays
		v := types.ValueOf(tc.hash(2))
		add(futureKey{2, 0, types.KindProposal, 1}, prop(t, 1, 0, tc.blocks[1]))
		for _, from := range []int{2, 3} {
			add(futureKey{2, 0, types.KindPrevote, types.ValidatorIndex(from)}, vote(t, from, types.KindPrevote, 2, 0, v))
			add(futureKey{2, 0, types.KindPrecommit, types.ValidatorIndex(from)}, vote(t, from, types.KindPrecommit, 2, 0, v))
		}
	}
	for n := 4 + rnd.IntN(12); n > 0; n-- {
		h := types.Height(2 + rnd.IntN(2))
		from := 1 + rnd.IntN(3)
		round := types.Round(rnd.IntN(4))
		if h == 2 {
			round = types.Round(rnd.IntN(6))
		}
		kind := types.KindPrevote + types.Kind(rnd.IntN(2))
		add(futureKey{h, round, kind, types.ValidatorIndex(from)}, vote(t, from, kind, h, round, val(h)))
	}
	for n := rnd.IntN(3); n > 0; n-- { // proposals of the proposer of (h, round), not node 0
		h := types.Height(2 + rnd.IntN(2))
		round := types.Round(rnd.IntN(4))
		if p := consensus.Proposer(validators(4), h, round); p != 0 {
			add(futureKey{h, round, types.KindProposal, p}, prop(t, int(p), round, tc.blocks[h-1]))
		}
	}
	rnd.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}

// withCopies copies some frames to later positions.
func withCopies(rnd *rand.Rand, seq [][]byte) ([][]byte, int) {
	out := append([][]byte(nil), seq...)
	copies := 0
	for i := 0; i < len(seq); i++ {
		if rnd.IntN(3) != 0 {
			continue
		}
		at := slices.IndexFunc(out, func(f []byte) bool { return bytes.Equal(f, seq[i]) })
		pos := at + 1 + rnd.IntN(len(out)-at)
		out = slices.Insert(out, pos, seq[i])
		copies++
	}
	return out, copies
}

type seqResult struct {
	calls     []call
	height    types.Height
	discards  uint64
	buffer    map[futureKey]consensus.Input
	committed []types.Hash
}

func runSequence(t *testing.T, tc *testChain, seq [][]byte) seqResult {
	r := newRealRig(t, 0, 4)
	r.commitFirst(t, tc)
	base := len(r.rec.calls)
	for _, f := range seq {
		r.send(t, f)
	}
	res := seqResult{calls: r.rec.calls[base:], height: r.n.Height(), discards: r.n.SyncDiscards(), buffer: r.n.future}
	for h := types.Height(1); h <= res.height; h++ {
		b, _, _ := r.store.Load(h)
		res.committed = append(res.committed, b.Hash())
	}
	return res
}

func TestAC08b_DuplicatesGiveTheSameActions(t *testing.T) {
	tc := buildChain(t, 3)
	var withCopy, committed int
	checkSeeds(t, 40, func(rnd *rand.Rand) bool {
		seq := genSequence(t, tc, rnd)
		dup, n := withCopies(rnd, seq)
		withCopy += n
		a, b := runSequence(t, tc, seq), runSequence(t, tc, dup)
		if a.height == 2 {
			committed++
		}
		var actA, actB [][]consensus.Action
		for _, c := range a.calls {
			actA = append(actA, c.Out)
		}
		for _, c := range b.calls {
			actB = append(actB, c.Out)
		}
		// The inputs differ by the copies at most when they go to the core; the
		// actions, the committed blocks and the buffer do not.
		noEmpty := func(in [][]consensus.Action) (out [][]consensus.Action) {
			for _, o := range in {
				if len(o) > 0 {
					out = append(out, o)
				}
			}
			return out
		}
		if !reflect.DeepEqual(noEmpty(actA), noEmpty(actB)) || a.height != b.height ||
			!reflect.DeepEqual(a.committed, b.committed) || !reflect.DeepEqual(a.buffer, b.buffer) || a.discards != b.discards {
			t.Logf("sequence of %d frames, %d copies: actions %d/%d, height %d/%d, buffer %d/%d, discards %d/%d",
				len(seq), n, len(noEmpty(actA)), len(noEmpty(actB)), a.height, b.height, len(a.buffer), len(b.buffer), a.discards, b.discards)
			return false
		}
		return true
	})
	if withCopy == 0 || committed == 0 {
		t.Errorf("the property was vacuous: %d copies, %d runs that commit height 2", withCopy, committed)
	}
}

// ---- AC-09 -------------------------------------------------------------------

type replayKey struct {
	round types.Round
	kind  types.Kind
	val   types.ValidatorIndex
}

// finishHeight1 lets node 0 commit height 1 and checks the replay: the core
// gets StartHeight{2}, then the buffered messages in the order (round, kind,
// validator index); the node height is 1 and all later actions are for height 2.
func finishHeight1(t *testing.T, r *rrig, tc *testChain, want []replayKey) {
	t.Helper()
	for _, f := range firstHeightFrames(t, tc) {
		r.send(t, f)
	}
	if r.n.Height() != 1 {
		t.Fatalf("node height %d, want 1", r.n.Height())
	}
	at := slices.IndexFunc(r.rec.calls, func(c call) bool { return c.In == consensus.StartHeight{H: 2} })
	if at < 0 {
		t.Fatal("the core got no StartHeight{2}")
	}
	if len(r.rec.calls) < at+1+len(want) {
		t.Fatalf("only %d inputs after StartHeight{2}, want %d replayed", len(r.rec.calls)-at-1, len(want))
	}
	for i, w := range want {
		v, ok := r.rec.calls[at+1+i].In.(consensus.VoteIn)
		if !ok || (replayKey{v.Vote.Vote.Round, v.Vote.Vote.Kind, v.Vote.Vote.Validator}) != w {
			t.Errorf("replayed input %d: %+v, want %+v", i, r.rec.calls[at+1+i].In, w)
		}
	}
	later := 0
	for _, c := range r.rec.calls[at:] {
		for _, a := range c.Out {
			later++
			if actionHeight(a) != 2 {
				t.Errorf("action %+v after the commit of height 1 is not for height 2", a)
			}
		}
	}
	if later == 0 {
		t.Error("no action after the commit of height 1")
	}
	if len(r.n.future) != 0 {
		t.Errorf("buffer holds %d entries after the replay", len(r.n.future))
	}
}

func TestAC09a_TwoValuesForOneSlotKeepOne(t *testing.T) {
	tc := buildChain(t, 2)
	r := newRealRig(t, 0, 4)
	if err := r.n.Start(); err != nil {
		t.Fatal(err)
	}
	r.send(t, vote(t, 2, types.KindPrevote, 2, 0, types.ValueOf(tc.hash(2))))
	r.send(t, vote(t, 2, types.KindPrevote, 2, 0, types.ValueOf(types.Hash{9})))
	if len(r.n.future) != 1 {
		t.Fatalf("buffer holds %d entries, want 1", len(r.n.future))
	}
	finishHeight1(t, r, tc, []replayKey{{0, types.KindPrevote, 2}})
}

func TestAC09b_BufferKeepsTheFourLowestRounds(t *testing.T) {
	tc := buildChain(t, 2)
	r := newRealRig(t, 0, 4)
	if err := r.n.Start(); err != nil {
		t.Fatal(err)
	}
	for _, round := range []types.Round{5, 4, 3, 2, 1, 0} {
		r.send(t, vote(t, 2, types.KindPrevote, 2, round, types.ValueOf(tc.hash(2))))
	}
	got := map[types.Round]bool{}
	for k := range r.n.future {
		if k.validator == 2 {
			got[k.round] = true
		}
	}
	if !reflect.DeepEqual(got, map[types.Round]bool{0: true, 1: true, 2: true, 3: true}) {
		t.Fatalf("buffered rounds %v, want 0..3", got)
	}
	finishHeight1(t, r, tc, []replayKey{{0, types.KindPrevote, 2}, {1, types.KindPrevote, 2}, {2, types.KindPrevote, 2}, {3, types.KindPrevote, 2}})
}

func TestAC09c_VoteOfAFarHeightIsCountedOnly(t *testing.T) {
	tc := buildChain(t, 2)
	r := newRealRig(t, 0, 4)
	if err := r.n.Start(); err != nil {
		t.Fatal(err)
	}
	calls, discards := len(r.rec.calls), r.n.SyncDiscards()
	r.send(t, vote(t, 2, types.KindPrevote, 1+1_000_000_000, 0, types.ValueOf(tc.hash(2))))
	if len(r.rec.calls) != calls || len(r.n.future) != 0 || r.n.SyncDiscards() != discards+1 {
		t.Errorf("core inputs %d -> %d, buffer %d, discards %d -> %d", calls, len(r.rec.calls), len(r.n.future), discards, r.n.SyncDiscards())
	}
	finishHeight1(t, r, tc, nil)
}

// The replay order holds for votes that arrive in another order, from several
// validators, in both kinds.
func TestAC09d_ReplayOrderIsRoundKindValidator(t *testing.T) {
	tc := buildChain(t, 2)
	r := newRealRig(t, 0, 4)
	if err := r.n.Start(); err != nil {
		t.Fatal(err)
	}
	v := types.ValueOf(tc.hash(2))
	var want []replayKey
	for round := types.Round(0); round < 2; round++ {
		for _, kind := range []types.Kind{types.KindPrevote, types.KindPrecommit} {
			for from := 1; from <= 3; from++ {
				want = append(want, replayKey{round, kind, types.ValidatorIndex(from)})
			}
		}
	}
	arrival := slices.Clone(want)
	rand.New(rand.NewPCG(1, 2)).Shuffle(len(arrival), func(i, j int) { arrival[i], arrival[j] = arrival[j], arrival[i] })
	if slices.Equal(arrival, want) {
		t.Fatal("arrival order equals the replay order")
	}
	for _, k := range arrival {
		r.send(t, vote(t, int(k.val), k.kind, 2, k.round, v))
	}
	finishHeight1(t, r, tc, want)
}

// ---- AC-10 -------------------------------------------------------------------

func TestAC10_ProposalFromANonProposerReachesTheCoreAndGivesNoAction(t *testing.T) {
	tc := buildChain(t, 1)
	b := tc.blocks[0] // valid for node 2 at height 1; proposer(1, 0) = 0
	if consensus.Proposer(validators(4), 1, 0) != 0 {
		t.Fatal("proposer(1, 0) is not validator 0")
	}
	run := func(from int) *rrig {
		r := newRealRig(t, 2, 4)
		if err := r.n.Start(); err != nil {
			t.Fatal(err)
		}
		r.send(t, prop(t, from, 0, b))
		return r
	}
	// proposalCall is the call of the core for the ProposalIn.
	proposalCall := func(r *rrig) call {
		i := slices.IndexFunc(r.rec.calls, func(c call) bool { _, ok := c.In.(consensus.ProposalIn); return ok })
		if i < 0 {
			t.Fatal("the core got no ProposalIn")
		}
		return r.rec.calls[i]
	}

	r := run(3) // (a) validator 3 is not the proposer
	if in := proposalCall(r).In.(consensus.ProposalIn); in.Proposal.Proposal.Validator != 3 {
		t.Fatalf("the core got %+v, want the ProposalIn of validator 3", in)
	}
	if out := proposalCall(r).Out; len(out) != 0 || len(r.net.frames) != 0 || len(r.rec.calls) != 2 {
		t.Errorf("non-proposer proposal gave actions %+v, %d frames, %d core inputs", out, len(r.net.frames), len(r.rec.calls))
	}

	r = run(0) // (b) control: the proposer
	var prevote *consensus.SendVote
	for _, a := range proposalCall(r).Out {
		if sv, ok := a.(consensus.SendVote); ok {
			prevote = &sv
		}
	}
	if prevote == nil || prevote.Vote.Kind != types.KindPrevote || prevote.Vote.Value != types.ValueOf(b.Hash()) || len(r.net.frames) != 1 {
		t.Errorf("control: actions %+v, frames %d, want a prevote for the value", proposalCall(r).Out, len(r.net.frames))
	}
}
