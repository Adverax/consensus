// Package node connects the consensus core to its ports (contract C2). A node
// runs on one goroutine: each public call pushes to the input queue Q and then
// processes Q until it is empty. The runtime, not the node, owns goroutines,
// sockets and timers.
//
// The node has the ingress, the sign guard with the write-ahead log, the
// commit path and the restart of contract C2.
//
// Retransmission (task retransmission): Start schedules a RetransmitTick, and
// each tick schedules the next one after P and broadcasts the own signed
// proposals of the current height and the votes of the core's KnownVotes.
//
// Mempool (task mempool): SubmitTx and the Tx frame add transactions to a
// bounded pool (package mempool); the proposer puts them in its block; a commit
// removes them.
package node

import (
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/adverax/consensus/internal/app"
	"github.com/adverax/consensus/internal/chain"
	"github.com/adverax/consensus/internal/consensus"
	"github.com/adverax/consensus/internal/evidence"
	"github.com/adverax/consensus/internal/mempool"
	"github.com/adverax/consensus/internal/types"
	"github.com/adverax/consensus/internal/wal"
)

// Peer is the index of the peer that sent a frame on an outbound connection,
// or Unknown for a frame on an inbound connection.
type Peer int32

// Unknown is the Peer of a frame on an inbound connection.
const Unknown Peer = -1

// ConnID identifies the connection that carried a frame, for Network.Reply.
type ConnID uint64

// Network sends frames. Calls are non-blocking and best effort, and never call
// back into the node on the same stack.
type Network interface {
	Send(to types.ValidatorIndex, frame []byte)
	Broadcast(frame []byte)
	Reply(conn ConnID, frame []byte)
}

// TimerEvent is delivered back to OnTimer.
type TimerEvent interface{ isTimerEvent() }

// ConsensusTimeout is the timer event of a core ScheduleTimeout.
type ConsensusTimeout struct{ In consensus.TimeoutIn }

func (ConsensusTimeout) isTimerEvent() {}

// RetransmitTick is the timer event of the retransmission period (C2
// Retransmission). The node schedules the first tick in Start and the next one
// on each tick.
type RetransmitTick struct{}

func (RetransmitTick) isTimerEvent() {}

// defaultRetransmit is P when Config.RetransmitPeriod is zero or negative
// (retransmission task A-01, A-02): half of the 1 s timeout base.
const defaultRetransmit = 500 * time.Millisecond

// Timers calls OnTimer(ev) on the node goroutine after d.
type Timers interface {
	After(d time.Duration, ev TimerEvent)
}

// Clock is for logs only.
type Clock interface{ Now() time.Time }

// WAL records intents before signing (C2 WAL port, C5). SyncDir is the
// directory sync of restart step 1. An error of Persist, Load, Segments,
// CleanTemps or SyncDir stops the node; a DropBelow error is logged.
type WAL interface {
	Persist(wal.Intent) error
	Load(h types.Height) ([]wal.Intent, consensus.Snapshot, error)
	Segments() ([]types.Height, error)
	CleanTemps() error
	SyncDir() error
	DropBelow(h types.Height) error
}

// BlockStore keeps the committed chain (C2 BlockStore port, C5). SyncDir is the
// directory sync of restart step 1. After Start, an error of any method stops
// the node.
type BlockStore interface {
	Append(b types.Block, c types.Commit) error
	Height() (types.Height, error)
	LastHash() (types.Hash, error)
	Load(h types.Height) (types.Block, types.Commit, error)
	CleanTemps() error
	SyncDir() error
}

// App is the replicated state machine (C2 revision 16).
type App interface {
	Apply(b types.Block) error                 // commit path step 3; restart step 2 (replay)
	StateHash() types.Hash                     // state hash of the current state
	Execute(b types.Block) (types.Hash, error) // no state change
	Get(key []byte) (value []byte, ok bool)    // no state change
}

