package runtime

// Block sync tests of the real runtime (block-sync AC-10 (a), AC-11, AC-13).

import (
	"context"
	"log/slog"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/app"
	"github.com/adverax/consensus/internal/node"
	"github.com/adverax/consensus/internal/transport"
	"github.com/adverax/consensus/internal/types"
)

// ---- helpers

// syncChain is a valid chain of the cluster genesis: empty blocks, and each commit
// signed by the validators 1, 2 and 3 (2f+1 of 4) in round 0.
type syncChain struct {
	blocks  []types.Block
	commits []types.Commit
}

func makeChain(t testing.TB, c *cluster, upto int) *syncChain {
	t.Helper()
	gh, err := c.g.Hash()
	if err != nil {
		t.Fatal(err)
	}
	sc := &syncChain{}
	prev := gh
	state := app.NewKV().StateHash() // empty blocks do not change the state
	for h := types.Height(1); h <= types.Height(upto); h++ {
		b := types.Block{Header: types.Header{ChainID: c.g.ChainID, Height: h, PrevHash: prev,
			TxsHash: types.TxsHash(nil), StateHash: state}}
		if h > 1 {
			b.LastCommit = sc.commits[h-2]
			if b.Header.LastCommitHash, err = b.LastCommit.Hash(); err != nil {
				t.Fatal(err)
			}
		}
		cm := types.Commit{Height: h, Round: 0, BlockHash: b.Hash()}
		for v := 1; v <= 3; v++ {
			sv, err := types.SignVote(c.keys[v], c.g.ChainID, types.Vote{Kind: types.KindPrecommit, Height: h,
				Value: types.ValueOf(b.Hash()), Validator: types.ValidatorIndex(v)})
			if err != nil {
				t.Fatal(err)
			}
			cm.Sigs = append(cm.Sigs, types.CommitSig{Validator: types.ValidatorIndex(v), Sig: sv.Sig})
		}
		sc.blocks, sc.commits = append(sc.blocks, b), append(sc.commits, cm)
		prev = b.Hash()
	}
	return sc
}

func frameOf(t testing.TB, typ types.FrameType, m interface{ Encode() ([]byte, error) }) []byte {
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

func (sc *syncChain) response(t testing.TB, h types.Height) []byte {
	return frameOf(t, types.FrameBlockResponse, types.BlockResponseMsg{Height: h, Found: true, Block: sc.blocks[h-1], Commit: sc.commits[h-1]})
}

func requestFrame(t testing.TB, h types.Height) []byte {
	return frameOf(t, types.FrameBlockRequest, types.BlockRequestMsg{Height: h})
}

func helloFrame(t testing.TB, c *cluster) []byte {
	gh, err := c.g.Hash()
	if err != nil {
		t.Fatal(err)
	}
	return frameOf(t, types.FrameHello, types.Hello{ChainID: c.g.ChainID, GenesisHash: gh})
}

// signedVoteFrame is a valid vote of validator v (round 0, nil value).
func signedVoteFrame(t testing.TB, c *cluster, v int, kind types.Kind, h types.Height) []byte {
	t.Helper()
	sv, err := types.SignVote(c.keys[v], c.g.ChainID, types.Vote{Kind: kind, Height: h, Validator: types.ValidatorIndex(v)})
	if err != nil {
		t.Fatal(err)
	}
	return frameOf(t, types.FrameVote, types.VoteMsg{ChainID: c.g.ChainID, Vote: sv})
}

// ---- AC-10 (a): the current-connection filter at the runtime seam

// reqRecorder is the network wrapper that records the BlockRequest frames of the node.
type reqRecorder struct {
	node.Network
	mu   sync.Mutex
	reqs []types.ValidatorIndex // the peer of each request, in order
}

func (r *reqRecorder) Send(to types.ValidatorIndex, f []byte) {
	if typ, _, err := types.DecodeFrame(f); err == nil && typ == types.FrameBlockRequest {
		r.mu.Lock()
		r.reqs = append(r.reqs, to)
		r.mu.Unlock()
	}
	r.Network.Send(to, f)
}

func (r *reqRecorder) requests() []types.ValidatorIndex {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]types.ValidatorIndex(nil), r.reqs...)
}

