package sim

// Tests of task mass-runner AC-05: the workload category and its check (A-03).
// The input seams (wlTweak, tweak) change what a check reads; the run does not
// change. The run seam of AC-05 (g) is the in-package hook onNew (no product option).

import (
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/types"
)

const mixWorkloadSeed = 5 // a seed of the category workload

// wlRun runs a mix seed with an input seam of the workload check (and an optional
// seam of the oracles).
func wlRun(seed uint64, tweak func(*wlInput), oracle func(*oracleInput)) (*sim, Result) {
	return runSim(Config{Seed: seed, Scenario: ScenarioMix, TargetHeight: 10, onNew: func(s *sim) { s.wlTweak, s.tweak = tweak, oracle }}, nil)
}

// txOf is the transaction with the hash h in the blocks of the input.
func txOf(in *wlInput, h types.Hash) []byte {
	for _, r := range in.commits {
		for _, tx := range r.b.Txs {
			if types.HashBytes(tx) == h {
				return tx
			}
		}
	}
	return nil
}

// dropEligible removes the first eligible and committed transaction of the input
// from the blocks that the check reads.
func dropEligible(t *testing.T, in *wlInput) submission {
	t.Helper()
	v := in.view()
	for _, sub := range in.subs {
		if _, ok := v.height[sub.hash]; !ok || !in.eligible(sub, &v) {
			continue
		}
		in.commits = slices.Clone(in.commits)
		for i := range in.commits {
			b := in.commits[i].b
			b.Txs = slices.DeleteFunc(slices.Clone(b.Txs), func(tx []byte) bool { return types.HashBytes(tx) == sub.hash })
			in.commits[i].b = b
		}
		return sub
	}
	t.Fatal("no eligible committed transaction")
	return submission{}
}

// eligibleCommitted is the first eligible and committed transaction of the input
// that satisfies ok, with the time of its first commit.
func eligibleCommitted(t *testing.T, in *wlInput, ok func(submission, time.Duration) bool) (submission, time.Duration) {
	t.Helper()
	v := in.view()
	for _, sub := range in.subs {
		if tc, has := v.at[sub.hash]; has && in.eligible(sub, &v) && ok(sub, tc) {
			return sub, tc
		}
	}
	t.Fatal("no eligible committed transaction of that shape")
	return submission{}, 0
}

// MR-R1-03, A-03 (1): a validator that crashed before the submission of a
// transaction does not make it not eligible. The transaction is removed from the
// blocks: workload (a mutant that counts it as not eligible passes the run).
func TestMR_AC05_CrashBeforeSubmissionStaysEligible(t *testing.T) {
	var sub submission
	_, res := wlRun(mixWorkloadSeed, func(in *wlInput) {
		sub, _ = eligibleCommitted(t, in, func(s submission, _ time.Duration) bool { return s.at > 0 })
		in.crashes = append(slices.Clone(in.crashes), Crash{Node: sub.node, At: sub.at - 1, Type: CrashProcess, RestartAt: sub.at})
		in.commits = withoutTx(in.commits, sub.hash, -1)
	}, nil)
	wantRun(t, res, InvWorkload, fmt.Sprintf("%x", sub.hash[:6]), fmt.Sprintf("validator %d", sub.node), "in no committed block")
}

// MR-R1-03, A-03 (1): a validator that crashed after the first commit of a
// transaction does not make it not eligible. Only the node of the first commit
// keeps the transaction: the other nodes lack it, so the check fails.
func TestMR_AC05_CrashAfterFirstCommitStaysEligible(t *testing.T) {
	var sub submission
	_, res := wlRun(mixWorkloadSeed, func(in *wlInput) {
		var tc time.Duration
		sub, tc = eligibleCommitted(t, in, func(submission, time.Duration) bool { return true })
		keep := -1
		for _, r := range in.commits {
			if r.at == tc && slices.ContainsFunc(r.b.Txs, func(tx []byte) bool { return types.HashBytes(tx) == sub.hash }) {
				keep = r.node
				break
			}
		}
		if keep < 0 {
			t.Fatal("no record of the first commit")
		}
		in.crashes = append(slices.Clone(in.crashes), Crash{Node: sub.node, At: tc + 1, Type: CrashProcess, RestartAt: tc + time.Millisecond})
		in.commits = withoutTx(in.commits, sub.hash, keep)
	}, nil)
	wantRun(t, res, InvWorkload, fmt.Sprintf("%x", sub.hash[:6]), "but not in the chain of node")
}

