package node

// Tests of the node part of block sync (task block-sync, AC-01 .. AC-08). The
// expected values come from C2 §Sync, C4 r14, C10 and the goal (A-01 .. A-07),
// not from the code under test. n = 4 and self = 0, unless a test says other.

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/app"
	"github.com/adverax/consensus/internal/chain"
	"github.com/adverax/consensus/internal/consensus"
	"github.com/adverax/consensus/internal/types"
	"github.com/adverax/consensus/internal/wal"
)

// ---- helpers ----------------------------------------------------------------

type sentFrame struct {
	to    types.ValidatorIndex
	frame []byte
}

type replyFrame struct {
	conn  ConnID
	frame []byte
}

// syncNet records Send, Broadcast and Reply.
type syncNet struct {
	sends   []sentFrame
	bcasts  [][]byte
	replies []replyFrame
}

func (f *syncNet) Send(to types.ValidatorIndex, fr []byte) {
	f.sends = append(f.sends, sentFrame{to, fr})
}
func (f *syncNet) Broadcast(fr []byte)       { f.bcasts = append(f.bcasts, fr) }
func (f *syncNet) Reply(c ConnID, fr []byte) { f.replies = append(f.replies, replyFrame{c, fr}) }

// countApp counts the Apply calls (heights, in order).
type countApp struct {
	app.Stub
	applied []types.Height
}

func (a *countApp) Apply(b types.Block) error {
	a.applied = append(a.applied, b.Header.Height)
	return a.Stub.Apply(b)
}

// countStore counts the Append calls (heights, in order).
type countStore struct {
	*wal.MemBlocks
	appended []types.Height
}

func (s *countStore) Append(b types.Block, c types.Commit) error {
	s.appended = append(s.appended, b.Header.Height)
	return s.MemBlocks.Append(b, c)
}

// failLoad is a block store whose Load fails.
type failLoad struct{ *wal.MemBlocks }

func (failLoad) Load(types.Height) (types.Block, types.Commit, error) {
	return types.Block{}, types.Commit{}, errors.New("disk read error")
}

type syncRig struct {
	t        *testing.T
	n        *Node
	core     *recorder
	net      *syncNet
	tm       *fakeTimers
	store    *countStore
	app      *countApp
	log      *capLog
	answered int // the number of net.sends that answer() handled
}

// newSyncRig makes a node with self = 0 and nval validators, the test-double
// core and an empty store.
func newSyncRig(t *testing.T, nval int) *syncRig {
	t.Helper()
	vs := validators(nval)
	gen, err := types.GenesisHash(chainID, vs)
	if err != nil {
		t.Fatal(err)
	}
	r := &syncRig{t: t, core: &recorder{}, net: &syncNet{}, tm: &fakeTimers{}, app: &countApp{}, log: &capLog{},
		store: &countStore{MemBlocks: &wal.MemBlocks{MemStore: chain.NewMemStore(gen)}}}
	r.n = New(Config{ChainID: chainID, Self: 0, BufferRounds: 4, Validators: vs, Consensus: consensus.Config{ProposeBase: time.Second}},
		Deps{Net: r.net, Timers: r.tm, Clock: fixedClock{}, WAL: wal.NewMem(), Store: r.store, App: r.app, Signer: signer{key(0)}, Log: slog.New(r.log)})
	r.n.core = r.core
	return r
}

// withChain stores blocks 1..upto of tc (no counting).
func (r *syncRig) withChain(tc *testChain, upto int) {
	r.t.Helper()
	for i := 0; i < upto; i++ {
		if err := r.store.MemBlocks.Append(tc.blocks[i], tc.commits[i]); err != nil {
			r.t.Fatal(err)
		}
	}
}

// lines returns the attributes of the log lines of one event, as text.
func (c *capLog) lines(event string) []map[string]string {
	var out []map[string]string
	for _, rec := range c.recs {
		m := map[string]string{}
		rec.Attrs(func(a slog.Attr) bool { m[a.Key] = fmt.Sprint(a.Value.Any()); return true })
		if m["event"] == event {
			out = append(out, m)
		}
	}
	return out
}

func (r *syncRig) msg(from Peer, conn ConnID, frame []byte) {
	r.t.Helper()
	if err := r.n.OnMessage(from, conn, frame); err != nil {
		r.t.Fatal(err)
	}
}

func (r *syncRig) timer(ev TimerEvent) {
	r.t.Helper()
	if err := r.n.OnTimer(ev); err != nil {
		r.t.Fatal(err)
	}
}

type request struct {
	to types.ValidatorIndex
	h  types.Height
}

// requests lists the BlockRequest frames that the node sent with Send.
func (r *syncRig) requests() []request {
	var out []request
	for _, s := range r.net.sends {
		typ, body, err := types.DecodeFrame(s.frame)
		if err != nil || typ != types.FrameBlockRequest {
			r.t.Fatalf("Send of a frame that is not a BlockRequest: %v %v", typ, err)
		}
		m, err := types.DecodeBlockRequest(body)
		if err != nil {
			r.t.Fatal(err)
		}
		out = append(out, request{s.to, m.Height})
	}
	return out
}

