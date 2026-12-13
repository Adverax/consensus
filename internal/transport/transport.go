// Package transport carries the C4 frames over TCP. Each node dials every peer
// at its genesis address and sends Send and Broadcast frames only on these
// outbound connections. An inbound connection is receive-only, with one
// exception: Reply writes a BlockResponse on the connection that carried the
// request (C4, T-29). The first frame of an inbound connection must be a Hello
// with the same chain ID and genesis hash (threat T-23). Message authenticity
// comes from the C3 signatures, not from the transport.
//
// Loss rules: a frame for a peer whose queue is full is dropped and counted
// (the fault model permits loss). A frame that the reader has read in full is
// delivered once, in the order of its connection: the reader waits until the
// runtime has room for it, so TCP back-pressure holds the sender. A partial
// frame of a connection that closes or times out is not a received frame.
// Memory is bounded (T-08): a limit on inbound connections, a byte budget for
// the received frames that wait for the runtime, and a deadline for the read of
// a frame body. CurrentConn is a read-only view of the current outbound
// connection to each peer (block-sync A-04).
package transport

import (
	"context"
	"encoding/binary"
	"io"
	"log/slog"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/adverax/consensus/internal/node"
	"github.com/adverax/consensus/internal/types"
)

const (
	sendQueue = 4096 // frames per peer, all types but Tx; a full queue drops
	txQueue   = 1024 // Tx frames per peer, a separate queue (R-11); a full queue drops
	inboxSize = 4096 // received frames that wait for the runtime
	// replyQueue is the number of BlockResponse frames that wait for each
	// connection; a full queue drops. The answers of one process are bounded by
	// (L + n − 1) × (replyQueue + 1) × MaxFrameSize bytes of public stored data: L
	// inbound connections and n − 1 outbound connections, each with 4 queued replies
	// and 1 more frame that its writer holds while it writes (up to writeTimeout).
	replyQueue   = 4
	recvBudget   = 16 * types.MaxFrameSize // payload bytes of received frames that are held for the runtime (A-03)
	helloTimeout = 5 * time.Second         // an inbound peer must say Hello within this time
	writeTimeout = 5 * time.Second
	dialTimeout  = 2 * time.Second
	minBackoff   = 20 * time.Millisecond
	maxBackoff   = time.Second
)

// bodyReadTimeout bounds the read of a frame body after the reservation
// (RAT-115): the value of the write timeout, so an honest sender that writes
// the whole frame within its own write timeout is not refused. It is a
// variable only so that a test can lower it.
var bodyReadTimeout = writeTimeout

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

// conn is one open connection, inbound or outbound. Exactly one goroutine
// writes to it: the session loop (outbound) or the reply writer (inbound).
type conn struct {
	id      node.ConnID
	c       net.Conn
	replies chan []byte   // BlockResponse frames that wait for the writer
	done    chan struct{} // closed when the connection ends
	once    sync.Once
}

func (cn *conn) close() {
	cn.once.Do(func() {
		close(cn.done)
		cn.c.Close()
	})
}

// budget bounds the payload bytes that the readers hold for the runtime.
type budget struct {
	mu   sync.Mutex
	held int
	wake chan struct{} // closed and replaced at each release
}

// acquire waits until n bytes fit, and reserves them. It returns false when a
// stop channel fires first.
func (b *budget) acquire(n int, stop1, stop2 <-chan struct{}) bool {
	for {
		b.mu.Lock()
		if b.held+n <= recvBudget {
			b.held += n
			b.mu.Unlock()
			return true
		}
		w := b.wake
		b.mu.Unlock()
		select {
		case <-w:
		case <-stop1:
			return false
		case <-stop2:
			return false
		}
	}
}

func (b *budget) release(n int) {
	b.mu.Lock()
	b.held -= n
	close(b.wake)
	b.wake = make(chan struct{})
	b.mu.Unlock()
}