// withoutTx removes the transaction from the blocks of all records, except those of node keep (-1: none).
func withoutTx(commits []commitRec, hash types.Hash, keep int) []commitRec {
	commits = slices.Clone(commits)
	for i := range commits {
		if commits[i].node == keep {
			continue
		}
		b := commits[i].b
		b.Txs = slices.DeleteFunc(slices.Clone(b.Txs), func(tx []byte) bool { return types.HashBytes(tx) == hash })
		commits[i].b = b
	}
	return commits
}

// AC-05 (a), (b): each workload seed of 1..1000 passes, each honest node executes
// a non-empty block, and the counts of the submissions show eligible and not eligible transactions.
func TestMR_AC05ab_WorkloadSeeds(t *testing.T) {
	var mu sync.Mutex
	var total wlStats
	runs := 0
	t.Run("seeds", func(t *testing.T) {
		for seed := uint64(mixWorkloadSeed); seed <= 1000; seed += 10 {
			t.Run(fmt.Sprint(seed), func(t *testing.T) {
				t.Parallel()
				s, res := runSim(Config{Seed: seed, Scenario: ScenarioMix, TargetHeight: 10}, nil)
				if res.Failure != "" {
					t.Errorf("seed %d: %s: %s", seed, res.Failure, res.Detail)
				}
				for i := range nodes {
					if res.Checks.Nodes[i].NonEmpty < 1 {
						t.Errorf("seed %d: node %d executed no non-empty block (counts %+v)", seed, i, res.Checks.Nodes[i])
					}
				}
				if st := s.wlStats; st.Submitted != mixTxs || st.Eligible+st.NotEligible != st.Submitted {
					t.Errorf("seed %d: counts %+v", seed, st)
				}
				mu.Lock()
				defer mu.Unlock()
				runs++
				total.Submitted += s.wlStats.Submitted
				total.Eligible += s.wlStats.Eligible
				total.NotEligible += s.wlStats.NotEligible
			})
		}
	})
	t.Logf("workload seeds of 1..1000: %d runs; submitted %d, eligible %d, not eligible %d", runs, total.Submitted, total.Eligible, total.NotEligible)
	if runs != 100 || total.NotEligible < 1 || total.Eligible < 1 {
		t.Errorf("%d runs, counts %+v: want 100 runs, and eligible and not eligible transactions", runs, total)
	}
}

// AC-05 (c): one eligible transaction is removed from the committed blocks that
// the check reads: workload, with the hash and the validator in the detail.
func TestMR_AC05c_MissingEligibleTransaction(t *testing.T) {
	var sub submission
	_, res := wlRun(mixWorkloadSeed, func(in *wlInput) { sub = dropEligible(t, in) }, nil)
	wantRun(t, res, InvWorkload, fmt.Sprintf("%x", sub.hash[:6]), fmt.Sprintf("validator %d", sub.node), "in no committed block")
}

// AC-05 (d): an eligible transaction is also in a second block of the same honest
// chain, 5 heights later: workload.
func TestMR_AC05d_Duplicate(t *testing.T) {
	var sub submission
	var h types.Height
	var node int
	_, res := wlRun(mixWorkloadSeed, func(in *wlInput) {
		v := in.view()
		for _, s := range in.subs {
			first, ok := v.height[s.hash]
			if !ok || !in.eligible(s, &v) {
				continue
			}
			for i, r := range in.commits { // the record of height first+5 of a node that has the transaction at first
				if r.b.Header.Height == first+5 && slices.Contains(v.has[r.node][s.hash], first) {
					tx := txOf(in, s.hash)
					in.commits = slices.Clone(in.commits)
					b := in.commits[i].b
					b.Txs = append(slices.Clone(b.Txs), tx)
					in.commits[i].b = b
					sub, h, node = s, first, r.node
					return
				}
			}
		}
		t.Fatal("no eligible transaction with a block 5 heights later")
	}, nil)
	wantRun(t, res, InvWorkload, fmt.Sprintf("%x", sub.hash[:6]), fmt.Sprintf("heights %d and %d of node %d", h, h+5, node))
}