func evsOf[T TimerEvent](r *syncRig) []T {
	var out []T
	for _, ev := range r.tm.evs {
		if e, ok := ev.(T); ok {
			out = append(out, e)
		}
	}
	return out
}

// timeoutOfOutstanding is the latest request timeout event.
func (r *syncRig) timeoutOfOutstanding() SyncRequestTimeout {
	r.t.Helper()
	ts := evsOf[SyncRequestTimeout](r)
	if len(ts) == 0 {
		r.t.Fatal("no request timeout scheduled")
	}
	return ts[len(ts)-1]
}

func respFrame(t testing.TB, m types.BlockResponseMsg) []byte {
	t.Helper()
	body, err := m.Encode()
	if err != nil {
		t.Fatal(err)
	}
	return mustFrame(t, types.FrameBlockResponse, body)
}

func reqFrame(t testing.TB, h types.Height) []byte {
	t.Helper()
	body, _ := types.BlockRequestMsg{Height: h}.Encode()
	return mustFrame(t, types.FrameBlockRequest, body)
}

func (tc *testChain) response(h types.Height) types.BlockResponseMsg {
	return types.BlockResponseMsg{Height: h, Found: true, Block: tc.blocks[h-1], Commit: tc.commits[h-1]}
}

// respond gives a response from peer on a connection of the test.
func (r *syncRig) respond(from int, m types.BlockResponseMsg) {
	r.t.Helper()
	r.msg(Peer(from), 77, respFrame(r.t, m))
}

// answer answers each request that the node sends, until it sends no more.
func (r *syncRig) answer(f func(peer types.ValidatorIndex, h types.Height) types.BlockResponseMsg) {
	r.t.Helper()
	for i := 0; i < 200; i++ {
		reqs := r.requests()
		if r.answered >= len(reqs) {
			return
		}
		q := reqs[r.answered]
		r.answered++
		r.respond(int(q.to), f(q.to, q.h))
	}
	r.t.Fatal("answer loop does not end")
}

func notFound(h types.Height) types.BlockResponseMsg { return types.BlockResponseMsg{Height: h} }

// farVote is a valid vote of validator from at height h (round 0).
func farVote(t *testing.T, from int, h types.Height) []byte {
	return vote(t, from, types.KindPrevote, h, 0, types.ValueOf(types.Hash{1}))
}

// startA starts an attempt of trigger (a) by validator from (outstanding request
// to from for height 1).
func (r *syncRig) startA(from int) {
	r.t.Helper()
	r.msg(Unknown, 1, farVote(r.t, from, 3))
	if got := r.requests(); len(got) != 1 || got[0] != (request{types.ValidatorIndex(from), 1}) {
		r.t.Fatalf("requests %v, want one to %d for height 1", got, from)
	}
}

// decide gives the core double a Decide of height h and runs it.
func (r *syncRig) decide(tc *testChain, h types.Height) {
	r.t.Helper()
	r.core.actions = []consensus.Action{consensus.Decide{H: h, R: 0, Block: tc.blocks[h-1], Commit: tc.commits[h-1]}}
	r.timer(ConsensusTimeout{In: consensus.TimeoutIn{H: h, R: 0, Step: consensus.StepPropose}})
}

// ---- AC-01 -------------------------------------------------------------------

