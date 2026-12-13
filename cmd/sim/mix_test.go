package main

// Tests of task mass-runner for cmd/sim: AC-01, AC-02 (c), AC-07.

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/sim"
	"github.com/adverax/consensus/internal/sim/runner"
)

// AC-01 (a): a seed of the category fault-free prints the PASS line with scenario=mix.
func TestMR_AC01a_PassLine(t *testing.T) {
	code, out, errs := exec("-seed", "10", "-scenario", "mix")
	if !regexp.MustCompile(`^PASS seed=10 scenario=mix heights=\[\d+ \d+ \d+ \d+\] events=\d+ digest=[0-9a-f]{64}\n$`).MatchString(out) || code != 0 || errs != "" {
		t.Errorf("exit %d, out %q, err %q", code, out, errs)
	}
}

// AC-01 (b): a mode run of the seeds 123..126 prints the first line in its current
// form, runs the mix (the summary shows the categories of these seeds), and two runs
// print the same. The seeds are of the short categories, and the category delay
// has a heavy seed only in the run of 20 seeds (AC-07).
func TestMR_AC01b_ModeRunRunsTheMix(t *testing.T) {
	code, a, _ := exec("-mode", "quick", "-seeds", "4", "-base", "123")
	_, b, _ := exec("-mode", "quick", "-seeds", "4", "-base", "123")
	if code != 0 || a != b || !strings.HasPrefix(a, "mode=quick base=123 seeds=4 (repeat: -mode quick -base 123 -seeds 4)\n") {
		t.Fatalf("%d\n%s\n%s", code, a, b)
	}
	for _, c := range []string{sim.CatPostLoss, sim.CatCrash, sim.CatWorkload, sim.CatByzantine} { // seeds 123..126
		if !strings.Contains(a, "\n  "+c+": 1 seeds, ") {
			t.Errorf("no summary line of one seed of %s in\n%s", c, a)
		}
	}
	if strings.Contains(a, "\n  named: ") || strings.Contains(a, "\n  delay: ") {
		t.Errorf("a seed of another category in\n%s", a)
	}
}

// AC-01 (c): -mode full -seeds 20 -scenario happy runs happy; the events are the
// events of the base (5350: 20 seeds, mean 267), and the summary names happy.
func TestMR_AC01c_ModeRunHappy(t *testing.T) {
	code, out, _ := exec("-mode", "full", "-seeds", "20", "-scenario", "happy")
	if code != 0 || !strings.Contains(out, "\n  happy: 20 seeds, ") || !strings.HasSuffix(out, "20 seeds, 5350 events (mean 267 per seed), exit 0\n") {
		t.Errorf("exit %d, out %q", code, out)
	}
}

// AC-01 (d): a result of the scenario mix with each failure name gives the FAIL
// line with the category in the detail and the repeat line of the mix, and exit 1.
func TestMR_AC01d_FailLineForEachName(t *testing.T) {
	names := []string{sim.InvAgreement, sim.InvIntegrity, sim.InvValidity, sim.InvEquivocation, sim.InvNodeAlive, sim.InvLiveness, sim.InvScenario, sim.InvWorkload}
	for _, name := range names {
		var out, errb bytes.Buffer
		r := sim.Result{Seed: 15, Scenario: "mix", Failure: name, Detail: "the detail of " + name, Mix: &sim.MixInfo{Category: sim.CatWorkload, Config: "gst=1s"}}
		code := report(&out, &errb, []sim.Result{r}, "mix")
		want := regexp.MustCompile(fmt.Sprintf(`^FAIL seed=15 scenario=mix invariant=%s\n  category=workload gst=1s: the detail of %s\n  repeat: go run -buildvcs=true \./cmd/sim -seed 15 -scenario mix \(go[^,]*, commit [^)]+\)\n$`, name, name))
		if code != 1 || !want.MatchString(out.String()) || errb.Len() != 0 {
			t.Errorf("%s: exit %d, out %q, err %q", name, code, out.String(), errb.String())
		}
	}
}

// AC-01 (e): the base PASS line and digest of seed 42 (C-03).
func TestMR_AC01e_Seed42IsTheBase(t *testing.T) {
	code, out, _ := exec("-seed", "42")
	const want = "PASS seed=42 scenario=happy heights=[10 10 10 10] events=267 digest=bb372b415adc9286eaae82695ec6930feb72b1c557e30fc6cf789767b3cc8a89\n"
	if code != 0 || out != want {
		t.Errorf("exit %d, out %q", code, out)
	}
}

// AC-02 (c): -seed <s> -scenario mix prints the digest of the result of sim.Run.
func TestMR_AC02c_CommandPrintsTheDigest(t *testing.T) {
	for _, seed := range []uint64{8, 10, 13, 14, 15, 16, 19} {
		r := sim.Run(sim.Config{Seed: seed, Scenario: sim.ScenarioMix, TargetHeight: 10})
		_, out, _ := exec("-seed", fmt.Sprint(seed), "-scenario", "mix")
		want := fmt.Sprintf("PASS seed=%d scenario=mix heights=%v events=%d digest=%x\n", seed, r.Heights, r.Events, r.Digest)
		if r.Failure != "" || out != want {
			t.Errorf("seed %d: %q, want %q (%s %s)", seed, out, want, r.Failure, r.Detail)
		}
	}
}