// Signer signs sign bytes with the validator key (ed25519, deterministic).
type Signer interface {
	Sign(signBytes []byte) types.Signature
}

// BufferRounds is the value of M (C2 step 5, consensus-core A-02) that the
// runtime and the sim give to Config.BufferRounds.
const BufferRounds = 4

// Config is the static configuration of a node.
type Config struct {
	ChainID    string
	Self       types.ValidatorIndex
	Validators types.ValidatorSet
	Consensus  consensus.Config
	// BufferRounds is M of C2 step 5: the number of lowest rounds per
	// validator that the h+1 buffer keeps. The consensus-core task tunes it.
	BufferRounds int
	// RetransmitPeriod is P of C2 Retransmission. A value of zero or less gives
	// the default of 500 ms, so a configuration without P never turns
	// retransmission off.
	RetransmitPeriod time.Duration
	// SyncDelay is the time between the first h+1 message and sync trigger (b)
	// (C2 ingress step 5). A value of zero or less gives the default of 1 s.
	SyncDelay time.Duration
	// SyncRequestTimeout is the timeout of one BlockRequest (C2 §Sync). A value
	// of zero or less gives the default of 500 ms.
	SyncRequestTimeout time.Duration
}

// Deps are the ports of a node.
type Deps struct {
	Net    Network
	Timers Timers
	Clock  Clock
	WAL    WAL
	Store  BlockStore
	App    App
	Signer Signer
	Log    *slog.Logger // injected: no package-level default logger
}

// ErrStopped is returned after a fail-stop error (a WAL, store or App error;
// mempool A-02: an App error when the empty proposal list also fails).
var ErrStopped = errors.New("node: stopped")

// Results of SubmitTx (task mempool). Match them with errors.Is.
var (
	// ErrAlreadyCommitted: the transaction is in the committed window (the last
	// mempool.WindowBlocks blocks).
	ErrAlreadyCommitted = errors.New("node: transaction already committed")
	// ErrInvalidTx: the application rules reject the transaction.
	ErrInvalidTx = errors.New("node: invalid transaction")
	// ErrMempoolFull: a limit of the pool forbids a new transaction.
	ErrMempoolFull = errors.New("node: mempool is full")
)

// Node is one validator.
type Node struct {
	cfg  Config
	d    Deps
	core core
	q    []consensus.Input
	err  error // fail-stop error
	pool *mempool.Pool

	det      *evidence.Detector            // the Evidence detector (steps 4 and 5)
	noDetect bool                          // test hook: the detector gets no message
	future   map[futureKey]consensus.Input // authenticated messages of height h+1 (step 5)
	syncSeen uint64                        // messages of height h+2 or more (step 6, sync trigger (a))
	bufDrops uint64                        // h+1 messages that the buffer dropped (bound M rounds for each validator)
	sync     syncState                     // the SyncDelay timer and the sync attempt (sync.go)

	own []ownProposal // the own proposals of the current height, first broadcast frames, ascending round

	guard  guard        // the sign guard (C5): the recorded intents of the current height
	height types.Height // the last height that the block store gave without an error
	// newCore makes the core of restart step 5 (a test seam; the default is consensus.New).
	newCore func(restored *consensus.Snapshot) (core, []consensus.Action)
}

// ownProposal is the frame of an own signed proposal, as first broadcast.
type ownProposal struct {
	round types.Round
	frame []byte
}

// Ingress step 5 (C2): the buffer of authenticated messages of height h+1
// keeps not more than one message per validator per (round, kind), and not more
// than Config.BufferRounds lowest rounds per validator. The Evidence detector
// (package evidence) sees each message of steps 4 and 5 first. The SyncDelay
// timer of step 5 and the sync triggers are in sync.go.
type futureKey struct {
	h         types.Height
	round     types.Round
	kind      types.Kind // KindProposal for proposals
	validator types.ValidatorIndex
}

// core is the part of consensus.Machine that the node uses; tests replace it.
type core interface {
	Handle(consensus.Input) []consensus.Action
	KnownVotes() []types.SignedVote
}