// Transport is the TCP layer of one node.
type Transport struct {
	cfg   Config
	hello []byte                               // the Hello frame that this node sends
	out   map[types.ValidatorIndex]chan []byte // frames of all types but Tx
	txOut map[types.ValidatorIndex]chan []byte // Tx frames
	inbox chan Inbound                         // filled by the readers
	in    chan Inbound                         // the runtime takes from here; the pump moves frames from inbox
	ready chan struct{}
	limit int // inbound connection limit L = 2 × (n − 1) (A-02)
	recv  budget

	mu        sync.Mutex
	everUp    map[types.ValidatorIndex]bool
	cur       map[types.ValidatorIndex]node.ConnID // the current outbound connection to each peer
	conns     map[node.ConnID]*conn                // open connections that Reply can reach
	inbound   int                                  // inbound connections that hold a slot
	up        atomic.Int32                         // peers whose outbound connection is up now
	dropped   atomic.Uint64
	txDrop    atomic.Uint64 // Tx frames among the dropped
	otherDrop atomic.Uint64 // other frames among the dropped (the steps of their log line)
	refused   atomic.Uint64 // inbound peers refused by the Hello check
	overLim   atomic.Uint64 // inbound connections refused by the connection limit
	replyDrp  atomic.Uint64 // replies dropped on a full reply queue
	nextConn  atomic.Uint64
	wg        sync.WaitGroup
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
		cfg: cfg, hello: hello, out: map[types.ValidatorIndex]chan []byte{}, txOut: map[types.ValidatorIndex]chan []byte{},
		inbox: make(chan Inbound, inboxSize), in: make(chan Inbound), ready: make(chan struct{}),
		limit: 2 * len(cfg.Peers), recv: budget{wake: make(chan struct{})},
		everUp: map[types.ValidatorIndex]bool{}, cur: map[types.ValidatorIndex]node.ConnID{}, conns: map[node.ConnID]*conn{},
	}
	for _, p := range cfg.Peers {
		t.out[p.Index] = make(chan []byte, sendQueue)
		t.txOut[p.Index] = make(chan []byte, txQueue)
	}
	if len(cfg.Peers) == 0 {
		close(t.ready)
	}
	return t, nil
}

// Start runs the accept loop, the delivery pump and one dial loop per peer. It
// returns at once. Cancel ctx to stop; Wait returns when all goroutines have ended.
func (t *Transport) Start(ctx context.Context) {
	t.wg.Add(2)
	go t.accept(ctx)
	go t.pump(ctx)
	for _, p := range t.cfg.Peers {
		t.wg.Add(1)
		go t.dial(ctx, p)
	}
}

// Wait blocks until all goroutines of the transport have ended.
func (t *Transport) Wait() { t.wg.Wait() }

// Ready is closed when the outbound connection to every peer has been up once:
// the connection is made and the Hello frame is written. Nothing uses it now:
// the runtime starts the node without a wait (block-sync A-05). It stays for
// tests and for a later user.
func (t *Transport) Ready() <-chan struct{} { return t.ready }

// CurrentConn is a read-only view of the current outbound connection to peer p:
// the ConnID of the newest connection that the transport dialed to p. The view
// changes before the reader of the new connection starts, so each frame of the
// current connection sees its own ID. A connection that has ended stays current
// until a newer one is up. ok is false if no connection to p has been made yet.
func (t *Transport) CurrentConn(p node.Peer) (id node.ConnID, ok bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	id, ok = t.cur[types.ValidatorIndex(p)]
	return id, ok
}

// In delivers the received frames. Hello frames stay inside the transport. A
// frame keeps its share of the byte budget until the receiver takes it.
func (t *Transport) In() <-chan Inbound { return t.in }

// Up is the number of peers whose outbound connection is up now.
func (t *Transport) Up() int { return int(t.up.Load()) }

// Dropped is the number of outbound frames dropped on a full queue.
func (t *Transport) Dropped() uint64 { return t.dropped.Load() }

// TxDropped is the number of Tx frames dropped on a full Tx queue. Dropped
// counts these frames too.
func (t *Transport) TxDropped() uint64 { return t.txDrop.Load() }

// Refused is the number of inbound connections refused by the Hello check.
func (t *Transport) Refused() uint64 { return t.refused.Load() }

// InboundRefused is the number of inbound connections refused by the
// connection limit.
func (t *Transport) InboundRefused() uint64 { return t.overLim.Load() }

// ReplyDropped is the number of replies dropped on a full reply queue.
func (t *Transport) ReplyDropped() uint64 { return t.replyDrp.Load() }

