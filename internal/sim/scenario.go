package sim

// The named failure scenarios S-F1..S-F6 (task byzantine-nodes, A-01..A-05). A
// named scenario is a fixed configuration of the sim whose random choices come
// only from the seed: it sets Faults and NonHonest, puts a Byzantine actor
// (package byzantine) between the node of b and the sim Network, and checks the
// expected result of the failure table after the F-13 oracles (failure name
// "scenario", A-02). The collection of the counts (A-05) only observes: it
// changes no event, no digest and no output of a run.

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/adverax/consensus/internal/byzantine"
	"github.com/adverax/consensus/internal/evidence"
	"github.com/adverax/consensus/internal/node"
	"github.com/adverax/consensus/internal/types"
)

// The scenario names of A-01.
const (
	ScenarioSF1 = "sf1-equivocating-proposer"
	ScenarioSF2 = "sf2-double-vote"
	ScenarioSF3 = "sf3-silent"
	ScenarioSF4 = "sf4-bad-signatures"
	ScenarioSF5 = "sf5-partition"
	ScenarioSF6 = "sf6-crash-restart"
)

// InvScenario is the failure name of a missing expected result (A-02). It comes
// after the F-13 names in the order of failures.
const InvScenario = "scenario"

// Scenarios lists the named scenarios of A-01.
var Scenarios = []string{ScenarioSF1, ScenarioSF2, ScenarioSF3, ScenarioSF4, ScenarioSF5, ScenarioSF6}

// Values of A-01.
const (
	scnTimeLimit   = 60 * time.Second
	sf5Start       = 200 * time.Millisecond
	sf5GST         = 5 * time.Second
	sf5Delta       = 20 * time.Millisecond
	sf6CrashAt     = 300 * time.Millisecond
	sf6RestartAt   = 3 * time.Second
	sf6Target      = 100
	scnTargetShort = 10
)

// byzSpec puts an actor on the Network of node `node` (a test-only seam of the
// sim; the named scenarios set it too). The sim fills ChainID, Validators,
// Self, Key, Rand and StateHash of cfg; the other fields are the behavior.
type byzSpec struct {
	node int
	cfg  byzantine.Config
}

// scenarioPlan is the fixed configuration of a named scenario for one seed.
type scenarioPlan struct {
	faults    Faults
	nonHonest []int
	byz       *byzSpec
	b, c      int // the Byzantine and the crashed node; -1: none
	target    types.Height
}

// planOf gives the configuration of the named scenario for seed (A-01); ok is
// false for a name that is not a named scenario.
func planOf(name string, seed uint64) (scenarioPlan, bool) {
	p := scenarioPlan{b: int(seed % nodes), c: -1, target: scnTargetShort, faults: Faults{TimeLimit: scnTimeLimit}}
	spec := &byzSpec{node: p.b}
	switch name {
	case ScenarioSF1:
		spec.cfg.Behaviors, spec.cfg.Split = byzantine.EquivocatingProposer, byzantine.SplitGroups
	case ScenarioSF2:
		spec.cfg.Behaviors, spec.cfg.VoteDelivery = byzantine.DoubleVote, byzantine.VotesToAll
	case ScenarioSF3:
		spec.cfg.Behaviors = byzantine.Silent
	case ScenarioSF4:
		spec.cfg.Behaviors = byzantine.BadSignature
	case ScenarioSF5:
		p.b, spec = -1, nil
		p.faults = Faults{HasGST: true, GST: sf5GST, Delta: sf5Delta, TimeLimit: scnTimeLimit,
			Partitions: []Partition{{Groups: [][]int{{0, 1}, {2, 3}}, Start: sf5Start, End: sf5GST}}}
	case ScenarioSF6:
		p.c = int(seed % nodes)
		p.b = (p.c + 1 + int(seed/4%3)) % nodes
		p.target = sf6Target
		crash := CrashProcess
		if seed/3%2 == 1 {
			crash = CrashPower
		}
		p.faults.Crashes = []Crash{{Node: p.c, At: sf6CrashAt, Type: crash, RestartAt: sf6RestartAt}}
		spec = &byzSpec{node: p.b}
		spec.cfg.Behaviors, spec.cfg.SyncKind = byzantine.SyncServer, byzantine.SyncKind(seed%3)
	default:
		return scenarioPlan{}, false
	}
	if spec != nil {
		p.nonHonest = []int{p.b}
		p.byz = spec
	}
	return p, true
}