// seamRuntime is validator 0 with no peer running, a view of the current connection
// that the test controls, and the inject channel for the received frames.
type seamRuntime struct {
	rt   *Runtime
	rec  *reqRecorder
	dec  *decisions
	cur  atomic.Uint64 // the current outbound ConnID of every peer, in the view
	done chan error
}

func newSeamRuntime(t *testing.T, c *cluster, ln net.Listener) *seamRuntime {
	t.Helper()
	s := &seamRuntime{dec: newDecisions(), done: make(chan error, 1)}
	rt, err := New(Config{Genesis: c.g, Self: 0, Key: c.keys[0], Listener: ln, Log: slog.New(s.dec), DataDir: t.TempDir(),
		WrapNetwork: func(n node.Network) node.Network { s.rec = &reqRecorder{Network: n}; return s.rec }})
	if err != nil {
		t.Fatal(err)
	}
	s.rt = rt
	rt.inject = make(chan transport.Inbound)
	rt.connView = func(node.Peer) (node.ConnID, bool) { return node.ConnID(s.cur.Load()), true }
	ctx, cancel := context.WithCancel(context.Background())
	go func() { s.done <- rt.Run(ctx) }()
	t.Cleanup(func() {
		cancel()
		if err := <-s.done; err != nil {
			t.Errorf("runtime stopped with an error: %v", err)
		}
	})
	return s
}

// give hands a received frame to the loop. It returns when the loop has taken it.
func (s *seamRuntime) give(from node.Peer, conn node.ConnID, f []byte) {
	s.rt.inject <- transport.Inbound{From: from, Conn: conn, Frame: f}
}

// settle returns after the loop has finished the pass of each frame that was given
// before it (the loop is one goroutine: it takes the next frame after the pass).
func (s *seamRuntime) settle(t *testing.T, c *cluster) {
	t.Helper()
	s.give(node.Unknown, 99, requestFrame(t, 0)) // a request: the answer goes to a connection that does not exist
	s.give(node.Unknown, 99, requestFrame(t, 0))
}

