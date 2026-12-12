package sim

// Carried checks of the task byzantine-nodes (slice 3): AC-04 (b) split delivery
// (RAT-80, RISK-24, RISK-32), AC-04 (c) R2-06 (RAT-105), AC-09 far-future votes
// (T-09, T-13), AC-10 invalid proposals (T-11), and the table of the named
// scenarios that the evidence needs (RISK-37, A-05). "Test seeds" are
// fixedSeeds. Each passing case is run two times and the digests must be equal
// (NFR-03). The tests log their per-seed evidence lines in one stable format, in
// the order of the seeds, after the seed group ends.

import (
	"context"
	"encoding/binary"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/byzantine"
	"github.com/adverax/consensus/internal/evidence"
	"github.com/adverax/consensus/internal/node"
	"github.com/adverax/consensus/internal/types"
)

// sameRun requires equal digests, event counts and failures of two runs (NFR-03).
func sameRun(t *testing.T, what string, a, b Result) {
	t.Helper()
	if a.Digest != b.Digest || a.Events != b.Events || a.Failure != b.Failure {
		t.Errorf("%s: two runs differ: %d events %q and %d events %q", what, a.Events, a.Failure, b.Events, b.Failure)
	}
}

// seedGroup runs f on each test seed in parallel subtests and, after all of them
// end, logs the line that each one returned, in the order of the seeds.
func seedGroup(t *testing.T, f func(t *testing.T, seed uint64) string) {
	t.Helper()
	lines := make([]string, len(fixedSeeds))
	t.Run("seeds", func(t *testing.T) {
		for i, seed := range fixedSeeds {
			t.Run(fmt.Sprint(seed), func(t *testing.T) {
				t.Parallel()
				lines[i] = f(t, seed)
			})
		}
	})
	for _, l := range lines {
		if l != "" {
			t.Log(l)
		}
	}
}

// maxCommitRound is the highest round of a commit certificate of an honest node.
func maxCommitRound(s *sim) types.Round {
	var r types.Round
	for _, c := range s.col.commits {
		if s.honest[c.node] {
			r = max(r, c.c.Round)
		}
	}
	return r
}

// evidenceHolders is the number of honest nodes that have Evidence for validator v.
func evidenceHolders(s *sim, v int) int {
	n := 0
	for _, list := range honestEvidence(s) {
		if slices.ContainsFunc(list, func(e evidence.Evidence) bool { return int(e.Validator) == v }) {
			n++
		}
	}
	return n
}

// eventLog is a log handler that gives the event name of each record to a function.
type eventLog struct {
	node int
	on   func(node int, event string)
}

func (eventLog) Enabled(context.Context, slog.Level) bool { return true }
func (h eventLog) Handle(_ context.Context, r slog.Record) error {
	r.Attrs(func(a slog.Attr) bool {
		if a.Key == "event" {
			h.on(h.node, a.Value.String())
		}
		return true
	})
	return nil
}
func (h eventLog) WithAttrs([]slog.Attr) slog.Handler { return h }
func (h eventLog) WithGroup(string) slog.Handler      { return h }

// authenticated reports whether a frame is a proposal or a vote that passes C2
// ingress steps 1 and 2 at an honest node; it returns the message height and
// whether it is a vote.
func authenticated(s *sim, frame []byte) (h types.Height, isVote, ok bool) {
	typ, body, err := types.DecodeFrame(frame)
	if err != nil {
		return 0, false, false
	}
	switch typ {
	case types.FrameProposal:
		m, err := types.DecodeProposal(body)
		if err != nil || m.ChainID != chainID || !m.Proposal.Verify(chainID, s.vs) ||
			m.Block.Hash() != m.Proposal.Proposal.Value || m.Block.Header.Height != m.Proposal.Proposal.Height {
			return 0, false, false
		}
		return m.Proposal.Proposal.Height, false, true
	case types.FrameVote:
		m, err := types.DecodeVote(body)
		if err != nil || m.ChainID != chainID || !m.Vote.Verify(chainID, s.vs) {
			return 0, false, false
		}
		return m.Vote.Vote.Height, true, true
	}
	return 0, false, false
}

// ---- AC-04 (b): split delivery (RISK-24 shape)

type splitRun struct {
	s    *sim
	res  Result
	prop map[[3]uint64]types.Hash  // (receiver, height, round) -> value of the first proposal of b that the receiver got
	prev map[[3]uint64]types.Value // the same for the first prevote of b
}