func TestSyncAC01_BlockRequestIsAnsweredWithReply(t *testing.T) {
	tc := buildChain(t, 3)
	r := newSyncRig(t, 4)
	r.withChain(tc, 3)
	state := r.app.StateHash()
	body := func(rf replyFrame) (types.BlockResponseMsg, int) {
		typ, b, err := types.DecodeFrame(rf.frame)
		if err != nil || typ != types.FrameBlockResponse {
			t.Fatalf("reply is not a BlockResponse frame: %v %v", typ, err)
		}
		m, err := types.DecodeBlockResponse(b)
		if err != nil {
			t.Fatal(err)
		}
		return m, len(b)
	}
	noEffect := func(what string) {
		t.Helper()
		if len(r.net.sends) != 0 || len(r.net.bcasts) != 0 || len(r.core.inputs) != 0 || len(r.tm.evs) != 0 ||
			len(r.n.future) != 0 || r.n.Height() != 3 || r.app.StateHash() != state || len(r.store.appended) != 0 {
			t.Errorf("%s: sends %d, broadcasts %d, core inputs %d, timers %d, buffer %d, height %d", what,
				len(r.net.sends), len(r.net.bcasts), len(r.core.inputs), len(r.tm.evs), len(r.n.future), r.n.Height())
		}
	}
	// (a) stored heights on an inbound connection.
	for _, x := range []types.Height{1, 3} {
		before := len(r.net.replies)
		r.msg(Unknown, 11, reqFrame(t, x))
		if len(r.net.replies) != before+1 || r.net.replies[before].conn != 11 {
			t.Fatalf("(a) x=%d: replies %+v, want one more on conn 11", x, r.net.replies)
		}
		m, _ := body(r.net.replies[before])
		wantB, _ := tc.blocks[x-1].Encode()
		gotB, _ := m.Block.Encode()
		wantC, _ := tc.commits[x-1].Encode()
		gotC, _ := m.Commit.Encode()
		if !m.Found || m.Height != x || !bytes.Equal(wantB, gotB) || !bytes.Equal(wantC, gotC) {
			t.Errorf("(a) x=%d: found %v height %d, block or commit differs from the stored one", x, m.Found, m.Height)
		}
		noEffect("(a)")
	}
	// (b) heights that the store does not hold.
	for _, x := range []types.Height{0, 4, 1<<64 - 1} {
		before := len(r.net.replies)
		r.msg(Unknown, 12, reqFrame(t, x))
		if len(r.net.replies) != before+1 || r.net.replies[before].conn != 12 {
			t.Fatalf("(b) x=%d: replies %d, want one more on conn 12", x, len(r.net.replies))
		}
		m, n := body(r.net.replies[before])
		if m.Found || m.Height != x || n != 9 {
			t.Errorf("(b) x=%d: found %v height %d body length %d, want not found, %d, 9", x, m.Found, m.Height, n, x)
		}
		noEffect("(b)")
	}
	// (c) a request on an outbound connection.
	before := len(r.net.replies)
	r.msg(2, 13, reqFrame(t, 2))
	if len(r.net.replies) != before+1 || r.net.replies[before].conn != 13 {
		t.Fatalf("(c) replies %d, want one more on conn 13", len(r.net.replies))
	}
	if m, _ := body(r.net.replies[before]); !m.Found || m.Height != 2 {
		t.Errorf("(c) found %v height %d, want found, 2", m.Found, m.Height)
	}
	noEffect("(c)")

	// (d) a Load error stops the node and no answer goes out.
	r2 := newSyncRig(t, 4)
	r2.withChain(tc, 3)
	r2.n.d.Store = failLoad{r2.store.MemBlocks}
	err := r2.n.OnMessage(Unknown, 14, reqFrame(t, 1))
	if !errors.Is(err, ErrStopped) || !errors.Is(r2.n.Err(), ErrStopped) || len(r2.net.replies) != 0 {
		t.Errorf("(d) err %v, node err %v, replies %d, want ErrStopped and no reply", err, r2.n.Err(), len(r2.net.replies))
	}
}

// ---- AC-02 -------------------------------------------------------------------

func TestSyncAC02_TriggerAAndTheRotation(t *testing.T) {
	r := newSyncRig(t, 4)
	// (a)
	r.msg(Unknown, 1, farVote(t, 2, 3))
	if got := r.requests(); !slices.Equal(got, []request{{2, 1}}) {
		t.Fatalf("(a) requests %v, want [{2 1}]", got)
	}
	ts := evsOf[SyncRequestTimeout](r)
	if len(ts) != 1 || r.tm.delays[0] != 500*time.Millisecond || ts[0].H != 1 {
		t.Errorf("(a) request timeouts %v delays %v, want one of 500 ms for height 1", ts, r.tm.delays)
	}
	ls := r.log.lines("sync_started")
	if len(ls) != 1 || ls[0]["trigger"] != "a" || ls[0]["peer"] != "2" || ls[0]["height"] != "1" {
		t.Errorf("(a) sync_started lines %v", ls)
	}
	if len(r.core.inputs) != 0 || len(r.n.future) != 0 || r.n.SyncDiscards() != 1 {
		t.Errorf("(a) core inputs %d, buffer %d, discards %d", len(r.core.inputs), len(r.n.future), r.n.SyncDiscards())
	}
	// (b) a trigger during the attempt does nothing (it is still counted).
	r.msg(Unknown, 1, farVote(t, 3, 5))
	if len(r.requests()) != 1 || len(r.log.lines("sync_started")) != 1 || r.n.SyncDiscards() != 2 {
		t.Errorf("(b) requests %v, sync_started %d, discards %d", r.requests(), len(r.log.lines("sync_started")), r.n.SyncDiscards())
	}
	// (c) a bad signature gives no attempt.
	r = newSyncRig(t, 4)
	bad := farVote(t, 1, 3)
	bad[len(bad)-1] ^= 1
	r.msg(Unknown, 1, bad)
	if len(r.net.sends) != 0 || len(r.tm.evs) != 0 || r.n.SyncDiscards() != 0 {
		t.Errorf("(c) sends %d, timers %d, discards %d, want none", len(r.net.sends), len(r.tm.evs), r.n.SyncDiscards())
	}
	// (d) a far-future vote: one rotation, then the end.
	r = newSyncRig(t, 4)
	r.msg(Unknown, 1, farVote(t, 3, 1+1_000_000_000))
	// the first answer (found = 0 from 3), then a vote of the current height between two requests
	r.respond(3, notFound(1))
	r.answered = 1
	if got := r.requests(); !slices.Equal(got, []request{{3, 1}, {1, 1}}) {
		t.Errorf("(d) requests after the first answer %v, want [{3 1} {1 1}]", got)
	}
	r.msg(Unknown, 1, farVote(t, 1, 1))
	if len(r.core.inputs) != 1 {
		t.Errorf("(d) core inputs %d, want 1 (the vote of height 1 during the attempt)", len(r.core.inputs))
	}
	r.answer(func(_ types.ValidatorIndex, h types.Height) types.BlockResponseMsg { return notFound(h) })
	if got := r.requests(); !slices.Equal(got, []request{{3, 1}, {1, 1}, {2, 1}}) {
		t.Errorf("(d) requests %v, want [{3 1} {1 1} {2 1}]", got)
	}
	if ls := r.log.lines("sync_ended"); len(ls) != 1 || ls[0]["blocks"] != "0" {
		t.Errorf("(d) sync_ended lines %v, want one with 0 blocks", ls)
	}
	if r.n.sync.att != nil {
		t.Error("(d) the attempt still runs")
	}
}

