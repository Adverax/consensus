package node

// Block sync (C2 §Sync, ADR-0007): the answer to a BlockRequest, the SyncDelay
// timer, the sync triggers, the attempt and the acceptance rules of a
// BlockResponse. An accepted block goes through the commit path. The code has no
// goroutine, no clock and no I/O: the timers go through the Timers port.

import (
	"time"

	"github.com/adverax/consensus/internal/chain"
	"github.com/adverax/consensus/internal/consensus"
	"github.com/adverax/consensus/internal/types"
)

// SyncDelay is the timer event of C2 ingress step 5. H is the current height h
// (BlockStore.Height()+1) at its start, and ID is the ID of that start. The event
// has an effect only if it is the current start and the height is still H.
type SyncDelay struct {
	H  types.Height
	ID uint64
}

func (SyncDelay) isTimerEvent() {}

// SyncRequestTimeout is the timeout event of one BlockRequest. It has an effect
// only if it belongs to the outstanding request of the running attempt.
type SyncRequestTimeout struct {
	Attempt uint64
	H       types.Height // the requested height
	Req     uint64       // the request number in the attempt
}

func (SyncRequestTimeout) isTimerEvent() {}

const (
	defaultSyncDelay          = time.Second
	defaultSyncRequestTimeout = 500 * time.Millisecond
)

// syncState is the sync state of the node. The sequence numbers only grow, so no
// ID repeats during the process.
type syncState struct {
	delay      delayState
	delaySeq   uint64
	attemptSeq uint64
	att        *attempt // nil when no attempt runs
}

// delayState is the SyncDelay timer: running, the ID of its start and the first
// peer of trigger (b).
type delayState struct {
	running bool
	id      uint64
	first   types.ValidatorIndex
}

// attempt is one sync attempt (A-02, A-03). order has the n-1 other validators:
// the first peer, then the rest in ascending index; pos is the current peer.
type attempt struct {
	id     uint64
	order  []types.ValidatorIndex
	pos    int
	req    uint64       // the number of the last request
	h      types.Height // the height of the last request
	out    bool         // the last request is outstanding
	misses int          // consecutive requests with no accepted block
	blocks int          // accepted blocks
}

// syncVia is the sync source of a commit, for the log.
type syncVia struct {
	peer    types.ValidatorIndex
	attempt uint64
}

// serve answers a BlockRequest on conn (R-01): the stored block and commit of
// height h, or found = 0. A store error stops the node and no answer goes out.
func (n *Node) serve(conn ConnID, h types.Height) {
	top := n.Height()
	if n.err != nil {
		return
	}
	m := types.BlockResponseMsg{Height: h}
	if h >= 1 && h <= top {
		b, c, err := n.d.Store.Load(h)
		if err != nil {
			n.fail("block store load", err)
			return
		}
		m.Found, m.Block, m.Commit = true, b, c
	}
	if frame := n.encode(types.FrameBlockResponse, m); frame != nil {
		n.d.Net.Reply(conn, frame)
	}
}

// startDelay starts SyncDelay for the h+1 message of signer if it does not run.
func (n *Node) startDelay(signer types.ValidatorIndex) {
	d := &n.sync.delay
	if d.running || n.err != nil {
		return
	}
	n.sync.delaySeq++
	*d = delayState{running: true, id: n.sync.delaySeq, first: signer}
	delay := n.cfg.SyncDelay
	if delay <= 0 {
		delay = defaultSyncDelay
	}
	n.d.Timers.After(delay, SyncDelay{H: n.Height() + 1, ID: d.id})
}

// onSyncDelay is sync trigger (b) when the event is the current start and the
// height is still h.
func (n *Node) onSyncDelay(ev SyncDelay) {
	d := &n.sync.delay
	if !d.running || d.id != ev.ID || n.Height()+1 != ev.H || n.err != nil {
		return
	}
	d.running = false
	if n.sync.att == nil {
		n.startAttempt("b", d.first)
	}
}

// triggerA is sync trigger (a): an authenticated message of height h+2 or more.
func (n *Node) triggerA(signer types.ValidatorIndex) {
	if n.sync.att == nil && n.err == nil {
		n.startAttempt("a", signer)
	}
}

func (n *Node) startAttempt(trigger string, first types.ValidatorIndex) {
	n.sync.attemptSeq++
	a := &attempt{id: n.sync.attemptSeq}
	if first != n.cfg.Self && int(first) < n.cfg.Validators.N() {
		a.order = append(a.order, first)
	}
	for i := range n.cfg.Validators.N() {
		if v := types.ValidatorIndex(i); v != n.cfg.Self && v != first {
			a.order = append(a.order, v)
		}
	}
	n.sync.att = a
	n.d.Log.Info("sync started", "event", "sync_started", "node", n.cfg.Self, "attempt", a.id,
		"trigger", trigger, "height", n.height+1, "peer", a.order[0])
	n.request()
}