func waitCond(t *testing.T, what string, limit time.Duration, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(limit)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timeout (%v) waiting for %s", limit, what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// AC-10 (a): the node has an outstanding request to peer 1 for height 1. A valid
// response with From = 1 and an old Conn of peer 1, after the view reports a newer
// connection, has no effect and does not move the request. The response on the
// current Conn is accepted.
func TestAC10a_OldConnectionFrameIsDroppedByTheRuntime(t *testing.T) {
	const oldConn, newConn = 7, 8
	for _, tc := range []struct {
		name string
		// the frame of the new connection follows the view update at once (no settle between them)
		updateThenFrame bool
	}{{"old_then_current", false}, {"view_update_then_frame_in_one_pass", true}} {
		t.Run(tc.name, func(t *testing.T) {
			ln := listen(t, "127.0.0.1:0")
			var addrs [nodes]string
			addrs[0] = ln.Addr().String()
			for i := 1; i < nodes; i++ {
				l := listen(t, "127.0.0.1:0")
				addrs[i] = l.Addr().String()
				l.Close() // no peer runs
			}
			c := newCluster(t, addrs)
			sc := makeChain(t, c, 1)
			s := newSeamRuntime(t, c, ln)
			s.cur.Store(oldConn)

			// Trigger (a): a valid vote of height 3 from validator 1 (h = 1). The first peer is 1.
			s.give(node.Unknown, 1, signedVoteFrame(t, c, 1, types.KindPrevote, 3))
			waitCond(t, "the request to peer 1", 2*time.Second, func() bool { return len(s.rec.requests()) == 1 })
			if got := s.rec.requests(); got[0] != 1 {
				t.Fatalf("first request to %d, want 1", got[0])
			}

			// A newer connection to peer 1 is up. The valid response arrives on the old one.
			s.cur.Store(newConn)
			s.give(1, oldConn, sc.response(t, 1))
			s.settle(t, c)
			if h := s.rt.Diag().Height; h != 0 {
				t.Fatalf("height %d after the response on an old connection, want 0", h)
			}
			if n, _ := s.dec.sources(); n != 0 || len(s.rec.requests()) != 1 {
				t.Errorf("sync commits %d, requests %v: the old-connection frame had an effect", n, s.rec.requests())
			}

			if tc.updateThenFrame {
				// The view changes again, and the frame of that connection follows at once.
				s.cur.Store(newConn + 1)
				s.give(1, newConn+1, sc.response(t, 1))
			} else {
				s.give(1, newConn, sc.response(t, 1))
			}
			waitCond(t, "the response on the current connection is accepted", 2*time.Second, func() bool { return s.rt.Diag().Height == 1 })
			if n, _ := s.dec.sources(); n != 1 {
				t.Errorf("sync commits %d, want 1", n)
			}
			if got := s.rec.requests(); len(got) < 2 || got[1] != 1 {
				t.Errorf("requests %v: the request for height 2 must go to peer 1", got)
			}
		})
	}
}

// ---- AC-11: real TCP with fake peers and an impostor

// tcpPeer is a fake validator: it listens at its genesis address, accepts the
// outbound connection of the runtime, reads the Hello frame and then the frames;
// it records each BlockRequest, and can write a frame on that connection.
type tcpPeer struct {
	ln   net.Listener
	mu   sync.Mutex
	conn net.Conn
	reqs chan reqSeen
}

type reqSeen struct {
	h  types.Height
	at time.Time
}

func newTCPPeer(t *testing.T) *tcpPeer {
	t.Helper()
	p := &tcpPeer{ln: listen(t, "127.0.0.1:0"), reqs: make(chan reqSeen, 64)}
	t.Cleanup(func() {
		p.ln.Close()
		p.mu.Lock()
		if p.conn != nil {
			p.conn.Close()
		}
		p.mu.Unlock()
	})
	go func() {
		for {
			cn, err := p.ln.Accept()
			if err != nil {
				return
			}
			go p.read(cn)
		}
	}()
	return p
}

func (p *tcpPeer) read(cn net.Conn) {
	defer cn.Close()
	if typ, _, err := types.ReadFrame(cn); err != nil || typ != types.FrameHello {
		return
	}
	p.mu.Lock()
	p.conn = cn
	p.mu.Unlock()
	for {
		typ, body, err := types.ReadFrame(cn)
		if err != nil {
			return
		}
		if typ != types.FrameBlockRequest {
			continue
		}
		if m, err := types.DecodeBlockRequest(body); err == nil {
			select {
			case p.reqs <- reqSeen{m.Height, time.Now()}:
			default:
			}
		}
	}
}

// write sends a frame on the connection that the runtime dialed.
func (p *tcpPeer) write(t *testing.T, f []byte) {
	t.Helper()
	p.mu.Lock()
	cn := p.conn
	p.mu.Unlock()
	if cn == nil {
		t.Fatal("the runtime has no connection to the fake peer")
	}
	if _, err := cn.Write(f); err != nil {
		t.Fatal(err)
	}
}

// next waits for the next BlockRequest.
func (p *tcpPeer) next(t *testing.T, what string, limit time.Duration) reqSeen {
	t.Helper()
	select {
	case r := <-p.reqs:
		return r
	case <-time.After(limit):
		t.Fatalf("no BlockRequest within %v: %s", limit, what)
		return reqSeen{}
	}
}

// rawClient is an inbound client of the runtime: it says Hello and then writes
// frames; a goroutine collects each frame that the runtime writes back.
type rawClient struct {
	cn     net.Conn
	frames chan []byte // the BlockResponse bodies
	n      atomic.Int64
	other  atomic.Int64 // frames of another type
}

func dialRaw(t *testing.T, addr string, hello []byte) *rawClient {
	t.Helper()
	cn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cn.Close() })
	rc := &rawClient{cn: cn, frames: make(chan []byte, 16)}
	if _, err := cn.Write(hello); err != nil {
		t.Fatal(err)
	}
	go func() {
		for {
			typ, body, err := types.ReadFrame(cn)
			if err != nil {
				return
			}
			rc.n.Add(1)
			if typ != types.FrameBlockResponse {
				rc.other.Add(1)
				continue
			}
			rc.frames <- body
		}
	}()
	return rc
}

func (rc *rawClient) send(t *testing.T, f []byte) {
	t.Helper()
	if _, err := rc.cn.Write(f); err != nil {
		t.Fatal(err)
	}
}