// New makes a node. Call Start to begin.
func New(cfg Config, d Deps) *Node {
	n := &Node{cfg: cfg, d: d, future: map[futureKey]consensus.Input{}, pool: mempool.New(),
		det: evidence.NewDetector(cfg.ChainID, cfg.BufferRounds)}
	n.newCore = func(restored *consensus.Snapshot) (core, []consensus.Action) {
		return consensus.New(cfg.Consensus, cfg.Validators, cfg.Self, ports{n}, restored)
	}
	n.core, _ = n.newCore(nil)
	return n
}

// SyncDiscards counts each authenticated message of height h+2 or more. C2
// step 6 makes each of them sync trigger (a); the message itself gives no core
// input and no buffer entry.
func (n *Node) SyncDiscards() uint64 { return n.syncSeen }

// BufferDrops counts the h+1 messages that the buffer dropped because of its
// bound of M rounds for each validator (the new message, or an evicted one). It
// is a read-only test view.
func (n *Node) BufferDrops() uint64 { return n.bufDrops }

// Err returns the fail-stop error, or nil.
func (n *Node) Err() error { return n.err }

// Height is the last committed height. A block store error stops the node
// (fail-stop); the result is then the last height that the store gave.
func (n *Node) Height() types.Height {
	h, err := n.d.Store.Height()
	if err != nil {
		n.fail("block store height", err)
		return n.height
	}
	n.height = h
	return h
}

// scheduleTick schedules the next RetransmitTick after P.
func (n *Node) scheduleTick() {
	p := n.cfg.RetransmitPeriod
	if p <= 0 {
		p = defaultRetransmit
	}
	n.d.Timers.After(p, RetransmitTick{})
}

// OnTimer delivers a timer event.
func (n *Node) OnTimer(ev TimerEvent) error {
	if n.err != nil {
		return n.err
	}
	switch t := ev.(type) {
	case ConsensusTimeout:
		n.q = append(n.q, t.In)
	case RetransmitTick:
		n.scheduleTick()
		n.retransmit()
	case SyncDelay:
		n.onSyncDelay(t)
	case SyncRequestTimeout:
		n.onRequestTimeout(t)
	}
	return n.drain()
}

// retransmit is the tick of C2 Retransmission: it broadcasts the own signed
// proposals of the current height in ascending round order, then each vote of
// KnownVotes() in its order (retransmission A-08). It does not relay the
// proposals of other validators, and it writes no log line (A-05).
func (n *Node) retransmit() {
	for _, p := range n.own {
		n.d.Net.Broadcast(p.frame)
	}
	for _, sv := range n.core.KnownVotes() {
		n.broadcast(types.FrameVote, types.VoteMsg{ChainID: n.cfg.ChainID, Vote: sv})
	}
}

// SubmitTx adds a transaction that a client sent (task mempool) and broadcasts
// it one time. tx is the transaction bytes; the node keeps its own copy. The
// check order is: fail-stop, application rules, dedupe (pool, then committed
// window), limits. It gives the transaction hash (SHA-256 of tx) with nil for an
// added or pending transaction, and with ErrAlreadyCommitted for a transaction
// in the committed window. Other errors give the zero hash: ErrInvalidTx,
// ErrMempoolFull, or the fail-stop error (matches ErrStopped).
func (n *Node) SubmitTx(tx []byte) (types.Hash, error) {
	if n.err != nil {
		return types.Hash{}, n.err
	}
	h, res, err := n.admit(tx)
	switch {
	case err != nil:
		return types.Hash{}, err
	case res == mempool.Full:
		return types.Hash{}, ErrMempoolFull
	case res == mempool.Committed:
		return h, ErrAlreadyCommitted
	case res == mempool.Added:
		n.broadcast(types.FrameTx, types.TxMsg{Tx: tx})
	}
	return h, nil
}

