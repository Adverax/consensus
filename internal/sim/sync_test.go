package sim

// Tests of task block-sync: the sim Reply and the connection values (R-07, A-08,
// AC-09, AC-10 (b)), the record of the commit source (R-08) and the catch-up runs
// (R-12, AC-14). The seams are in sim.go: filter, inject, at, onDeliver, newLog.

import (
	"context"
	"crypto/ed25519"
	"fmt"
	"log/slog"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/node"
	"github.com/adverax/consensus/internal/types"
)

// ---- frame helpers

func decodeVote(f []byte) (types.Vote, bool) {
	typ, body, err := types.DecodeFrame(f)
	if err != nil || typ != types.FrameVote {
		return types.Vote{}, false
	}
	m, err := types.DecodeVote(body)
	return m.Vote.Vote, err == nil
}

func decodeProposalValue(f []byte) (types.Proposal, bool) {
	typ, body, err := types.DecodeFrame(f)
	if err != nil || typ != types.FrameProposal {
		return types.Proposal{}, false
	}
	m, err := types.DecodeProposal(body)
	return m.Proposal.Proposal, err == nil
}

func decodeReq(f []byte) (types.Height, bool) {
	typ, body, err := types.DecodeFrame(f)
	if err != nil || typ != types.FrameBlockRequest {
		return 0, false
	}
	m, err := types.DecodeBlockRequest(body)
	return m.Height, err == nil
}

func decodeResp(f []byte) (types.BlockResponseMsg, bool) {
	typ, body, err := types.DecodeFrame(f)
	if err != nil || typ != types.FrameBlockResponse {
		return types.BlockResponseMsg{}, false
	}
	m, err := types.DecodeBlockResponse(body)
	return m, err == nil
}

type encoder interface{ Encode() ([]byte, error) }