// isZero reports whether f is the zero value (no fault).
func (f Faults) isZero() bool {
	return f.Delay == (Delay{}) && !f.HasGST && f.GST == 0 && f.Delta == 0 && f.PreLoss == 0 && f.PostLoss == 0 &&
		len(f.Partitions) == 0 && len(f.Crashes) == 0 && f.TimeLimit == 0
}

// ---- counts (A-05)

// EvidenceCount is the Evidence of one node instance for one kind and validator.
type EvidenceCount struct {
	Node      int
	Instance  int // 0 for the first instance of the node, 1 after one restart, ...
	Kind      types.Kind
	Validator types.ValidatorIndex
	N         int
}

// InvalidCounts counts the invalid_message events of a node by reason.
type InvalidCounts struct {
	Proposal int // reason "proposal check"
	Vote     int // reason "vote check"
	Other    int
}

// SyncRequest is a BlockRequest of the restarted node of S-F6.
type SyncRequest struct {
	At         time.Duration
	To         int
	Height     types.Height // the height that it asks for
	PeerHeight types.Height // the committed height of the peer at that time
}

// F5Counts are the counts of S-F5 (computed from the commit records).
type F5Counts struct {
	Start, GST time.Duration
	Hs         types.Height // the highest honest commit before Start
	Top        types.Height // the highest honest commit in [Start, GST)
	AfterGST   [nodes]int   // the commits of each honest node at or after GST
}

// F6Counts are the counts of S-F6.
type F6Counts struct {
	CrashType      CrashType
	AnswerKind     byzantine.SyncKind
	SentBefore     int // signed proposals and votes that c sent before its crash
	SentAfter      int // and after its restart
	HeightAtC      types.Height
	OthersAtC      [nodes]types.Height // the committed heights at the restart of c
	Requests       []SyncRequest       // the BlockRequests of c after its restart, in order
	Rejected       [nodes]int          // sync_rejected events of c, by peer
	FirstSyncPeer  int                 // the peer of the first sync_started of c after its restart, -1 if none
	RestartedAt    time.Duration
	SyncCommitSrc  []int // the source peer of each commit of c by sync after its restart
	RequestsToB    int
	FirstRequestOK bool // the first request of c goes to b for a height that b holds
}

// SyncCommits is the number of commits of c by sync after its restart.
func (f *F6Counts) SyncCommits() int { return len(f.SyncCommitSrc) }

// SyncFrom is the number of these commits whose source is peer.
func (f *F6Counts) SyncFrom(peer int) int {
	n := 0
	for _, p := range f.SyncCommitSrc {
		if p == peer {
			n++
		}
	}
	return n
}

// syncSources gives the source peer of each commit of node by sync at or after from.
func syncSources(commits []commitRec, node int, from time.Duration) []int {
	var src []int
	for _, r := range commits {
		if r.node == node && r.sync && r.at >= from {
			src = append(src, r.peer)
		}
	}
	return src
}

// ScenarioCounts are the counts that show that each expected-result check ran
// (A-05). cmd/sim does not print them.
type ScenarioCounts struct {
	Byz, Crashed int // the Byzantine and the crashed node, -1 if none
	Actor        byzantine.Counts
	SentByB      int // frames of the node of b (sends, broadcasts, replies) in the sim send records
	Alterations  []byzantine.Alteration
	X            int // the node that gets both blocks / the first vote (actor.X()), -1 if no actor
	Evidence     []EvidenceCount
	Invalid      [nodes]InvalidCounts
	BadDelivered [nodes]int // frames of b that fail the signature check, delivered to each honest node
	SyncBySource [nodes][nodes]int
	SyncDiscards [nodes]uint64
	BufferDrops  [nodes]uint64
	F5           F5Counts
	F6           F6Counts
}

// ---- state of a run

type instRec struct {
	node int
	n    *node.Node
}