func splitDelivery(seed uint64) *splitRun {
	r := &splitRun{prop: map[[3]uint64]types.Hash{}, prev: map[[3]uint64]types.Value{}}
	b := int(seed % nodes)
	cfg := Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: 10, NonHonest: []int{b},
		Faults: Faults{Delay: Delay{Min: ms, Max: 1500 * ms}, HasGST: true, GST: 5 * time.Second, Delta: 20 * ms, PostLoss: 0, TimeLimit: 60 * time.Second},
		byz: &byzSpec{node: b, cfg: byzantine.Config{
			Behaviors: byzantine.EquivocatingProposer | byzantine.DoubleVote,
			Split:     byzantine.SplitToX, VoteDelivery: byzantine.VotesSplitToX}},
		onNew: func(s *sim) {
			r.s = s
			s.onDeliver = func(to, _ int, _ node.Peer, _ node.ConnID, frame []byte) {
				m, ok := decodeSigned(frame)
				if !s.honest[to] || !ok || int(m.validator) != b {
					return
				}
				k := [3]uint64{uint64(to), uint64(m.h), uint64(m.r)}
				switch m.kind {
				case types.KindProposal:
					if _, seen := r.prop[k]; !seen {
						r.prop[k] = m.val.Hash
					}
				case types.KindPrevote:
					if _, seen := r.prev[k]; !seen {
						r.prev[k] = m.val
					}
				}
			}
		}}
	r.s, r.res = runSim(cfg, nil)
	return r
}

// first tells whether the first proposal and the first prevote of b that node to
// got in the round of alt are the block with hash v and its id.
func (r *splitRun) first(to int, alt byzantine.Alteration, v types.Hash) bool {
	k := [3]uint64{uint64(to), uint64(alt.Height), uint64(alt.Round)}
	p, ok := r.prop[k]
	if !ok || p != v {
		return false
	}
	pv, ok := r.prev[k]
	return ok && pv.Present && pv.Hash == v
}

// shapes counts the rounds of b with the RISK-24 shape: X got v and id(v) first,
// each of the other two honest nodes got w and id(w) first. rounds is the number
// of rounds of b with a second block.
func (r *splitRun) shapes() (shape, rounds int) {
	a := r.s.scn.actor
	x, b := int(a.X()), r.s.scn.plan.b
	for _, alt := range a.Alterations() {
		if alt.Kind != "second" {
			continue
		}
		rounds++
		ok := r.first(x, alt, alt.Original)
		for i := 0; i < nodes && ok; i++ {
			if i != x && i != b {
				ok = r.first(i, alt, alt.Hash)
			}
		}
		if ok {
			shape++
		}
	}
	return shape, rounds
}

// AC-04 (b): each seed passes; over the seeds the shape count is above zero; the
// log gives, for each seed, the number of honest nodes with Evidence and the
// highest commit round (RISK-32 evidence).
func TestBN_AC04b_SplitDelivery(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	totalShapes, noEvidence := 0, 0
	seedGroup(t, func(t *testing.T, seed uint64) string {
		a, b := splitDelivery(seed), splitDelivery(seed)
		sameRun(t, fmt.Sprintf("split seed %d", seed), a.res, b.res)
		if a.res.Failure != "" {
			t.Errorf("seed %d: %s: %s", seed, a.res.Failure, a.res.Detail)
			logLiveness(t, fmt.Sprintf("AC-04b seed %d", seed), a.res)
			return fmt.Sprintf("AC04B seed=%d result=%s", seed, a.res.Failure)
		}
		shape, rounds := a.shapes()
		bz := byzOf(a.res)
		holders := evidenceHolders(a.s, bz)
		for node, list := range honestEvidence(a.s) { // no Evidence names an honest validator
			for _, e := range list {
				if int(e.Validator) != bz {
					t.Errorf("seed %d: node %d has Evidence for validator %d, who is honest", seed, node, e.Validator)
				}
			}
		}
		mu.Lock()
		totalShapes += shape
		if holders == 0 {
			noEvidence++
		}
		mu.Unlock()
		bd := a.res.Checks.Bound
		return fmt.Sprintf("AC04B seed=%d result=pass b=%d X=%d rounds_of_b_with_second_block=%d shape_rounds=%d evidence_nodes=%d highest_commit_round=%d bound=%s ratio=%.3f",
			seed, bz, a.s.scn.actor.X(), rounds, shape, holders, maxCommitRound(a.s), bd.Status, bd.Ratio)
	})
	t.Logf("AC04B total shape_rounds=%d seeds_without_evidence=%d", totalShapes, noEvidence)
	if totalShapes == 0 {
		t.Error("no round of b has the shape (X: v and id(v) first; the other two: w and id(w) first): the check is vacuous")
	}
}