func frameOf(t *testing.T, typ types.FrameType, m encoder) []byte {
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

func reqFrame(t *testing.T, h types.Height) []byte {
	return frameOf(t, types.FrameBlockRequest, types.BlockRequestMsg{Height: h})
}

func respFrame(t *testing.T, m types.BlockResponseMsg) []byte {
	return frameOf(t, types.FrameBlockResponse, m)
}

func signedVote(t *testing.T, key ed25519.PrivateKey, v types.Vote) types.SignedVote {
	t.Helper()
	sv, err := types.SignVote(key, chainID, v)
	if err != nil {
		t.Fatal(err)
	}
	return sv
}

func voteFrame(t *testing.T, key ed25519.PrivateKey, v types.Vote) []byte {
	return frameOf(t, types.FrameVote, types.VoteMsg{ChainID: chainID, Vote: signedVote(t, key, v)})
}

// ---- run log

// srcLog reads the records of the commit source (R-08): per node, the heights of
// the commit records in order, and the peer of each sync commit. It also checks
// that a sync record comes just before the commit record of the same height.
type srcLog struct {
	decides map[int][]types.Height
	sync    map[int]map[types.Height]int
	pend    bool
	pendN   int
	pendH   types.Height
	bad     []string
}

func newSrcLog() *srcLog {
	return &srcLog{decides: map[int][]types.Height{}, sync: map[int]map[types.Height]int{}}
}

func (l *srcLog) record(kind byte, n int, data []byte) {
	if l.pend && !(kind == recDecide && n == l.pendN && types.Height(be64(data)) == l.pendH) {
		l.bad = append(l.bad, "a sync record is not followed by its commit record")
	}
	l.pend = false
	switch kind {
	case recSync:
		if l.sync[n] == nil {
			l.sync[n] = map[types.Height]int{}
		}
		h := types.Height(be64(data))
		if _, dup := l.sync[n][h]; dup {
			l.bad = append(l.bad, "two sync records of one height")
		}
		l.sync[n][h] = int(data[8])
		l.pend, l.pendN, l.pendH = true, n, h
	case recDecide:
		l.decides[n] = append(l.decides[n], types.Height(be64(data)))
	}
}

// commits is the number of commit records of node n for height h.
func (l *srcLog) commits(n int, h types.Height) int {
	c := 0
	for _, x := range l.decides[n] {
		if x == h {
			c++
		}
	}
	return c
}

type logEv struct {
	node  int
	event string
	attrs map[string]any
}

type logSink struct {
	node int
	c    *syncCase
}

func (logSink) Enabled(context.Context, slog.Level) bool { return true }
func (h logSink) Handle(_ context.Context, r slog.Record) error {
	ev := logEv{node: h.node, attrs: map[string]any{}}
	r.Attrs(func(a slog.Attr) bool {
		ev.attrs[a.Key] = a.Value.Any()
		return true
	})
	ev.event, _ = ev.attrs["event"].(string)
	h.c.logs = append(h.c.logs, ev)
	if h.c.onLog != nil {
		h.c.onLog(ev)
	}
	return nil
}
func (h logSink) WithAttrs([]slog.Attr) slog.Handler { return h }
func (h logSink) WithGroup(string) slog.Handler      { return h }

// syncCase is one sim run of the block-sync tests.
type syncCase struct {
	seed   uint64
	target types.Height
	faults Faults
	setup  func(c *syncCase, s *sim) // sets the seams before the first event
	obs    func(Observation)
	rec    func(kind byte, node int, data []byte)
	onLog  func(logEv)
	// nonHonest is Config.NonHonest (task invariants); the block-sync cases leave it empty.
	nonHonest []int

	s     *sim
	res   Result
	src   *srcLog
	logs  []logEv
	facts map[string]int // counters that a case keeps for its checks
}

func (c *syncCase) run() *syncCase {
	c.src, c.facts = newSrcLog(), map[string]int{}
	cfg := Config{Seed: c.seed, Scenario: ScenarioHappy, TargetHeight: c.target, Faults: c.faults, NonHonest: c.nonHonest,
		Observer: func(o Observation) {
			if c.obs != nil {
				c.obs(o)
			}
		},
		onNew: func(s *sim) {
			c.s = s
			s.newLog = func(i int) slog.Handler { return logSink{node: i, c: c} }
			if c.setup != nil {
				c.setup(c, s)
			}
		}}
	s, res := runSim(cfg, func(kind byte, n int, data []byte) {
		c.src.record(kind, n, data)
		if c.rec != nil {
			c.rec(kind, n, data)
		}
	})
	c.s, c.res = s, res
	return c
}

// runTwice runs a case two times and requires equal digests and event counts (C-05).
func runTwice(t *testing.T, mk func() *syncCase) *syncCase {
	t.Helper()
	a, b := mk().run(), mk().run()
	if a.res.Digest != b.res.Digest || a.res.Events != b.res.Events {
		t.Errorf("two runs differ: events %d and %d", a.res.Events, b.res.Events)
	}
	if a.res.Failure != b.res.Failure {
		t.Errorf("two runs differ: %q and %q", a.res.Failure, b.res.Failure)
	}
	return a
}

func (c *syncCase) checkSrc(t *testing.T) {
	t.Helper()
	for _, b := range c.src.bad {
		t.Error(b)
	}
}

// wantPass: no failure, each node at the target height, agreement by block hash.
func (c *syncCase) wantPass(t *testing.T) {
	t.Helper()
	if c.res.Failure != "" {
		t.Fatalf("result %q (%s), want none", c.res.Failure, c.res.Detail)
	}
	for i, h := range c.res.Heights {
		if h < c.target {
			t.Errorf("node %d at height %d, want %d", i, h, c.target)
		}
	}
	agree(t, c.s)
	c.checkSrc(t)
}

// wantSilent: node 3 is silent, so the result is liveness at the time limit and
// the nodes 0, 1 and 2 reach the target.
func (c *syncCase) wantSilent(t *testing.T) {
	t.Helper()
	logLiveness(t, t.Name(), c.res)
	if c.res.Failure != InvLiveness {
		t.Fatalf("result %q (%s), want liveness at the time limit", c.res.Failure, c.res.Detail)
	}
	for i := 0; i < 3; i++ {
		if top, _ := c.s.stores[i].Height(); top < c.target {
			t.Errorf("node %d at height %d, want %d", i, top, c.target)
		}
	}
	agree(t, c.s)
	c.checkSrc(t)
}

func (c *syncCase) wantSync(t *testing.T, n int, h types.Height) int {
	t.Helper()
	p, ok := c.src.sync[n][h]
	if !ok {
		t.Fatalf("node %d: no sync commit of height %d (commit records %v)", n, h, c.src.decides[n])
	}
	if c.src.commits(n, h) != 1 {
		t.Errorf("node %d: %d commit records of height %d, want 1", n, c.src.commits(n, h), h)
	}
	return p
}

func (c *syncCase) count(n int, event string) int {
	k := 0
	for _, l := range c.logs {
		if l.node == n && l.event == event {
			k++
		}
	}
	return k
}

// dropPrecommits is the filter of a lost decision: each precommit of height h to
// node to (also each retransmission of it).
func dropPrecommits(to int, h types.Height) func(from, to2 int, frame []byte, reply bool) bool {
	return func(_, t2 int, frame []byte, _ bool) bool {
		v, ok := decodeVote(frame)
		return ok && t2 == to && v.Kind == types.KindPrecommit && v.Height == h
	}
}

var silent3 = []Crash{{Node: 3, At: 0, Type: CrashProcess}}

// ---- AC-09: the sim Reply

var fixed5ms = Delay{Min: 5 * ms, Max: 5 * ms}

const ac09At = 100 * ms // the virtual time of the request of AC-09; all delays are 5 ms

// requestAt makes node 1 send BlockRequest{1} to node 2 at the time ac09At.
func requestAt(t *testing.T, s *sim) {
	s.at(ac09At, func() {
		if s.nodes[2].Height() < 1 {
			t.Error("node 2 has no block at the time of the request")
		}
		(&simNet{s: s, self: 1}).Send(2, reqFrame(t, 1))
	})
}

type replySeen struct {
	hash  [32]byte
	lost  map[LossReason]int
	to1   int
	block types.Hash
}

// ac09Case runs the 4 nodes with 5 ms delays: node 1 asks node 2 at ac09At.
func ac09Case(t *testing.T, f Faults) (*syncCase, *replySeen) {
	f.Delay = fixed5ms
	seen := &replySeen{lost: map[LossReason]int{}}
	c := &syncCase{seed: 1, target: 40, faults: f}
	c.setup = func(c *syncCase, s *sim) {
		requestAt(t, s)
		s.onFrame = func(n int, frame []byte) {
			if m, ok := decodeResp(frame); ok && n == 2 && m.Height == 1 && s.now == ac09At+5*ms {
				seen.hash = [32]byte(sum(frame))
				seen.block = m.Block.Hash()
			}
		}
		s.onDeliver = func(to, sender int, from node.Peer, conn node.ConnID, frame []byte) {
			if to == 1 && [32]byte(sum(frame)) == seen.hash && seen.hash != [32]byte{} {
				seen.to1++
				if from != 2 {
					t.Errorf("the answer arrives with from %d, want 2", from)
				}
			}
		}
	}
	c.obs = func(o Observation) {
		if o.Kind == ObsLoss && o.Node == 1 && o.From == 2 && o.Frame == seen.hash && seen.hash != [32]byte{} {
			seen.lost[o.Reason]++
		}
	}
	c.run()
	if c.res.Failure != "" {
		t.Fatalf("result %q (%s)", c.res.Failure, c.res.Detail)
	}
	if seen.hash == [32]byte{} {
		t.Fatal("node 2 sent no answer to the request of node 1")
	}
	return c, seen
}

// AC-09 (a): the answer reaches node 1 with from = 2.
func TestAC09a_ReplyReachesTheRequester(t *testing.T) {
	c, seen := ac09Case(t, Faults{})
	if seen.to1 != 1 {
		t.Fatalf("the answer was delivered %d times, want 1", seen.to1)
	}
	if want := c.s.blockHash(2, 1); seen.block != want {
		t.Errorf("the answer has block %x, want the stored block 1 %x", seen.block, want)
	}
}

// AC-09 (b): a partition between nodes 1 and 2 at the time of the answer: it is lost.
func TestAC09b_ReplyLostByPartition(t *testing.T) {
	f := Faults{Partitions: []Partition{{Groups: [][]int{{0, 2, 3}, {1}}, Start: ac09At + 5*ms + 1, End: ac09At + 60*ms}}}
	_, seen := ac09Case(t, f)
	if seen.to1 != 0 || seen.lost[LossPartition] != 1 {
		t.Errorf("answer delivered %d times, lost by partition %d times; want 0 and 1", seen.to1, seen.lost[LossPartition])
	}
}

// AC-09 (c): node 1 crashes after the request was delivered and restarts before
// the delivery time of the answer: it is not delivered, also not to the new instance.
func TestAC09c_ReplyToACrashedInstanceIsNotDelivered(t *testing.T) {
	f := Faults{Crashes: []Crash{{Node: 1, At: ac09At + 6*ms, Type: CrashProcess, RestartAt: ac09At + 8*ms}}}
	_, seen := ac09Case(t, f)
	if seen.to1 != 0 || seen.lost[LossClosed] != 1 {
		t.Errorf("answer delivered %d times, lost as closed %d times; want 0 and 1", seen.to1, seen.lost[LossClosed])
	}
}

// AC-09 (d): a Reply with a frame that is not a BlockResponse delivers nothing.
func TestAC09d_ReplyWithAVoteDeliversNothing(t *testing.T) {
	c := &syncCase{seed: 1, target: 30}
	_, keys := validators(1)
	c.setup = func(c *syncCase, s *sim) {
		s.at(ac09At, func() {
			conn := mkConn(1, 2, s.inst[1], s.inst[2])
			n := len(s.q)
			(&simNet{s: s, self: 2}).Reply(conn, voteFrame(t, keys[2], types.Vote{Kind: types.KindPrevote, Height: 1_000_000, Validator: 2}))
			if len(s.q) != n {
				t.Error("a Reply with a Vote frame queued a delivery")
			}
			(&simNet{s: s, self: 2}).Reply(conn, respFrame(t, types.BlockResponseMsg{Height: 1_000_000}))
			if len(s.q) != n+1 {
				t.Error("positive control: a Reply with a BlockResponse frame queued no delivery")
			}
		})
	}
	c.run()
	c.wantPass(t)
}

// AC-09 (e): each Send and Broadcast delivery arrives with from = Unknown and a
// conn that a Reply of the receiver turns into a delivery to the sender.
func TestAC09e_DeliveryValuesAndConnection(t *testing.T) {
	type pair struct{ sender, receiver int }
	want := map[types.Height]pair{}
	got := 0
	deliveries := 0
	c := &syncCase{seed: 5, target: 10}
	c.setup = func(c *syncCase, s *sim) {
		s.onDeliver = func(to, sender int, from node.Peer, conn node.ConnID, frame []byte) {
			if from != node.Unknown { // a Reply of this test
				m, ok := decodeResp(frame)
				p, known := want[m.Height]
				if !ok || !known || to != p.sender || int(from) != p.receiver {
					t.Errorf("a reply arrives at node %d with from %d (height %d)", to, from, m.Height)
				}
				got++
				return
			}
			deliveries++
			rq, rp, _, _, ok := connParts(conn)
			if !ok || rq != sender || rp != to {
				t.Errorf("conn of a delivery %d -> %d reads as %d -> %d (ok %v)", sender, to, rq, rp, ok)
				return
			}
			if len(want) < 60 {
				h := types.Height(1_000_000 + len(want))
				want[h] = pair{sender, to}
				(&simNet{s: s, self: to}).Reply(conn, respFrame(t, types.BlockResponseMsg{Height: h}))
			}
		}
	}
	c.run()
	c.wantPass(t)
	if deliveries == 0 || got != len(want) || len(want) != 60 {
		t.Errorf("%d deliveries, %d replies queued, %d replies delivered; want 60 and 60", deliveries, len(want), got)
	}
}

// AC-10 (b): the answer of node 2 is delayed so that node 2 restarts before the
// delivery time: it has no effect on the attempt of node 1, which asks the next peer.
func TestAC10b_AnswerOverARestartHasNoEffect(t *testing.T) {
	mk := func(crashes []Crash) *syncCase {
		c := &syncCase{seed: 3, target: 10, faults: Faults{Delay: fixed5ms, Crashes: crashes}}
		c.setup = func(c *syncCase, s *sim) { s.filter = dropPrecommits(1, 2) }
		return c
	}
	probe := mk(nil)
	p := -1
	var td time.Duration
	probe.setup = func(c *syncCase, s *sim) {
		s.filter = dropPrecommits(1, 2)
		s.onDeliver = func(to, sender int, from node.Peer, conn node.ConnID, frame []byte) {
			if h, ok := decodeReq(frame); ok && sender == 1 && p < 0 {
				p, td = to, s.now
				if h != 2 {
					t.Errorf("first request of node 1 is for height %d, want 2", h)
				}
			}
		}
	}
	probe.run()
	if p < 0 {
		t.Fatal("node 1 sent no request in the probe run")
	}
	c := mk([]Crash{{Node: p, At: td + ms, Type: CrashProcess, RestartAt: td + 3*ms}})
	closed := 0
	c.obs = func(o Observation) {
		if o.Kind == ObsLoss && o.Reason == LossClosed && o.Node == 1 && o.From == p {
			closed++
		}
	}
	c.run()
	c.wantPass(t)
	if closed != 1 {
		t.Errorf("%d answers of node %d lost as closed, want 1", closed, p)
	}
	if q := c.wantSync(t, 1, 2); q == p {
		t.Errorf("node 1 committed height 2 from node %d: the answer of the old connection was accepted", p)
	}
}

// ---- AC-14

// AC-14 (a): a lost decision, no crash. Node 3 misses the precommits of height 2.
func TestAC14a_LostDecisionIsCaughtUpBySync(t *testing.T) {
	c := runTwice(t, func() *syncCase {
		return &syncCase{seed: 11, target: target, faults: Faults{TimeLimit: 10 * time.Second},
			setup: func(c *syncCase, s *sim) { s.filter = dropPrecommits(3, 2) }}
	})
	c.wantPass(t)
	c.wantSync(t, 3, 2)
}

// equivocation tracks the signed messages of one node by (kind, height, round).
type equivocation struct {
	seen map[[3]uint64]types.Value
	bad  int
}

// frame reads a frame that the node sends; votes of other validators (retransmitted) do not count.
func (e *equivocation) frame(self types.ValidatorIndex, f []byte) {
	if v, ok := decodeVote(f); ok && v.Validator == self {
		e.add([3]uint64{uint64(v.Kind), uint64(v.Height), uint64(v.Round)}, v.Value)
	} else if p, ok := decodeProposalValue(f); ok && p.Validator == self {
		e.add([3]uint64{uint64(types.KindProposal), uint64(p.Height), uint64(p.Round)}, types.ValueOf(p.Value))
	}
}

func (e *equivocation) add(k [3]uint64, v types.Value) {
	if old, ok := e.seen[k]; ok && old != v {
		e.bad++
	}
	e.seen[k] = v
}

// AC-14 (b): node 2 crashes at its height 2 and restarts after the others reached
// height 6. It catches up by sync and signs nothing that conflicts with its past.
func TestAC14b_CrashedNodeCatchesUpBySync(t *testing.T) {
	const seed = 7
	times, _ := faultFree(t, seed)
	crashAt := times[2][2] + ms
	probe := &syncCase{seed: seed, target: 40, faults: Faults{TimeLimit: 20 * time.Second, Crashes: []Crash{{Node: 2, At: crashAt, Type: CrashProcess}}}}
	var at6 time.Duration
	probe.rec = func(kind byte, n int, _ []byte) {
		if kind == recDecide && at6 == 0 && len(probe.src.decides[0]) >= 6 && len(probe.src.decides[1]) >= 6 && len(probe.src.decides[3]) >= 6 {
			at6 = probe.s.now
		}
	}
	probe.run()
	if at6 == 0 {
		t.Fatal("the others did not reach height 6 in the probe run")
	}
	var eq *equivocation
	var atCrash int
	c := runTwice(t, func() *syncCase {
		eq = &equivocation{seen: map[[3]uint64]types.Value{}}
		c := &syncCase{seed: seed, target: target,
			faults: Faults{TimeLimit: 30 * time.Second, Crashes: []Crash{{Node: 2, At: crashAt, Type: CrashProcess, RestartAt: at6 + ms}}}}
		c.setup = func(c *syncCase, s *sim) {
			s.onFrame = func(n int, f []byte) {
				if n == 2 {
					eq.frame(2, f)
				}
			}
		}
		c.obs = func(o Observation) {
			if o.Kind == ObsCrash && o.Node == 2 {
				atCrash = len(c.src.decides[2])
			}
		}
		return c
	})
	c.wantPass(t)
	if atCrash != 2 {
		t.Fatalf("node 2 crashes at height %d, want 2", atCrash)
	}
	for h := types.Height(3); h <= 6; h++ {
		c.wantSync(t, 2, h)
	}
	if len(eq.seen) == 0 || eq.bad != 0 {
		t.Errorf("node 2 signed %d messages, %d of them conflict with an earlier one", len(eq.seen), eq.bad)
	}
}

// AC-14 (c): node 3 is silent for the whole run; node 2 misses the precommits of
// height 2 and catches up by sync from node 0 or 1, which needs it for a quorum.
func TestAC14c_SilentValidatorAndALaggingNode(t *testing.T) {
	c := runTwice(t, func() *syncCase {
		return &syncCase{seed: 21, target: target, faults: Faults{TimeLimit: 30 * time.Second, Crashes: silent3},
			setup: func(c *syncCase, s *sim) { s.filter = dropPrecommits(2, 2) }}
	})
	c.wantSilent(t)
	c.wantSync(t, 2, 2)
}

// nilVotes are the signed nil prevotes and precommits of validator 3 for rounds 0..M+1.
func nilVotes(t *testing.T, key ed25519.PrivateKey, h types.Height) [][]byte {
	var out [][]byte
	for r := 0; r <= node.BufferRounds+1; r++ {
		for _, k := range []types.Kind{types.KindPrevote, types.KindPrecommit} {
			out = append(out, voteFrame(t, key, types.Vote{Kind: k, Height: h, Round: types.Round(r), Validator: 3}))
		}
	}
	return out
}

// AC-14 (d): as (c); the first attempt of node 2 loses all its requests; validator
// 3 (silent, faulty) fills the h+1 buffer of node 2 with the nil votes of rounds
// 0..M+1, so that the buffer drops the rounds above the M lowest (the R2-03 stall).
func TestAC14d_R203StallEndsByASecondAttempt(t *testing.T) {
	const seed = 31
	_, keys := validators(seed)
	frames := nilVotes(t, keys[3], 3)
	c := runTwice(t, func() *syncCase {
		dropping, done, dropped, injected := false, false, 0, 0
		c := &syncCase{seed: seed, target: target, faults: Faults{TimeLimit: 30 * time.Second, Crashes: silent3}}
		c.onLog = func(l logEv) {
			switch {
			case l.node == 2 && l.event == "sync_started" && !done:
				dropping = true
			case l.node == 2 && l.event == "sync_ended" && dropping:
				dropping, done = false, true
			}
		}
		c.setup = func(c *syncCase, s *sim) {
			drop := dropPrecommits(2, 2)
			s.filter = func(from, to int, f []byte, reply bool) bool {
				if _, ok := decodeReq(f); ok && from == 2 && dropping {
					dropped++
					return true
				}
				return drop(from, to, f, reply)
			}
		}
		c.obs = func(o Observation) {
			// The first SyncDelay of node 2 that starts at its height 2 (committed height 1).
			if sd, ok := o.Timer.(node.SyncDelay); ok && o.Kind == ObsSchedule && o.Node == 2 && sd.H == 2 && injected == 0 {
				injected = 1
				c.s.at(ms, func() {
					if h := c.s.nodes[2].Height(); h != 1 {
						t.Errorf("node 2 is at height %d at the injection, want 1 (the messages are of h+1)", h)
					}
					for _, f := range frames {
						c.s.inject(0, 2, 3, f, false)
					}
				})
			}
		}
		c.rec = func(kind byte, n int, data []byte) {
			c.facts["dropped"], c.facts["injected"] = dropped, injected
			// The first commit record of height 2 of node 2 (its catch-up): the drop count
			// is read before the commit, at the append.
			if kind == recDecide && n == 2 && types.Height(be64(data)) == 2 && c.facts["catchups"] == 0 {
				c.facts["catchups"] = 1
				c.facts["dropsBefore"] = int(c.s.nodes[2].BufferDrops())
			}
		}
		return c
	})
	c.wantSilent(t)
	c.wantSync(t, 2, 2)
	if c.facts["catchups"] != 1 || c.facts["dropsBefore"] < 1 {
		t.Errorf("the buffer of node 2 dropped %d messages before it committed height 2, want 1 or more", c.facts["dropsBefore"])
	}
	// The first attempt asks the 3 other validators; the request to the silent validator 3 is
	// lost by the network model, so 2 requests reach the filter. The attempt gets no block.
	if c.facts["dropped"] != 2 || c.facts["injected"] != 1 {
		t.Errorf("%d requests of the first attempt dropped (want 2), injected %d times (want 1)", c.facts["dropped"], c.facts["injected"])
	}
	for _, l := range c.logs {
		if l.node == 2 && l.event == "sync_ended" {
			if l.attrs["attempt"] != uint64(1) || l.attrs["blocks"] != int64(0) {
				t.Errorf("the first attempt of node 2 ends with attrs %v, want attempt 1 and 0 blocks", l.attrs)
			}
			break
		}
	}
	if got := c.count(2, "sync_started"); got < 2 {
		t.Errorf("node 2 ran %d attempts, want 2 or more", got)
	}
	// The nil votes of validator 3 are of rounds 0..M+1, and the buffer keeps M rounds
	// for each validator, so the rounds above the M lowest are dropped (BufferDrops, above).
	if len(frames) <= 2*node.BufferRounds {
		t.Errorf("%d injected votes do not exceed the buffer bound", len(frames))
	}
}

// AC-14 (e): a signed vote of height 1 + 10^9 does not stop consensus; each
// attempt that it starts also ends.
func TestAC14e_FarFutureVoteStartsAttemptsThatEnd(t *testing.T) {
	const seed = 41
	_, keys := validators(seed)
	far := voteFrame(t, keys[3], types.Vote{Kind: types.KindPrevote, Height: 1 + 1_000_000_000, Validator: 3})
	c := runTwice(t, func() *syncCase {
		c := &syncCase{seed: seed, target: 100, faults: Faults{Delay: Delay{Min: 10 * ms, Max: 30 * ms}}}
		c.setup = func(c *syncCase, s *sim) {
			for _, at := range []time.Duration{time.Second, 2 * time.Second, 3 * time.Second} {
				s.inject(at, 0, 3, far, false)
			}
		}
		return c
	})
	c.wantPass(t)
	if c.s.now < 5*time.Second {
		t.Errorf("the run ends at %v, before the last attempt can end (want 5 s or later)", c.s.now)
	}
	started, ended := c.count(0, "sync_started"), c.count(0, "sync_ended")
	if started < 3 || started != ended {
		t.Errorf("node 0: %d attempts started, %d ended; want 3 or more, equal", started, ended)
	}
}

// AC-14 (f): seed 1328081 happy (RISK-21) passes.
func TestAC14f_Seed1328081Happy(t *testing.T) {
	c := runTwice(t, func() *syncCase { return &syncCase{seed: 1328081, target: target} })
	c.wantPass(t)
}

// AC-14 (g): as (a), and the answers of nodes 0 and 1 to node 3 carry a commit of
// 2f+1 precommits from two rounds (DRV-01). Node 3 commits only from node 2.
func TestAC14g_ForgedMixedRoundAnswersAreRejected(t *testing.T) {
	const seed = 11
	_, keys := validators(seed)
	c := runTwice(t, func() *syncCase {
		c := &syncCase{seed: seed, target: target, faults: Faults{TimeLimit: 10 * time.Second}}
		c.setup = func(c *syncCase, s *sim) {
			drop := dropPrecommits(3, 2)
			s.filter = func(from, to int, f []byte, reply bool) bool {
				if m, ok := decodeResp(f); ok && reply && to == 3 && (from == 0 || from == 1) && m.Found {
					bh := m.Block.Hash()
					cm := types.Commit{Height: m.Height, Round: 0, BlockHash: bh}
					for v := 0; v < 3; v++ { // validator 0 in round 0, validators 1 and 2 in round 1
						r := types.Round(min(v, 1))
						sv := signedVote(t, keys[v], types.Vote{Kind: types.KindPrecommit, Height: m.Height, Round: r, Value: types.ValueOf(bh), Validator: types.ValidatorIndex(v)})
						cm.Sigs = append(cm.Sigs, types.CommitSig{Validator: types.ValidatorIndex(v), Sig: sv.Sig})
					}
					m.Commit = cm
					s.inject(2*ms, to, from, respFrame(t, m), true)
					return true
				}
				return drop(from, to, f, reply)
			}
		}
		c.rec = func(kind byte, n int, data []byte) {
			if kind == recSync && n == 3 && data[8] != 2 {
				t.Errorf("node 3 committed height %d from peer %d, want peer 2", be64(data), data[8])
			}
		}
		return c
	})
	c.wantPass(t)
	c.wantSync(t, 3, 2)
	if got := c.count(3, "sync_rejected"); got == 0 {
		t.Error("node 3 rejected no response: no forged answer reached it")
	}
	for h, p := range c.src.sync[3] {
		if p != 2 {
			t.Errorf("node 3 committed height %d from peer %d, want 2", h, p)
		}
	}
}

// AC-14 (h): a Decide and an accepted answer of height 2 on node 3 give one commit,
// in both orders. A hook holds the precommits of height 2 until node 3 sends its
// BlockRequest{2}, then delivers them close to the answer.
func TestAC14h_DecideAndSyncOfOneHeight(t *testing.T) {
	for _, tc := range []struct {
		name  string
		after time.Duration // the precommits arrive this long after the request is sent
		sync  bool          // the answer comes first
	}{{"decide first", ms, false}, {"answer first", 100 * ms, true}} {
		t.Run(tc.name, func(t *testing.T) {
			var rejected []string // "height/reason" of each sync_rejected line of node 3 (last run)
			c := runTwice(t, func() *syncCase {
				type held struct {
					from  int
					frame []byte
				}
				var hold []held
				released := false
				rejected = nil
				c := &syncCase{seed: 51, target: target, faults: Faults{TimeLimit: 10 * time.Second}}
				c.onLog = func(l logEv) {
					if l.node == 3 && l.event == "sync_rejected" {
						rejected = append(rejected, fmt.Sprintf("%v/%v", l.attrs["height"], l.attrs["reason"]))
					}
				}
				c.setup = func(c *syncCase, s *sim) {
					s.filter = func(from, to int, f []byte, _ bool) bool {
						if v, ok := decodeVote(f); ok && to == 3 && v.Kind == types.KindPrecommit && v.Height == 2 && !released {
							hold = append(hold, held{from, f})
							return true
						}
						return false
					}
					s.onFrame = func(n int, f []byte) {
						if h, ok := decodeReq(f); ok && n == 3 && h == 2 && !released {
							released = true
							for _, x := range hold {
								s.inject(tc.after, 3, x.from, x.frame, false)
							}
						}
					}
				}
				return c
			})
			c.wantPass(t)
			if c.src.commits(3, 2) != 1 {
				t.Fatalf("node 3 has %d commit records of height 2, want 1", c.src.commits(3, 2))
			}
			if _, isSync := c.src.sync[3][2]; isSync != tc.sync {
				t.Errorf("height 2 of node 3 committed by sync = %v, want %v", isSync, tc.sync)
			}
			if !tc.sync { // the answer of height 2 reached node 3 after the Decide, and the node refused it (BS-R1-04)
				found := false
				for _, r := range rejected {
					found = found || r == "2/height"
				}
				if !found {
					t.Errorf("node 3 sync_rejected lines %v, want one with height 2 and reason height", rejected)
				}
			}
			for i := range c.s.stores { // the state of each node is the state of its top block
				top, _ := c.s.stores[i].Height()
				b, _, err := c.s.stores[i].Load(top)
				if err != nil || b.Header.StateHash != c.s.apps[i].StateHash() {
					t.Errorf("node %d: state hash differs from the header of its block %d (%v)", i, top, err)
				}
			}
		})
	}
}

// AC-14 (i): as (c); a nil prevote of validator 3 (silent) of height 4 makes trigger
// (a) with node 3 as the first sync peer; node 2 then commits height 2 from another peer.
func TestAC14i_SilentFirstSyncPeer(t *testing.T) {
	const seed = 21
	_, keys := validators(seed)
	vote := voteFrame(t, keys[3], types.Vote{Kind: types.KindPrevote, Height: 4, Validator: 3})
	c := runTwice(t, func() *syncCase {
		c := &syncCase{seed: seed, target: target, faults: Faults{TimeLimit: 30 * time.Second, Crashes: silent3}}
		c.setup = func(c *syncCase, s *sim) {
			s.filter = dropPrecommits(2, 2)
			injected := false
			c.rec = func(kind byte, n int, data []byte) {
				if kind == recDecide && !injected && n <= 1 && len(c.src.decides[0]) >= 2 && len(c.src.decides[1]) >= 2 {
					injected = true
					s.inject(ms, 2, 3, vote, false)
				}
			}
			c.onLog = func(l logEv) {
				if l.node == 2 && l.event == "sync_started" && c.count(2, "sync_started") == 1 && l.attrs["peer"] != types.ValidatorIndex(3) {
					t.Errorf("the first attempt of node 2 starts with peer %v, want 3", l.attrs["peer"])
				}
			}
		}
		return c
	})
	c.wantSilent(t)
	if p := c.wantSync(t, 2, 2); p == 3 {
		t.Errorf("node 2 committed height 2 from the silent node 3")
	}
	if c.count(2, "sync_started") < 1 {
		t.Error("node 2 started no attempt")
	}
}