// Query reads a key of the committed state (C2 node method Query, task
// client-api). value is a copy; ok is false if the state has no such key;
// height is BlockStore.Height() at the read. It changes no state and sends no
// frame. A block store error in the height read stops the node. After a
// fail-stop, err matches ErrStopped.
func (n *Node) Query(key []byte) (value []byte, ok bool, height types.Height, err error) {
	if n.err != nil {
		return nil, false, 0, n.err
	}
	height = n.Height()
	if n.err != nil {
		return nil, false, 0, n.err
	}
	v, ok := n.d.App.Get(key)
	if !ok {
		return nil, false, height, nil
	}
	return append([]byte{}, v...), true, height, nil
}

// admit applies the application rules (ErrInvalidTx) and then the pool to one
// transaction. A relayed transaction (ingress) uses it too.
func (n *Node) admit(tx []byte) (types.Hash, mempool.Result, error) {
	if _, err := app.DecodeTx(tx); err != nil {
		return types.Hash{}, 0, fmt.Errorf("%w: %w", ErrInvalidTx, err)
	}
	h, res := n.pool.Add(tx)
	return h, res, nil
}

// OnMessage processes one frame (ingress, C2). A frame that fails a check is
// discarded and logged; the node never panics on input.
func (n *Node) OnMessage(from Peer, conn ConnID, frame []byte) error {
	if n.err != nil {
		return n.err
	}
	if in, ok := n.ingress(from, conn, frame); ok {
		n.q = append(n.q, in)
	}
	return n.drain()
}

func (n *Node) invalid(from Peer, why string, err error) {
	n.d.Log.Warn("invalid message", "event", "invalid_message", "node", n.cfg.Self, "from", from, "reason", why, "err", err)
}

// ingress runs the ingress rule (steps 1-6) and returns the core input. A
// BlockRequest gets its answer here (R-01), and a BlockResponse goes to the sync
// attempt.
func (n *Node) ingress(from Peer, conn ConnID, frame []byte) (consensus.Input, bool) {
	typ, body, err := types.DecodeFrame(frame) // step 1
	if err != nil {
		n.invalid(from, "frame", err)
		return nil, false
	}
	var in consensus.Input
	var key futureKey
	switch typ {
	case types.FrameProposal:
		m, err := types.DecodeProposal(body)
		if err != nil {
			n.invalid(from, "proposal body", err)
			return nil, false
		}
		p := m.Proposal.Proposal
		// Step 2: chain, sender in the set, signature, and the block bound to the signed hash.
		if m.ChainID != n.cfg.ChainID || !m.Proposal.Verify(n.cfg.ChainID, n.cfg.Validators) ||
			m.Block.Hash() != p.Value || m.Block.Header.Height != p.Height {
			n.invalid(from, "proposal check", nil)
			return nil, false
		}
		in, key = consensus.ProposalIn{Proposal: m.Proposal, Block: m.Block}, futureKey{p.Height, p.Round, types.KindProposal, p.Validator}
	case types.FrameVote:
		m, err := types.DecodeVote(body)
		if err != nil {
			n.invalid(from, "vote body", err)
			return nil, false
		}
		if m.ChainID != n.cfg.ChainID || !m.Vote.Verify(n.cfg.ChainID, n.cfg.Validators) {
			n.invalid(from, "vote check", nil)
			return nil, false
		}
		v := m.Vote.Vote
		in, key = consensus.VoteIn{Vote: m.Vote}, futureKey{v.Height, v.Round, v.Kind, v.Validator}
	case types.FrameTx:
		// A relayed transaction goes to the pool (task mempool). The node never
		// sends a frame because of it, and a transaction that the application
		// rules reject is dropped without an invalid_message event.
		m, err := types.DecodeTx(body)
		if err != nil {
			n.invalid(from, "tx body", err)
			return nil, false
		}
		n.admit(m.Tx)
		return nil, false
	case types.FrameBlockRequest:
		m, err := types.DecodeBlockRequest(body)
		if err != nil {
			n.invalid(from, "block request body", err)
			return nil, false
		}
		n.serve(conn, m.Height)
		return nil, false
	case types.FrameBlockResponse:
		m, err := types.DecodeBlockResponse(body)
		if err != nil {
			n.invalid(from, "block response body", err)
			n.onUndecodable(from)
			return nil, false
		}
		n.onResponse(from, m)
		return nil, false
	default:
		// Hello is the transport's: a valid frame gives no core input, no buffer
		// entry and no state change.
		if _, err := types.DecodeHello(body); err != nil {
			n.invalid(from, "hello body", err)
		}
		return nil, false
	}
	cur := n.Height() + 1
	switch {
	case key.h < cur: // step 3
		return nil, false
	case key.h > cur+1: // step 6: sync trigger (a)
		n.syncSeen++
		n.triggerA(key.validator)
		return nil, false
	}
	n.detect(cur, in)   // steps 4 and 5: the Evidence detector first; it changes nothing else
	if key.h == cur+1 { // step 5
		n.buffer(key, in)
		n.startDelay(key.validator)
		return nil, false
	}
	return in, true // step 4
}