// AC-05 (e): a transaction that is not eligible and is not committed: pass.
func TestMR_AC05e_NotEligibleNotCommitted(t *testing.T) {
	s, res := wlRun(mixWorkloadSeed, func(in *wlInput) {
		sub := dropEligible(t, in)
		in.crashes = append(slices.Clone(in.crashes), Crash{Node: sub.node, At: sub.at, Type: CrashProcess, RestartAt: sub.at + time.Millisecond})
	}, nil)
	wantRun(t, res, "")
	if s.wlStats.NotEligible < 1 {
		t.Errorf("counts %+v, want a transaction that is not eligible", s.wlStats)
	}
}

// AC-05 (f), regression of the base behavior (RISK-27, sim part): a workload
// transaction whose trigger height is above the height of its validator at a
// crash is submitted after the restart. The configuration is not mix.
func TestMR_AC05f_SubmissionWaitsForTheRestart(t *testing.T) {
	// Every message takes 10 ms, so a height takes 30 ms: node 1 commits height 3 at
	// 90 ms, crashes at 92 ms and restarts at 95 ms, before the next proposal (100 ms).
	faults := Faults{Delay: Delay{Min: 10 * ms, Max: 10 * ms}, TimeLimit: 10 * time.Second,
		Crashes: []Crash{{Node: 1, At: 92 * ms, Type: CrashProcess, RestartAt: 95 * ms}}}
	work := []ClientTx{{Node: 1, Height: 5, Tx: setTx("k", "v")}}
	var sm *sim
	var decides int
	var submits []time.Duration
	_, res := runSim(Config{Seed: 3, Scenario: ScenarioHappy, TargetHeight: 10, Faults: faults, Workload: work, onNew: func(s *sim) { sm = s }},
		func(kind byte, node int, _ []byte) {
			switch {
			case kind == recDecide && node == 1 && sm.now < 95*ms:
				decides++
			case kind == recSubmit:
				submits = append(submits, sm.now)
			}
		})
	if res.Failure != "" { // also not usage
		t.Fatalf("%s: %s", res.Failure, res.Detail)
	}
	if decides != 3 || len(submits) != 1 || submits[0] <= 95*ms {
		t.Errorf("node 1 commits %d heights before its crash; submission records at %v, want one after 95ms", decides, submits)
	}
}

// AC-05 (g): a real run. The Tx frames and the proposal frames of the validator of
// one eligible transaction are dropped (run seam onNew): the transaction stays in
// the pool of its validator only. The honest validators reach the target, and the
// result is workload, not liveness (A-03 (3)).
func TestMR_AC05g_TransactionOnlyInItsPool(t *testing.T) {
	p := mixOf(mixWorkloadSeed)
	crashed := p.faults.Crashes[0].Node
	i := slices.IndexFunc(p.workload, func(w ClientTx) bool { return w.Node != crashed })
	v, hash := p.workload[i].Node, types.HashBytes(p.workload[i].Tx)
	dropped := 0
	s, res := runSim(Config{Seed: mixWorkloadSeed, Scenario: ScenarioMix, TargetHeight: 10, onNew: func(s *sim) {
		s.filter = func(from, _ int, frame []byte, _ bool) bool {
			typ, _, err := types.DecodeFrame(frame)
			drop := from == v && err == nil && (typ == types.FrameTx || typ == types.FrameProposal)
			if drop {
				dropped++
			}
			return drop
		}
	}}, nil)
	if dropped == 0 {
		t.Fatal("no frame dropped")
	}
	wantRun(t, res, InvWorkload, "validator", "in no committed block")
	for n, h := range res.Heights {
		if h < 10 {
			t.Errorf("node %d at height %d: the honest validators did not reach the target", n, h)
		}
	}
	t.Logf("validator %d, transaction %x: %d frames dropped, %d events, %v virtual time; %s", v, hash[:6], dropped, res.Events, s.now, res.Detail)
}

// AC-05 (h): a safety failure and a workload failure in one run report the safety name (A-03 (4)).
func TestMR_AC05h_SafetyBeforeWorkload(t *testing.T) {
	drop := func(in *wlInput) { dropEligible(t, in) }
	_, res := wlRun(mixWorkloadSeed, drop, nil)
	wantRun(t, res, InvWorkload)
	_, res = wlRun(mixWorkloadSeed, drop, func(in *oracleInput) { // a second block at height 1: Agreement fails
		r := in.commits[0]
		r.node = (r.node + 1) % nodes
		r.b.Header.StateHash[0] ^= 1
		in.commits = append(slices.Clone(in.commits), r)
	})
	wantRun(t, res, InvAgreement, "height 1")
}
