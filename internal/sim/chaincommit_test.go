package sim

// AC-07 of task chain-commit (R-03, R-04): in sim runs, each commit that a
// node appends after a Decide passes VerifyCommit, and the chain that each
// node stores is hash-linked with a verifiable certificate at each height.

import (
	"fmt"
	"testing"

	"github.com/adverax/consensus/internal/chain"
	"github.com/adverax/consensus/internal/types"
)

// storedChain is the part of a block store that the R-04 check reads.
type storedChain interface {
	Height() (types.Height, error)
	Load(h types.Height) (types.Block, types.Commit, error)
}

// checkChainR04 applies the R-04 checks to each stored height. It returns the
// number of checked heights, the number of stored commits with round 1 or
// more, and the failures.
func checkChainR04(vs types.ValidatorSet, id string, genesis types.Hash, st storedChain) (checked, laterRounds int, failures []string) {
	top, _ := st.Height()
	prev := genesis
	for h := types.Height(1); h <= top; h++ {
		b, c, err := st.Load(h)
		if err != nil {
			return checked, laterRounds, append(failures, fmt.Sprintf("height %d: no block: %v", h, err))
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
		if c.Round >= 1 {
			laterRounds++
		}
		checked++
		prev = b.Hash()
	}
	return checked, laterRounds, failures
}

// ccRun runs one seed. The hook checks each commit at the moment that a node
// appends it (the Decide record: height, round, block hash, commit).
func ccRun(t *testing.T, seed uint64, target types.Height, f Faults) (s *sim, res Result, hooked int) {
	t.Helper()
	vs, _ := validators(seed)
	s, res = runSim(Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: target, Faults: f}, func(kind byte, node int, data []byte) {
		if kind != recDecide {
			return
		}
		h, round := types.Height(be64(data)), data[8:12]
		var hash types.Hash
		copy(hash[:], data[12:44])
		c, err := types.DecodeCommit(data[44:])
		if err != nil {
			t.Errorf("seed %d node %d: the recorded commit does not decode: %v", seed, node, err)
			return
		}
		hooked++
		if !chain.VerifyCommit(vs, chainID, h, hash, c) {
			t.Errorf("seed %d node %d height %d: the commit that the node appended is refused by VerifyCommit (round bytes %x)", seed, node, h, round)
		}
	})
	return s, res, hooked
}

func checkAllNodes(t *testing.T, s *sim, seed uint64) (checked, later int) {
	t.Helper()
	gen, err := types.GenesisHash(chainID, s.vs)
	if err != nil {
		t.Fatal(err)
	}
	for i := range s.stores {
		c, l, fails := checkChainR04(s.vs, chainID, gen, s.stores[i])
		for _, f := range fails {
			t.Errorf("seed %d node %d: %s", seed, i, f)
		}
		checked, later = checked+c, later+l
	}
	return checked, later
}

func TestCC_AC07_FaultFreeRunStoresVerifiableChains(t *testing.T) {
	s, res, hooked := ccRun(t, 42, 10, Faults{})
	if res.Failure != "" {
		t.Fatalf("seed 42: %s %s", res.Failure, res.Detail)
	}
	checked, _ := checkAllNodes(t, s, 42)
	for i := range s.stores {
		if top, _ := s.stores[i].Height(); top < 5 {
			t.Errorf("node %d stores %d heights, want at least 5", i, top)
		}
	}
	t.Logf("seed 42: %d commits checked at Append, %d stored heights checked", hooked, checked)
	if hooked < 4*5 || checked < 4*5 {
		t.Errorf("vacuous run: %d commits at Append, %d stored heights", hooked, checked)
	}
}

// Fault runs: the faults of lock-properties AC-05 (delays longer than the
// timeouts, loss and partitions before GST). A run can end with liveness
// (RISK-21); the checks apply to the chains of such a run too.
func TestCC_AC07_FaultRunsStoreVerifiableChains(t *testing.T) {
	const seeds = 50
	var hookedTotal, checkedTotal, laterTotal, liveness int
	for seed := uint64(1); seed <= seeds; seed++ {
		s, res, hooked := ccRun(t, seed, 6, lpSimFaults())
		logLiveness(t, fmt.Sprintf("%s seed %d", t.Name(), seed), res)
		if s == nil || (res.Failure != "" && res.Failure != InvLiveness) {
			t.Fatalf("seed %d: %q %s", seed, res.Failure, res.Detail)
		}
		if res.Failure == InvLiveness {
			liveness++
		}
		checked, later := checkAllNodes(t, s, seed)
		hookedTotal, checkedTotal, laterTotal = hookedTotal+hooked, checkedTotal+checked, laterTotal+later
	}
	t.Logf("%d seeds: %d commits checked at Append, %d stored heights checked, %d stored commits of round 1 or more, %d liveness ends",
		seeds, hookedTotal, checkedTotal, laterTotal, liveness)
	if checkedTotal < 100 {
		t.Errorf("vacuous: %d stored heights checked, want at least 100", checkedTotal)
	}
	if laterTotal < 1 {
		t.Errorf("vacuous: no stored commit of round 1 or more")
	}
}