// detect gives an authenticated message of height h or h+1 to the Evidence
// detector (C2 steps 4 and 5). The detector only observes: it changes no core
// input, no buffer entry, no action and no timer. A new Evidence is logged in
// full, in one line (ADR-0006).
func (n *Node) detect(cur types.Height, in consensus.Input) {
	if n.noDetect {
		return
	}
	var o evidence.Observed
	switch in := in.(type) {
	case consensus.ProposalIn:
		p := in.Proposal.Proposal
		sb, err := p.SignBytes(n.cfg.ChainID)
		if err != nil {
			return
		}
		o = evidence.Observed{Validator: p.Validator, Kind: types.KindProposal, Height: p.Height, Round: p.Round, SignBytes: sb, Sig: in.Proposal.Sig}
	case consensus.VoteIn:
		v := in.Vote.Vote
		sb, err := v.SignBytes(n.cfg.ChainID)
		if err != nil {
			return
		}
		o = evidence.Observed{Validator: v.Validator, Kind: v.Kind, Height: v.Height, Round: v.Round, SignBytes: sb, Sig: in.Vote.Sig}
	default:
		return
	}
	if ev, ok := n.det.Observe(cur, o); ok {
		n.d.Log.Warn("equivocation detected", "event", "equivocation_detected", "node", n.cfg.Self, "evidence", ev)
	}
}

// Evidence returns a copy of the Evidence that this node made since the process
// started, in detection order (C7). Changes to the copy do not reach the node.
// Like each call of the node, it runs on the node goroutine.
func (n *Node) Evidence() []evidence.Evidence { return n.det.List() }

// EvidenceCount is the length of Evidence(), without a copy.
func (n *Node) EvidenceCount() int { return n.det.Len() }

// buffer is the h+1 buffer of C2 step 5.
func (n *Node) buffer(key futureKey, in consensus.Input) {
	if _, dup := n.future[key]; dup {
		return
	}
	// The rounds that this validator already has in the buffer.
	rounds := map[types.Round]bool{}
	for k := range n.future {
		if k.validator == key.validator {
			rounds[k.round] = true
		}
	}
	if !rounds[key.round] && len(rounds) >= n.cfg.BufferRounds {
		var highest types.Round = -1
		for r := range rounds {
			highest = max(highest, r)
		}
		if key.round > highest {
			n.bufDrops++
			return // not among the M lowest rounds
		}
		for k := range n.future { // evict the highest round to make room
			if k.validator == key.validator && k.round == highest {
				delete(n.future, k)
				n.bufDrops++
			}
		}
	}
	n.future[key] = in
}

// fail stops the node (fail-stop). The first error stays.
func (n *Node) fail(what string, err error) error {
	if n.err != nil {
		return n.err
	}
	n.err = fmt.Errorf("%w: %s: %v", ErrStopped, what, err)
	n.d.Log.Error("node stopped", "event", "node_stopped", "node", n.cfg.Self, "reason", what, "err", err)
	return n.err
}

