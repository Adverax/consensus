package runtime

// AC-08 of task chain-commit (R-04): four runtimes on real TCP (127.0.0.1:0),
// no fault. Each stored chain is hash-linked with a verifiable certificate at
// each height. The stores are read after the runtimes stopped, so that no
// goroutine writes them while the test reads them (race-free under -race).

import (
	"crypto/ed25519"
	"fmt"
	"net"
	"testing"

	"github.com/adverax/consensus/internal/chain"
	"github.com/adverax/consensus/internal/types"
	"github.com/adverax/consensus/internal/wal"
)

// checkStoredChain applies the R-04 checks to each stored height of st.
func checkStoredChain(vs types.ValidatorSet, id string, genesis types.Hash, st *wal.FileBlocks) (checked int, failures []string) {
	top, err := st.Height()
	if err != nil {
		return checked, append(failures, fmt.Sprintf("height: %v", err))
	}
	prev := genesis
	for h := types.Height(1); h <= top; h++ {
		b, c, err := st.Load(h)
		if err != nil {
			return checked, append(failures, fmt.Sprintf("height %d: no block: %v", h, err))
		}
		bad := func(what string) { failures = append(failures, fmt.Sprintf("height %d: %s", h, what)) }
		if b.Header.Height != h {
			bad("block height")
		}
		if b.Header.PrevHash != prev {
			bad("PrevHash is not the hash of the previous stored block")
		}
		if b.Header.TxsHash != types.TxsHash(b.Txs) {
			bad("TxsHash")
		}
		if h == 1 {
			if !b.LastCommit.IsEmpty() || b.Header.LastCommitHash != (types.Hash{}) {
				bad("LastCommit of block 1")
			}
		} else {
			if lch, err := b.LastCommit.Hash(); err != nil || lch != b.Header.LastCommitHash {
				bad("LastCommitHash")
			}
			if !chain.VerifyCommit(vs, id, h-1, prev, b.LastCommit) {
				bad("LastCommit is refused by VerifyCommit")
			}
		}
		if !chain.VerifyCommit(vs, id, h, b.Hash(), c) {
			bad("the stored commit is refused by VerifyCommit")
		}
		checked++
		prev = b.Hash()
	}
	return checked, failures
}

func TestCC_AC08_ClusterStoresVerifiableChains(t *testing.T) {
	var lns [nodes]net.Listener
	var addrs [nodes]string
	for i := range lns {
		lns[i] = listen(t, "127.0.0.1:0")
		addrs[i] = lns[i].Addr().String()
	}
	c := newCluster(t, addrs)
	for i := range lns {
		c.start(i, lns[i], nil)
	}
	c.waitFor("every node at height 3", func() bool { return c.allAtLeast(3) })
	// Stop every runtime and wait for its Run to return. The error goes back
	// into the channel for the cleanup of the cluster.
	for i, n := range c.nodes {
		n.cancel()
		err := <-n.done
		n.done <- err
		if err != nil {
			t.Errorf("node %d stopped with an error: %v", i, err)
		}
	}
	vs := types.ValidatorSet{Keys: make([]types.PublicKey, nodes)}
	for i, k := range c.keys {
		copy(vs.Keys[i][:], k.Public().(ed25519.PublicKey))
	}
	gen, err := types.GenesisHash(c.g.ChainID, vs)
	if err != nil {
		t.Fatal(err)
	}
	for i, n := range c.nodes {
		checked, fails := checkStoredChain(vs, c.g.ChainID, gen, n.rt.blocks)
		for _, f := range fails {
			t.Errorf("node %d: %s", i, f)
		}
		if checked < 3 {
			t.Errorf("node %d: %d stored heights checked, want at least 3", i, checked)
		}
	}
}