// scenarioState is what a run of a named scenario (or of a run with an actor)
// keeps for the actor hook-up and the counts. It only observes the run.
type scenarioState struct {
	name string
	plan scenarioPlan
	spec *byzSpec

	actor *byzantine.Actor // the actor of the node of b (no scenario restarts that node)
	insts []instRec        // each node instance, in the order of building

	invalid [nodes]InvalidCounts
	bad     [nodes]int
	f6      F6Counts
	sentByB int // the send actions of the node of b that reach the sim network

	restarted   bool // c has restarted
	syncStarted bool // c has started its first sync attempt after the restart
}

func newScenarioState(name string, plan scenarioPlan, spec *byzSpec) *scenarioState {
	st := &scenarioState{name: name, plan: plan, spec: spec}
	st.f6.FirstSyncPeer = -1
	if plan.c >= 0 && len(plan.faults.Crashes) > 0 {
		st.f6.CrashType = plan.faults.Crashes[0].Type
	}
	if spec != nil {
		st.f6.AnswerKind = spec.cfg.SyncKind
	}
	return st
}

// actorSeed is the seed of the random source of the actor of a run.
func actorSeed(seed uint64) uint64 {
	in := binary.BigEndian.AppendUint64([]byte("sim-byz"), seed)
	h := sha256.Sum256(in)
	return binary.BigEndian.Uint64(h[:8])
}

// network gives the Network of node i: the sim Network, or the actor on it (the
// actor is made again with each instance of the node of b).
func (st *scenarioState) network(s *sim, i int, inner node.Network, app interface {
	Execute(types.Block) (types.Hash, error)
}) node.Network {
	if st.spec == nil || st.spec.node != i {
		return inner
	}
	cfg := st.spec.cfg
	cfg.ChainID, cfg.Validators, cfg.Self, cfg.Key = chainID, s.vs, types.ValidatorIndex(i), s.keys[i]
	cfg.Rand = rand.New(rand.NewPCG(actorSeed(s.seed), 0x62797a616e74696e))
	cfg.StateHash = app.Execute
	st.actor = byzantine.New(cfg, inner)
	return st.actor
}

// ---- hooks of the sim

// onSend sees each send action of node (recordSend): the signed proposals and
// votes that c sends before its crash and after its restart.
func (st *scenarioState) onSend(node int, frame []byte) {
	if node == st.plan.b {
		st.sentByB++ // a send, broadcast or reply of the node of b reaches the sim network
	}
	if node != st.plan.c {
		return
	}
	if m, ok := decodeSigned(frame); ok && int(m.validator) == node {
		if st.restarted {
			st.f6.SentAfter++
		} else {
			st.f6.SentBefore++
		}
	}
}

// onCopy sees each copy of a frame that a node sends to one receiver.
func (st *scenarioState) onCopy(s *sim, from, to int, frame []byte) {
	if from != st.plan.c || !st.restarted || to == from {
		return
	}
	typ, body, err := types.DecodeFrame(frame)
	if err != nil || typ != types.FrameBlockRequest {
		return
	}
	m, err := types.DecodeBlockRequest(body)
	if err != nil {
		return
	}
	r := SyncRequest{At: s.now, To: to, Height: m.Height, PeerHeight: s.rep[to].h}
	if len(st.f6.Requests) == 0 {
		st.f6.FirstRequestOK = to == st.plan.b && m.Height <= r.PeerHeight
	}
	if to == st.plan.b {
		st.f6.RequestsToB++
	}
	st.f6.Requests = append(st.f6.Requests, r)
}

// drop is the S-F6 drop window (A-01): from the restart of c until its first
// sync_started, each frame to c is dropped except a proposal or vote frame whose
// signer is b.
func (st *scenarioState) drop(to int, frame []byte) bool {
	if st.plan.c < 0 || to != st.plan.c || !st.restarted || st.syncStarted {
		return false
	}
	m, ok := decodeSigned(frame)
	return !(ok && int(m.validator) == st.plan.b)
}

// onDeliver sees each frame before the node gets it: the frames of b that fail
// the signature check and reach an honest node (S-F4 bad frames).
func (st *scenarioState) onDeliver(s *sim, to, sender int, frame []byte) {
	if st.plan.b < 0 || sender != st.plan.b || !s.honest[to] {
		return
	}
	typ, body, err := types.DecodeFrame(frame)
	if err != nil {
		return
	}
	switch typ {
	case types.FrameProposal:
		if m, err := types.DecodeProposal(body); err == nil && m.ChainID == chainID && !m.Proposal.Verify(chainID, s.vs) {
			st.bad[to]++
		}
	case types.FrameVote:
		if m, err := types.DecodeVote(body); err == nil && m.ChainID == chainID && !m.Vote.Verify(chainID, s.vs) {
			st.bad[to]++
		}
	}
}

