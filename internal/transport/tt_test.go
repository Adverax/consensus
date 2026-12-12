package transport

// Tests of the tcp-transport task (AC-01..AC-06 of its goal). All use real TCP
// on 127.0.0.1, validator count n = 4 (three configured peers, so L = 6), and
// wait on conditions. The expected values come from the contracts C2, C4, C10,
// the threat model and the A-01..A-04 values of the goal, not from the code.

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"log/slog"
	"net"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/node"
	"github.com/adverax/consensus/internal/types"
)

const (
	ttChain  = "c"
	ttSlots  = 6        // L = 2 × (4 − 1) (A-02)
	ttBudget = 32 << 20 // B (A-03)
)

var ttGenesis = types.Hash{1}

// Read-only views of the transport state.

func (t *Transport) heldBytes() int {
	t.recv.mu.Lock()
	defer t.recv.mu.Unlock()
	return t.recv.held
}

func (t *Transport) inboundSlots() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.inbound
}

func (t *Transport) openConns() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.conns)
}

// connEnded reports whether the connection is closed (its reader can still run).
func (t *Transport) connEnded(id node.ConnID) bool {
	t.mu.Lock()
	cn := t.conns[id]
	t.mu.Unlock()
	if cn == nil {
		return true
	}
	select {
	case <-cn.done:
		return true
	default:
		return false
	}
}

// Helpers.

type logBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *logBuf) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *logBuf) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

func ttLog(w io.Writer) *slog.Logger { return slog.New(slog.NewTextHandler(w, nil)) }

func ttListen(t *testing.T) net.Listener {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	return ln
}

// ttStart starts validator self of a cluster of 4. addrs gives the address of
// each peer that runs; the other peers get an address where nothing listens.
func ttStart(t *testing.T, self types.ValidatorIndex, ln net.Listener, addrs map[types.ValidatorIndex]string, log *slog.Logger) (*Transport, context.CancelFunc) {
	t.Helper()
	return ttStartN(t, 4, self, ln, addrs, log)
}

// ttStartN starts validator self of a cluster of n (L = 2 × (n − 1)).
func ttStartN(t *testing.T, n int, self types.ValidatorIndex, ln net.Listener, addrs map[types.ValidatorIndex]string, log *slog.Logger) (*Transport, context.CancelFunc) {
	t.Helper()
	var peers []Peer
	for i := types.ValidatorIndex(0); int(i) < n; i++ {
		if i == self {
			continue
		}
		addr, ok := addrs[i]
		if !ok {
			addr = "127.0.0.1:1"
		}
		peers = append(peers, Peer{Index: i, Addr: addr})
	}
	tr, err := New(Config{Self: self, ChainID: ttChain, GenesisHash: ttGenesis, Peers: peers, Listener: ln, Log: log})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	tr.Start(ctx)
	t.Cleanup(func() { cancel(); tr.Wait() })
	return tr, cancel
}