// drain processes Q until it is empty or the node stops.
func (n *Node) drain() error {
	for n.err == nil && len(n.q) > 0 {
		in := n.q[0]
		n.q = n.q[1:]
		for _, a := range n.core.Handle(in) {
			if n.err != nil {
				break
			}
			n.process(a)
		}
	}
	return n.err
}

func (n *Node) process(a consensus.Action) {
	switch a := a.(type) {
	case consensus.SendProposal:
		n.sendProposal(a)
	case consensus.SendVote:
		n.sendVote(a)
	case consensus.ScheduleTimeout:
		n.d.Timers.After(a.Delay, ConsensusTimeout{In: consensus.TimeoutIn{H: a.H, R: a.R, Step: a.Step}})
	case consensus.Decide:
		n.commit(a, nil)
	}
}

// guardIntent is action step 0 and the sign guard (C2 §Action processing, C5). It
// refuses (false, with an Error log line and no other effect) an intent whose
// H is not Height()+1 or whose Snap.H is not H, and an intent that the guard
// refuses. A passed intent is recorded in the guard at once; fresh tells that
// the intent is new, so that Persist must write it (C5 rule 1: an identical
// intent is not persisted again).
func (n *Node) guardIntent(i wal.Intent) (fresh, ok bool) {
	h := n.Height()
	if n.err != nil {
		return false, false
	}
	if i.H != h+1 || i.Snap.H != i.H {
		n.logRefusal(i, "step 0: height")
		return false, false
	}
	k, err := keyOf(i.SignBytes)
	if err != nil || k.h != i.H {
		n.logRefusal(i, "step 0: sign bytes")
		return false, false
	}
	switch v := n.guard.check(k, i.SignBytes); v {
	case verdictKnown:
		return false, true
	case verdictNew:
		return true, true
	default:
		n.logRefusal(i, "guard: "+v.String())
		return false, false
	}
}

// logRefusal is the Error line of a refused intent. It has H, R and step when
// the sign bytes decode.
func (n *Node) logRefusal(i wal.Intent, why string) {
	args := []any{"event", "intent_refused", "node", n.cfg.Self, "height", i.H, "reason", why}
	if k, err := keyOf(i.SignBytes); err == nil {
		args = append(args, "round", k.r, "step", k.step)
	}
	n.d.Log.Error("intent refused", args...)
}

// persistAndSign implements steps 0-3 of action processing: the guard, the
// record, then the signature. ok is false after a refusal or a fail-stop. An
// identical intent (rule 1) is not persisted again; it gets the same
// signature.
func (n *Node) persistAndSign(i wal.Intent) (sig types.Signature, ok bool) {
	fresh, ok := n.guardIntent(i)
	if !ok {
		return types.Signature{}, false
	}
	if fresh {
		if err := n.d.WAL.Persist(i); err != nil {
			n.fail("wal persist", err)
			return types.Signature{}, false
		}
	}
	return n.d.Signer.Sign(i.SignBytes), true
}

func (n *Node) sendProposal(a consensus.SendProposal) {
	sb, err := a.Proposal.SignBytes(n.cfg.ChainID)
	if err != nil {
		n.d.Log.Error("bad own proposal", "event", "intent_refused", "node", n.cfg.Self, "err", err)
		return
	}
	sig, ok := n.persistAndSign(wal.Intent{H: a.Proposal.Height, SignBytes: sb, ProposalBlock: &a.Block, Snap: a.Snap})
	if !ok {
		return
	}
	sp := types.SignedProposal{Proposal: a.Proposal, Sig: sig}
	n.q = append(n.q, consensus.ProposalIn{Proposal: sp, Block: a.Block}) // step 4: back of Q
	if frame := n.broadcast(types.FrameProposal, types.ProposalMsg{ChainID: n.cfg.ChainID, Proposal: sp, Block: a.Block}); frame != nil {
		n.keepOwn(ownProposal{round: a.Proposal.Round, frame: frame})
	}
}