// Send queues a frame for one peer. It never blocks.
func (t *Transport) Send(to types.ValidatorIndex, frame []byte) {
	q, ok := t.out[to]
	if !ok {
		return // self or unknown
	}
	if typ, _, err := types.DecodeFrame(frame); err == nil && typ == types.FrameTx {
		select {
		case t.txOut[to] <- frame:
		default:
			t.dropped.Add(1)
			if n := t.txDrop.Add(1); n&(n-1) == 0 { // log the 1st, 2nd, 4th, 8th, ... Tx drop
				t.cfg.Log.Warn("tx queue full: frame dropped", "event", "send_dropped", "node", t.cfg.Self, "to", to, "tx_dropped", n)
			}
		}
		return
	}
	select {
	case q <- frame:
	default:
		t.dropped.Add(1)
		if n := t.otherDrop.Add(1); n&(n-1) == 0 { // log the 1st, 2nd, 4th, 8th, ... drop of another frame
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

// Reply writes a BlockResponse frame on the open connection conn, which can be
// inbound or outbound (C2, C4). It never blocks. It drops a frame of another
// type, a frame for an unknown or closed connection, and a frame for a
// connection whose reply queue is full (the last case is counted).
func (t *Transport) Reply(id node.ConnID, frame []byte) {
	if typ, _, err := types.DecodeFrame(frame); err != nil || typ != types.FrameBlockResponse {
		return
	}
	t.mu.Lock()
	cn := t.conns[id]
	t.mu.Unlock()
	if cn == nil {
		return
	}
	select {
	case <-cn.done:
	case cn.replies <- frame:
	default:
		if n := t.replyDrp.Add(1); n&(n-1) == 0 {
			t.cfg.Log.Warn("reply queue full: frame dropped", "event", "reply_dropped", "node", t.cfg.Self, "conn", id, "dropped", n)
		}
	}
}

// pump hands the received frames to the receiver of In, and then gives their
// bytes back to the budget.
func (t *Transport) pump(ctx context.Context) {
	defer t.wg.Done()
	for {
		select {
		case m := <-t.inbox:
			select {
			case t.in <- m:
				t.recv.release(len(m.Frame) - 4)
			case <-ctx.Done():
				return
			}
		case <-ctx.Done():
			return
		}
	}
}

// open registers a new connection under a new ConnID.
func (t *Transport) open(c net.Conn) *conn {
	cn := &conn{id: node.ConnID(t.nextConn.Add(1)), c: c, replies: make(chan []byte, replyQueue), done: make(chan struct{})}
	t.mu.Lock()
	t.conns[cn.id] = cn
	t.mu.Unlock()
	return cn
}

func (t *Transport) closeConn(cn *conn) {
	cn.close()
	t.mu.Lock()
	delete(t.conns, cn.id)
	t.mu.Unlock()
}

// takeSlot reserves one of the L inbound slots.
func (t *Transport) takeSlot() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.inbound >= t.limit {
		return false
	}
	t.inbound++
	return true
}

func (t *Transport) freeSlot() {
	t.mu.Lock()
	t.inbound--
	t.mu.Unlock()
}

// accept takes inbound connections until ctx ends. A connection above the
// limit is closed at once, and no byte is read from it.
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
		if !t.takeSlot() {
			n := t.overLim.Add(1)
			if n&(n-1) == 0 { // log the 1st, 2nd, 4th, 8th, ... refusal
				t.cfg.Log.Warn("inbound peer refused", "event", "peer_refused", "node", t.cfg.Self, "remote", c.RemoteAddr().String(), "reason", "inbound limit", "refused", n)
			}
			c.Close()
			continue
		}
		t.wg.Add(1)
		go t.serve(ctx, c)
	}
}

// serve reads one inbound connection: Hello first, then frames for the node.
// The connection holds its inbound slot until this function returns.
func (t *Transport) serve(ctx context.Context, c net.Conn) {
	defer t.wg.Done()
	defer t.freeSlot()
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
	cn := t.open(c)
	defer t.closeConn(cn)
	t.wg.Add(1)
	go t.replyWriter(cn)
	t.read(ctx, cn, node.Unknown)
}