func waitWithin(t *testing.T, d time.Duration, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(d)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timeout (%v) waiting for %s", d, what)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func ttFrame(t *testing.T, typ types.FrameType, body []byte) []byte {
	t.Helper()
	f, err := types.EncodeFrame(typ, body)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func ttHello(t *testing.T) []byte {
	t.Helper()
	body, err := types.Hello{ChainID: ttChain, GenesisHash: ttGenesis}.Encode()
	if err != nil {
		t.Fatal(err)
	}
	return ttFrame(t, types.FrameHello, body)
}

// ttVote returns a Vote frame; i makes it distinct.
func ttVote(t *testing.T, i int) []byte {
	t.Helper()
	body, err := types.VoteMsg{ChainID: ttChain, Vote: types.SignedVote{Vote: types.Vote{Kind: types.KindPrevote, Height: types.Height(i), Value: types.ValueOf(types.Hash{1})}}}.Encode()
	if err != nil {
		t.Fatal(err)
	}
	return ttFrame(t, types.FrameVote, body)
}

func ttRequest(t *testing.T, h types.Height) []byte {
	t.Helper()
	body, err := types.BlockRequestMsg{Height: h}.Encode()
	if err != nil {
		t.Fatal(err)
	}
	return ttFrame(t, types.FrameBlockRequest, body)
}

// ttResponse returns a BlockResponse frame with found = 0.
func ttResponse(t *testing.T, h types.Height) []byte {
	t.Helper()
	body, err := types.BlockResponseMsg{Height: h}.Encode()
	if err != nil {
		t.Fatal(err)
	}
	return ttFrame(t, types.FrameBlockResponse, body)
}

func be32(n uint32) []byte { return binary.BigEndian.AppendUint32(nil, n) }

// ttRaw opens a raw client connection; it sends nothing.
func ttRaw(t *testing.T, addr string) net.Conn {
	t.Helper()
	c, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

// ttRawHello opens a raw client connection and sends a valid Hello.
func ttRawHello(t *testing.T, addr string) net.Conn {
	t.Helper()
	c := ttRaw(t, addr)
	if _, err := c.Write(ttHello(t)); err != nil {
		t.Fatal(err)
	}
	return c
}

// ttClosed reports whether the peer closes c within d (EOF or reset; a
// timeout is "not closed").
func ttClosed(c net.Conn, d time.Duration) bool {
	c.SetReadDeadline(time.Now().Add(d))
	buf := make([]byte, 512)
	for {
		if _, err := c.Read(buf); err != nil {
			ne, ok := err.(net.Error)
			return !(ok && ne.Timeout())
		}
	}
}

// ttOpen reports whether c is still open: a short read times out.
func ttOpen(c net.Conn) bool {
	c.SetReadDeadline(time.Now().Add(30 * time.Millisecond))
	_, err := c.Read(make([]byte, 1))
	ne, ok := err.(net.Error)
	return err != nil && ok && ne.Timeout()
}

func ttRecv(t *testing.T, tr *Transport) Inbound {
	t.Helper()
	select {
	case m := <-tr.In():
		return m
	case <-time.After(limit):
		t.Fatal("no frame delivered")
		return Inbound{}
	}
}

func ttNothing(t *testing.T, tr *Transport, d time.Duration) {
	t.Helper()
	select {
	case m := <-tr.In():
		t.Fatalf("unexpected frame delivered: %d bytes, from %d", len(m.Frame), m.From)
	case <-time.After(d):
	}
}

// collector keeps all bytes that a raw client reads.
type collector struct {
	mu sync.Mutex
	b  []byte
}

func ttCollect(c net.Conn) *collector {
	co := &collector{}
	go func() {
		buf := make([]byte, 64<<10)
		for {
			n, err := c.Read(buf)
			co.mu.Lock()
			co.b = append(co.b, buf[:n]...)
			co.mu.Unlock()
			if err != nil {
				return
			}
		}
	}()
	return co
}

func (co *collector) get() []byte {
	co.mu.Lock()
	defer co.mu.Unlock()
	return append([]byte(nil), co.b...)
}

// countListener counts the bytes that the accepted connections give to readers.
type countListener struct {
	net.Listener
	n *atomic.Int64
}

func (l countListener) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	return countConn{c, l.n}, nil
}

type countConn struct {
	net.Conn
	n *atomic.Int64
}

func (c countConn) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	c.n.Add(int64(n))
	return n, err
}

// AC-01 (a), (b): the largest permitted Proposal and BlockResponse frames fit
// into MaxFrameSize and cross TCP unchanged.
func TestTT_AC01_LargestFrames(t *testing.T) {
	chain := strings.Repeat("c", types.MaxChainIDLen)
	txs := make([][]byte, 1000)
	for i := range txs {
		txs[i] = bytes.Repeat([]byte{byte(i)}, 1095) // kv-app/A-01: 1 + 2 + 64 + 4 + 1024
	}
	sigs := make([]types.CommitSig, 1000)
	for i := range sigs {
		sigs[i] = types.CommitSig{Validator: types.ValidatorIndex(i), Sig: types.Signature{byte(i)}}
	}
	blk := types.Block{
		Header:     types.Header{ChainID: chain, Height: 2},
		Txs:        txs,
		LastCommit: types.Commit{Height: 1, BlockHash: types.Hash{7}, Sigs: sigs},
	}
	commit := types.Commit{Height: 2, BlockHash: types.Hash{8}, Sigs: sigs}
	pbody, err := types.ProposalMsg{ChainID: chain, Block: blk, Proposal: types.SignedProposal{
		Proposal: types.Proposal{Height: 2, ValidRound: types.NoRound, Value: types.Hash{9}},
	}}.Encode()
	if err != nil {
		t.Fatal(err)
	}
	rbody, err := types.BlockResponseMsg{Height: 2, Found: true, Block: blk, Commit: commit}.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if types.MaxFrameSize != 2097152 {
		t.Fatalf("MaxFrameSize = %d, want 2097152 (A-01)", types.MaxFrameSize)
	}
	proposal := ttFrame(t, types.FrameProposal, pbody)
	response := ttFrame(t, types.FrameBlockResponse, rbody)
	// The lengths of the A-01 text (contract review TT-C-10).
	if got := len(proposal) - 4; got != 1165467 {
		t.Errorf("Proposal frame length %d, want 1165467", got)
	}
	if got := len(response) - 4; got != 1231324 {
		t.Errorf("BlockResponse frame length %d, want 1231324", got)
	}

	lnA, lnB := ttListen(t), ttListen(t)
	a, _ := ttStart(t, 0, lnA, map[types.ValidatorIndex]string{1: lnB.Addr().String()}, ttLog(io.Discard))
	b, _ := ttStart(t, 1, lnB, map[types.ValidatorIndex]string{0: lnA.Addr().String()}, ttLog(io.Discard))
	waitWithin(t, 10*time.Second, "A to be up", func() bool { return a.Up() == 1 })
	a.Send(1, proposal)
	a.Send(1, response)
	for i, want := range [][]byte{proposal, response} {
		m := ttRecv(t, b)
		if !bytes.Equal(m.Frame, want) {
			t.Errorf("frame %d differs (%d bytes, want %d)", i, len(m.Frame), len(want))
		}
	}
}

