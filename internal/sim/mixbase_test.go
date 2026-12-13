package sim

// AC-11 (c) of task mass-runner (C-03): configurations that are not mix give the
// events and the digest of the base (b1f0707). The values come from a run at the base.

import (
	"fmt"
	"testing"
)

func TestMR_AC11c_NonMixRunsEqualBase(t *testing.T) {
	f, w, _ := mpSetup(42)
	r := Run(Config{Seed: 42, Scenario: ScenarioHappy, TargetHeight: mpTarget, Faults: f, Workload: w})
	if got := fmt.Sprintf("%q %d %x", r.Failure, r.Events, r.Digest); got != `"" 454 105bc426b1dce8bb064401095302048f6524aee5b75aba7d52893581ce5b7cec` {
		t.Errorf("mempool AC-10 seed 42: %s", got)
	}
	want := map[string]string{
		ScenarioSF1 + "/1":  `"" 1209 3f49cb62141ee5a4de5e6242caebc09f202a0ffa5eab6a936cd21aaa1860c4c8`,
		ScenarioSF1 + "/42": `"" 949 8bd04fda5f2e1dc084685a8763d496639b7d9fc06529f4d31a60aafa517cc3e2`,
		ScenarioSF2 + "/1":  `"" 328 ad01e42bef2da00cb84530ca0514066bddfbadb127fc7610576baef3211a68ad`,
		ScenarioSF2 + "/42": `"" 322 c006a6085f2c3e3da68039186c83e3ba1a4aa20910d2e50b469621a66176eee7`,
		ScenarioSF3 + "/1":  `"" 691 5185e248544747b3bcde84000740bd515304d30fe5236a63b56a9b66fa4edec6`,
		ScenarioSF3 + "/42": `"" 528 e07c704117f0ad5e08fb4f9cd0176242433c8e959343b091f2b3b6b66bfc2fdd`,
		ScenarioSF4 + "/1":  `"" 1243 ab93892a00b8db0944971c5b0da92db2e1b40fe5b10fab4bd374651bd4984857`,
		ScenarioSF4 + "/42": `"" 966 8c905a22e9deed2c1a5c82dc8d9ffb10da7de15d6268c773ba5096730be1f3b4`,
		ScenarioSF5 + "/1":  `"" 669 552df3d0080ecfe16512b1db7828be29dbd177aecc8297eff1568b5fba7c4b3d`,
		ScenarioSF5 + "/42": `"" 715 4629da04a7e5862f9c0eabde4b5083e9b2fdc766de49fc7a0745f538d9d1bbb8`,
		ScenarioSF6 + "/1":  `"" 3414 63f525513c7dbe2b1791702c52f617ee051c85fcb3290826aad0279341e0272f`,
		ScenarioSF6 + "/42": `"" 3388 45eb1afe902ab016ca2364697992a964c8d1589e6dc0c852564b70466c00548d`,
	}
	for _, name := range Scenarios {
		for _, seed := range []uint64{1, 42} {
			r := Run(Config{Seed: seed, Scenario: name, TargetHeight: 10})
			if got := fmt.Sprintf("%q %d %x", r.Failure, r.Events, r.Digest); got != want[fmt.Sprintf("%s/%d", name, seed)] {
				t.Errorf("%s seed %d: %s", name, seed, got)
			}
		}
	}
}
