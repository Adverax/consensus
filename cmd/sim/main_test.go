package main

import (
	"bytes"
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
	code, a, _ := exec("-mode", "quick", "-seeds", "5", "-base", "100")
	_, b, _ := exec("-mode", "quick", "-seeds", "5", "-base", "100")
	if code != 0 || a != b || !strings.Contains(a, "base=100 seeds=5") {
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
		!strings.Contains(got, "repeat: go run ./cmd/sim -seed 9 -scenario happy (go") || !strings.Contains(got, "commit ") {
		t.Errorf("invariant failure: exit %d, out %q", code, got)
	}
	out.Reset()
	errb.Reset()
	code = report(&out, &errb, []sim.Result{{Seed: 9, Scenario: "happy", Failure: "internal", Detail: "boom"}}, "happy")
	if code != 2 || strings.Contains(out.String(), "FAIL") || !strings.Contains(errb.String(), "boom") {
		t.Errorf("internal error: exit %d, out %q, err %q", code, out.String(), errb.String())
	}
}
