package node

// Tests of task retransmission (F-22, C2 Retransmission): AC-01 .. AC-04.
// AC-07 is in retransmit_split_test.go.

import (
	"bytes"
	"reflect"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/consensus"
	"github.com/adverax/consensus/internal/types"
	"github.com/adverax/consensus/internal/wal"
)

// signedVote signs a vote of validator v with its test key.
func signedVote(t testing.TB, v int, kind types.Kind, h types.Height, round types.Round, val types.Value) types.SignedVote {
	t.Helper()
	sv, err := types.SignVote(key(v), chainID, types.Vote{Kind: kind, Height: h, Round: round, Value: val, Validator: types.ValidatorIndex(v)})
	if err != nil {
		t.Fatal(err)
	}
	return sv
}

func voteFrameOf(t testing.TB, sv types.SignedVote) []byte {
	t.Helper()
	body, err := types.VoteMsg{ChainID: chainID, Vote: sv}.Encode()
	if err != nil {
		t.Fatal(err)
	}
	f, err := types.EncodeFrame(types.FrameVote, body)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// tick delivers one RetransmitTick and returns the frames that it broadcast.
func tick(t testing.TB, n *Node, net *fakeNet) [][]byte {
	t.Helper()
	before := len(net.frames)
	if err := n.OnTimer(RetransmitTick{}); err != nil {
		t.Fatal(err)
	}
	return append([][]byte(nil), net.frames[before:]...)
}

// AC-01 (R-01, R-02): a tick sends the own proposals in ascending round order,
// byte-equal to their first broadcast, then each vote of KnownVotes() in order.
func TestRT_AC01_TickSendsOwnProposalsThenKnownVotes(t *testing.T) {
	r := newRig(t, nil)
	b0, b1 := blk(1, 1), blk(1, 2)
	p0 := types.Proposal{Height: 1, Round: 0, ValidRound: types.NoRound, Value: b0.Hash(), Validator: 1}
	p1 := types.Proposal{Height: 1, Round: 1, ValidRound: types.NoRound, Value: b1.Hash(), Validator: 1}
	own := types.Vote{Kind: types.KindPrevote, Height: 1, Round: 0, Value: types.ValueOf(b0.Hash()), Validator: 1}
	r.core.votes = []types.SignedVote{
		signedVote(t, 0, types.KindPrevote, 1, 0, types.ValueOf(b0.Hash())),
		signedVote(t, 1, types.KindPrevote, 1, 0, types.ValueOf(b0.Hash())),
		signedVote(t, 2, types.KindPrecommit, 1, 0, types.Value{}),
	}
	// The action order is the guard order of C5 (the sign guard refuses a lower
	// (H, R, step) than the highest recorded one; wal-signguard C-04).
	r.core.actions = []consensus.Action{
		consensus.SendProposal{Proposal: p0, Block: b0, Snap: consensus.Snapshot{H: 1}},
		consensus.SendVote{Vote: own, Snap: consensus.Snapshot{H: 1}},
		consensus.SendProposal{Proposal: p1, Block: b1, Snap: consensus.Snapshot{H: 1, R: 1}},
	}
	if err := r.n.Start(); err != nil {
		t.Fatal(err)
	}
	if len(r.net.frames) != 3 {
		t.Fatalf("first broadcasts: %d frames, want 3", len(r.net.frames))
	}
	first0, first1 := r.net.frames[0], r.net.frames[2] // round 0, round 1 in action order
	got := tick(t, r.n, r.net)
	if len(got) != 5 {
		t.Fatalf("tick sent %d frames, want 2 proposals and 3 votes", len(got))
	}
	if !bytes.Equal(got[0], first0) || !bytes.Equal(got[1], first1) {
		t.Errorf("proposal frames: not byte-equal to the first broadcast, in round order 0, 1")
	}
	for i, sv := range r.core.votes {
		if !bytes.Equal(got[2+i], voteFrameOf(t, sv)) {
			t.Errorf("vote frame %d: is not the vote %d of KnownVotes()", i, i)
		}
	}
	// A second tick sends the same frames.
	if again := tick(t, r.n, r.net); !reflect.DeepEqual(again, got) {
		t.Errorf("second tick differs from the first")
	}
}

// AC-02 (R-01, A-02): the first tick is scheduled by Start after P, each tick
// schedules the next after P (also after a height change), P <= 0 gives 500 ms,
// and after a fail-stop a tick sends and schedules nothing.
func TestRT_AC02_TickScheduling(t *testing.T) {
	const p = 200 * time.Millisecond
	t.Run("a: P set", func(t *testing.T) {
		r := newRig(t, &failingWAL{})
		r.n.cfg.RetransmitPeriod = p
		r.core.votes = []types.SignedVote{signedVote(t, 2, types.KindPrevote, 1, 0, types.Value{})}
		if err := r.n.Start(); err != nil {
			t.Fatal(err)
		}
		if len(r.tm.evs) != 1 || r.tm.evs[0] != (RetransmitTick{}) || r.tm.delays[0] != p {
			t.Fatalf("Start scheduled %+v %v, want one tick after %v", r.tm.evs, r.tm.delays, p)
		}
		for i := 1; i <= 3; i++ {
			if i == 2 { // the height changes between the ticks
				b1 := blk(1, 0)
				if err := r.store.Append(b1, types.Commit{Height: 1}); err != nil {
					t.Fatal(err)
				}
			}
			if got := tick(t, r.n, r.net); len(got) != 1 {
				t.Fatalf("tick %d sent %d frames, want the 1 known vote", i, len(got))
			}
			if len(r.tm.evs) != 1+i || r.tm.evs[i] != (RetransmitTick{}) || r.tm.delays[i] != p {
				t.Fatalf("tick %d: scheduled %+v %v", i, r.tm.evs, r.tm.delays)
			}
		}
		// A fail-stop: the WAL of this rig fails at the first signed intent.
		r.core.actions = []consensus.Action{consensus.SendVote{
			Vote: types.Vote{Kind: types.KindPrevote, Height: 2, Value: types.Value{}, Validator: 1}, Snap: consensus.Snapshot{H: 2}}}
		if err := r.n.OnTimer(ConsensusTimeout{}); err == nil || r.n.Err() == nil {
			t.Fatalf("no fail-stop: %v", err)
		}
		frames, timers := len(r.net.frames), len(r.tm.evs)
		if err := r.n.OnTimer(RetransmitTick{}); err == nil {
			t.Error("tick after the fail-stop gave no error")
		}
		if len(r.net.frames) != frames || len(r.tm.evs) != timers {
			t.Errorf("tick after the fail-stop sent %d frames and set %d timers", len(r.net.frames)-frames, len(r.tm.evs)-timers)
		}
	})
	for _, p := range []time.Duration{0, -time.Second} {
		r := newRig(t, nil)
		r.n.cfg.RetransmitPeriod = p
		if err := r.n.Start(); err != nil {
			t.Fatal(err)
		}
		if len(r.tm.evs) != 1 || r.tm.evs[0] != (RetransmitTick{}) || r.tm.delays[0] != 500*time.Millisecond {
			t.Errorf("b: P = %v: Start scheduled %+v %v, want one tick after 500 ms", p, r.tm.evs, r.tm.delays)
		}
		tick(t, r.n, r.net)
		if len(r.tm.evs) != 2 || r.tm.delays[1] != 500*time.Millisecond {
			t.Errorf("b: P = %v: the next tick is %v", p, r.tm.delays)
		}
	}
}

// decoded returns the proposals and the votes in the frames, in order of the frames.
func decoded(t testing.TB, frames [][]byte) (props []types.ProposalMsg, votes []types.VoteMsg) {
	t.Helper()
	for _, f := range frames {
		typ, body, err := types.DecodeFrame(f)
		if err != nil {
			t.Fatal(err)
		}
		switch typ {
		case types.FrameProposal:
			m, err := types.DecodeProposal(body)
			if err != nil {
				t.Fatal(err)
			}
			props = append(props, m)
		case types.FrameVote:
			m, err := types.DecodeVote(body)
			if err != nil {
				t.Fatal(err)
			}
			votes = append(votes, m)
		default:
			t.Fatalf("unexpected frame type %v in a tick", typ)
		}
	}
	return props, votes
}

// AC-03 (R-03, T-09): the node does not relay a proposal of another validator,
// a vote of a round above its own round, or a vote of the next height.
func TestRT_AC03_NoRelayOfForeignProposalOrOutOfRangeVotes(t *testing.T) {
	tc := buildChain(t, 1)
	r := newRealRig(t, 1, 2) // validator 1 is not the proposer of round 0 (that is validator 0)
	if err := r.n.Start(); err != nil {
		t.Fatal(err)
	}
	v := types.ValueOf(tc.hash(1))
	r.send(t, prop(t, 0, 0, tc.blocks[0]))            // (a) a valid proposal of validator 0
	r.send(t, vote(t, 2, types.KindPrevote, 1, 0, v)) // a vote of the own round, to see a non-empty set
	r.send(t, vote(t, 2, types.KindPrevote, 1, 5, v)) // (b) a prevote of round 5 > own round 0
	r.send(t, vote(t, 2, types.KindPrevote, 2, 0, v)) // (c) a prevote of height 2 (h+1 buffer)
	if len(r.n.future) != 1 {
		t.Fatalf("fixture: %d buffered messages, want 1", len(r.n.future))
	}
	// RT-R1-08: the round-5 prevote reached the core (it is in the range M = 2).
	reached := false
	for _, c := range r.rec.calls {
		if vi, ok := c.In.(consensus.VoteIn); ok && vi.Vote.Vote.Round == 5 && vi.Vote.Vote.Kind == types.KindPrevote {
			reached = true
		}
	}
	if !reached {
		t.Fatal("fixture: the round-5 prevote did not reach the core")
	}
	want := r.rec.inner.KnownVotes()
	for _, sv := range want {
		if sv.Vote.Round > 0 || sv.Vote.Height != 1 {
			t.Fatalf("fixture: KnownVotes() holds %+v", sv.Vote)
		}
	}
	if len(want) < 2 { // the own prevote and the prevote of validator 2
		t.Fatalf("fixture: KnownVotes() has %d votes", len(want))
	}
	got := tick(t, r.n, r.net)
	props, votes := decoded(t, got)
	if len(props) != 0 {
		t.Errorf("the tick relayed %d proposals", len(props))
	}
	if len(votes) != len(want) {
		t.Fatalf("the tick sent %d votes, KnownVotes() has %d", len(votes), len(want))
	}
	for i, m := range votes {
		if !reflect.DeepEqual(m.Vote, want[i]) {
			t.Errorf("vote %d of the tick is not vote %d of KnownVotes()", i, i)
		}
		if m.Vote.Vote.Round == 5 || m.Vote.Vote.Height == 2 {
			t.Errorf("the tick sent a vote of round %d height %d", m.Vote.Vote.Round, m.Vote.Vote.Height)
		}
	}
}

// AC-04 (a) (R-02, C2 commit path step 6): after the commit of height h the tick
// sends no own proposal of h, and the votes are exactly KnownVotes().
func TestRT_AC04a_NoOwnProposalAfterCommit(t *testing.T) {
	tc := buildChain(t, 1)
	r := newRealRig(t, 0, 2) // validator 0 proposes at height 1, round 0
	if err := r.n.Start(); err != nil {
		t.Fatal(err)
	}
	pre := tick(t, r.n, r.net)
	if props, _ := decoded(t, pre); len(props) != 1 {
		t.Fatalf("fixture: the tick before the commit sent %d proposals, want the own proposal", len(props))
	}
	for _, f := range firstHeightFrames(t, tc) {
		r.send(t, f)
	}
	if r.n.Height() != 1 {
		t.Fatalf("height %d, want 1", r.n.Height())
	}
	// RT-R1-01: the real commit schedules no tick. Start and the delivered tick
	// scheduled two; one of them is delivered, so exactly one is pending.
	scheduled := 0
	for _, ev := range r.tm.evs {
		if ev == (RetransmitTick{}) {
			scheduled++
		}
	}
	const delivered = 1
	if scheduled-delivered != 1 {
		t.Fatalf("after the commit %d ticks are scheduled and %d delivered, want exactly one pending", scheduled, delivered)
	}
	r.send(t, vote(t, 2, types.KindPrevote, 2, 0, types.Value{}))
	want := r.rec.inner.KnownVotes()
	if len(want) == 0 {
		t.Fatal("fixture: KnownVotes() is empty at height 2")
	}
	props, votes := decoded(t, tick(t, r.n, r.net))
	if len(props) != 0 {
		t.Errorf("the tick after the commit sent %d own proposals of height 1", len(props))
	}
	if len(votes) != len(want) {
		t.Fatalf("the tick sent %d votes, KnownVotes() has %d", len(votes), len(want))
	}
	for i, m := range votes {
		if !reflect.DeepEqual(m.Vote, want[i]) {
			t.Errorf("vote %d is not vote %d of KnownVotes()", i, i)
		}
	}
}

// AC-04 (b) (R-04, T-04): a duplicate vote or proposal gives no action and no
// state change, and the next input gives the same actions as on a twin node.
func TestRT_AC04b_DuplicatesGiveNoAction(t *testing.T) {
	tc := buildChain(t, 1)
	v := types.ValueOf(tc.hash(1))
	frames := [][]byte{prop(t, 0, 0, tc.blocks[0]), vote(t, 2, types.KindPrevote, 1, 0, v)}
	build := func() *rrig {
		r := newRealRig(t, 1, 2)
		if err := r.n.Start(); err != nil {
			t.Fatal(err)
		}
		for _, f := range frames {
			r.send(t, f)
		}
		return r
	}
	r, twin := build(), build()
	w := r.n.d.WAL.(*wal.Mem)
	intents, sent, timers := len(w.Intents(1)), len(r.net.frames), len(r.tm.evs)
	known := r.rec.inner.KnownVotes()
	calls := len(r.rec.calls)
	for i := 0; i < 3; i++ {
		for _, f := range frames {
			r.send(t, f)
		}
	}
	for _, c := range r.rec.calls[calls:] {
		if len(c.Out) != 0 {
			t.Errorf("a duplicate gave the actions %+v", c.Out)
		}
	}
	if len(w.Intents(1)) != intents || len(r.net.frames) != sent || len(r.tm.evs) != timers {
		t.Errorf("a duplicate gave %d intents, %d frames, %d timers",
			len(w.Intents(1))-intents, len(r.net.frames)-sent, len(r.tm.evs)-timers)
	}
	if !reflect.DeepEqual(r.rec.inner.KnownVotes(), known) {
		t.Error("KnownVotes() changed")
	}
	next := ConsensusTimeout{In: consensus.TimeoutIn{H: 1, R: 0, Step: consensus.StepPrevote}}
	if err := r.n.OnTimer(next); err != nil {
		t.Fatal(err)
	}
	if err := twin.n.OnTimer(next); err != nil {
		t.Fatal(err)
	}
	a, b := r.rec.calls[len(r.rec.calls)-1], twin.rec.calls[len(twin.rec.calls)-1]
	if !reflect.DeepEqual(a.Out, b.Out) {
		t.Errorf("next input: actions %+v, twin %+v", a.Out, b.Out)
	}
}

// AC-01 (R-01, C-04): the tick sends the own proposals in ascending round order
// whatever the order in which they entered the retransmission set. The set gets
// rounds 2, 0, 1 (and a second proposal of round 1, which replaces the first).
// The sign guard refuses a lower (H, R, step) than the highest recorded one, so
// the action order cannot give this input; keepOwn is the function that the
// action path and the restart path call.
func TestRT_AC01_b_TickSendsOwnProposalsSortedByRound(t *testing.T) {
	r := newRig(t, nil)
	if err := r.n.Start(); err != nil {
		t.Fatal(err)
	}
	f := func(s string) []byte { return []byte(s) }
	r.n.keepOwn(ownProposal{round: 2, frame: f("round 2")})
	r.n.keepOwn(ownProposal{round: 0, frame: f("round 0")})
	r.n.keepOwn(ownProposal{round: 1, frame: f("round 1 first")})
	r.n.keepOwn(ownProposal{round: 1, frame: f("round 1 second")})
	got := tick(t, r.n, r.net)
	want := [][]byte{f("round 0"), f("round 1 second"), f("round 2")}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("tick sent %q, want %q", got, want)
	}
}