func (t *Transport) refuse(c net.Conn, why string, err error) {
	t.refused.Add(1)
	t.cfg.Log.Warn("inbound peer refused", "event", "peer_refused", "node", t.cfg.Self, "remote", c.RemoteAddr().String(), "reason", why, "err", err)
}

// replyWriter writes the replies of an inbound connection. A write error or a
// write timeout closes the connection.
func (t *Transport) replyWriter(cn *conn) {
	defer t.wg.Done()
	for {
		select {
		case f := <-cn.replies:
			if err := write(cn.c, f); err != nil {
				cn.close()
				return
			}
		case <-cn.done:
			return
		}
	}
}

func write(c net.Conn, f []byte) error {
	c.SetWriteDeadline(time.Now().Add(writeTimeout))
	_, err := c.Write(f)
	return err
}

// read delivers the frames of cn until it fails. It reserves the frame length
// from the byte budget after the length check and before it allocates the
// payload, and it waits when the frame does not fit. Only the Hello frame is
// consumed by the transport; a second Hello is a protocol error. A header with
// a length outside 1..MaxFrameSize ends the connection (T-08).
func (t *Transport) read(ctx context.Context, cn *conn, from node.Peer) {
	for {
		var hdr [4]byte
		if _, err := io.ReadFull(cn.c, hdr[:]); err != nil {
			return
		}
		n := binary.BigEndian.Uint32(hdr[:])
		if n < 1 || n > types.MaxFrameSize {
			return
		}
		if !t.recv.acquire(int(n), ctx.Done(), cn.done) {
			return
		}
		frame := make([]byte, 4+int(n)) // the frame as C4 encodes it: header and payload
		copy(frame, hdr[:])
		// A peer that sends a header and no body must not hold its reservation
		// for ever (RAT-115). A partial frame is not a received frame.
		cn.c.SetReadDeadline(time.Now().Add(bodyReadTimeout))
		if _, err := io.ReadFull(cn.c, frame[4:]); err != nil {
			t.recv.release(int(n))
			return
		}
		cn.c.SetReadDeadline(time.Time{})
		typ, _, err := types.DecodeFrame(frame)
		if err != nil || typ == types.FrameHello {
			t.recv.release(int(n))
			return
		}
		// The frame was read in full: it is delivered even when the connection
		// has ended since (R-03, R-04 (f)). Only the stop of the transport ends the wait.
		select {
		case t.inbox <- Inbound{From: from, Conn: cn.id, Frame: frame}:
		case <-ctx.Done():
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

// session runs one connected outbound session until it breaks. It is the only
// writer of the connection: it writes the Hello, the Send frames and the replies.
func (t *Transport) session(ctx context.Context, p Peer, c net.Conn) {
	defer c.Close()
	stop := context.AfterFunc(ctx, func() { c.Close() })
	defer stop()

	if err := write(c, t.hello); err != nil {
		return
	}
	cn := t.open(c)
	t.mu.Lock()
	t.cur[p.Index] = cn.id // before the reader starts: its frames see the new ID
	t.mu.Unlock()
	t.markUp(p.Index)  // after cur: Up counts a peer only when its view is set (AC-11 (b))
	defer t.up.Add(-1) // registered before closeConn, as in the base: it runs after it
	defer t.closeConn(cn)
	broken := make(chan struct{})
	t.wg.Add(1)
	go func() { // the peer sends only replies, but a read ends when it closes
		defer t.wg.Done()
		defer close(broken)
		t.read(ctx, cn, node.Peer(p.Index))
	}()
	// The session does not wait for the reader when it ends: the reader can still
	// wait for room in the inbox with a frame that it has read in full (R-03).
	// It ends on its own, and Wait covers it.

	for {
		// The choice among the other frames, the replies, a broken connection and
		// the end is the base choice. Only between the queue of the other frames
		// and the Tx queue is there a priority: a Tx frame waits for the other
		// frames that are queued now.
		select {
		case f := <-t.out[p.Index]:
			if write(c, f) != nil {
				return
			}
		case f := <-t.txOut[p.Index]:
			for len(t.out[p.Index]) > 0 {
				if write(c, <-t.out[p.Index]) != nil {
					return
				}
			}
			if write(c, f) != nil {
				return
			}
		case f := <-cn.replies:
			if write(c, f) != nil {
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