// ---- AC-03 -------------------------------------------------------------------

func TestSyncAC03_TriggerBAndTheSyncDelayTimer(t *testing.T) {
	v2 := func(t *testing.T, from int) []byte { return farVote(t, from, 2) }
	// (a) one timer for many h+1 messages (also a duplicate).
	r := newSyncRig(t, 4)
	r.msg(Unknown, 1, v2(t, 3))
	r.msg(Unknown, 1, v2(t, 3))
	r.msg(Unknown, 1, v2(t, 1))
	ds := evsOf[SyncDelay](r)
	if len(ds) != 1 || r.tm.delays[0] != time.Second || ds[0].H != 1 {
		t.Fatalf("(a) SyncDelay timers %v delays %v, want one of 1 s for height 1", ds, r.tm.delays)
	}
	// (b) it fires: trigger (b), first peer = the signer of the first message.
	r.timer(ds[0])
	if got := r.requests(); !slices.Equal(got, []request{{3, 1}}) {
		t.Errorf("(b) requests %v, want [{3 1}]", got)
	}
	if ls := r.log.lines("sync_started"); len(ls) != 1 || ls[0]["trigger"] != "b" || ls[0]["peer"] != "3" {
		t.Errorf("(b) sync_started %v", ls)
	}

	// (c) first case: a Decide stops SyncDelay.
	tc := buildChain(t, 2)
	r = newSyncRig(t, 4)
	r.msg(Unknown, 1, v2(t, 3))
	old := evsOf[SyncDelay](r)[0]
	r.decide(tc, 1)
	r.msg(Unknown, 1, farVote(t, 3, 3))
	if ds := evsOf[SyncDelay](r); len(ds) != 2 || ds[1].H != 2 {
		t.Fatalf("(c) SyncDelay timers %v, want a new one for height 2 at once", ds)
	}
	r.timer(old)
	if len(r.net.sends) != 0 {
		t.Errorf("(c) the old SyncDelay event started a request: %v", r.requests())
	}
	// (c) second case: a sync commit stops SyncDelay.
	r = newSyncRig(t, 4)
	r.msg(Unknown, 1, v2(t, 3))
	old = evsOf[SyncDelay](r)[0]
	r.startA(2)
	r.respond(2, tc.response(1))
	if r.n.Height() != 1 {
		t.Fatalf("(c) height %d, want 1", r.n.Height())
	}
	r.msg(Unknown, 1, farVote(t, 3, 3))
	if ds := evsOf[SyncDelay](r); len(ds) != 2 || ds[1].H != 2 {
		t.Fatalf("(c) second case: SyncDelay timers %v, want a new one for height 2 at once", ds)
	}
	sends := len(r.net.sends)
	r.timer(old)
	if len(r.net.sends) != sends {
		t.Errorf("(c) second case: the old SyncDelay event started a request")
	}

	// (d) the first peer of a restart is the first message of the buffer in the
	// order (round, kind, validator), not the first arrival.
	r = newSyncRig(t, 4)
	r.msg(Unknown, 1, vote(t, 1, types.KindPrecommit, 2, 0, types.ValueOf(types.Hash{1})))
	r.msg(Unknown, 1, vote(t, 3, types.KindPrevote, 2, 0, types.ValueOf(types.Hash{1})))
	r.timer(evsOf[SyncDelay](r)[0])
	if got := r.requests(); len(got) != 1 || got[0].to != 1 {
		t.Fatalf("(d) the first request %v, want one to validator 1", got)
	}
	for range 3 {
		r.timer(r.timeoutOfOutstanding())
	}
	if len(r.log.lines("sync_ended")) != 1 {
		t.Fatalf("(d) the attempt did not end")
	}
	ds = evsOf[SyncDelay](r)
	if len(ds) != 2 {
		t.Fatalf("(d) SyncDelay timers %d, want a new one at the end of the attempt", len(ds))
	}
	n := len(r.net.sends)
	r.timer(ds[1])
	if got := r.requests()[n:]; len(got) != 1 || got[0].to != 3 {
		t.Errorf("(d) the request after the restart %v, want one to validator 3", got)
	}

	// (e) SyncDelay runs at the end of the attempt: it keeps its time and gets the
	// new first peer.
	r = newSyncRig(t, 4)
	r.msg(Unknown, 1, vote(t, 1, types.KindPrecommit, 2, 0, types.ValueOf(types.Hash{1})))
	s1 := evsOf[SyncDelay](r)[0]
	r.msg(Unknown, 1, farVote(t, 2, 3)) // trigger (a) by validator 2
	r.msg(Unknown, 1, vote(t, 3, types.KindPrevote, 2, 0, types.ValueOf(types.Hash{1})))
	r.answer(func(_ types.ValidatorIndex, h types.Height) types.BlockResponseMsg { return notFound(h) })
	if len(r.log.lines("sync_ended")) != 1 {
		t.Fatalf("(e) the attempt did not end")
	}
	if ds := evsOf[SyncDelay](r); len(ds) != 1 {
		t.Fatalf("(e) SyncDelay timers %d, want 1 (S1 keeps its time)", len(ds))
	}
	n = len(r.net.sends)
	r.timer(s1)
	if got := r.requests()[n:]; len(got) != 1 || got[0].to != 3 {
		t.Errorf("(e) the request after S1 fired %v, want one to validator 3", got)
	}
}