// onRestart runs before the new instance of a restarted node is built.
func (st *scenarioState) onRestart(node int, at time.Duration) {
	if node == st.plan.c {
		st.restarted, st.f6.RestartedAt = true, at
	}
}

// onStarted runs after the new instance has started.
func (st *scenarioState) onStarted(s *sim, node int) {
	if node == st.plan.c {
		st.f6.HeightAtC = s.nodes[node].Height()
		for i := range s.nodes {
			st.f6.OthersAtC[i] = s.rep[i].h
		}
	}
}

// ---- log handler

// scnLog reads the log events that the counts need and passes each record on.
type scnLog struct {
	inner slog.Handler
	st    *scenarioState
	node  int
}

func (h *scnLog) Enabled(context.Context, slog.Level) bool { return true }

func (h *scnLog) Handle(ctx context.Context, r slog.Record) error {
	var event, reason string
	peer := -1
	r.Attrs(func(a slog.Attr) bool {
		switch a.Key {
		case "event":
			event, _ = a.Value.Any().(string)
		case "reason":
			reason, _ = a.Value.Any().(string)
		case "peer":
			peer = asInt(a.Value.Any())
		}
		return true
	})
	st := h.st
	switch event {
	case "invalid_message":
		c := &st.invalid[h.node]
		switch reason {
		case "proposal check":
			c.Proposal++
		case "vote check":
			c.Vote++
		default:
			c.Other++
		}
	case "sync_started":
		if h.node == st.plan.c && st.restarted {
			if !st.syncStarted {
				st.syncStarted, st.f6.FirstSyncPeer = true, peer
			}
		}
	case "sync_rejected":
		if h.node == st.plan.c && st.restarted && peer >= 0 && peer < nodes {
			st.f6.Rejected[peer]++
		}
	}
	if h.inner.Enabled(ctx, r.Level) {
		return h.inner.Handle(ctx, r)
	}
	return nil
}

func (h *scnLog) WithAttrs(as []slog.Attr) slog.Handler {
	return &scnLog{inner: h.inner.WithAttrs(as), st: h.st, node: h.node}
}

func (h *scnLog) WithGroup(name string) slog.Handler {
	return &scnLog{inner: h.inner.WithGroup(name), st: h.st, node: h.node}
}

func asInt(v any) int {
	switch x := v.(type) {
	case int:
		return x
	case int64:
		return int(x)
	case uint64:
		return int(x)
	case types.ValidatorIndex:
		return int(x)
	}
	return -1
}

// ---- the counts and the expected-result check

// scnInput is the input of the expected-result check (a seam of the tests
// changes it before the check, like oracleInput). The check reads the commit
// records and the Evidence lists, and the counts.
type scnInput struct {
	name    string
	vs      types.ValidatorSet
	honest  [nodes]bool
	faults  Faults
	commits []commitRec
	ev      [nodes][]evidence.Evidence // the Evidence of each honest node, all its instances
	c       *ScenarioCounts
}

// f5Stats computes the S-F5 counts from the commit records.
func f5Stats(commits []commitRec, honest [nodes]bool, start, gst time.Duration) F5Counts {
	f := F5Counts{Start: start, GST: gst}
	for _, r := range commits {
		if !honest[r.node] {
			continue
		}
		h := r.b.Header.Height
		switch {
		case r.at < start:
			f.Hs = max(f.Hs, h)
		case r.at < gst:
			f.Top = max(f.Top, h)
		default:
			f.AfterGST[r.node]++
		}
	}
	return f
}

