//go:build e2e

package e2e

import (
	"fmt"
	"math/rand/v2"
	"path/filepath"
	"testing"
	"time"
)

// TestAC12b_ThreeOfFourProcessesProgress (block-sync AC-12 (b), R-09, S-F3 on TCP):
// three validator processes of a 4-validator genesis start in a random order with
// the default -block-interval, and the fourth process is never started. Within
// 60 s each of the three shows status height >= 3.
func TestAC12b_ThreeOfFourProcessesProgress(t *testing.T) {
	seed := uint64(time.Now().UnixNano())
	rng := rand.New(rand.NewPCG(seed, 2))
	order := rng.Perm(nodes)[:nodes-1]
	t.Logf("start order seed %d, order %v (node %d never starts)", seed, order, nodes*(nodes-1)/2-sum(order))

	dir := t.TempDir()
	nodeBin, ctlBin := build(t, dir)
	run(t, dir, ctlBin, "keygen", "--n", fmt.Sprint(nodes), "--out", dir)
	g := readGenesis(t, filepath.Join(dir, "genesis.json"))
	ports := freePorts(t, 2*nodes)
	httpAddrs := map[int]string{}
	for i := range g.Validators {
		g.Validators[i].P2PAddr = fmt.Sprintf("127.0.0.1:%d", ports[i])
		g.Validators[i].HTTPAddr = fmt.Sprintf("127.0.0.1:%d", ports[nodes+i])
		httpAddrs[i] = g.Validators[i].HTTPAddr
	}
	writeGenesis(t, filepath.Join(dir, "genesis.json"), g)

	procs := map[int]*proc{}
	t.Cleanup(func() { // also on failure: no process stays
		for _, p := range procs {
			p.stop()
		}
	})
	var addrs []string
	for _, i := range order {
		d := time.Duration(rng.Int64N(int64(2 * time.Second)))
		t.Logf("start node %d after %v", i, d.Round(time.Millisecond))
		time.Sleep(d)
		procs[i] = startNode(t, nodeBin, dir, i) // the default -block-interval
		addrs = append(addrs, httpAddrs[i])
	}
	begin := time.Now()
	waitFor(t, 60*time.Second, "height >= 3 on each of the three processes", func() string {
		for i, p := range procs {
			if p.exited() {
				t.Fatalf("node %d exited: %v\n%s", i, p.err, logTail(p.log))
			}
		}
		return allHeightAtLeast(addrs, 3)()
	})
	t.Logf("height 3 on the three processes %v after the last start", time.Since(begin).Round(time.Millisecond))
	for i, p := range procs {
		p.stop()
		if p.err != nil {
			t.Errorf("node %d did not stop cleanly on SIGTERM: %v\n%s", i, p.err, logTail(p.log))
		}
	}
}

func sum(xs []int) (s int) {
	for _, x := range xs {
		s += x
	}
	return s
}