// ---- AC-04 (c): R2-06, two conflicting prevotes of height h+1 at a node that is at height h

const r206Height types.Height = 4 // h

type r206Run struct {
	s          *sim
	res        Result
	x, b       int
	deliveries int
	atDelivery []types.Height // the committed height of X at each delivery of a frame of the pair
	pair       map[string]bool
	pairVals   []types.Hash
	sentAt     time.Duration
	started    bool
	endAt      time.Duration
	triggered  bool
}

func r206(seed uint64) *r206Run {
	h := r206Height
	r := &r206Run{b: int(seed % nodes), pair: map[string]bool{}}
	r.x = (r.b + 1) % nodes
	capturing := false
	cfg := Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: 10, NonHonest: []int{r.b}, Faults: Faults{TimeLimit: 60 * time.Second},
		byz: &byzSpec{node: r.b},
		onNew: func(s *sim) {
			r.s = s
			// The drop window to X: from the start of height h until 200 ms after the pair.
			s.filter = func(from, to int, frame []byte, reply bool) bool {
				if to != r.x {
					return false
				}
				if !r.started {
					for i := range s.rep {
						if s.rep[i].h >= h-1 {
							r.started = true
						}
					}
				}
				if !r.started || (r.endAt != 0 && s.now >= r.endAt) {
					return false
				}
				if typ, _, err := types.DecodeFrame(frame); err == nil && typ == types.FrameBlockResponse {
					return true
				}
				m, ok := decodeSigned(frame)
				return ok && (m.h >= h+2 || (m.kind == types.KindPrecommit && m.h == h))
			}
			s.onFrame = func(n int, frame []byte) {
				if capturing && n == r.b {
					r.pair[string(sum(frame))] = true
					if m, ok := decodeSigned(frame); ok {
						r.pairVals = append(r.pairVals, m.val.Hash)
					}
				}
			}
			s.onDeliver = func(to, _ int, _ node.Peer, _ node.ConnID, frame []byte) {
				if to == r.x && r.pair[string(sum(frame))] {
					r.deliveries++
					r.atDelivery = append(r.atDelivery, s.nodes[to].Height())
				}
			}
		}}
	r.s, r.res = runSim(cfg, func(kind byte, n int, data []byte) {
		// The node of b commits height h: it starts height h+1. The pair goes out at
		// the same virtual time, after the current event.
		if kind != recDecide || n != r.b || r.triggered || types.Height(binary.BigEndian.Uint64(data)) != h {
			return
		}
		r.triggered = true
		r.s.at(0, func() {
			capturing = true
			r.s.scn.actor.SendConflictingPrevotes(types.ValidatorIndex(r.x), h+1, 0)
			capturing = false
			r.sentAt, r.endAt = r.s.now, r.s.now+200*ms
		})
	})
	return r
}

