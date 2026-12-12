package main

import (
	"bytes"
	"fmt"
	"regexp"
	"testing"

	"github.com/adverax/consensus/internal/sim"
)

// Task invariants AC-01 (a): each invariant name that the oracles give is a value of
// C8 `invariant=<name>`: the FAIL line, the detail, the repeat line, exit 1.
func TestINV_AC01_FailLineForEachName(t *testing.T) {
	for _, name := range []string{sim.InvAgreement, sim.InvIntegrity, sim.InvValidity, sim.InvEquivocation, sim.InvNodeAlive, sim.InvLiveness} {
		var out, errb bytes.Buffer
		code := report(&out, &errb, []sim.Result{{Seed: 11, Scenario: "happy", Failure: name, Detail: "the detail of " + name}}, "happy")
		want := regexp.MustCompile(fmt.Sprintf(`^FAIL seed=11 scenario=happy invariant=%s\n  the detail of %s\n  repeat: go run -buildvcs=true \./cmd/sim -seed 11 -scenario happy \(go[^,]*, commit [^)]+\)\n$`, name, name))
		if code != 1 || !want.MatchString(out.String()) || errb.Len() != 0 {
			t.Errorf("%s: exit %d, out %q, err %q", name, code, out.String(), errb.String())
		}
	}
}

// AC-01 (b): the PASS line of a run keeps its form, with the oracles on.
func TestINV_AC01_PassLine(t *testing.T) {
	code, out, errs := exec("-seed", "42")
	if !regexp.MustCompile(`^PASS seed=42 scenario=happy heights=\[10 10 10 10\] events=\d+ digest=[0-9a-f]{64}\n$`).MatchString(out) || code != 0 || errs != "" {
		t.Errorf("exit %d, out %q, err %q", code, out, errs)
	}
}