// keepOwn keeps an own proposal for retransmission, ordered by round. A second
// proposal of the same round replaces the first.
func (n *Node) keepOwn(p ownProposal) {
	i, found := slices.BinarySearchFunc(n.own, p, func(a, b ownProposal) int { return int(a.round) - int(b.round) })
	if found {
		n.own[i] = p
		return
	}
	n.own = slices.Insert(n.own, i, p)
}

func (n *Node) sendVote(a consensus.SendVote) {
	sb, err := a.Vote.SignBytes(n.cfg.ChainID)
	if err != nil {
		n.d.Log.Error("bad own vote", "event", "intent_refused", "node", n.cfg.Self, "err", err)
		return
	}
	sig, ok := n.persistAndSign(wal.Intent{H: a.Vote.Height, SignBytes: sb, Snap: a.Snap})
	if !ok {
		return
	}
	sv := types.SignedVote{Vote: a.Vote, Sig: sig}
	n.q = append(n.q, consensus.VoteIn{Vote: sv}) // step 4: back of Q
	n.broadcast(types.FrameVote, types.VoteMsg{ChainID: n.cfg.ChainID, Vote: sv})
}

type bodyEncoder interface{ Encode() ([]byte, error) }

// broadcast sends one frame and returns it, or returns nil if it cannot encode.
func (n *Node) broadcast(t types.FrameType, m bodyEncoder) []byte {
	frame := n.encode(t, m)
	if frame != nil {
		n.d.Net.Broadcast(frame)
	}
	return frame
}

// encode returns the frame of an own message, or nil (with an Error log line)
// if it cannot encode.
func (n *Node) encode(t types.FrameType, m bodyEncoder) []byte {
	body, err := m.Encode()
	if err == nil {
		var frame []byte
		if frame, err = types.EncodeFrame(t, body); err == nil {
			return frame
		}
	}
	n.d.Log.Error("cannot encode own message", "event", "encode_failed", "node", n.cfg.Self, "err", err)
	return nil
}

// commit is the commit path (C2) for both sources: append, apply, drop the WAL,
// stop SyncDelay, start H+1. via is nil for a Decide and the sync data for an
// accepted block (log only).
func (n *Node) commit(d consensus.Decide, via *syncVia) {
	h := n.Height()
	if n.err != nil { // the height read failed: no Append
		return
	}
	if d.H != h+1 { // step 1: H <= Height() is ignored
		return
	}
	if err := n.d.Store.Append(d.Block, d.Commit); err != nil { // step 2
		n.fail("block store append", err)
		return
	}
	if err := n.d.App.Apply(d.Block); err != nil { // step 3
		n.fail("app apply", err)
		return
	}
	n.own = nil                                        // retransmission A-04: the own proposals of the height end with it
	n.pool.Commit(d.Block.Txs)                         // mempool A-08: after step 3, before step 6
	n.guard.reset()                                    // the recorded intents of H end with the height
	n.det.Advance(d.H + 1)                             // the detector state of H ends; the kept h+1 messages are now of the current height
	if err := n.d.WAL.DropBelow(d.H + 1); err != nil { // step 4: the node continues (restart step 3 ignores old segments)
		n.d.Log.Warn("drop below failed", "event", "wal_drop_below_failed", "node", n.cfg.Self, "height", d.H+1, "err", err)
	}
	n.sync.delay.running = false          // step 5: a SyncDelay event of this start has no effect
	n.q = append(n.replay(d.H+1), n.q...) // step 6: StartHeight(H+1), then the buffered messages
	args := []any{"event", "decided", "node", n.cfg.Self, "height", d.H, "round", d.R,
		"block_hash", fmt.Sprintf("%x", d.Block.Hash()), "clock", n.d.Clock.Now()}
	if via != nil {
		args = append(args, "source", "sync", "peer", via.peer, "attempt", via.attempt)
	} else {
		args = append(args, "source", "decide")
	}
	n.d.Log.Info("decided", args...)
}