// request sends BlockRequest{Height()+1} to the current peer and schedules its
// timeout.
func (n *Node) request() {
	a := n.sync.att
	h := n.Height() + 1
	if n.err != nil {
		return
	}
	a.req++
	a.h, a.out = h, true
	if frame := n.encode(types.FrameBlockRequest, types.BlockRequestMsg{Height: h}); frame != nil {
		n.d.Net.Send(a.order[a.pos], frame)
	}
	timeout := n.cfg.SyncRequestTimeout
	if timeout <= 0 {
		timeout = defaultSyncRequestTimeout
	}
	n.d.Timers.After(timeout, SyncRequestTimeout{Attempt: a.id, H: h, Req: a.req})
}

// onRequestTimeout moves the outstanding request to the next peer.
func (n *Node) onRequestTimeout(ev SyncRequestTimeout) {
	a := n.sync.att
	if a == nil || !a.out || ev.Attempt != a.id || ev.Req != a.req || ev.H != a.h || n.err != nil {
		return
	}
	n.moveOn()
}

// moveOn counts a request with no accepted block, then sends the request to the
// next peer, or ends the attempt after n-1 such requests.
func (n *Node) moveOn() {
	a := n.sync.att
	a.out = false
	a.misses++
	if a.misses >= len(a.order) {
		n.endAttempt()
		return
	}
	a.pos = (a.pos + 1) % len(a.order)
	n.request()
}

// endAttempt ends the attempt. If the h+1 buffer is not empty, SyncDelay starts
// again, or keeps its time if it runs; its first peer is the signer of the first
// message of the buffer (C2 step 5, R5-07).
func (n *Node) endAttempt() {
	a := n.sync.att
	n.sync.att = nil
	n.d.Log.Info("sync ended", "event", "sync_ended", "node", n.cfg.Self, "attempt", a.id, "blocks", a.blocks)
	if len(n.future) == 0 {
		return
	}
	first := n.bufferOrder()[0].validator
	if n.sync.delay.running {
		n.sync.delay.first = first
		return
	}
	n.startDelay(first)
}

// current reports whether a frame from `from` is from the peer of the
// outstanding request.
func (n *Node) current(from Peer) bool {
	a := n.sync.att
	return a != nil && a.out && from == Peer(a.order[a.pos])
}

// onUndecodable handles a BlockResponse frame that the decoder refused: from the
// current peer it is an invalid response.
func (n *Node) onUndecodable(from Peer) {
	if n.current(from) {
		n.reject("undecodable")
		n.moveOn()
	}
}

func (n *Node) reject(reason string) {
	a := n.sync.att
	n.d.Log.Warn("sync response rejected", "event", "sync_rejected", "node", n.cfg.Self, "attempt", a.id,
		"peer", a.order[a.pos], "height", a.h, "reason", reason)
}

// onResponse applies the acceptance rules of C2 §Sync item 3 to a decoded
// BlockResponse. A frame of another peer has no effect.
func (n *Node) onResponse(from Peer, m types.BlockResponseMsg) {
	if !n.current(from) {
		return
	}
	if reason := n.check(m); reason != "" {
		if n.err == nil {
			n.reject(reason)
			n.moveOn()
		}
		return
	}
	a := n.sync.att
	n.commit(consensus.Decide{H: m.Height, R: m.Commit.Round, Block: m.Block, Commit: m.Commit},
		&syncVia{peer: a.order[a.pos], attempt: a.id})
	if n.err != nil {
		return
	}
	a.misses = 0
	a.blocks++
	n.request()
}

// check returns the reason that the response of the current peer is not
// acceptable, or "" (checks 3-7 of R-04).
func (n *Node) check(m types.BlockResponseMsg) string {
	h := n.Height() + 1
	switch {
	case n.err != nil:
		return "stopped"
	case !m.Found:
		return "not found"
	case m.Height != h:
		return "height"
	case m.Block.Header.PrevHash != n.lastHash():
		return "prev hash"
	case !chain.VerifyCommit(n.cfg.Validators, n.cfg.ChainID, h, m.Block.Hash(), m.Commit):
		return "commit"
	case !(ports{n}).Valid(m.Block):
		return "block"
	}
	return ""
}
