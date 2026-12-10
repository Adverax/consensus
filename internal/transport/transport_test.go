package transport

import (
	"context"
	"io"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/node"
	"github.com/adverax/consensus/internal/types"
)

const limit = 30 * time.Second

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(limit)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timeout waiting for %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// side is the chain ID and the genesis hash that a transport announces and expects.
type side struct {
	chainID string
	genesis types.Hash
}

// pair makes transports 0 and 1 that dial each other.
func pair(t *testing.T, s0, s1 side) (*Transport, *Transport) {
	t.Helper()
	var lns [2]net.Listener
	for i := range lns {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		lns[i] = ln
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	mk := func(self, other types.ValidatorIndex, s side) *Transport {
		tr, err := New(Config{Self: self, ChainID: s.chainID, GenesisHash: s.genesis, Listener: lns[self],
			Peers: []Peer{{Index: other, Addr: lns[other].Addr().String()}}, Log: log})
		if err != nil {
			t.Fatal(err)
		}
		return tr
	}
	a, b := mk(0, 1, s0), mk(1, 0, s1)
	ctx, cancel := context.WithCancel(context.Background())
	a.Start(ctx)
	b.Start(ctx)
	t.Cleanup(func() { cancel(); a.Wait(); b.Wait() })
	return a, b
}

func voteFrame(t *testing.T) []byte {
	t.Helper()
	body, err := types.VoteMsg{ChainID: "c", Vote: types.SignedVote{Vote: types.Vote{Kind: types.KindPrevote, Height: 1, Value: types.ValueOf(types.Hash{1})}}}.Encode()
	if err != nil {
		t.Fatal(err)
	}
	f, err := types.EncodeFrame(types.FrameVote, body)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestDelivery(t *testing.T) {
	a, b := pair(t, side{"c", types.Hash{1}}, side{"c", types.Hash{1}})
	<-a.Ready()
	<-b.Ready()
	f := voteFrame(t)
	a.Send(1, f)
	select {
	case m := <-b.In():
		if string(m.Frame) != string(f) || m.From != node.Unknown {
			t.Fatalf("got from=%d, frame differs: %v", m.From, string(m.Frame) != string(f))
		}
	case <-time.After(limit):
		t.Fatal("no frame")
	}
}

// T-23: a peer with another genesis hash or chain ID is refused, and none of
// its frames reaches the node.
func TestHelloMismatch(t *testing.T) {
	for name, s1 := range map[string]side{
		"genesis hash": {"c", types.Hash{2}},
		"chain id":     {"other", types.Hash{1}},
	} {
		t.Run(name, func(t *testing.T) { helloMismatch(t, s1) })
	}
}

func helloMismatch(t *testing.T, s1 side) {
	a, b := pair(t, side{"c", types.Hash{1}}, s1)
	<-a.Ready() // the dialer cannot know that the peer will refuse it
	f := voteFrame(t)
	waitFor(t, "b to refuse a", func() bool { a.Send(1, f); return b.Refused() > 0 })
	select {
	case m := <-b.In():
		t.Fatalf("a frame of a refused peer reached the node: %d bytes", len(m.Frame))
	case <-time.After(200 * time.Millisecond): // the refusal is already counted; this only looks for a late frame
	}
}

// The first frame of an inbound connection must be Hello (T-23).
func TestFirstFrameMustBeHello(t *testing.T) {
	_, b := pair(t, side{"c", types.Hash{1}}, side{"c", types.Hash{1}})
	conn, err := net.Dial("tcp", b.cfg.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.Write(voteFrame(t))
	waitFor(t, "b to refuse a connection without Hello", func() bool { return b.Refused() > 0 })
	select {
	case m := <-b.In():
		t.Fatalf("a frame without Hello reached the node: %d bytes", len(m.Frame))
	default:
	}
}

// WS-R1-04: a first frame with a length above the Hello maximum is refused
// from its header alone: the node does not wait for, or allocate, the payload.
func TestFirstFrameLengthBound(t *testing.T) {
	_, b := pair(t, side{"c", types.Hash{1}}, side{"c", types.Hash{1}})
	conn, err := net.Dial("tcp", b.cfg.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.Write([]byte{0, 0x20, 0, 0, byte(types.FrameHello)}) // 2 MiB announced, 1 byte sent
	// The refusal must come from the header alone, far below the Hello timeout
	// (a transport that used ReadFrame would wait for the payload until then).
	start := time.Now()
	waitFor(t, "b to refuse the oversized first frame", func() bool { return b.Refused() > 0 })
	if d := time.Since(start); d > time.Second {
		t.Errorf("refusal took %v, want under 1s (Hello timeout %v)", d, helloTimeout)
	}
	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, err := conn.Read(make([]byte, 1)); err == nil {
		t.Error("connection still open")
	} else if ne, ok := err.(net.Error); ok && ne.Timeout() {
		t.Error("connection not closed after the oversized first frame")
	}
}

// A full queue drops the frame and counts it; Send never blocks.
func TestQueueDrop(t *testing.T) {
	tr, err := New(Config{Self: 0, ChainID: "c", Peers: []Peer{{Index: 1, Addr: "127.0.0.1:1"}}, Log: slog.New(slog.NewTextHandler(io.Discard, nil))})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < sendQueue+10; i++ {
		tr.Send(1, []byte{1})
	}
	tr.Send(0, []byte{1}) // self: ignored
	if tr.Dropped() != 10 {
		t.Fatalf("dropped %d, want 10", tr.Dropped())
	}
}
