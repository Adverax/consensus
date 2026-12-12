package sim

// Sim tests of task mempool: AC-10 (a workload of client transactions with
// delays and GST, no loss, no partition, no crash) and AC-11 (a). The expected
// state hashes come from refHash, which writes the kv-app A-02 byte layout from
// a plain key-value map; it does not use the code under test.

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/types"
)

const (
	mpSeeds   = 20 // A-07; the floor is 10
	mpTxs     = 20 // A-07; the floor is 10
	mpMaxSwap = 5  // replacements that AC-10 permits
	mpTarget  = types.Height(4 + 2*nodes + 2)
)

func refHash(m map[string]string) types.Hash {
	var b bytes.Buffer
	b.WriteString("consensus.kvs.v1")
	binary.Write(&b, binary.BigEndian, uint32(len(m)))
	for _, k := range slices.Sorted(maps.Keys(m)) {
		binary.Write(&b, binary.BigEndian, uint16(len(k)))
		b.WriteString(k)
		binary.Write(&b, binary.BigEndian, uint32(len(m[k])))
		b.WriteString(m[k])
	}
	return types.Hash(sha256.Sum256(b.Bytes()))
}

// setTx is the A-01 encoding of "set key value", written by hand.
func setTx(key, value string) []byte {
	b := []byte{1}
	b = binary.BigEndian.AppendUint16(b, uint16(len(key)))
	b = append(b, key...)
	b = binary.BigEndian.AppendUint32(b, uint32(len(value)))
	return append(b, value...)
}

// mpSetup makes the fault schedule and the workload of a seed (AC-10). The keys
// repeat (5 keys, 20 distinct values), so the order of the commits shows in the state.
// It also returns the pair (key, value) of each transaction.
func mpSetup(seed uint64) (Faults, []ClientTx, map[string][2]string) {
	rng := rand.New(rand.NewPCG(seed, 0x6d656d706f6f6c))
	d := time.Duration(1+rng.IntN(50)) * ms
	f := Faults{Delay: Delay{Min: ms, Max: d}, HasGST: true, GST: time.Duration(rng.IntN(2001)) * ms, Delta: 20 * ms, TimeLimit: 60 * time.Second}
	var work []ClientTx
	pairs := map[string][2]string{}
	for i := range mpTxs {
		k, v := fmt.Sprintf("k%d", i%5), fmt.Sprintf("v%d", i)
		tx := setTx(k, v)
		pairs[string(tx)] = [2]string{k, v}
		work = append(work, ClientTx{Node: rng.IntN(nodes), Height: types.Height(1 + rng.IntN(4)), Tx: tx})
	}
	return f, work, pairs
}