// ---- AC-04 -------------------------------------------------------------------

// commitWith makes a commit of height h for hash with the given entries; the
// signature of an entry is over round signRound.
type commitEntry struct {
	validator int
	signRound types.Round
}

func commitWith(t *testing.T, h types.Height, hash types.Hash, round types.Round, entries ...commitEntry) types.Commit {
	t.Helper()
	c := types.Commit{Height: h, Round: round, BlockHash: hash}
	for _, e := range entries {
		sv, err := types.SignVote(key(e.validator), chainID, types.Vote{Kind: types.KindPrecommit, Height: h, Round: e.signRound,
			Value: types.ValueOf(hash), Validator: types.ValidatorIndex(e.validator)})
		if err != nil {
			t.Fatal(err)
		}
		c.Sigs = append(c.Sigs, types.CommitSig{Validator: types.ValidatorIndex(e.validator), Sig: sv.Sig})
	}
	return c
}

// rawResponse is a BlockResponse frame for height 1 whose commit entries are
// written as given (also with a duplicate signer, which the encoder refuses).
func rawResponse(t *testing.T, b types.Block, c types.Commit) []byte {
	t.Helper()
	bb, err := b.Encode()
	if err != nil {
		t.Fatal(err)
	}
	body := binary.BigEndian.AppendUint64(nil, 1)
	body = append(append(body, 1), bb...)
	body = binary.BigEndian.AppendUint64(body, uint64(c.Height))
	body = binary.BigEndian.AppendUint32(body, uint32(c.Round))
	body = append(body, c.BlockHash[:]...)
	body = binary.BigEndian.AppendUint16(body, uint16(len(c.Sigs)))
	for _, s := range c.Sigs {
		body = binary.BigEndian.AppendUint16(body, uint16(s.Validator))
		body = append(body, s.Sig[:]...)
	}
	return mustFrame(t, types.FrameBlockResponse, body)
}