// AC-01 (c): a header with a length above MaxFrameSize closes the connection,
// and nothing after it is delivered.
func TestTT_AC01_OversizeHeaderClosesConnection(t *testing.T) {
	ln := ttListen(t)
	b, _ := ttStart(t, 1, ln, nil, ttLog(io.Discard))
	for _, n := range []uint32{types.MaxFrameSize + 1, 0xFFFFFFFF} {
		c := ttRawHello(t, ln.Addr().String())
		if _, err := c.Write(append(be32(n), ttVote(t, 1)...)); err != nil { // the header without its body, then a valid Vote
			t.Fatal(err)
		}
		if !ttClosed(c, 2*time.Second) {
			t.Errorf("length %d: connection still open after 2 s", n)
		}
		ttNothing(t, b, 100*time.Millisecond)
	}
}

// AC-02 (a), (b): 6 connections that send nothing hold the 6 slots; the 7th is
// closed at once; a freed slot is used again.
func TestTT_AC02_InboundLimitBeforeHello(t *testing.T) {
	ln := ttListen(t)
	logs := &logBuf{}
	tr, _ := ttStart(t, 0, ln, nil, ttLog(logs))
	var held []net.Conn
	for i := 0; i < ttSlots; i++ {
		held = append(held, ttRaw(t, ln.Addr().String()))
	}
	waitWithin(t, 5*time.Second, "6 slots", func() bool { return tr.inboundSlots() == ttSlots })

	c7 := ttRaw(t, ln.Addr().String())
	c7.Write(append(ttHello(t), ttVote(t, 1)...)) // may fail after the close
	if !ttClosed(c7, time.Second) {
		t.Fatal("the 7th connection is not closed within 1 s")
	}
	ttNothing(t, tr, 100*time.Millisecond)
	if got := tr.InboundRefused(); got != 1 {
		t.Errorf("inbound-limit counter %d, want 1", got)
	}
	if got := tr.Refused(); got != 0 {
		t.Errorf("Hello-refusal counter %d, want 0 (separate counters)", got)
	}
	if l := logs.String(); !strings.Contains(l, "peer_refused") || !strings.Contains(l, "inbound limit") {
		t.Errorf("no peer_refused line with reason inbound limit in the log:\n%s", l)
	}
	time.Sleep(time.Second) // the 6 first connections stay open for at least 1 s
	for i, c := range held {
		if !ttOpen(c) {
			t.Errorf("connection %d is closed", i)
		}
	}

	held[0].Close()
	waitWithin(t, 5*time.Second, "5 slots", func() bool { return tr.inboundSlots() == ttSlots-1 })
	c := ttRawHello(t, ln.Addr().String())
	vote := ttVote(t, 2)
	c.Write(vote)
	if m := ttRecv(t, tr); !bytes.Equal(m.Frame, vote) || m.From != node.Unknown {
		t.Errorf("the new connection's Vote not delivered intact (from %d)", m.From)
	}
}

// AC-02 (c): the limit holds also for connections after Hello.
func TestTT_AC02_InboundLimitAfterHello(t *testing.T) {
	ln := ttListen(t)
	tr, _ := ttStart(t, 0, ln, nil, ttLog(io.Discard))
	var held []net.Conn
	for i := 0; i < ttSlots; i++ {
		c := ttRawHello(t, ln.Addr().String())
		c.Write(ttVote(t, i+1))
		held = append(held, c)
	}
	for i := 0; i < ttSlots; i++ { // each Vote delivered: all 6 are past Hello
		ttRecv(t, tr)
	}
	c7 := ttRawHello(t, ln.Addr().String())
	c7.Write(ttVote(t, 99))
	if !ttClosed(c7, time.Second) {
		t.Fatal("the 7th connection is not closed within 1 s")
	}
	ttNothing(t, tr, 100*time.Millisecond)
	if got := tr.InboundRefused(); got != 1 {
		t.Errorf("inbound-limit counter %d, want 1", got)
	}
	time.Sleep(time.Second)
	for i, c := range held {
		if !ttOpen(c) {
			t.Errorf("connection %d is closed", i)
		}
	}
}