// mpRun runs one seed with the workload and checks AC-10. It returns "" if the
// run is good, or the RISK-21 sign of a run that stopped early (a validator that
// stays behind with SyncDiscards() > 0); any other problem fails the test.
func mpRun(t *testing.T, seed uint64) (sign string, digest [32]byte) {
	t.Helper()
	faults, work, byTx := mpSetup(seed)
	submitted := map[int][]types.Hash{}
	// Before a node applies height h (its Decide record), its application holds
	// the state of heights 1..h-1: the test reads StateHash() of each validator
	// at each height step, also when one event commits more than one height.
	var sm *sim
	before := map[[2]int]types.Hash{} // (node, h-1) -> StateHash() before height h
	s, res := runSim(Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: mpTarget, Faults: faults, Workload: work,
		onNew: func(s *sim) { sm = s }},
		func(kind byte, node int, data []byte) {
			switch kind {
			case recSubmit:
				submitted[node] = append(submitted[node], types.Hash(data))
			case recDecide:
				h := int(binary.BigEndian.Uint64(data[:8]))
				before[[2]int{node, h - 1}] = sm.apps[node].StateHash()
			}
		})
	logLiveness(t, fmt.Sprintf("%s seed %d", t.Name(), seed), res)
	if res.Failure != "" {
		if res.Failure == InvLiveness && s != nil {
			for i, n := range s.nodes {
				if n.Height() < mpTarget && n.SyncDiscards() > 0 {
					return fmt.Sprintf("node %d at height %d with %d discards (%s)", i, n.Height(), n.SyncDiscards(), res.Detail), res.Digest
				}
			}
		}
		t.Fatalf("seed %d: %s: %s", seed, res.Failure, res.Detail)
	}
	for i, h := range res.Heights {
		if h < mpTarget {
			t.Fatalf("seed %d: node %d at height %d", seed, i, h)
		}
	}
	// Each submission has its digest record.
	for _, w := range work {
		want := types.Hash(sha256.Sum256(w.Tx))
		if !slices.Contains(submitted[w.Node], want) {
			t.Fatalf("seed %d: no digest record for the submission of %q at node %d", seed, w.Tx, w.Node)
		}
	}
	// The chains of heights 1..14 are equal; each transaction is in exactly one block.
	count := map[string]int{}
	for h := types.Height(1); h <= mpTarget; h++ {
		ref, _, _ := s.stores[0].Load(h)
		for _, tx := range ref.Txs {
			count[string(tx)]++
		}
		for i := 1; i < nodes; i++ {
			if b, _, _ := s.stores[i].Load(h); b.Hash() != ref.Hash() {
				t.Fatalf("seed %d: height %d differs at node %d", seed, h, i)
			}
		}
	}
	for _, w := range work {
		if count[string(w.Tx)] != 1 {
			t.Fatalf("seed %d: transaction %q is in %d blocks of heights 1..%d, want 1", seed, w.Tx, count[string(w.Tx)], mpTarget)
		}
	}
	// The StateHash of each block and the final state of each node equal the reference hash of the chain.
	kv := map[string]string{}
	steps := 0
	for h := types.Height(0); h <= mpTarget; h++ {
		if h > 0 {
			ref, _, _ := s.stores[0].Load(h)
			for _, tx := range ref.Txs {
				kv[byTx[string(tx)][0]] = byTx[string(tx)][1]
			}
		}
		for i := range s.stores {
			if got, ok := before[[2]int{i, int(h)}]; ok {
				steps++
				if got != refHash(kv) {
					t.Fatalf("seed %d: node %d StateHash() %x after height %d, want %x", seed, i, got, h, refHash(kv))
				}
			}
			if h == 0 {
				continue
			}
			if b, _, _ := s.stores[i].Load(h); b.Header.StateHash != refHash(kv) {
				t.Fatalf("seed %d: node %d height %d: StateHash %x, want %x", seed, i, h, b.Header.StateHash, refHash(kv))
			}
		}
	}
	if steps < nodes*int(mpTarget) { // heights 0..mpTarget-1 at each node are read before the next Apply
		t.Fatalf("seed %d: %d StateHash() reads, want at least %d", seed, steps, nodes*int(mpTarget))
	}
	for i := range s.apps {
		top := s.nodes[i].Height()
		full := map[string]string{}
		for h := types.Height(1); h <= top; h++ {
			b, _, _ := s.stores[i].Load(h)
			for _, tx := range b.Txs {
				full[byTx[string(tx)][0]] = byTx[string(tx)][1]
			}
		}
		if got := s.apps[i].StateHash(); got != refHash(full) {
			t.Fatalf("seed %d: node %d StateHash() %x at height %d, want %x", seed, i, got, top, refHash(full))
		}
	}
	return "", res.Digest
}

// AC-10 (R-08, A-05, S-05): the workload commits, once each, with equal chains and the reference state.
func TestMP_AC10_WorkloadCommitsOnceInEqualChains(t *testing.T) {
	start := time.Now()
	swaps := 0
	good := 0
	for seed := uint64(1); good < mpSeeds; seed++ {
		sign, _ := mpRun(t, seed)
		if sign != "" {
			if swaps++; swaps > mpMaxSwap {
				t.Fatalf("more than %d replacements (seed %d: %s)", mpMaxSwap, seed, sign)
			}
			t.Logf("replacement %d: seed %d stopped early with the RISK-21 sign: %s", swaps, seed, sign)
			continue
		}
		good++
	}
	t.Logf("%d seeds, %d replacements, %v", good, swaps, time.Since(start).Round(time.Millisecond))
}

// AC-11 (a) (R-09, C-05, NFR-03): seed 42 with the AC-10 form of faults and
// workload gives the same digest in two runs of one process, and each
// submission is processed.
func TestMP_AC11a_WorkloadDigestIsStable(t *testing.T) {
	var digests [2][32]byte
	for i := range digests {
		sign, d := mpRun(t, 42)
		if sign != "" {
			t.Fatalf("seed 42 stopped early: %s", sign)
		}
		digests[i] = d
	}
	if digests[0] != digests[1] {
		t.Fatalf("digests differ: %x vs %x", digests[0], digests[1])
	}
}