func TestSyncAC04_InvalidResponsesAreNotCommitted(t *testing.T) {
	tc := buildChain(t, 2)
	b1 := tc.blocks[0]
	h1 := b1.Hash()
	ok := []commitEntry{{1, 0}, {2, 0}, {3, 0}}

	other := b1
	other.Header.StateHash = types.Hash{0xAA}
	badPrev := b1
	badPrev.Header.PrevHash = types.Hash{0xBB}
	badState := b1
	badState.Header.StateHash = types.Hash{0xCC}
	badBody := b1
	badBody.Txs = [][]byte{[]byte("tx")} // TxsHash stays the hash of no transactions

	resp := func(b types.Block, c types.Commit) []byte {
		return respFrame(t, types.BlockResponseMsg{Height: 1, Found: true, Block: b, Commit: c})
	}
	cases := []struct {
		name  string
		frame []byte
	}{
		{"(i) 2f signatures", resp(b1, commitWith(t, 1, h1, 0, commitEntry{1, 0}, commitEntry{2, 0}))},
		{"(ii) duplicate signer", rawResponse(t, b1, func() types.Commit {
			c := commitWith(t, 1, h1, 0, ok...)
			c.Sigs = []types.CommitSig{c.Sigs[0], c.Sigs[0], c.Sigs[1]}
			return c
		}())},
		{"(iii) non-validator index", resp(b1, commitWith(t, 1, h1, 0, commitEntry{1, 0}, commitEntry{2, 0}, commitEntry{9, 0}))},
		{"(iv) two rounds", resp(b1, commitWith(t, 1, h1, 0, commitEntry{1, 0}, commitEntry{2, 0}, commitEntry{3, 1}))},
		{"(v) commit of another block", resp(b1, commitWith(t, 1, other.Hash(), 0, ok...))},
		{"(vi) height 2", respFrame(t, tc.response(2))},
		{"(vii) wrong PrevHash", resp(badPrev, commitWith(t, 1, badPrev.Hash(), 0, ok...))},
		{"(viii) wrong StateHash", resp(badState, commitWith(t, 1, badState.Hash(), 0, ok...))},
		{"(viii) body does not match the header", resp(badBody, commitWith(t, 1, badBody.Hash(), 0, ok...))},
		{"(ix) found 0", respFrame(t, notFound(1))},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newSyncRig(t, 4)
			r.startA(2)
			r.msg(2, 77, c.frame)
			if len(r.store.appended) != 0 || len(r.app.applied) != 0 || r.n.Height() != 0 {
				t.Errorf("appended %v applied %v height %d, want nothing", r.store.appended, r.app.applied, r.n.Height())
			}
			if ls := r.log.lines("sync_rejected"); len(ls) != 1 || ls[0]["peer"] != "2" {
				t.Errorf("sync_rejected lines %v, want one for peer 2", ls)
			}
			if got := r.requests(); !slices.Equal(got, []request{{2, 1}, {1, 1}}) {
				t.Errorf("requests %v, want the next request to validator 1 for height 1", got)
			}
		})
	}
	t.Run("positive control", func(t *testing.T) {
		r := newSyncRig(t, 4)
		r.startA(2)
		r.msg(2, 77, respFrame(t, tc.response(1)))
		if !slices.Equal(r.store.appended, []types.Height{1}) || !slices.Equal(r.app.applied, []types.Height{1}) || r.n.Height() != 1 {
			t.Errorf("appended %v applied %v height %d, want one of height 1", r.store.appended, r.app.applied, r.n.Height())
		}
		ls := r.log.lines("decided")
		if len(ls) != 1 || ls[0]["source"] != "sync" || ls[0]["peer"] != "2" || ls[0]["height"] != "1" || ls[0]["round"] != "0" {
			t.Errorf("decided lines %v, want one with source sync, peer 2", ls)
		}
		if got := r.requests(); !slices.Equal(got, []request{{2, 1}, {2, 2}}) {
			t.Errorf("requests %v, want the next request to validator 2 for height 2", got)
		}
	})
}

// ---- AC-05 -------------------------------------------------------------------

func TestSyncAC05_OnlyTheCurrentPeerCounts(t *testing.T) {
	tc := buildChain(t, 2)
	good := respFrame(t, tc.response(1))
	unchanged := func(r *syncRig, what string, wantReqs []request) {
		t.Helper()
		if len(r.store.appended) != 0 || r.n.Height() != 0 || len(r.log.lines("sync_rejected")) != 0 || !slices.Equal(r.requests(), wantReqs) {
			t.Errorf("%s: appended %v height %d rejected %d requests %v, want no effect", what, r.store.appended, r.n.Height(),
				len(r.log.lines("sync_rejected")), r.requests())
		}
	}
	for _, c := range []struct {
		name  string
		from  Peer
		frame []byte
	}{
		{"(a) inbound connection", Unknown, good},
		{"(b) another peer", 3, good},
		{"(c) found 0 from another peer", 3, respFrame(t, notFound(1))},
	} {
		r := newSyncRig(t, 4)
		r.startA(2)
		r.msg(c.from, 77, c.frame)
		unchanged(r, c.name, []request{{2, 1}})
		r.timer(r.timeoutOfOutstanding()) // the request to 2 is still outstanding: its timeout moves it to 1
		if got := r.requests(); !slices.Equal(got, []request{{2, 1}, {1, 1}}) {
			t.Errorf("%s: after the timeout requests %v, want the request to move to 1", c.name, got)
		}
	}
	// (d) a late response from validator 2 after its timeout.
	r := newSyncRig(t, 4)
	r.startA(2)
	r.timer(r.timeoutOfOutstanding())
	r.msg(2, 77, good)
	unchanged(r, "(d)", []request{{2, 1}, {1, 1}})
	// (e) after the end of the attempt.
	r = newSyncRig(t, 4)
	r.msg(Unknown, 1, farVote(t, 3, 1+1_000_000_000))
	r.answer(func(_ types.ValidatorIndex, h types.Height) types.BlockResponseMsg { return notFound(h) })
	n := len(r.net.sends)
	rejected := len(r.log.lines("sync_rejected"))
	r.msg(2, 77, good)
	if len(r.store.appended) != 0 || len(r.net.sends) != n || len(r.log.lines("sync_rejected")) != rejected {
		t.Errorf("(e) the response after the end had an effect")
	}
}