// AC-03: the received frames that wait for the runtime never hold more than B
// bytes; no frame is dropped, and all arrive once, in order.
func TestTT_AC03_ReceivedBytesBound(t *testing.T) {
	const nFrames = 64
	lnA, lnB := ttListen(t), ttListen(t)
	var read atomic.Int64 // bytes that B's readers took from the sockets
	a, _ := ttStart(t, 0, lnA, map[types.ValidatorIndex]string{1: lnB.Addr().String()}, ttLog(io.Discard))
	b, _ := ttStart(t, 1, countListener{lnB, &read}, map[types.ValidatorIndex]string{0: lnA.Addr().String()}, ttLog(io.Discard))
	waitWithin(t, 10*time.Second, "both directions up", func() bool {
		return a.Up() == 1 && b.Up() == 1 && a.openConns() == 2 && b.openConns() == 2
	})
	helloBytes := read.Load() // B read only A's Hello so far
	connsBefore := a.nextConn.Load()

	frames := make([][]byte, nFrames)
	body := make([]byte, 1<<20-1) // payload of 1 MiB with the type byte
	for i := range frames {
		for j := range body {
			body[j] = byte(i)
		}
		body[0], body[1] = byte(i>>8), byte(i)
		frames[i] = ttFrame(t, types.FrameTx, body)
	}

	start := time.Now()
	for _, f := range frames {
		a.Send(1, f)
	}
	var over16 time.Time
	for {
		held := b.heldBytes()
		if held > ttBudget {
			t.Fatalf("B holds %d payload bytes, more than B = %d", held, ttBudget)
		}
		// A frame in the read counts: the readers took from the sockets at most
		// B bytes of payload, and the headers (4 bytes each, one more for the frame that waits).
		if got := read.Load() - helloBytes; got > ttBudget+4*(nFrames+1) {
			t.Fatalf("B took %d bytes from its sockets, more than B = %d plus headers", got, ttBudget)
		}
		if over16.IsZero() && held > 16<<20 {
			over16 = time.Now()
		}
		if (!over16.IsZero() && time.Since(over16) >= time.Second) || time.Since(start) >= 2*time.Second {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if over16.IsZero() {
		t.Fatal("B never held more than 16 MiB: the bound was not reached")
	}

	deadline := time.After(30 * time.Second)
	for i := range frames {
		select {
		case m := <-b.In():
			if m.From != node.Unknown || !bytes.Equal(m.Frame, frames[i]) {
				t.Fatalf("frame %d: from %d, bytes equal %v", i, m.From, bytes.Equal(m.Frame, frames[i]))
			}
		case <-deadline:
			t.Fatalf("only %d of %d frames delivered", i, nFrames)
		}
	}
	if d := a.Dropped(); d != 0 {
		t.Errorf("A dropped %d frames", d)
	}
	if n := a.nextConn.Load(); n != connsBefore {
		t.Errorf("A's connections changed during the test (%d new)", n-connsBefore)
	}
	waitWithin(t, 5*time.Second, "the budget to be free", func() bool { return b.heldBytes() == 0 })
	ttNothing(t, b, 50*time.Millisecond) // each frame once
}

// AC-04: Reply writes only BlockResponse frames, only on an open connection,
// never blocks; Send and Broadcast never write on an inbound connection.
func TestTT_AC04_Reply(t *testing.T) {
	lnA, lnB := ttListen(t), ttListen(t)
	a, _ := ttStart(t, 0, lnA, map[types.ValidatorIndex]string{1: lnB.Addr().String()}, ttLog(io.Discard))
	b, _ := ttStart(t, 1, lnB, map[types.ValidatorIndex]string{0: lnA.Addr().String()}, ttLog(io.Discard))
	waitWithin(t, 10*time.Second, "both directions up", func() bool {
		return a.Up() == 1 && b.Up() == 1 && a.openConns() == 2 && b.openConns() == 2
	})

	// (a) the impostor: a valid Hello, not a validator.
	imp := ttRawHello(t, lnA.Addr().String())
	impBytes := ttCollect(imp)
	req := ttRequest(t, 5)
	imp.Write(req)
	m := ttRecv(t, a)
	if m.From != node.Unknown || !bytes.Equal(m.Frame, req) {
		t.Fatalf("request: from %d, equal %v", m.From, bytes.Equal(m.Frame, req))
	}
	impID := m.Conn
	vote := ttVote(t, 1)
	for i := 0; i < 10; i++ { // (b)
		a.Broadcast(vote)
		a.Send(1, vote)
	}
	f := ttResponse(t, 5)
	a.Reply(impID, f)
	a.Reply(impID, vote) // (c) not a BlockResponse
	var bConn node.ConnID
	for i := 0; i < 20; i++ {
		m := ttRecv(t, b)
		if m.From != node.Unknown || !bytes.Equal(m.Frame, vote) {
			t.Fatalf("B frame %d: from %d, equal %v", i, m.From, bytes.Equal(m.Frame, vote))
		}
		bConn = m.Conn
	}
	waitWithin(t, 5*time.Second, "the impostor to read the reply", func() bool { return len(impBytes.get()) >= len(f) })
	time.Sleep(time.Second) // a late frame would show here
	if got := impBytes.get(); !bytes.Equal(got, f) {
		t.Fatalf("the impostor read %d bytes, want exactly the BlockResponse (%d bytes)", len(got), len(f))
	}

	// (d) an unknown conn, and a closed conn whose slot is free.
	a.Reply(node.ConnID(1<<40), f)
	time.Sleep(200 * time.Millisecond) // a late frame would show here
	if got := impBytes.get(); !bytes.Equal(got, f) {
		t.Fatalf("after Reply on an unknown ConnID the impostor read %d bytes, want exactly the BlockResponse (%d bytes)", len(got), len(f))
	}
	imp.Close()
	waitWithin(t, 5*time.Second, "the impostor's slot to be free", func() bool { return a.inboundSlots() == 1 }) // B's connection stays
	a.Reply(impID, f)

	// (e) an impostor that never reads: Reply does not block.
	imp2 := ttRawHello(t, lnA.Addr().String())
	imp2.Write(req)
	m2 := ttRecv(t, a)
	big := ttFrame(t, types.FrameBlockResponse, make([]byte, 1<<20-1))
	for i := 0; i < 200; i++ {
		start := time.Now()
		a.Reply(m2.Conn, big)
		if d := time.Since(start); d > 50*time.Millisecond {
			t.Fatalf("Reply %d took %v", i, d)
		}
	}
	if a.ReplyDropped() == 0 {
		t.Error("no dropped reply counted")
	}

	// (f) the reply goes also to a validator that asked: B's outbound connection to A.
	breq := ttRequest(t, 7)
	b.Send(0, breq)
	mb := ttRecv(t, a)
	if mb.From != node.Unknown || !bytes.Equal(mb.Frame, breq) {
		t.Fatalf("B's request: from %d, equal %v", mb.From, bytes.Equal(mb.Frame, breq))
	}
	g := ttResponse(t, 7)
	a.Reply(mb.Conn, g)
	mg := ttRecv(t, b)
	if mg.From != 0 || !bytes.Equal(mg.Frame, g) {
		t.Fatalf("B's reply: from %d, equal %v", mg.From, bytes.Equal(mg.Frame, g))
	}

	// (g) distinct connections have distinct ConnID values, in one process.
	aIDs := map[node.ConnID]bool{impID: true, m2.Conn: true, mb.Conn: true}
	if len(aIDs) != 3 {
		t.Errorf("A's ConnIDs are not distinct: %d %d %d", impID, m2.Conn, mb.Conn)
	}
	if bConn == mg.Conn {
		t.Errorf("B's inbound and outbound connection share ConnID %d", bConn)
	}
	ttNothing(t, b, 50*time.Millisecond) // B got no other frame
}

// AC-06: when a peer stops and starts again at its address, the connections
// come back (reconnect with the existing backoff), with new ConnID values.
func TestTT_AC06_Reconnect(t *testing.T) {
	lnA, lnB := ttListen(t), ttListen(t)
	addrA, addrB := lnA.Addr().String(), lnB.Addr().String()
	a, _ := ttStart(t, 0, lnA, map[types.ValidatorIndex]string{1: addrB}, ttLog(io.Discard))
	b, stopB := ttStart(t, 1, lnB, map[types.ValidatorIndex]string{0: addrA}, ttLog(io.Discard))
	waitWithin(t, 10*time.Second, "A's connection to B", func() bool { return a.Up() == 1 && b.Up() == 1 })
	b.Send(0, ttVote(t, 100))
	oldConn := ttRecv(t, a).Conn

	stopB()
	b.Wait()
	waitWithin(t, 5*time.Second, "A to see B gone", func() bool { return a.Up() == 0 })

	ln, err := net.Listen("tcp", addrB)
	if err != nil {
		t.Fatal(err)
	}
	b2, _ := ttStart(t, 1, ln, map[types.ValidatorIndex]string{0: addrA}, ttLog(io.Discard))
	waitWithin(t, 5*time.Second, "A's connection to the new B", func() bool { return a.Up() == 1 && b2.Up() == 1 })

	for i := 1; i <= 5; i++ {
		a.Send(1, ttVote(t, i))
		b2.Send(0, ttVote(t, 10+i))
	}
	for i := 1; i <= 5; i++ {
		if m := ttRecv(t, b2); !bytes.Equal(m.Frame, ttVote(t, i)) {
			t.Errorf("new B: frame %d differs", i)
		}
		m := ttRecv(t, a)
		if !bytes.Equal(m.Frame, ttVote(t, 10+i)) {
			t.Errorf("A: frame %d differs", i)
		}
		if m.Conn == oldConn {
			t.Errorf("A: frame %d came on the old ConnID %d", i, oldConn)
		}
	}
}

// TT-R1-01 (R-03, R-04 (f)): a frame that the reader has read in full is
// delivered once, also when its connection fails while the reader waits for
// room in the inbox. An impostor sends a request and more Vote frames than the
// inbox and the pump hold, A replies, the reply write fails, and the runtime
// reads afterwards. Every frame that A read in full is delivered, in order.
func TestTT_R1_01_FullFrameDeliveredAfterConnectionFails(t *testing.T) {
	var read atomic.Int64
	ln := ttListen(t)
	a, _ := ttStart(t, 0, countListener{ln, &read}, nil, ttLog(io.Discard))
	imp := ttRawHello(t, ln.Addr().String())
	req := ttRequest(t, 5)
	imp.Write(req)
	m := ttRecv(t, a)
	impID := m.Conn

	const votes = inboxSize + 2 + 300 // the inbox, the pump, the reader, and a surplus in the socket
	var buf []byte
	for i := 0; i < votes; i++ {
		buf = append(buf, ttVote(t, i+1)...) // Height 0 is invalid
	}
	voteLen := len(ttVote(t, 1))
	imp.SetWriteDeadline(time.Now().Add(10 * time.Second))
	if _, err := imp.Write(buf); err != nil {
		t.Fatal(err)
	}
	// The reader holds a full frame and waits for the inbox: the inbox, the pump and the reader hold 4098 frames.
	waitWithin(t, 10*time.Second, "the reader to wait with a full frame", func() bool {
		return a.heldBytes() == (inboxSize+2)*(voteLen-4)
	})

	f := ttResponse(t, 5)
	a.Reply(impID, f)
	imp.(*net.TCPConn).SetLinger(0) // close with a reset: the next write on A fails
	imp.Close()
	waitWithin(t, 10*time.Second, "the reply write to fail and close the connection", func() bool {
		a.Reply(impID, f)
		return a.connEnded(impID)
	})
	// A reader that gives up its frame frees its slot now; a correct reader keeps the slot until the frame is delivered.
	deadline := time.Now().Add(300 * time.Millisecond)
	for a.inboundSlots() != 0 && time.Now().Before(deadline) {
		time.Sleep(2 * time.Millisecond)
	}

	var got [][]byte
	for end := time.Now().Add(10 * time.Second); a.inboundSlots() != 0 || a.heldBytes() != 0; {
		if time.Now().After(end) {
			t.Fatalf("the reader did not end: %d slots, %d bytes held", a.inboundSlots(), a.heldBytes())
		}
		select {
		case m := <-a.In():
			got = append(got, m.Frame)
		case <-time.After(5 * time.Millisecond):
		}
	}
	// Frames that A read in full: the request, then whole Vote frames (at most one partial frame was read).
	fromVotes := int(read.Load()) - len(ttHello(t)) - len(req)
	want := fromVotes / voteLen
	if len(got) != want {
		t.Fatalf("delivered %d Vote frames, but A read %d bytes = %d whole frames", len(got), read.Load(), want)
	}
	for i, fr := range got {
		if !bytes.Equal(fr, ttVote(t, i+1)) {
			t.Fatalf("frame %d differs or is out of order", i)
		}
	}
	ttNothing(t, a, 50*time.Millisecond) // each frame once
}

// TT-S1-01 (RAT-115, R-03): a connection that sends a frame header and no body
// holds its reservation only until the body read deadline. 16 such
// connections hold the whole budget; after the deadline the budget is free,
// the connections are closed, and an honest frame is delivered. n = 10, so
// that L = 18 holds the 16 stalled connections and one honest connection.
func TestTT_S1_01_StalledBodyReleasesBudget(t *testing.T) {
	old := bodyReadTimeout
	bodyReadTimeout = time.Second
	t.Cleanup(func() { bodyReadTimeout = old })
	ln := ttListen(t)
	a, _ := ttStartN(t, 10, 0, ln, nil, ttLog(io.Discard))

	nStalled := (ttBudget + types.MaxFrameSize - 1) / types.MaxFrameSize // ceil(B / MaxFrameSize) = 16
	var stalled []net.Conn
	for i := 0; i < nStalled; i++ {
		c := ttRawHello(t, ln.Addr().String())
		if _, err := c.Write(be32(types.MaxFrameSize)); err != nil {
			t.Fatal(err)
		}
		stalled = append(stalled, c)
	}
	waitWithin(t, 5*time.Second, "the stalled connections to hold the budget", func() bool { return a.heldBytes() == ttBudget })

	honest := ttRawHello(t, ln.Addr().String())
	vote := ttVote(t, 1)
	if _, err := honest.Write(vote); err != nil {
		t.Fatal(err)
	}
	// After the deadline only the honest frame is held (the vote did not fit before).
	waitWithin(t, 5*time.Second, "the budget to return to the honest frame", func() bool { return a.heldBytes() == len(vote)-4 })
	for i, c := range stalled {
		if !ttClosed(c, 2*time.Second) {
			t.Errorf("stalled connection %d is still open", i)
		}
	}
	if m := ttRecv(t, a); !bytes.Equal(m.Frame, vote) {
		t.Fatal("the honest frame differs")
	}
	waitWithin(t, 5*time.Second, "the budget to be free", func() bool { return a.heldBytes() == 0 })
	waitWithin(t, 5*time.Second, "the stalled slots to be free", func() bool { return a.inboundSlots() == 1 })
	ttNothing(t, a, 50*time.Millisecond)
}

// TT-S1-03, TT-R1-02 (R-01, T-08): a header above MaxFrameSize closes the
// connection and the transport allocates nothing near the announced length.
func TestTT_S1_03_OversizeHeaderAllocatesNothing(t *testing.T) {
	ln := ttListen(t)
	ttStart(t, 1, ln, nil, ttLog(io.Discard))
	for _, n := range []uint32{0xFFFFFFFF, types.MaxFrameSize + 1} {
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		c := ttRawHello(t, ln.Addr().String())
		if _, err := c.Write(be32(n)); err != nil {
			t.Fatal(err)
		}
		if !ttClosed(c, 2*time.Second) {
			t.Fatalf("length %d: connection still open after 2 s", n)
		}
		runtime.ReadMemStats(&after)
		if grew := after.TotalAlloc - before.TotalAlloc; grew > 64<<20 {
			t.Errorf("length %d: the process allocated %d bytes", n, grew)
		}
	}
}

// waitingReaders counts the goroutines that wait in the budget (budget.acquire).
// It reads the goroutine stacks into buf and allocates nothing.
func waitingReaders(buf []byte) int {
	n := runtime.Stack(buf, true)
	return bytes.Count(buf[:n], []byte("(*budget).acquire("))
}

// blockedOnInbox counts the readers that hold a frame that they have read in
// full and wait for room in the inbox.
func blockedOnInbox(buf []byte) int {
	n := runtime.Stack(buf, true)
	c := 0
	for _, g := range bytes.Split(buf[:n], []byte("\n\n")) {
		if bytes.Contains(g, []byte("[select")) && bytes.Contains(g, []byte("(*Transport).read(")) && !bytes.Contains(g, []byte("acquire(")) {
			c++
		}
	}
	return c
}

// TT-S1-03b (R-01, T-08): a reader that waits for the byte budget holds no frame
// buffer. 16 stalled connections hold the whole budget (the body deadline is
// long here); two more connections send a valid Hello and a header of
// MaxFrameSize and wait in the budget. The process must not allocate the
// buffers of the waiting frames (2 × MaxFrameSize), only a small amount.
func TestTT_S1_03b_NoAllocationWhileWaitingForBudget(t *testing.T) {
	old := bodyReadTimeout
	bodyReadTimeout = 30 * time.Second
	t.Cleanup(func() { bodyReadTimeout = old })
	ln := ttListen(t)
	a, _ := ttStartN(t, 10, 0, ln, nil, ttLog(io.Discard)) // L = 18: 16 stalled + 2 waiting

	for i := 0; i < ttBudget/types.MaxFrameSize; i++ {
		c := ttRawHello(t, ln.Addr().String())
		if _, err := c.Write(be32(types.MaxFrameSize)); err != nil {
			t.Fatal(err)
		}
	}
	waitWithin(t, 5*time.Second, "the stalled connections to hold the budget", func() bool { return a.heldBytes() == ttBudget })

	stacks := make([]byte, 1<<20) // allocated before the first measure
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	const waiting = 2
	for i := 0; i < waiting; i++ {
		c := ttRawHello(t, ln.Addr().String())
		if _, err := c.Write(be32(types.MaxFrameSize)); err != nil {
			t.Fatal(err)
		}
	}
	waitWithin(t, 5*time.Second, "the readers to wait for the budget", func() bool { return waitingReaders(stacks) == waiting })
	runtime.ReadMemStats(&after)
	if grew := after.TotalAlloc - before.TotalAlloc; grew > 1<<20 {
		t.Errorf("%d readers wait for the budget and the process allocated %d bytes (a frame buffer is %d bytes)", waiting, grew, types.MaxFrameSize)
	}
	if held := a.heldBytes(); held != ttBudget {
		t.Errorf("held %d bytes, want %d", held, ttBudget)
	}
}

// TT-R2 (R-03): the outbound connection of A to B breaks while A's inbox is full
// and A's readers hold frames that they have read in full. The session ends and
// redials without waiting for the readers; A sends again; no frame that A read
// before the break is lost. A does not read In() until the end.
func TestTT_R2_RedialWithFullInbox(t *testing.T) {
	lnA, lnB := ttListen(t), ttListen(t)
	addrA, addrB := lnA.Addr().String(), lnB.Addr().String()
	a, _ := ttStart(t, 0, lnA, map[types.ValidatorIndex]string{1: addrB}, ttLog(io.Discard))
	b, stopB := ttStart(t, 1, lnB, map[types.ValidatorIndex]string{0: addrA}, ttLog(io.Discard))
	waitWithin(t, 10*time.Second, "both directions up", func() bool { return a.Up() == 1 && b.Up() == 1 })

	// B -> A over B's outbound connection: the inbox (4096), the pump (1) and the
	// reader (1) hold 4098 Vote frames; the reader waits for room.
	const votes = inboxSize + 2
	voteLen := len(ttVote(t, 1))
	fill := time.Now().Add(10 * time.Second)
	for i := 1; i <= votes; i++ {
		for len(b.out[0]) > sendQueue/2 { // the send queue must not drop
			if time.Now().After(fill) {
				t.Fatal("timeout filling A's inbox")
			}
			time.Sleep(time.Millisecond)
		}
		b.Send(0, ttVote(t, i))
	}
	waitWithin(t, 10*time.Second, "A to hold 4098 Vote frames", func() bool { return a.heldBytes() == votes*(voteLen-4) })

	// A's reader of its outbound connection to B holds a BlockResponse that it has read in full.
	req := ttRequest(t, 5)
	a.Send(1, req)
	mreq := ttRecv(t, b)
	if !bytes.Equal(mreq.Frame, req) {
		t.Fatal("B did not get A's request intact")
	}
	resp := ttResponse(t, 5)
	b.Reply(mreq.Conn, resp)
	stacks := make([]byte, 1<<20)
	waitWithin(t, 10*time.Second, "both readers to hold a full frame and wait for the inbox", func() bool {
		return a.heldBytes() == votes*(voteLen-4)+len(resp)-4 && blockedOnInbox(stacks) == 2
	})

	// Break A's outbound connection. The reader cannot see it (it waits for the
	// inbox), so A's writes show it.
	stopB()
	b.Wait()
	for i := 0; a.Up() != 0; i++ {
		if i > 500 {
			t.Fatal("A's session did not end after the connection broke (timeout 5 s)")
		}
		a.Send(1, ttVote(t, 9000+i))
		time.Sleep(10 * time.Millisecond)
	}

	ln, err := net.Listen("tcp", addrB)
	if err != nil {
		t.Fatal(err)
	}
	b2, _ := ttStart(t, 1, ln, map[types.ValidatorIndex]string{0: addrA}, ttLog(io.Discard))
	waitWithin(t, 5*time.Second, "A's connection to the new B", func() bool { return a.Up() == 1 })
	for i := 1; i <= 5; i++ {
		a.Send(1, ttVote(t, 20000+i))
	}
	for next := 1; next <= 5; { // the filler frames of the loop above can come first
		if m := ttRecv(t, b2); bytes.Equal(m.Frame, ttVote(t, 20000+next)) {
			next++
		}
	}
	if got := len(a.inbox); got != inboxSize {
		t.Errorf("A's inbox holds %d frames, want %d (it must still be full)", got, inboxSize)
	}

	// Drain: all 4099 frames that A read before the break, each once, the Vote
	// frames in order.
	nextVote, responses := 1, 0
	deadline := time.After(20 * time.Second)
	for i := 0; i < votes+1; i++ {
		select {
		case m := <-a.In():
			if bytes.Equal(m.Frame, resp) {
				responses++
				if m.From != 1 {
					t.Errorf("the reply came from %d, want 1", m.From)
				}
			} else if bytes.Equal(m.Frame, ttVote(t, nextVote)) {
				nextVote++
			} else {
				t.Fatalf("frame %d is neither the reply nor Vote %d", i, nextVote)
			}
		case <-deadline:
			t.Fatalf("only %d of %d frames delivered", i, votes+1)
		}
	}
	if nextVote != votes+1 || responses != 1 {
		t.Errorf("delivered %d Vote frames and %d replies, want %d and 1", nextVote-1, responses, votes)
	}
	waitWithin(t, 5*time.Second, "the budget to be free", func() bool { return a.heldBytes() == 0 })
	ttNothing(t, a, 50*time.Millisecond) // each frame once
}

// TT-S1-02, TT-R1-03 (R-06, A-04, AC-10 (a)): after each redial CurrentConn(p) is
// a new, larger ID, and the Conn of the first frame that the reader of the new
// outbound connection delivers equals CurrentConn(p) (the view changes before the
// reader starts). The fake peer writes a frame as soon as it accepts the
// connection, then closes the connection after the check.
func TestTT_S1_02_CurrentConnAfterRedial(t *testing.T) {
	ln, lnPeer := ttListen(t), ttListen(t)
	tr, _ := ttStart(t, 0, ln, map[types.ValidatorIndex]string{1: lnPeer.Addr().String()}, ttLog(io.Discard))
	hello := ttHello(t)
	var prev node.ConnID
	for i := 1; i <= 40; i++ {
		lnPeer.(*net.TCPListener).SetDeadline(time.Now().Add(10 * time.Second))
		c, err := lnPeer.Accept()
		if err != nil {
			t.Fatalf("redial %d: no outbound connection: %v", i, err)
		}
		if _, err := io.ReadFull(c, make([]byte, len(hello))); err != nil {
			t.Fatalf("redial %d: no Hello: %v", i, err)
		}
		if _, err := c.Write(ttVote(t, i)); err != nil {
			t.Fatalf("redial %d: write: %v", i, err)
		}
		m := ttRecv(t, tr)
		cur, ok := tr.CurrentConn(1)
		if !ok || m.From != 1 || m.Conn != cur {
			t.Fatalf("redial %d: frame from %d on conn %d, CurrentConn = %d (ok %v), want equal", i, m.From, m.Conn, cur, ok)
		}
		if cur <= prev {
			t.Fatalf("redial %d: CurrentConn %d, want larger than the old %d", i, cur, prev)
		}
		prev = cur
		c.Close()
		waitWithin(t, 5*time.Second, "the session to end", func() bool { return tr.Up() == 0 })
	}
}
