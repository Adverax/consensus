package sim

// The workload check of the category workload (task mass-runner, A-03). It reads
// only the commit records and the submission records of the sim, after the F-13
// oracles and the scenario check. A violation has the failure name "workload".

import (
	"fmt"
	"slices"
	"time"

	"github.com/adverax/consensus/internal/types"
)

// InvWorkload is the failure name of a violation of the workload check (A-03 (4)).
// It comes after InvScenario in the order of failures.
const InvWorkload = "workload"

// commitWindow is the number of heights of the committed window of the mempool (mempool A-03).
const commitWindow = 100

// submission is one workload transaction that the sim gave to its validator.
type submission struct {
	node int
	at   time.Duration
	hash types.Hash
}

// wlInput is what the workload check reads (a seam of the tests changes it, as it
// does for oracleInput).
type wlInput struct {
	subs    []submission
	commits []commitRec // in time order
	crashes []Crash
	honest  [nodes]bool
	end     time.Duration
}

// wlStats counts the submitted transactions and their eligibility (A-03 (1)).
type wlStats struct{ Submitted, Eligible, NotEligible int }

// wlView is the committed chains of the honest validators, as the commit records
// give them (the first record of a height wins).
type wlView struct {
	top    [nodes]types.Height
	has    [nodes]map[types.Hash][]types.Height // the heights of the blocks of the chain with the transaction, ascending
	at     map[types.Hash]time.Duration         // the first commit time of a transaction by any honest validator
	height map[types.Hash]types.Height          // the lowest height of a block with the transaction
}

func (in *wlInput) view() wlView {
	v := wlView{at: map[types.Hash]time.Duration{}, height: map[types.Hash]types.Height{}}
	var seen [nodes]map[types.Height]bool
	for n := range v.has {
		v.has[n], seen[n] = map[types.Hash][]types.Height{}, map[types.Height]bool{}
	}
	for _, r := range in.commits {
		h := r.b.Header.Height
		if !in.honest[r.node] || seen[r.node][h] {
			continue
		}
		seen[r.node][h] = true
		v.top[r.node] = max(v.top[r.node], h)
		for _, tx := range r.b.Txs {
			th := types.HashBytes(tx)
			v.has[r.node][th] = append(v.has[r.node][th], h)
			if t, ok := v.at[th]; !ok || r.at < t {
				v.at[th] = r.at
			}
			if x, ok := v.height[th]; !ok || h < x {
				v.height[th] = h
			}
		}
	}
	for n := range v.has {
		for _, hs := range v.has[n] {
			slices.Sort(hs)
		}
	}
	return v
}

// eligible is A-03 (1): the validator of the transaction is honest and has no
// crash between the submission and the first commit of the transaction by an
// honest validator (the end of the run, if there is none).
func (in *wlInput) eligible(sub submission, v *wlView) bool {
	if !in.honest[sub.node] {
		return false
	}
	tc, ok := v.at[sub.hash]
	if !ok {
		tc = in.end
	}
	for _, c := range in.crashes {
		if c.Node == sub.node && c.At >= sub.at && c.At <= tc {
			return false
		}
	}
	return true
}

// check is A-03 (2): the counts, and the first violation as text, or "".
func (in *wlInput) check() (st wlStats, detail string) {
	v := in.view()
	bad := func(format string, args ...any) {
		if detail == "" {
			detail = fmt.Sprintf(format, args...)
		}
	}
	for _, sub := range in.subs {
		st.Submitted++
		if !in.eligible(sub, &v) {
			st.NotEligible++
			continue
		}
		st.Eligible++
		h, ok := v.height[sub.hash]
		if !ok {
			bad("eligible transaction %x of validator %d, submitted at %v, is in no committed block", sub.hash[:6], sub.node, sub.at)
			continue
		}
		for n := range v.has {
			if in.honest[n] && v.top[n] >= h && !slices.Contains(v.has[n][sub.hash], h) {
				bad("transaction %x of validator %d is in the block of height %d, but not in the chain of node %d (height %d)", sub.hash[:6], sub.node, h, n, v.top[n])
			}
		}
	}
	for _, sub := range in.subs { // the transactions of the workload only: they are the only ones in the blocks
		for n := range v.has {
			hs := v.has[n][sub.hash]
			for i := 1; i < len(hs); i++ {
				if hs[i]-hs[i-1] < commitWindow {
					bad("transaction %x of validator %d is in the blocks of heights %d and %d of node %d, less than %d heights apart", sub.hash[:6], sub.node, hs[i-1], hs[i], n, commitWindow)
				}
			}
		}
	}
	return st, detail
}

// settled is the last part of the stop rule (A-03 (3)): each eligible transaction
// is in the committed chain of each honest validator that is up.
func (in *wlInput) settled(down [nodes]bool) bool {
	v := in.view()
	for _, sub := range in.subs {
		if !in.eligible(sub, &v) {
			continue
		}
		for n := range in.honest {
			if in.honest[n] && !down[n] && len(v.has[n][sub.hash]) == 0 {
				return false
			}
		}
	}
	return true
}

func (s *sim) wlInput() wlInput {
	return wlInput{subs: s.subs, commits: s.col.commits, crashes: s.faults.Crashes, honest: s.honest, end: s.now}
}

// workloadDone is the stop rule of the category workload after the target height
// (A-03 (3)): each transaction is submitted, the last restart is done, and the
// eligible transactions are committed. It reads the records again only when a
// commit record is new.
func (s *sim) workloadDone() bool {
	m := s.mix
	if s.now < m.lastRestart || len(s.work) > 0 {
		return false
	}
	for _, d := range s.down {
		if d {
			return false
		}
	}
	n := len(s.col.commits)
	if n == m.checkedAt {
		return false
	}
	m.checkedAt = n
	in := s.wlInput()
	return in.settled(s.down)
}

// workloadLate tells that the run of the category workload, at its time limit,
// has reached the target and has a violation of the check: the result is then
// "workload", not "liveness" (A-03 (3)).
func (s *sim) workloadLate(target types.Height) bool {
	if s.mix == nil || s.mix.stop != stopWorkload || len(s.q) == 0 || s.events >= maxEvents || !s.reached(target) {
		return false
	}
	in := s.wlInput()
	_, d := in.check()
	return d != ""
}
