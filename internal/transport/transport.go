// Package transport carries the C4 frames over TCP. Each node dials every peer
// at its genesis address and sends only on these outbound connections. An
// inbound connection is receive-only, and its first frame must be a Hello with
// the same chain ID and genesis hash (threat T-23). Message authenticity comes
// from the C3 signatures, not from the transport.
//
// Loss rules: a frame for a peer whose queue is full is dropped and counted
// (the fault model permits loss). A frame that arrived is never dropped: the
// reader blocks until the runtime takes it, so TCP back-pressure holds the
// sender. The walking skeleton has no retransmission or sync, so the runtime
// uses Ready as its start barrier (RAT-10).
package transport

import (
	"context"
	"log/slog"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/adverax/consensus/internal/node"
	"github.com/adverax/consensus/internal/types"
)

const (
	sendQueue    = 4096            // frames per peer; a full queue drops
	inboxSize    = 4096            // received frames that wait for the runtime
	helloTimeout = 5 * time.Second // an inbound peer must say Hello within this time
	writeTimeout = 5 * time.Second
	dialTimeout  = 2 * time.Second
	minBackoff   = 20 * time.Millisecond
	maxBackoff   = time.Second
)

// Peer is another validator and the address that the genesis gives for it.
type Peer struct {
	Index types.ValidatorIndex
	Addr  string
}

// Config configures a transport.
type Config struct {
	Self        types.ValidatorIndex
	ChainID     string
	GenesisHash types.Hash
	Peers       []Peer       // all validators except Self
	Listener    net.Listener // bound by the caller; closed by the transport on stop
	Log         *slog.Logger
}

// Inbound is a received frame, in the form of node.OnMessage.
type Inbound struct {
	From  node.Peer // the peer index on an outbound connection, node.Unknown on an inbound one
	Conn  node.ConnID
	Frame []byte
}

// Transport is the TCP layer of one node.
type Transport struct {
	cfg   Config
	hello []byte // the Hello frame that this node sends
	out   map[types.ValidatorIndex]chan []byte
	in    chan Inbound
	ready chan struct{}

	mu       sync.Mutex
	everUp   map[types.ValidatorIndex]bool
	up       atomic.Int32 // peers whose outbound connection is up now
	dropped  atomic.Uint64
	refused  atomic.Uint64 // inbound peers refused by the Hello check
	nextConn atomic.Uint64
	wg       sync.WaitGroup
}

// New builds a transport. Call Start to run it.
func New(cfg Config) (*Transport, error) {
	body, err := types.Hello{ChainID: cfg.ChainID, GenesisHash: cfg.GenesisHash}.Encode()
	if err != nil {
		return nil, err
	}
	hello, err := types.EncodeFrame(types.FrameHello, body)
	if err != nil {
		return nil, err
	}
	t := &Transport{
		cfg: cfg, hello: hello, out: map[types.ValidatorIndex]chan []byte{},
		in: make(chan Inbound, inboxSize), ready: make(chan struct{}), everUp: map[types.ValidatorIndex]bool{},
	}
	for _, p := range cfg.Peers {
		t.out[p.Index] = make(chan []byte, sendQueue)
	}
	if len(cfg.Peers) == 0 {
		close(t.ready)
	}
	return t, nil
}

// Start runs the accept loop and one dial loop per peer. It returns at once.
// Cancel ctx to stop; Wait returns when all goroutines have ended.
func (t *Transport) Start(ctx context.Context) {
	t.wg.Add(1)
	go t.accept(ctx)
	for _, p := range t.cfg.Peers {
		t.wg.Add(1)
		go t.dial(ctx, p)
	}
}

// Wait blocks until all goroutines of the transport have ended.
func (t *Transport) Wait() { t.wg.Wait() }

// Ready is closed when the outbound connection to every peer has been up once:
// the connection is made and the Hello frame is written. The runtime starts
// height 1 only after that (RAT-10).
func (t *Transport) Ready() <-chan struct{} { return t.ready }

// In delivers the received frames. Hello frames stay inside the transport.
func (t *Transport) In() <-chan Inbound { return t.in }

// Up is the number of peers whose outbound connection is up now.
func (t *Transport) Up() int { return int(t.up.Load()) }

// Dropped is the number of outbound frames dropped on a full queue.
func (t *Transport) Dropped() uint64 { return t.dropped.Load() }

// Refused is the number of inbound connections refused by the Hello check.
func (t *Transport) Refused() uint64 { return t.refused.Load() }

// Send queues a frame for one peer. It never blocks.
func (t *Transport) Send(to types.ValidatorIndex, frame []byte) {
	q, ok := t.out[to]
	if !ok {
		return // self or unknown
	}
	select {
	case q <- frame:
	default:
		if n := t.dropped.Add(1); n&(n-1) == 0 { // log the 1st, 2nd, 4th, 8th, ... drop
			t.cfg.Log.Warn("outbound queue full: frame dropped", "event", "send_dropped", "node", t.cfg.Self, "to", to, "dropped", n)
		}
	}
}