// AC-07 (a), (b): a mode run of 20 seeds, with one failed result put in: the
// results are in seed order, the FAIL block comes with the category, the summary
// is before the last line, and its counts equal the counts of the results.
func TestMR_AC07_Summary(t *testing.T) {
	// The seeds 125..144 have two delay and two loss-partition seeds, with a Delta of 179 ms or more.
	results := runner.Run(125, 20, sim.Config{Scenario: sim.ScenarioMix, TargetHeight: 10})
	results[0].Failure, results[0].Detail = sim.InvWorkload, "the detail"
	results[7].Failure, results[7].Detail = sim.InvLiveness, "the second detail"
	var out, errb bytes.Buffer
	code := report(&out, &errb, results, "mix")
	got := out.String()
	lines := strings.Split(strings.TrimSuffix(got, "\n"), "\n")
	events := 0
	cats := map[string]int{}
	checkedR0, messages := 0, 0
	var sums sim.NodeChecks
	ratio, ratioSeed := 0.0, uint64(0)
	// The text of a group line, built from the results: the seeds, each status with its count and share, the means.
	groupLine := func(rs []sim.Result) string {
		s := fmt.Sprintf("%d seeds", len(rs))
		for _, st := range []string{sim.BoundChecked, sim.BoundShort, sim.BoundNALoss, sim.BoundNAFaulty} {
			c := 0
			for _, r := range rs {
				if r.Checks.Bound.Status == st {
					c++
				}
			}
			s += fmt.Sprintf(", %s %d (%.1f%%)", st, c, 100*float64(c)/float64(len(rs)))
		}
		ev, virtual := 0, time.Duration(0)
		for _, r := range rs {
			ev += r.Events
			virtual += r.Checks.Bound.T0 + r.Checks.Bound.Span
		}
		return s + fmt.Sprintf("; mean %d events, %v virtual time", ev/len(rs), (virtual/time.Duration(len(rs))).Round(time.Millisecond))
	}
	byCat := map[string][]sim.Result{}
	for i, r := range results {
		if r.Seed != uint64(125+i) {
			t.Errorf("result %d has seed %d, want %d", i, r.Seed, 125+i)
		}
		events += r.Events
		cats[r.Mix.Category]++
		byCat[r.Mix.Category] = append(byCat[r.Mix.Category], r)
		if r.Checks.Bound.Status == sim.BoundChecked && r.Checks.Bound.R0 >= 1 {
			checkedR0++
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
	last := fmt.Sprintf("20 seeds, %d events (mean %d per seed), exit 1", events, events/20)
	failAt := slicesIndex(lines, "FAIL seed=125 scenario=mix invariant=workload")
	sumAt := slicesIndex(lines, "summary: 20 seeds")
	if code != 1 || errb.Len() != 0 || lines[len(lines)-1] != last || failAt < 0 || sumAt < failAt+3 || sumAt > len(lines)-2 {
		t.Fatalf("exit %d, fail line at %d, summary at %d, last %q\n%s", code, failAt, sumAt, lines[len(lines)-1], got)
	}
	if !strings.HasPrefix(lines[failAt+1], "  category=workload gst=") || !strings.Contains(lines[failAt+1], ": the detail") ||
		!strings.HasPrefix(lines[failAt+2], "  repeat: go run -buildvcs=true ./cmd/sim -seed 125 -scenario mix (go") {
		t.Errorf("detail and repeat lines: %q, %q", lines[failAt+1], lines[failAt+2])
	}
	// The seed order: the FAIL blocks come in the order of the seeds, before the summary.
	if second := slicesIndex(lines, "FAIL seed=132 scenario=mix invariant=liveness"); second < failAt+3 || second > sumAt {
		t.Errorf("the FAIL block of seed 132 is at %d, the first at %d, the summary at %d", second, failAt, sumAt)
	}
	// The summary lines, whole: the exact text of each line.
	want := []string{"summary: 20 seeds"}
	for _, c := range sim.Categories {
		if rs := byCat[c]; len(rs) > 0 {
			want = append(want, fmt.Sprintf("  %s: %s", c, groupLine(rs)))
		}
	}
	want = append(want, "  all: "+groupLine(results),
		fmt.Sprintf("  checked seeds with R0 >= 1: %d", checkedR0),
		fmt.Sprintf("  check counts: commits %d, sync commits %d, integrity checks %d, executed blocks %d, non-empty blocks %d, signed messages %d",
			sums.Commits, sums.SyncCommits, sums.Integrity, sums.Executed, sums.NonEmpty, messages),
		fmt.Sprintf("  largest gap/bound ratio: %.3f (seed %d)", ratio, ratioSeed))
	if got := lines[sumAt : len(lines)-1]; !slices.Equal(got, want) {
		t.Errorf("summary lines\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	for c, n := range cats {
		if got := len(byCat[c]); got != n || !strings.HasPrefix(slicesFind(lines, "  "+c+": "), fmt.Sprintf("  %s: %d seeds, ", c, n)) {
			t.Errorf("count of %s: %d, line %q", c, n, slicesFind(lines, "  "+c+": "))
		}
	}
}

// slicesFind is the first line with the prefix, or "".
func slicesFind(lines []string, prefix string) string {
	for _, l := range lines {
		if strings.HasPrefix(l, prefix) {
			return l
		}
	}
	return ""
}

func slicesIndex(lines []string, s string) int {
	for i, l := range lines {
		if l == s {
			return i
		}
	}
	return -1
}