func TestBN_AC04c_R206(t *testing.T) {
	t.Parallel()
	seedGroup(t, func(t *testing.T, seed uint64) string {
		a, b := r206(seed), r206(seed)
		sameRun(t, fmt.Sprintf("R2-06 seed %d", seed), a.res, b.res)
		if a.res.Failure != "" {
			t.Errorf("seed %d: %s: %s", seed, a.res.Failure, a.res.Detail)
			return fmt.Sprintf("AC04C seed=%d result=%s", seed, a.res.Failure)
		}
		h := r206Height
		if !a.triggered || a.deliveries != 2 || len(a.pairVals) != 2 || a.pairVals[0] == a.pairVals[1] {
			t.Fatalf("seed %d: vacuous: pair triggered %v, %d deliveries to X, values %x", seed, a.triggered, a.deliveries, a.pairVals)
		}
		for _, got := range a.atDelivery {
			if got != h-1 {
				t.Errorf("seed %d: the committed height of X at a delivery of the pair is %d, want %d (vacuous)", seed, got, h-1)
			}
		}
		n := 0
		for _, e := range honestEvidence(a.s)[a.x] {
			if e.Kind == types.KindPrevote && int(e.Validator) == a.b && e.Height == h+1 {
				n++
				verifyViaJSON(t, a.s, e)
				va, err1 := types.DecodeSignBytes(e.A.SignBytes)
				vb, err2 := types.DecodeSignBytes(e.B.SignBytes)
				if err1 != nil || err2 != nil || va.Vote == nil || vb.Vote == nil {
					t.Errorf("seed %d: Evidence does not decode", seed)
				} else if got := []types.Hash{va.Vote.Value.Hash, vb.Vote.Value.Hash}; !slices.Contains(a.pairVals, got[0]) && !slices.Contains(a.pairVals, got[1]) {
					t.Errorf("seed %d: the Evidence does not use a vote of the pair", seed)
				}
			}
		}
		if n == 0 {
			t.Errorf("seed %d: node %d has no prevote Evidence of validator %d for height %d", seed, a.x, a.b, h+1)
		}
		for node, list := range honestEvidence(a.s) {
			for _, e := range list {
				if int(e.Validator) != a.b {
					t.Errorf("seed %d: node %d has Evidence for validator %d, who is honest", seed, node, e.Validator)
				}
			}
		}
		return fmt.Sprintf("AC04C seed=%d result=pass b=%d X=%d committed_height_at_deliveries=%v prevote_evidence_h%d=%d pair_at=%v",
			seed, a.b, a.x, a.atDelivery, h+1, n, a.sentAt)
	})
}

// ---- AC-09: far-future votes (T-09, T-13)

type farRun struct {
	s        *sim
	res      Result
	b        int
	expected [nodes]uint64 // authenticated proposal and vote frames delivered with height >= committed + 3
	far      [nodes]int    // of these, the far-future votes
	started  [nodes][]time.Duration
	ended    [nodes][]time.Duration
	end      time.Duration
}

// farTimes are the three send times of the far-future votes (all inside the run).
var farTimes = []time.Duration{100 * ms, 250 * ms, 400 * ms}

func farFuture(seed uint64, target types.Height) *farRun {
	r := &farRun{b: int(seed % nodes)}
	cfg := Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: target, NonHonest: []int{r.b}, Faults: Faults{TimeLimit: 60 * time.Second},
		byz: &byzSpec{node: r.b, cfg: byzantine.Config{}},
		onNew: func(s *sim) {
			r.s = s
			s.newLog = func(i int) slog.Handler {
				return eventLog{node: i, on: func(n int, ev string) {
					switch ev {
					case "sync_started":
						r.started[n] = append(r.started[n], s.now)
					case "sync_ended":
						r.ended[n] = append(r.ended[n], s.now)
					}
				}}
			}
			s.onDeliver = func(to, _ int, _ node.Peer, _ node.ConnID, frame []byte) {
				if !s.honest[to] {
					return
				}
				if h, isVote, ok := authenticated(s, frame); ok && h >= s.nodes[to].Height()+3 {
					r.expected[to]++
					if isVote && h >= byzantine.FarFutureOffset {
						r.far[to]++
					}
				}
			}
			for _, at := range farTimes {
				s.at(at, func() { s.scn.actor.SendFarFuture(s.nodes[r.b].Height() + 1) })
			}
		}}
	r.s, r.res = runSim(cfg, nil)
	if r.s != nil {
		r.end = r.s.now
	}
	return r
}

// AC-09 with target 20 (the AC), and with target 100: the run is long, so that an
// attempt starts 2 s or more before its end and the check "each such attempt also
// ends" is not vacuous.
func TestBN_AC09_FarFuture(t *testing.T) {
	t.Parallel()
	for _, target := range []types.Height{20, 100} {
		t.Run(fmt.Sprintf("target%d", target), func(t *testing.T) { farFutureGroup(t, target) })
	}
}

