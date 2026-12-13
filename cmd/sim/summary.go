package main

import (
	"fmt"
	"io"
	"slices"
	"time"

	"github.com/adverax/consensus/internal/sim"
)

// label is the group of a result in the summary: the category of a mix run, and
// the scenario name of any other run.
func label(r sim.Result) string {
	if r.Mix != nil {
		return r.Mix.Category
	}
	return r.Scenario
}

// statuses are the time bound statuses in the order of the summary. A result
// with no status (it has no oracle input) is counted in the whole run only.
var statuses = []string{sim.BoundChecked, sim.BoundShort, sim.BoundNALoss, sim.BoundNAFaulty}

// summary prints the lines of R-07 for a mode run: the seeds of each category,
// the time bound statuses (whole run and each category), the checked seeds with
// R0 >= 1, the sums of the check counts, and the largest gap/bound ratio.
func summary(w io.Writer, results []sim.Result) {
	groups := map[string][]sim.Result{}
	var others []string // the labels that are not categories, in the order of the first seed
	for _, r := range results {
		l := label(r)
		if groups[l] == nil && !slices.Contains(sim.Categories, l) {
			others = append(others, l)
		}
		groups[l] = append(groups[l], r)
	}
	fmt.Fprintf(w, "summary: %d seeds\n", len(results))
	for _, l := range append(slices.Clone(sim.Categories), others...) {
		if rs := groups[l]; len(rs) > 0 {
			fmt.Fprintf(w, "  %s: %s\n", l, line(rs))
		}
	}
	fmt.Fprintf(w, "  all: %s\n", line(results))
	var r0, ratioSeed uint64
	var ratio float64
	var sums sim.NodeChecks
	var messages int
	for _, r := range results {
		if r.Checks.Bound.Status == sim.BoundChecked && r.Checks.Bound.R0 >= 1 {
			r0++
		}
		if r.Checks.Bound.Ratio > ratio {
			ratio, ratioSeed = r.Checks.Bound.Ratio, r.Seed
		}
		for _, n := range r.Checks.Nodes {
			sums.Commits += n.Commits
			sums.SyncCommits += n.SyncCommits
			sums.Integrity += n.Integrity
			sums.Executed += n.Executed
			sums.NonEmpty += n.NonEmpty
		}
		messages += r.Checks.Messages
	}
	fmt.Fprintf(w, "  checked seeds with R0 >= 1: %d\n", r0)
	fmt.Fprintf(w, "  check counts: commits %d, sync commits %d, integrity checks %d, executed blocks %d, non-empty blocks %d, signed messages %d\n",
		sums.Commits, sums.SyncCommits, sums.Integrity, sums.Executed, sums.NonEmpty, messages)
	fmt.Fprintf(w, "  largest gap/bound ratio: %.3f (seed %d)\n", ratio, ratioSeed)
}

// line is the text of one group: the seeds, the count and the fraction of each
// status, and the mean events and the mean virtual time of a run. The end of a
// run is T0 + the span of the oracle (A-05 (1)).
func line(rs []sim.Result) string {
	n := len(rs)
	s := fmt.Sprintf("%d seeds", n)
	for _, st := range statuses {
		c := 0
		for _, r := range rs {
			if r.Checks.Bound.Status == st {
				c++
			}
		}
		s += fmt.Sprintf(", %s %d (%.1f%%)", st, c, 100*float64(c)/float64(n))
	}
	var events int
	var virtual time.Duration
	for _, r := range rs {
		events += r.Events
		virtual += r.Checks.Bound.T0 + r.Checks.Bound.Span
	}
	return s + fmt.Sprintf("; mean %d events, %v virtual time", events/n, (virtual/time.Duration(n)).Round(time.Millisecond))
}
