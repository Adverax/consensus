package runtime

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"net"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/types"
)

// kvSetState is the kv-app A-02 state hash of one pair, written by hand from
// the byte layout (not the code under test).
func kvSetState(key, value string) string {
	b := append([]byte("consensus.kvs.v1"), 0, 0, 0, 1)
	b = binary.BigEndian.AppendUint16(b, uint16(len(key)))
	b = append(b, key...)
	b = binary.BigEndian.AppendUint32(b, uint32(len(value)))
	b = append(b, value...)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// AC-13 (R-03, R-06, R-07, F-08, T-31): a local process sends one valid Tx frame
// to validator 1; the transaction goes into a block of some proposer, and the four
// nodes show the same state hash. The nodes run with the 1 s block-interval pause
// (as TestAC16_BlockIntervalKeepsRoundZero a): without the pause a node can fall
// behind (RISK-21).
func TestMP_AC13_InjectedTransactionReachesAllNodes(t *testing.T) {
	const limit = 60 * time.Second
	var lns [nodes]net.Listener
	var addrs [nodes]string
	for i := range lns {
		lns[i] = listen(t, "127.0.0.1:0")
		addrs[i] = lns[i].Addr().String()
	}
	c := newCluster(t, addrs)
	c.interval = time.Second
	for i := range lns {
		c.start(i, lns[i], nil)
	}

	gh, err := c.g.Hash()
	if err != nil {
		t.Fatal(err)
	}
	hello, err := types.Hello{ChainID: c.g.ChainID, GenesisHash: gh}.Encode()
	if err != nil {
		t.Fatal(err)
	}
	tx := []byte{1, 0, 1, 'k', 0, 0, 0, 1, 'v'} // set "k" to "v" (kv-app A-01)
	body, err := types.TxMsg{Tx: tx}.Encode()
	if err != nil {
		t.Fatal(err)
	}
	conn, err := net.Dial("tcp", addrs[1])
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	for _, f := range []struct {
		typ  types.FrameType
		body []byte
	}{{types.FrameHello, hello}, {types.FrameTx, body}} {
		fr, err := types.EncodeFrame(f.typ, f.body)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := conn.Write(fr); err != nil {
			t.Fatal(err)
		}
	}

	want := kvSetState("k", "v")
	deadline := time.Now().Add(limit)
	for {
		ok := true
		for i := range c.nodes {
			if c.status(i).StateHash != want {
				ok = false
			}
		}
		if ok {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("the state hashes of the four nodes are not %s after %v%s", want, limit, c.diag())
		}
		time.Sleep(50 * time.Millisecond)
	}
}