// bufferOrder returns the keys of the h+1 buffer sorted by round, kind and
// validator index.
func (n *Node) bufferOrder() []futureKey {
	var keys []futureKey
	for k := range n.future {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b futureKey) int {
		switch {
		case a.round != b.round:
			return int(a.round) - int(b.round)
		case a.kind != b.kind:
			return int(a.kind) - int(b.kind)
		}
		return int(a.validator) - int(b.validator)
	})
	return keys
}

// replay returns StartHeight{h} followed by the buffered messages (all of
// height h), sorted by round, kind and validator index, and clears the buffer.
func (n *Node) replay(h types.Height) []consensus.Input {
	out := []consensus.Input{consensus.StartHeight{H: h}}
	for _, k := range n.bufferOrder() {
		out = append(out, n.future[k])
	}
	clear(n.future)
	return out
}

// ports are the synchronous services that the core calls.
type ports struct{ n *Node }

func (p ports) expect(h types.Height, state types.Hash) chain.Expect {
	return chain.Expect{ChainID: p.n.cfg.ChainID, Height: h, PrevHash: p.n.lastHash(), StateHash: state,
		Validators: p.n.cfg.Validators}
}

// lastHash is the hash of the last stored block. A block store error stops the
// node, and the result is the zero hash.
func (n *Node) lastHash() types.Hash {
	h, err := n.d.Store.LastHash()
	if err != nil {
		n.fail("block store last hash", err)
	}
	return h
}

// GetValue builds the block of height h on top of the stored chain with the
// first app.MaxTxsPerBlock pending transactions in arrival order. Its StateHash
// is the hash that App.Execute gives for the block (C10: execute before
// propose). The proposal does not remove the transactions from the pool; a
// commit does. Error path (mempool A-02): if Execute rejects the selection, the
// selected transactions leave the pool and the block has no transaction; if
// Execute rejects that block too, the node stops (fail-stop) and the caller
// does not process the proposal.
func (p ports) GetValue(h types.Height) types.Block {
	b := types.Block{Header: types.Header{
		ChainID: p.n.cfg.ChainID, Height: h, PrevHash: p.n.lastHash(),
		TxsHash: types.TxsHash(nil),
	}}
	if h > 1 {
		_, c, err := p.n.d.Store.Load(h - 1)
		if err != nil {
			p.n.fail("block store load", err)
			return b
		}
		b.LastCommit = c
		b.Header.LastCommitHash, _ = c.Hash()
	}
	if txs := p.n.pool.First(app.MaxTxsPerBlock); len(txs) > 0 {
		b.Txs, b.Header.TxsHash = txs, types.TxsHash(txs)
		state, err := p.n.d.App.Execute(b)
		if err == nil {
			b.Header.StateHash = state
			return b
		}
		p.n.d.Log.Error("own block does not execute", "event", "execute_failed", "node", p.n.cfg.Self, "height", h, "err", err)
		p.n.pool.Remove(txs)
		b.Txs, b.Header.TxsHash = nil, types.TxsHash(nil)
	}
	state, err := p.n.d.App.Execute(b)
	if err != nil {
		p.n.d.Log.Error("own empty block does not execute", "event", "execute_failed", "node", p.n.cfg.Self, "height", h, "err", err)
		p.n.fail("app execute", err)
		return b
	}
	b.Header.StateHash = state
	return b
}

// Valid is the chain check of C10 where the expected StateHash is the hash that
// App.Execute gives for b; a block that Execute rejects is not valid.
func (p ports) Valid(b types.Block) bool {
	state, err := p.n.d.App.Execute(b)
	return err == nil && chain.CheckBlock(b, p.expect(p.n.Height()+1, state)) == nil
}