// Broadcast queues a frame for every peer.
func (t *Transport) Broadcast(frame []byte) {
	for _, p := range t.cfg.Peers {
		t.Send(p.Index, frame)
	}
}

// Reply is for BlockResponse (a later task). The skeleton never calls it.
func (t *Transport) Reply(node.ConnID, []byte) {}

func (t *Transport) deliver(ctx context.Context, m Inbound) bool {
	select {
	case t.in <- m:
		return true
	case <-ctx.Done():
		return false
	}
}

// accept takes inbound connections until ctx ends.
func (t *Transport) accept(ctx context.Context) {
	defer t.wg.Done()
	stop := context.AfterFunc(ctx, func() { t.cfg.Listener.Close() })
	defer stop()
	for {
		c, err := t.cfg.Listener.Accept()
		if err != nil {
			if ctx.Err() == nil {
				t.cfg.Log.Error("accept failed", "event", "accept_failed", "node", t.cfg.Self, "err", err)
			}
			return
		}
		t.wg.Add(1)
		go t.serve(ctx, c)
	}
}

// serve reads one inbound connection: Hello first, then frames for the node.
func (t *Transport) serve(ctx context.Context, c net.Conn) {
	defer t.wg.Done()
	defer c.Close()
	stop := context.AfterFunc(ctx, func() { c.Close() })
	defer stop()

	c.SetReadDeadline(time.Now().Add(helloTimeout))
	typ, body, err := types.ReadFrameMax(c, types.MaxHelloFrame) // bound the length before the allocation
	if err != nil || typ != types.FrameHello {
		t.refuse(c, "no hello", err)
		return
	}
	h, err := types.DecodeHello(body)
	if err != nil {
		t.refuse(c, "bad hello", err)
		return
	}
	if h.ChainID != t.cfg.ChainID || h.GenesisHash != t.cfg.GenesisHash {
		t.refuse(c, "chain id or genesis hash differs", nil)
		return
	}
	c.SetReadDeadline(time.Time{})
	t.read(ctx, c, node.Unknown, node.ConnID(t.nextConn.Add(1)))
}

func (t *Transport) refuse(c net.Conn, why string, err error) {
	t.refused.Add(1)
	t.cfg.Log.Warn("inbound peer refused", "event", "peer_refused", "node", t.cfg.Self, "remote", c.RemoteAddr().String(), "reason", why, "err", err)
}

// read delivers the frames of c until it fails. Only the Hello frame is
// consumed by the transport; a second Hello is a protocol error.
func (t *Transport) read(ctx context.Context, c net.Conn, from node.Peer, id node.ConnID) {
	for {
		typ, body, err := types.ReadFrame(c)
		if err != nil || typ == types.FrameHello {
			return
		}
		frame, err := types.EncodeFrame(typ, body)
		if err != nil || !t.deliver(ctx, Inbound{From: from, Conn: id, Frame: frame}) {
			return
		}
	}
}

// dial keeps one outbound connection to the peer: dial, send Hello, then write
// the queued frames. It redials with a growing pause after a failure.
func (t *Transport) dial(ctx context.Context, p Peer) {
	defer t.wg.Done()
	backoff := minBackoff
	for ctx.Err() == nil {
		d := net.Dialer{Timeout: dialTimeout}
		c, err := d.DialContext(ctx, "tcp", p.Addr)
		if err == nil {
			backoff = minBackoff
			t.session(ctx, p, c)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		backoff = min(backoff*2, maxBackoff)
	}
}

// session runs one connected outbound session until it breaks.
func (t *Transport) session(ctx context.Context, p Peer, c net.Conn) {
	defer c.Close()
	stop := context.AfterFunc(ctx, func() { c.Close() })
	defer stop()

	c.SetWriteDeadline(time.Now().Add(writeTimeout))
	if _, err := c.Write(t.hello); err != nil {
		return
	}
	t.markUp(p.Index)
	defer t.up.Add(-1)

	broken := make(chan struct{})
	t.wg.Add(1)
	go func() { // the peer sends nothing in the skeleton, but a read ends when it closes
		defer t.wg.Done()
		defer close(broken)
		t.read(ctx, c, node.Peer(p.Index), node.ConnID(t.nextConn.Add(1)))
	}()
	defer func() { c.Close(); <-broken }()

	for {
		select {
		case f := <-t.out[p.Index]:
			c.SetWriteDeadline(time.Now().Add(writeTimeout))
			if _, err := c.Write(f); err != nil {
				return
			}
		case <-broken:
			return
		case <-ctx.Done():
			return
		}
	}
}

func (t *Transport) markUp(i types.ValidatorIndex) {
	t.up.Add(1)
	t.mu.Lock()
	defer t.mu.Unlock()
	t.everUp[i] = true
	if len(t.everUp) == len(t.cfg.Peers) {
		select {
		case <-t.ready:
		default:
			close(t.ready)
		}
	}
}