func farFutureGroup(t *testing.T, target types.Height) {
	seedGroup(t, func(t *testing.T, seed uint64) string {
		oldTotal := 0
		a, b := farFuture(seed, target), farFuture(seed, target)
		sameRun(t, fmt.Sprintf("far-future seed %d", seed), a.res, b.res)
		if a.res.Failure != "" {
			t.Fatalf("seed %d: %s: %s", seed, a.res.Failure, a.res.Detail)
		}
		var line string
		for i := 0; i < nodes; i++ {
			if !a.s.honest[i] {
				continue
			}
			c := a.res.Counts
			if c.SyncDiscards[i] != a.expected[i] {
				t.Errorf("seed %d node %d: SyncDiscards %d, delivered authenticated frames with height >= committed+3: %d", seed, i, c.SyncDiscards[i], a.expected[i])
			}
			if a.far[i] < 3 {
				t.Errorf("seed %d node %d: %d far-future votes delivered, want 3 or more", seed, i, a.far[i])
			}
			if c.BufferDrops[i] != 0 {
				t.Errorf("seed %d node %d: BufferDrops %d, want 0", seed, i, c.BufferDrops[i])
			}
			// Each attempt that starts 2 s or more before the end of the run also ends.
			old := 0
			for k, at := range a.started[i] {
				if at+2*time.Second > a.end {
					continue
				}
				old++
				if k >= len(a.ended[i]) || a.ended[i][k] < at {
					t.Errorf("seed %d node %d: sync_started at %v has no sync_ended", seed, i, at)
				}
			}
			oldTotal += old
			line += fmt.Sprintf(" n%d{discards=%d far=%d drops=%d started=%d ended=%d started_2s_before_end=%d}", i, c.SyncDiscards[i], a.far[i], c.BufferDrops[i], len(a.started[i]), len(a.ended[i]), old)
		}
		if a.end <= farTimes[len(farTimes)-1] {
			t.Errorf("seed %d: the run ends at %v, before the last send at %v", seed, a.end, farTimes[len(farTimes)-1])
		}
		if target == 100 && oldTotal == 0 {
			t.Errorf("seed %d: no sync attempt starts 2 s or more before the end of the run, the clause is vacuous", seed)
		}
		return fmt.Sprintf("AC09 target=%d seed=%d result=pass end=%v%s", target, seed, a.end, line)
	})
}

// ---- AC-10: invalid proposals (T-11)

type invalidRun struct {
	s   *sim
	res Result
}

func invalidProposal(seed uint64) *invalidRun {
	r := &invalidRun{}
	b := int(seed % nodes)
	cfg := Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: 10, NonHonest: []int{b}, Faults: Faults{TimeLimit: 60 * time.Second},
		byz:   &byzSpec{node: b, cfg: byzantine.Config{Behaviors: byzantine.InvalidProposal, InvalidKind: byzantine.InvalidBySeed}},
		onNew: func(s *sim) { r.s = s }}
	r.s, r.res = runSim(cfg, nil)
	return r
}

// AC-10: in each altered round no honest node prevotes for a changed hash and
// each honest prevote of the round is nil; no committed hash is a changed hash;
// both changes occur over the test seeds. In a round with a re-proposal
// (ValidRound >= 0) or a round that the honest nodes skip, an honest node can
// send no prevote at all: the AC speaks of each prevote that exists, so the
// check is on those, and the log counts the altered rounds by the number of
// honest prevotes (all three nil, fewer than three, none).
func TestBN_AC10_InvalidProposal(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	kinds := map[string]int{}
	rounds, withPrevotes, allNil := 0, 0, 0
	seedGroup(t, func(t *testing.T, seed uint64) string {
		a, b := invalidProposal(seed), invalidProposal(seed)
		sameRun(t, fmt.Sprintf("invalid proposal seed %d", seed), a.res, b.res)
		if a.res.Failure != "" {
			t.Fatalf("seed %d: %s: %s", seed, a.res.Failure, a.res.Detail)
		}
		alts := a.s.scn.actor.Alterations()
		changed := map[types.Hash]bool{}
		nRounds, nWith, nAll := 0, 0, 0
		for _, alt := range alts {
			if alt.Kind != "state-hash" && alt.Kind != "tx" {
				t.Errorf("seed %d: alteration kind %q", seed, alt.Kind)
			}
			changed[alt.Hash] = true
			nRounds++
			prevotes := map[types.ValidatorIndex]types.Value{}
			for _, m := range a.s.col.msgs {
				if m.kind != types.KindPrevote || m.h != alt.Height || m.r != alt.Round || int(m.validator) >= nodes || !a.s.honest[m.validator] {
					continue
				}
				prevotes[m.validator] = m.val
				if m.val.Present {
					t.Errorf("seed %d: honest validator %d prevotes %x in the altered round (%d, %d) (changed hash %x)", seed, m.validator, m.val.Hash[:6], alt.Height, alt.Round, alt.Hash[:6])
				}
			}
			if len(prevotes) > 0 {
				nWith++
			}
			if len(prevotes) == 3 {
				nAll++
			}
		}
		for _, c := range a.s.col.commits {
			if bh := c.b.Hash(); changed[bh] {
				t.Errorf("seed %d: node %d commits the changed block %x at height %d", seed, c.node, bh[:6], c.b.Header.Height)
			}
		}
		if nRounds == 0 {
			t.Errorf("seed %d: no altered round", seed)
		}
		perKind := map[string]int{}
		mu.Lock()
		for _, alt := range alts {
			kinds[alt.Kind]++
			perKind[alt.Kind]++
		}
		rounds, withPrevotes, allNil = rounds+nRounds, withPrevotes+nWith, allNil+nAll
		mu.Unlock()
		bd := a.res.Checks.Bound
		return fmt.Sprintf("AC10 seed=%d result=pass b=%d altered_rounds=%d state_hash=%d tx=%d rounds_with_honest_prevotes=%d rounds_with_three_nil_prevotes=%d highest_commit_round=%d bound=%s ratio=%.3f",
			seed, byzOf(a.res), nRounds, perKind["state-hash"], perKind["tx"], nWith, nAll, maxCommitRound(a.s), bd.Status, bd.Ratio)
	})
	t.Logf("AC10 total altered_rounds=%d kinds=%v rounds_with_honest_prevotes=%d rounds_with_three_nil_prevotes=%d", rounds, kinds, withPrevotes, allNil)
	if kinds["state-hash"] == 0 || kinds["tx"] == 0 {
		t.Errorf("both changes must occur over the test seeds: %v", kinds)
	}
	if withPrevotes == 0 {
		t.Error("no altered round has an honest prevote: the check on the prevotes is vacuous")
	}
}