func (rc *rawClient) response(t *testing.T) types.BlockResponseMsg {
	t.Helper()
	select {
	case body := <-rc.frames:
		m, err := types.DecodeBlockResponse(body)
		if err != nil {
			t.Fatal(err)
		}
		return m
	case <-time.After(2 * time.Second):
		t.Fatal("no BlockResponse within 2 s")
		return types.BlockResponseMsg{}
	}
}

// AC-11: a BlockResponse on an inbound connection (an impostor) has no effect on the
// attempt, and a response from the peer that was asked is accepted.
func TestAC11_ImpostorResponseHasNoEffectOverTCP(t *testing.T) {
	ln0 := listen(t, "127.0.0.1:0")
	var addrs [nodes]string
	addrs[0] = ln0.Addr().String()
	var peers [nodes]*tcpPeer
	for i := 1; i < nodes; i++ {
		peers[i] = newTCPPeer(t)
		addrs[i] = peers[i].ln.Addr().String()
	}
	c := newCluster(t, addrs)
	sc := makeChain(t, c, 2)
	hello := helloFrame(t, c)
	c.start(0, ln0, nil)
	rt := c.nodes[0].rt

	// (a) The impostor (a raw client with a valid Hello) asks for height 0 and 10^6.
	imp := dialRaw(t, addrs[0], hello)
	imp.send(t, requestFrame(t, 0))
	imp.send(t, requestFrame(t, 1_000_000))
	for _, h := range []types.Height{0, 1_000_000} {
		if m := imp.response(t); m.Found || m.Height != h {
			t.Fatalf("(a) answer found=%v height=%d, want found=false height=%d", m.Found, m.Height, h)
		}
	}

	// (b) Three outbound connections are up; fake peer 1 dials in and sends a valid vote of height 3.
	c.waitFor("3 outbound connections up", func() bool { return rt.Diag().Up == nodes-1 })
	in1 := dialRaw(t, addrs[0], hello)
	in1.send(t, signedVoteFrame(t, c, 1, types.KindPrevote, 3))
	r1 := peers[1].next(t, "(b) the request to fake peer 1", 2*time.Second)
	if r1.h != 1 {
		t.Fatalf("(b) fake peer 1 read BlockRequest{%d}, want 1", r1.h)
	}

	// (c) At once: the impostor sends the valid response of height 1 on its inbound connection.
	imp.send(t, sc.response(t, 1))
	r2 := peers[2].next(t, "(c) the moved request to fake peer 2", 2*time.Second)
	if r2.h != 1 {
		t.Fatalf("(c) fake peer 2 read BlockRequest{%d}, want 1", r2.h)
	}
	if d := r2.at.Sub(r1.at); d < 400*time.Millisecond {
		t.Errorf("(c) the request moved %v after the first one, want 400 ms or more (timeout 500 ms): the impostor frame moved it", d)
	}
	if h := rt.Diag().Height; h != 0 {
		t.Fatalf("(c) status height %d before the answer of fake peer 2, want 0", h)
	}
	select {
	case r := <-peers[3].reqs:
		if r.at.Before(r2.at) {
			t.Errorf("(c) fake peer 3 read a request before fake peer 2")
		}
	default:
	}

	// (d) Fake peer 2 answers on the connection of the runtime to it.
	peers[2].write(t, sc.response(t, 1))
	waitCond(t, "(d) status height 1", 2*time.Second, func() bool { return rt.Diag().Height >= 1 })
	if r := peers[2].next(t, "(d) the next request to fake peer 2", 2*time.Second); r.h != 2 {
		t.Errorf("(d) fake peer 2 read BlockRequest{%d}, want 2", r.h)
	}

	// (e) The impostor asks for height 1 and gets the stored block.
	imp.send(t, requestFrame(t, 1))
	m := imp.response(t)
	if !m.Found || m.Height != 1 || m.Block.Hash() != sc.blocks[0].Hash() {
		t.Errorf("(e) answer found=%v height=%d, want block 1", m.Found, m.Height)
	}
	// The impostor read exactly the three answers, and no other frame (T-29).
	time.Sleep(100 * time.Millisecond)
	if imp.n.Load() != 3 || imp.other.Load() != 0 {
		t.Errorf("the impostor read %d frames (%d of another type), want 3 BlockResponse frames", imp.n.Load(), imp.other.Load())
	}
}