// counts builds the counts of the run and the Evidence lists.
func (st *scenarioState) counts(s *sim) (*ScenarioCounts, [nodes][]evidence.Evidence) {
	c := &ScenarioCounts{Byz: st.plan.b, Crashed: st.plan.c, X: -1, Invalid: st.invalid, BadDelivered: st.bad, F6: st.f6}
	c.F6.Requests = slices.Clone(st.f6.Requests)
	c.SentByB = st.sentByB
	if st.actor != nil {
		c.Actor = st.actor.Counts()
		c.X = int(st.actor.X())
		c.Alterations = st.actor.Alterations()
	}
	var ev [nodes][]evidence.Evidence
	seen := [nodes]int{}
	for _, in := range st.insts {
		inst := seen[in.node]
		seen[in.node]++
		if !s.honest[in.node] {
			continue
		}
		type key struct {
			kind types.Kind
			v    types.ValidatorIndex
		}
		var order []key
		n := map[key]int{}
		for _, e := range in.n.Evidence() {
			ev[in.node] = append(ev[in.node], e)
			k := key{e.Kind, e.Validator}
			if n[k] == 0 {
				order = append(order, k)
			}
			n[k]++
		}
		for _, k := range order {
			c.Evidence = append(c.Evidence, EvidenceCount{Node: in.node, Instance: inst, Kind: k.kind, Validator: k.v, N: n[k]})
		}
	}
	for _, r := range s.col.commits {
		if r.sync && r.peer >= 0 && r.peer < nodes {
			c.SyncBySource[r.node][r.peer]++
		}
	}
	for i := range s.nodes {
		if s.down[i] {
			continue
		}
		c.SyncDiscards[i], c.BufferDrops[i] = s.nodes[i].SyncDiscards(), s.nodes[i].BufferDrops()
	}
	if len(st.plan.faults.Partitions) > 0 {
		p := st.plan.faults.Partitions[0]
		c.F5 = f5Stats(s.col.commits, s.honest, p.Start, st.plan.faults.GST)
	}
	st.f6sync(c, s.col.commits)
	return c, ev
}

// f6sync fills the sync-commit counts of c after its restart from the records.
func (st *scenarioState) f6sync(c *ScenarioCounts, commits []commitRec) {
	c.F6.SyncCommitSrc = nil
	if st.plan.c < 0 {
		return
	}
	c.F6.SyncCommitSrc = syncSources(commits, st.plan.c, st.plan.faults.Crashes[0].RestartAt)
}

// totalFrames is the sum of a FrameCounts.
func totalFrames(f byzantine.FrameCounts) uint64 {
	var n uint64
	for _, x := range f {
		n += x
	}
	return n
}

// evidenceN is the number of Evidence entries of node (-1: any honest node) for
// a kind (0: any) and a validator (-1: any).
func (c *ScenarioCounts) evidenceN(node int, kind types.Kind, v int) int {
	n := 0
	for _, e := range c.Evidence {
		if (node < 0 || e.Node == node) && (kind == 0 || e.Kind == kind) && (v < 0 || int(e.Validator) == v) {
			n += e.N
		}
	}
	return n
}

// check is the expected-result check of the scenario (R-11, A-02): the first
// missing result as text, or "". An unnamed run (a test) has no check.
func (in *scnInput) check() string {
	c := in.c
	missing := func(format string, args ...any) string {
		return fmt.Sprintf("scenario %s: expected result missing: %s", in.name, fmt.Sprintf(format, args...))
	}
	honestEvidence := func() string { // no Evidence names an honest validator (T-07)
		for _, e := range c.Evidence {
			if e.Validator < nodes && in.honest[e.Validator] {
				return missing("node %d has Evidence that names the honest validator %d", e.Node, e.Validator)
			}
		}
		return ""
	}
	switch in.name {
	case ScenarioSF1:
		if len(c.Alterations) == 0 {
			return missing("the actor of validator %d made no second proposal", c.Byz)
		}
		if c.X < 0 || c.evidenceN(c.X, types.KindProposal, c.Byz) == 0 {
			return missing("no proposal Evidence for validator %d on node %d, which receives both proposals", c.Byz, c.X)
		}
		return honestEvidence()
	case ScenarioSF2:
		if c.evidenceN(-1, 0, c.Byz) == 0 {
			return missing("no honest node has Evidence for validator %d", c.Byz)
		}
		if d := honestEvidence(); d != "" {
			return d
		}
		for n := range in.ev {
			for _, e := range in.ev[n] {
				if _, ce := evidence.Verify(e, chainID, in.vs); ce != nil {
					return missing("the Evidence of node %d does not pass the verifier: %v", n, ce)
				}
			}
		}
	case ScenarioSF3:
		if t := totalFrames(c.Actor.Sent); t != 0 || c.Actor.Answered != 0 {
			return missing("the actor of validator %d sent %d frames and %d answers, want none", c.Byz, t, c.Actor.Answered)
		}
		if c.SentByB != 0 {
			return missing("%d frames of validator %d reached the network in the send records of the sim, want none", c.SentByB, c.Byz)
		}
	case ScenarioSF4:
		if c.evidenceN(-1, 0, -1) != 0 {
			return missing("an honest node made Evidence from a discarded frame")
		}
		for n := range in.honest {
			if !in.honest[n] {
				continue
			}
			got := c.Invalid[n].Proposal + c.Invalid[n].Vote
			switch {
			case c.BadDelivered[n] == 0:
				return missing("no bad frame reached node %d", n)
			case got != c.BadDelivered[n]:
				return missing("node %d logs %d invalid_message events for %d bad frames", n, got, c.BadDelivered[n])
			}
		}
	case ScenarioSF5:
		f := f5Stats(in.commits, in.honest, c.F5.Start, c.F5.GST)
		switch {
		case f.Hs < 1:
			return missing("no honest node commits a height before the partition")
		case f.Top > f.Hs+1:
			return missing("an honest node commits height %d in [%v, %v), above Hs+1 = %d", f.Top, f.Start, f.GST, f.Hs+1)
		}
		for n := range in.honest {
			if in.honest[n] && f.AfterGST[n] == 0 {
				return missing("node %d commits no height after GST", n)
			}
		}
	case ScenarioSF6:
		return in.checkF6(missing)
	}
	return ""
}

