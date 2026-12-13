package transport

// Tests of the separate Tx queue (client-api R-11, A-07, AC-12 (a), (c)).

import (
	"bytes"
	"encoding/binary"
	"io"
	"net"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/types"
)

func txFrame(t *testing.T, size int) []byte {
	t.Helper()
	return ttFrame(t, types.FrameTx, bytes.Repeat([]byte{7}, size))
}

// AC-12 (a): Tx frames do not take the room of other frames, and a Tx frame
// that finds its queue full is dropped and counted.
func TestTxQueue_AC12a_OtherFramesKeepFullQueue(t *testing.T) {
	const txs, votes = 5000, 4096
	// Reserve an address where nothing listens yet.
	rl := ttListen(t)
	addr := rl.Addr().String()
	rl.Close()

	tr, _ := ttStartN(t, 2, 0, ttListen(t), map[types.ValidatorIndex]string{1: addr}, ttLog(io.Discard))
	tx := txFrame(t, 100)
	for i := 0; i < txs; i++ {
		tr.Broadcast(tx)
	}
	want := make([][]byte, votes)
	for i := range want {
		want[i] = ttVote(t, i+1)
		tr.Broadcast(want[i])
	}
	if got := tr.TxDropped(); got != txs-txQueue {
		t.Fatalf("TxDropped %d, want %d", got, txs-txQueue)
	}
	if d := tr.Dropped() - tr.TxDropped(); d != 0 {
		t.Fatalf("%d frames of other types dropped, want 0", d)
	}

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	c, err := ln.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.SetReadDeadline(time.Now().Add(10 * time.Second))
	if typ, _, err := types.ReadFrame(c); err != nil || typ != types.FrameHello {
		t.Fatalf("first frame: type %d, err %v; want Hello", typ, err)
	}
	var gotVotes, gotTx int
	for gotVotes+gotTx < votes+txQueue {
		typ, body, err := types.ReadFrame(c)
		if err != nil {
			t.Fatalf("after %d votes and %d tx frames: %v", gotVotes, gotTx, err)
		}
		switch typ {
		case types.FrameVote:
			f, _ := types.EncodeFrame(typ, body)
			if gotVotes >= votes || !bytes.Equal(f, want[gotVotes]) {
				t.Fatalf("vote %d is not in send order", gotVotes)
			}
			gotVotes++
		case types.FrameTx:
			gotTx++
		default:
			t.Fatalf("unexpected frame type %d", typ)
		}
	}
	if gotVotes != votes || gotTx != txQueue {
		t.Fatalf("received %d votes and %d tx frames, want %d and %d", gotVotes, gotTx, votes, txQueue)
	}
}

// AC-12 (c): a peer that reads nothing makes only Tx frames drop.
func TestTxQueue_AC12c_StalledPeer(t *testing.T) {
	ln := ttListen(t)
	defer ln.Close()
	accepted := make(chan net.Conn, 1)
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		if tc, ok := c.(*net.TCPConn); ok {
			tc.SetReadBuffer(4096)
		}
		accepted <- c
	}()
	tr, _ := ttStartN(t, 2, 0, ttListen(t), map[types.ValidatorIndex]string{1: ln.Addr().String()}, ttLog(io.Discard))
	c := <-accepted
	defer c.Close()
	if typ, _, err := types.ReadFrame(c); err != nil || typ != types.FrameHello {
		t.Fatalf("first frame: type %d, err %v; want Hello", typ, err)
	}
	// The peer reads nothing from here on.
	tx := txFrame(t, 1095)
	for i := 0; i < 5000; i++ {
		tr.Broadcast(tx)
	}
	for i := 0; i < 4096; i++ {
		tr.Broadcast(ttVote(t, i+1))
	}
	if d := tr.Dropped() - tr.TxDropped(); d != 0 {
		t.Fatalf("%d frames of other types dropped, want 0", d)
	}
	if tr.TxDropped() == 0 {
		t.Fatal("no Tx frame dropped")
	}
}

// A frame that is not a valid C4 header goes to the queue of the other frames,
// and the classification does not panic.
func TestTxQueue_ClassificationOfBadHeader(t *testing.T) {
	tr, err := New(Config{Self: 0, ChainID: "c", Peers: []Peer{{Index: 1, Addr: "127.0.0.1:1"}}, Log: ttLog(io.Discard)})
	if err != nil {
		t.Fatal(err)
	}
	bad := [][]byte{
		nil,
		{},
		{3},
		{0, 0, 0},
		{0, 0, 0, 1},                         // header without the type byte
		{0, 0, 0, 0, 3},                      // length 0
		{0xff, 0xff, 0xff, 0xff, 3},          // length above the maximum
		{0, 0, 0, 1, 99},                     // unknown type
		{0, 0, 0, 1, byte(types.FrameTx), 1}, // trailing byte
		bytes.Repeat([]byte{0xAB}, 64),
	}
	for _, f := range bad {
		tr.Send(1, f)
	}
	if len(tr.out[1]) != len(bad) || len(tr.txOut[1]) != 0 {
		t.Fatalf("queues: other %d, tx %d; want %d and 0", len(tr.out[1]), len(tr.txOut[1]), len(bad))
	}
	if tr.Dropped() != 0 || tr.TxDropped() != 0 {
		t.Fatalf("dropped %d, tx dropped %d; want 0", tr.Dropped(), tr.TxDropped())
	}
	good := binary.BigEndian.AppendUint32(nil, 2)
	tr.Send(1, append(good, byte(types.FrameTx), 1))
	if len(tr.txOut[1]) != 1 {
		t.Fatalf("a valid Tx frame is not in the Tx queue")
	}
}

// The log steps of the drops of other frames count only those drops (1st, 2nd,
// 4th, ...), as at the base; Tx drops have their own steps (CA-CODE-03).
func TestTxQueue_OtherDropLogStepsIgnoreTxDrops(t *testing.T) {
	var buf bytes.Buffer
	tr, err := New(Config{Self: 0, ChainID: "c", Peers: []Peer{{Index: 1, Addr: "127.0.0.1:1"}}, Log: ttLog(&buf)})
	if err != nil {
		t.Fatal(err)
	}
	tx := txFrame(t, 10)
	for i := 0; i < txQueue+4; i++ { // 4 Tx drops: the next total of drops is 5, not a power of 2
		tr.Send(1, tx)
	}
	if tr.TxDropped() != 4 {
		t.Fatalf("TxDropped %d, want 4", tr.TxDropped())
	}
	for i := 0; i < cap(tr.out[1]); i++ {
		tr.Send(1, ttVote(t, i+1))
	}
	if tr.Dropped() != 4 {
		t.Fatalf("Dropped %d after filling the queue, want 4", tr.Dropped())
	}
	buf.Reset()
	for i := 0; i < 4; i++ { // the 1st, 2nd, 3rd and 4th drop of other frames
		tr.Send(1, ttVote(t, 9000+i))
	}
	if got := tr.Dropped() - tr.TxDropped(); got != 4 {
		t.Fatalf("drops of other frames %d, want 4", got)
	}
	var steps []string
	for _, line := range strings.Split(buf.String(), "\n") {
		if i := strings.Index(line, " dropped="); i >= 0 && strings.Contains(line, "outbound queue full") {
			steps = append(steps, strings.Fields(line[i+1:])[0])
		}
	}
	if want := []string{"dropped=1", "dropped=2", "dropped=4"}; !slices.Equal(steps, want) {
		t.Fatalf("logged steps %v, want %v\n%s", steps, want, buf.String())
	}
}