// BS-S1-02, BS-R1-03 (R-06, A-04): the fake peer 1 closes the outbound connection of
// the runtime. After the redial, the request goes on the new connection and the valid
// response that the fake peer writes on it is accepted (height + 1). The transport
// view (CurrentConn) is the real one here.
func TestAC11_ResponseOnTheRedialedConnectionIsAccepted(t *testing.T) {
	ln0 := listen(t, "127.0.0.1:0")
	var addrs [nodes]string
	addrs[0] = ln0.Addr().String()
	var peers [nodes]*tcpPeer
	for i := 1; i < nodes; i++ {
		peers[i] = newTCPPeer(t)
		addrs[i] = peers[i].ln.Addr().String()
	}
	c := newCluster(t, addrs)
	sc := makeChain(t, c, 1)
	hello := helloFrame(t, c)
	c.start(0, ln0, nil)
	rt := c.nodes[0].rt
	waitCond(t, "3 outbound connections up", 5*time.Second, func() bool { return rt.Diag().Up == nodes-1 })

	peers[1].mu.Lock()
	old := peers[1].conn
	peers[1].mu.Unlock()
	if old == nil {
		t.Fatal("fake peer 1 has no connection")
	}
	old.Close()
	waitCond(t, "the redialed connection of fake peer 1", 5*time.Second, func() bool {
		peers[1].mu.Lock()
		defer peers[1].mu.Unlock()
		return peers[1].conn != old && rt.Diag().Up == nodes-1
	})

	in1 := dialRaw(t, addrs[0], hello)
	in1.send(t, signedVoteFrame(t, c, 1, types.KindPrevote, 3))
	if r := peers[1].next(t, "the request to fake peer 1 on the new connection", 2*time.Second); r.h != 1 {
		t.Fatalf("fake peer 1 read BlockRequest{%d}, want 1", r.h)
	}
	peers[1].write(t, sc.response(t, 1))
	waitCond(t, "status height 1", 2*time.Second, func() bool { return rt.Diag().Height >= 1 })
	if r := peers[1].next(t, "the next request to fake peer 1", 2*time.Second); r.h != 2 {
		t.Errorf("fake peer 1 read BlockRequest{%d}, want 2", r.h)
	}
}

// ---- AC-13: catch-up over TCP, in-process, BlockInterval = 0

const (
	catchUpLimit   = 15 * time.Second
	rejoinLimit    = 30 * time.Second
	catchUpAtStart = 6
)

// maxHeight is the highest height among the running nodes except `skip`.
func (c *cluster) maxHeight(skip int) uint64 {
	var h uint64
	for i, n := range c.nodes {
		if i != skip && n != nil {
			h = max(h, n.rt.Diag().Height)
		}
	}
	return h
}

// checkCatchUp is the observable result of AC-13 for the runtime i that started at
// the time `began` when the other nodes had the highest height h0.
func checkCatchUp(t *testing.T, c *cluster, i int, began time.Time, h0 uint64) {
	t.Helper()
	tn := c.nodes[i]
	var caught time.Duration
	waitCond(t, "the started runtime reaches H0 (15 s)", catchUpLimit, func() bool { return tn.rt.Diag().Height >= h0 })
	caught = time.Since(began)
	if n, _ := tn.dec.sources(); n == 0 {
		t.Errorf("no `decided` line with source = sync in the log of node %d", i)
	}
	waitCond(t, "a `decided` line with source = decide above H0 (30 s)", rejoinLimit-caught, func() bool {
		_, top := tn.dec.sources()
		return top > h0
	})
	rejoined := time.Since(began)
	nsync, top := tn.dec.sources()
	t.Logf("AC-13 evidence: node %d H0=%d, catch-up time %v, rejoin time %v, sync lines %d, highest decide height %d", i, h0, caught, rejoined, nsync, top)
	for k, n := range c.nodes {
		t.Logf("AC-13 evidence: log size of runtime %d: %d bytes, height %d", k, len(n.dec.logText()), n.rt.Diag().Height)
	}
}

// bindHeld binds the held-back address again.
func bindHeld(t *testing.T, c *cluster, addr string) net.Listener {
	t.Helper()
	var ln net.Listener
	c.waitFor("the port can be bound", func() bool {
		var err error
		ln, err = net.Listen("tcp", addr)
		return err == nil
	})
	return ln
}