func (in *scnInput) checkF6(missing func(string, ...any) string) string {
	c := in.c
	f, b, cn := &c.F6, c.Byz, c.Crashed
	if f.RestartedAt == 0 {
		return missing("node %d did not restart", cn)
	}
	for i := range in.honest {
		if in.honest[i] && i != cn && f.OthersAtC[i] < f.HeightAtC+2 {
			return missing("at the restart of node %d (height %d) node %d is at height %d, less than two heights above", cn, f.HeightAtC, i, f.OthersAtC[i])
		}
	}
	if f.SentBefore == 0 || f.SentAfter == 0 {
		return missing("node %d sent %d signed messages before its crash and %d after its restart", cn, f.SentBefore, f.SentAfter)
	}
	if f.FirstSyncPeer != b {
		return missing("the first sync attempt of node %d starts with peer %d, want the Byzantine validator %d", cn, f.FirstSyncPeer, b)
	}
	if !f.FirstRequestOK {
		return missing("the first request of node %d does not ask validator %d for a height that it holds", cn, b)
	}
	switch f.AnswerKind {
	case byzantine.SyncNoAnswer:
		if c.Actor.Answered != 0 || f.Rejected[b] != 0 {
			return missing("validator %d answered a request (kind 2: no answer)", b)
		}
	default:
		if c.Actor.Forged == 0 {
			return missing("validator %d sent no forged answer (kind %d)", b, f.AnswerKind)
		}
		if f.Rejected[b] == 0 {
			return missing("node %d did not reject the forged answer of validator %d", cn, b)
		}
	}
	src := F6Counts{SyncCommitSrc: syncSources(in.commits, cn, f.RestartedAt)}
	switch {
	case src.SyncCommits() == 0:
		return missing("node %d commits no height by block sync after its restart", cn)
	case src.SyncFrom(b) > 0:
		return missing("node %d commits %d heights by block sync from validator %d, who is not honest", cn, src.SyncFrom(b), b)
	}
	return ""
}

// scenarioVerdict sets the counts of the result and, if the oracles found no
// failure, runs the expected-result check (A-02: the name "scenario" comes after
// the F-13 names).
func (s *sim) scenarioVerdict(res Result) Result {
	st := s.scn
	counts, ev := st.counts(s)
	res.Counts = counts
	if res.Failure != "" || st.name == ScenarioHappy {
		return res
	}
	cc := *counts
	in := scnInput{name: st.name, vs: s.vs, honest: s.honest, faults: s.faults, commits: slices.Clone(s.col.commits), ev: ev, c: &cc}
	if s.scnTweak != nil {
		s.scnTweak(&in)
	}
	if d := in.check(); d != "" {
		res.Failure, res.Detail = InvScenario, d
	}
	return res
}