// A frame that the decoder refuses counts as an invalid response only from the
// current peer (BS-S1-01, T-29, R-04).
func TestSyncAC05_UndecodableFrameOfAnotherPeerHasNoEffect(t *testing.T) {
	tc := buildChain(t, 2)
	b1 := tc.blocks[0]
	dup := func() []byte {
		c := commitWith(t, 1, b1.Hash(), 0, commitEntry{1, 0}, commitEntry{2, 0}, commitEntry{3, 0})
		c.Sigs = []types.CommitSig{c.Sigs[0], c.Sigs[0], c.Sigs[1]}
		return rawResponse(t, b1, c)
	}()
	for _, c := range []struct {
		name string
		from Peer
	}{{"Unknown", Unknown}, {"validator 3", 3}} {
		t.Run(c.name, func(t *testing.T) {
			r := newSyncRig(t, 4)
			r.startA(2)
			r.msg(c.from, 77, dup)
			if len(r.log.lines("sync_rejected")) != 0 || !slices.Equal(r.requests(), []request{{2, 1}}) {
				t.Errorf("rejected %d requests %v, want no effect", len(r.log.lines("sync_rejected")), r.requests())
			}
			r.timer(r.timeoutOfOutstanding()) // the request to 2 is still outstanding: its timeout moves it to 1
			if got := r.requests(); !slices.Equal(got, []request{{2, 1}, {1, 1}}) {
				t.Errorf("after the timeout requests %v, want the request to move to 1", got)
			}
		})
	}
	t.Run("control: the current peer", func(t *testing.T) {
		r := newSyncRig(t, 4)
		r.startA(2)
		r.msg(2, 77, dup)
		if ls := r.log.lines("sync_rejected"); len(ls) != 1 || ls[0]["reason"] != "undecodable" {
			t.Errorf("sync_rejected lines %v, want one undecodable", ls)
		}
	})
}

// ---- AC-06 -------------------------------------------------------------------

func TestSyncAC06_RotationAndTimeouts(t *testing.T) {
	// (a)
	r := newSyncRig(t, 4)
	r.startA(2)
	for range 3 {
		r.timer(r.timeoutOfOutstanding())
	}
	if got := r.requests(); !slices.Equal(got, []request{{2, 1}, {1, 1}, {3, 1}}) {
		t.Errorf("(a) requests %v, want [{2 1} {1 1} {3 1}]", got)
	}
	if len(r.log.lines("sync_ended")) != 1 || r.n.sync.att != nil {
		t.Errorf("(a) the attempt did not end")
	}
	// (b) another attempt ID.
	r = newSyncRig(t, 4)
	r.startA(2)
	ev := r.timeoutOfOutstanding()
	r.timer(SyncRequestTimeout{Attempt: ev.Attempt + 1, H: ev.H, Req: ev.Req})
	if len(r.requests()) != 1 {
		t.Errorf("(b) a timeout of another attempt moved the request: %v", r.requests())
	}
	// (c) the timeout of a request that got an accepted response.
	tc := buildChain(t, 2)
	r = newSyncRig(t, 4)
	r.startA(2)
	old := r.timeoutOfOutstanding()
	r.respond(2, tc.response(1))
	r.timer(old)
	if got := r.requests(); !slices.Equal(got, []request{{2, 1}, {2, 2}}) {
		t.Errorf("(c) requests %v, want the old timeout to have no effect", got)
	}
	// (d) n = 7: n-1 = 6 requests.
	r = newSyncRig(t, 7)
	r.msg(Unknown, 1, farVote(t, 4, 3))
	for range 6 {
		r.timer(r.timeoutOfOutstanding())
	}
	want := []request{{4, 1}, {1, 1}, {2, 1}, {3, 1}, {5, 1}, {6, 1}}
	if got := r.requests(); !slices.Equal(got, want) {
		t.Errorf("(d) requests %v, want %v", got, want)
	}
	if len(r.log.lines("sync_ended")) != 1 {
		t.Errorf("(d) the attempt did not end after 6 requests")
	}
	// (e) an invalid response moves the request; the old timeout has no effect.
	r = newSyncRig(t, 4)
	r.startA(2)
	old = r.timeoutOfOutstanding()
	r.respond(2, notFound(1))
	r.timer(old)
	if got := r.requests(); !slices.Equal(got, []request{{2, 1}, {1, 1}}) {
		t.Errorf("(e) requests %v, want the request to 1 to stay outstanding", got)
	}
}

// ---- AC-07 -------------------------------------------------------------------