func holdBack(t *testing.T) (lns [nodes]net.Listener, addrs [nodes]string) {
	for i := range lns {
		lns[i] = listen(t, "127.0.0.1:0")
		addrs[i] = lns[i].Addr().String()
	}
	return lns, addrs
}

// AC-13 (a): three runtimes run; when each has height 6 or more, the fourth starts
// with an empty data directory and catches up by sync.
func TestAC13a_LateRuntimeCatchesUpOverTCP(t *testing.T) {
	lns, addrs := holdBack(t)
	lns[3].Close() // the fourth runtime is not started: nobody listens on its address
	c := newCluster(t, addrs)
	for i := 0; i < 3; i++ {
		c.start(i, lns[i], nil)
	}
	c.waitFor("the three runtimes at height 6", func() bool {
		for i := 0; i < 3; i++ {
			if c.nodes[i].rt.Diag().Height < catchUpAtStart {
				return false
			}
		}
		return true
	})
	ln3 := bindHeld(t, c, addrs[3])
	began := time.Now()
	h0 := c.maxHeight(3)
	c.start(3, ln3, nil)
	checkCatchUp(t, c, 3, began, h0)
}

// sink is a fake node: it accepts the inbound connections of the other runtimes,
// reads the Hello frame (the dialer writes it) and discards each frame after it.
type sink struct {
	ln    net.Listener
	mu    sync.Mutex
	conns []net.Conn
	wg    sync.WaitGroup

	accepted chan struct{} // closed when the accept loop has ended
}

func newSink(t *testing.T, ln net.Listener) *sink {
	t.Helper()
	s := &sink{ln: ln, accepted: make(chan struct{})}
	t.Cleanup(s.close)
	go func() {
		defer close(s.accepted)
		for {
			cn, err := ln.Accept()
			if err != nil {
				return
			}
			s.mu.Lock()
			s.conns = append(s.conns, cn)
			s.mu.Unlock()
			s.wg.Add(1)
			go func() {
				defer s.wg.Done()
				defer cn.Close()
				if typ, _, err := types.ReadFrame(cn); err != nil || typ != types.FrameHello {
					return
				}
				for {
					if _, _, err := types.ReadFrame(cn); err != nil {
						return
					}
				}
			}()
		}
	}()
	return s
}

// close stops the listener and closes each connection; it can run twice.
func (s *sink) close() {
	s.ln.Close()
	<-s.accepted // after this no connection is added
	s.mu.Lock()
	for _, cn := range s.conns {
		cn.Close()
	}
	s.mu.Unlock()
	s.wg.Wait()
}

// AC-13 (b): four runtimes run; when each has height 3 or more, one stops; when the
// others are 5 heights above its height, it starts again with the same data
// directory and reaches their height by sync.
func TestAC13b_RestartedRuntimeCatchesUpOverTCP(t *testing.T) {
	lns, addrs := holdBack(t)
	c := newCluster(t, addrs)
	for i := range lns {
		c.start(i, lns[i], nil)
	}
	c.waitFor("the four runtimes at height 3", func() bool { return c.allAtLeast(3) })
	tn := c.nodes[3]
	tn.cancel()
	if err := <-tn.done; err != nil {
		t.Fatalf("node 3 stopped with an error: %v", err)
	}
	tn.done <- nil // the cleanup of start waits for one value
	tn.http.Close()
	stopped := tn.rt.Diag().Height // read after Run returned: the height does not change any more
	// The base transport keeps an outbound queue for a peer that is down and writes
	// it after the redial. Then node 3 would decide the missed heights by ordinary
	// consensus from that backlog and would not use sync. The sink takes the place of
	// node 3 so that the others write their frames to it, like frames that are lost
	// while a peer is down.
	sink := newSink(t, bindHeld(t, c, addrs[3]))
	c.waitFor("the others 5 heights above the stopped runtime", func() bool { return c.maxHeight(3) >= stopped+5 })
	sink.close()
	ln3 := bindHeld(t, c, addrs[3])
	began := time.Now()
	h0 := c.maxHeight(3)
	c.start(3, ln3, nil)
	t.Logf("AC-13 (b): the runtime stopped at height %d", stopped)
	checkCatchUp(t, c, 3, began, h0)
}