// ---- the table of the named scenarios (the evidence of the verification section)

func countsLine(c *ScenarioCounts) string {
	holders, ev := map[int]bool{}, 0
	for _, e := range c.Evidence {
		holders[e.Node] = true
		ev += e.N
	}
	var inv, bad, disc, drops int
	for i := range c.Invalid {
		inv += c.Invalid[i].Proposal + c.Invalid[i].Vote
		bad += c.BadDelivered[i]
		disc += int(c.SyncDiscards[i])
		drops += int(c.BufferDrops[i])
	}
	a := c.Actor
	s := fmt.Sprintf("actor{sent=%d dropped=%d changed=%d added=%d forged=%d answered=%d} evidence{entries=%d nodes=%d} invalid_message=%d bad_delivered=%d sync_discards=%d buffer_drops=%d",
		totalFrames(a.Sent), totalFrames(a.Dropped), totalFrames(a.Changed), totalFrames(a.Added), a.Forged, a.Answered, ev, len(holders), inv, bad, disc, drops)
	if c.Crashed >= 0 {
		f := c.F6
		s += fmt.Sprintf(" f6{sent_before=%d sent_after=%d first_sync_peer=%d requests_to_b=%d rejected_b=%d sync_commits=%d from_b=%d kind=%d crash=%v}",
			f.SentBefore, f.SentAfter, f.FirstSyncPeer, f.RequestsToB, f.Rejected[c.Byz], f.SyncCommits(), f.SyncFrom(c.Byz), f.AnswerKind, f.CrashType)
	}
	if c.F5.GST != 0 {
		s += fmt.Sprintf(" f5{hs=%d top=%d}", c.F5.Hs, c.F5.Top)
	}
	return s
}

// TestBN_ScenarioTable logs one line for each named scenario and test seed: the
// result, the time bound status and the largest gap/bound ratio (RISK-37), the
// highest commit round and the A-05 counts.
func TestBN_ScenarioTable(t *testing.T) {
	t.Parallel()
	for _, name := range Scenarios {
		t.Run(name, func(t *testing.T) {
			seedGroup(t, func(t *testing.T, seed uint64) string {
				s, res := namedRun(t, name, seed)
				result := "pass"
				if res.Failure != "" {
					result = res.Failure
					t.Errorf("%s seed %d: %s: %s", name, seed, res.Failure, res.Detail)
					return fmt.Sprintf("TABLE scenario=%s seed=%d result=%s", name, seed, result)
				}
				bd := res.Checks.Bound
				return fmt.Sprintf("TABLE scenario=%s seed=%d result=%s bound=%q ratio=%.3f T0=%v highest_commit_round=%d %s",
					name, seed, result, bd.Status, bd.Ratio, bd.T0, maxCommitRound(s), countsLine(res.Counts))
			})
		})
	}
}