func TestSyncAC07_CatchUpInOrder(t *testing.T) {
	tc := buildChain(t, 5)
	r := newSyncRig(t, 4)
	r.msg(Unknown, 1, vote(t, 3, types.KindPrevote, 2, 0, types.ValueOf(tc.hash(2)))) // the h+1 buffer
	r.msg(Unknown, 1, farVote(t, 2, 3))                                               // trigger (a) by validator 2
	r.answer(func(peer types.ValidatorIndex, h types.Height) types.BlockResponseMsg {
		if peer == 2 && h <= 5 {
			return tc.response(h)
		}
		return notFound(h)
	})
	want := []request{{2, 1}, {2, 2}, {2, 3}, {2, 4}, {2, 5}, {2, 6}, {1, 6}, {3, 6}}
	if got := r.requests(); !slices.Equal(got, want) {
		t.Errorf("requests %v, want %v", got, want)
	}
	if !slices.Equal(r.store.appended, []types.Height{1, 2, 3, 4, 5}) || !slices.Equal(r.app.applied, []types.Height{1, 2, 3, 4, 5}) || r.n.Height() != 5 {
		t.Errorf("appended %v applied %v height %d, want 1..5", r.store.appended, r.app.applied, r.n.Height())
	}
	if ls := r.log.lines("sync_ended"); len(ls) != 1 || ls[0]["blocks"] != "5" {
		t.Errorf("sync_ended %v, want one with 5 blocks", ls)
	}
	if len(r.core.inputs) < 2 {
		t.Fatalf("core inputs %d", len(r.core.inputs))
	}
	if sh, ok := r.core.inputs[0].(consensus.StartHeight); !ok || sh.H != 2 {
		t.Errorf("first core input %#v, want StartHeight{2}", r.core.inputs[0])
	}
	if v, ok := r.core.inputs[1].(consensus.VoteIn); !ok || v.Vote.Vote.Height != 2 || v.Vote.Vote.Validator != 3 {
		t.Errorf("second core input %#v, want the buffered prevote of height 2 from validator 3", r.core.inputs[1])
	}
}

// ---- AC-08 -------------------------------------------------------------------

func TestSyncAC08_DecideAndSyncCommitOnce(t *testing.T) {
	tc := buildChain(t, 2)
	// (a) Decide first.
	r := newSyncRig(t, 4)
	r.startA(2)
	r.decide(tc, 1)
	r.respond(2, tc.response(1))
	if !slices.Equal(r.store.appended, []types.Height{1}) || !slices.Equal(r.app.applied, []types.Height{1}) || r.n.Height() != 1 {
		t.Errorf("(a) appended %v applied %v height %d", r.store.appended, r.app.applied, r.n.Height())
	}
	if b, _, _ := r.store.Load(1); b.Hash() != tc.hash(1) {
		t.Error("(a) the stored block is not the decided block")
	}
	if len(r.log.lines("sync_rejected")) != 1 {
		t.Errorf("(a) sync_rejected lines %d, want 1", len(r.log.lines("sync_rejected")))
	}
	if got := r.requests(); !slices.Equal(got, []request{{2, 1}, {1, 2}}) {
		t.Errorf("(a) requests %v, want the next request to validator 1 for height 2", got)
	}
	if ls := r.log.lines("decided"); len(ls) != 1 || ls[0]["source"] != "decide" {
		t.Errorf("(a) decided lines %v, want one with source decide", ls)
	}
	// (b) sync first.
	r = newSyncRig(t, 4)
	r.startA(2)
	r.respond(2, tc.response(1))
	r.decide(tc, 1)
	if !slices.Equal(r.store.appended, []types.Height{1}) || !slices.Equal(r.app.applied, []types.Height{1}) || r.n.Height() != 1 {
		t.Errorf("(b) appended %v applied %v height %d", r.store.appended, r.app.applied, r.n.Height())
	}
	if ls := r.log.lines("decided"); len(ls) != 1 || ls[0]["source"] != "sync" {
		t.Errorf("(b) decided lines %v, want one with source sync", ls)
	}
}

// BufferDrops counts the h+1 messages that the buffer bound (M = 4 rounds for each
// validator) drops: a new message above the M lowest rounds, and an evicted one.
func TestBufferDropsCountsBoundDrops(t *testing.T) {
	val := types.ValueOf(types.Hash{1})
	r := newSyncRig(t, 4)
	for rd := types.Round(0); rd < 4; rd++ { // the M lowest rounds fit
		r.msg(Unknown, 1, vote(t, 3, types.KindPrevote, 2, rd, val))
	}
	if r.n.BufferDrops() != 0 {
		t.Fatalf("drops %d after M rounds, want 0", r.n.BufferDrops())
	}
	r.msg(Unknown, 1, vote(t, 3, types.KindPrevote, 2, 3, val)) // a duplicate is not a drop
	r.msg(Unknown, 1, vote(t, 3, types.KindPrevote, 2, 4, val)) // above the M lowest: dropped
	r.msg(Unknown, 1, vote(t, 3, types.KindPrevote, 2, 9, val))
	if r.n.BufferDrops() != 2 || len(r.n.future) != 4 {
		t.Errorf("drops %d buffer %d, want 2 and 4", r.n.BufferDrops(), len(r.n.future))
	}
	r2 := newSyncRig(t, 4) // a lower round evicts the highest one
	for _, rd := range []types.Round{5, 4, 3, 2, 1, 0} {
		r2.msg(Unknown, 1, vote(t, 3, types.KindPrevote, 2, rd, val))
	}
	if r2.n.BufferDrops() != 2 || len(r2.n.future) != 4 {
		t.Errorf("eviction: drops %d buffer %d, want 2 and 4", r2.n.BufferDrops(), len(r2.n.future))
	}
}
