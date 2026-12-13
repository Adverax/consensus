package main

import (
	"bytes"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/adverax/consensus/internal/sim"
)

func exec(args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := run(args, &out, &errb)
	return code, out.String(), errb.String()
}

func TestExitCodes(t *testing.T) {
	if code, out, _ := exec("-seed", "42"); code != 0 || !strings.HasPrefix(out, "PASS seed=42 ") {
		t.Errorf("seed 42: %d %q", code, out)
	}
	for name, args := range map[string][]string{
		"bad flag":         {"-nope"},
		"no arguments":     {},
		"unknown mode":     {"-mode", "slow"},
		"seed and mode":    {"-seed", "1", "-mode", "quick"},
		"unknown scenario": {"-seed", "1", "-scenario", "nope"},
		"zero seeds":       {"-mode", "quick", "-seeds", "0"},
		"stray argument":   {"-seed", "1", "extra"},
	} {
		if code, _, _ := exec(args...); code != 2 {
			t.Errorf("%s: exit %d, want 2", name, code)
		}
	}
}

func TestModeRunIsRepeatable(t *testing.T) {
	// C-04: the mode run now runs the mix; the seeds 103..107 are of the short categories.
	code, a, _ := exec("-mode", "quick", "-seeds", "5", "-base", "103")
	_, b, _ := exec("-mode", "quick", "-seeds", "5", "-base", "103")
	if code != 0 || a != b || !strings.Contains(a, "base=103 seeds=5") {
		t.Errorf("%d\n%s\n%s", code, a, b)
	}
}

// WS-R1-03: the report paths. An invariant failure is exit 1 with the FAIL
// line and the repeat command; an internal error is exit 2.
func TestReportPaths(t *testing.T) {
	var out, errb bytes.Buffer
	code := report(&out, &errb, []sim.Result{{Seed: 9, Scenario: "happy", Failure: sim.InvAgreement, Detail: "height 3: differ"}}, "happy")
	got := out.String()
	if code != 1 || !strings.HasPrefix(got, "FAIL seed=9 scenario=happy invariant=agreement\n") ||
		!strings.Contains(got, "repeat: go run -buildvcs=true ./cmd/sim -seed 9 -scenario happy (go") || !strings.Contains(got, "commit ") {
		t.Errorf("invariant failure: exit %d, out %q", code, got)
	}
	// The commit in the line is the build revision when there is one.
	if want := revision(debug.ReadBuildInfo()); !strings.Contains(got, "commit "+want+")") {
		t.Errorf("repeat line has no commit %q: %q", want, got)
	}
	out.Reset()
	errb.Reset()
	code = report(&out, &errb, []sim.Result{{Seed: 9, Scenario: "happy", Failure: "internal", Detail: "boom"}}, "happy")
	if code != 2 || strings.Contains(out.String(), "FAIL") || !strings.Contains(errb.String(), "boom") {
		t.Errorf("internal error: exit %d, out %q, err %q", code, out.String(), errb.String())
	}
}

// AC-01 (d) of task byzantine-nodes: a result with the failure name of the
// expected-result check (A-02) is printed in the C8 FAIL form and exits 1 (C-01:
// no output change, only a new value of invariant=).
func TestReportScenarioFailure(t *testing.T) {
	var out, errb bytes.Buffer
	detail := "scenario sf2-double-vote: expected result missing: no honest node has Evidence for validator 1"
	code := report(&out, &errb, []sim.Result{{Seed: 7, Scenario: sim.ScenarioSF2, Failure: sim.InvScenario, Detail: detail}}, sim.ScenarioSF2)
	got := out.String()
	if code != 1 || errb.Len() != 0 || !strings.HasPrefix(got, "FAIL seed=7 scenario=sf2-double-vote invariant=scenario\n  "+detail+"\n") ||
		!strings.Contains(got, "repeat: go run -buildvcs=true ./cmd/sim -seed 7 -scenario sf2-double-vote (go") || !strings.Contains(got, "commit ") {
		t.Errorf("exit %d, out %q, err %q", code, got, errb.String())
	}
	// Each named scenario passes with one seed and prints the PASS line in its current form.
	for _, name := range []string{sim.ScenarioSF3, sim.ScenarioSF5} {
		code, out, _ := exec("-seed", "2", "-scenario", name)
		if code != 0 || !strings.HasPrefix(out, "PASS seed=2 scenario="+name+" heights=[") {
			t.Errorf("%s: exit %d, out %q", name, code, out)
		}
	}
	if code, _, _ := exec("-seed", "2", "-scenario", "sf9-nosuch"); code != 2 {
		t.Errorf("unknown scenario: exit %d, want 2", code)
	}
}

// WS-R2-03: the revision comes from the build info; "unknown" only if it has none.
func TestRevision(t *testing.T) {
	bi := &debug.BuildInfo{Settings: []debug.BuildSetting{{Key: "vcs", Value: "git"}, {Key: "vcs.revision", Value: "abc123"}}}
	if got := revision(bi, true); got != "abc123" {
		t.Errorf("revision %q, want abc123", got)
	}
	if got := revision(&debug.BuildInfo{}, true); got != "unknown" {
		t.Errorf("no revision: %q", got)
	}
	if got := revision(nil, false); got != "unknown" {
		t.Errorf("no build info: %q", got)
	}
}
