// Command sim runs the deterministic simulation (contract C8).
//
//	go run -buildvcs=true ./cmd/sim -seed <n> [-scenario <name>]
//	go run -buildvcs=true ./cmd/sim -mode quick|full [-seeds <k>] [-base <n>] [-scenario <name>]
//
// A mode run without -scenario runs the scenario mix: each seed selects a fault
// category. A mode run prints a summary before its last line.
//
// Exit codes: 0 pass, 1 invariant failure, 2 usage or internal error.
package main

import (
	"flag"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"runtime"
	"runtime/debug"

	"github.com/adverax/consensus/internal/sim"
	"github.com/adverax/consensus/internal/sim/runner"
	"github.com/adverax/consensus/internal/types"
)

// targetHeight is the height that each node commits in a run (task R-14).
const targetHeight types.Height = 10

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("sim", flag.ContinueOnError)
	fs.SetOutput(stderr)
	seed := fs.Uint64("seed", 0, "run one seed")
	scenario := fs.String("scenario", sim.ScenarioHappy, "scenario name (default: happy for -seed, mix for -mode)")
	mode := fs.String("mode", "", "quick (100 seeds, random base seed) or full (1000 seeds from base 1)")
	seeds := fs.Int("seeds", 0, "number of seeds in a mode run (default: 100 quick, 1000 full)")
	base := fs.Uint64("base", 0, "first seed of a mode run (default: random in quick, 1 in full)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	set := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { set[f.Name] = true })

	switch {
	case fs.NArg() != 0 || (set["seed"] && *mode != "") || (!set["seed"] && *mode == "") || (!set["seed"] && (set["base"] || set["seeds"]) && *mode == ""):
		fmt.Fprintln(stderr, "usage: sim -seed <n> [-scenario <name>] | sim -mode quick|full [-seeds <k>] [-base <n>]")
		return 2
	case set["seed"]:
		return report(stdout, stderr, []sim.Result{sim.Run(sim.Config{Seed: *seed, Scenario: *scenario, TargetHeight: targetHeight})}, *scenario)
	}

	if !set["scenario"] { // a mode run without -scenario runs the mix (task mass-runner A-01)
		*scenario = sim.ScenarioMix
	}
	count := 100
	first := rand.Uint64N(1 << 40)
	switch *mode {
	case "quick":
	case "full":
		count, first = 1000, 1
	default:
		fmt.Fprintf(stderr, "unknown mode %q\n", *mode)
		return 2
	}
	if set["seeds"] {
		count = *seeds
	}
	if set["base"] {
		first = *base
	}
	if count < 1 {
		fmt.Fprintln(stderr, "-seeds must be at least 1")
		return 2
	}
	fmt.Fprintf(stdout, "mode=%s base=%d seeds=%d (repeat: -mode %s -base %d -seeds %d)\n", *mode, first, count, *mode, first, count)
	return report(stdout, stderr, runner.Run(first, count, sim.Config{Scenario: *scenario, TargetHeight: targetHeight}), *scenario)
}

// report prints the results in seed order and returns the exit code.
func report(stdout, stderr io.Writer, results []sim.Result, scenario string) int {
	code, events := 0, 0
	for _, r := range results {
		events += r.Events
		switch r.Failure {
		case "":
			if len(results) == 1 {
				fmt.Fprintf(stdout, "PASS seed=%d scenario=%s heights=%v events=%d digest=%x\n", r.Seed, r.Scenario, r.Heights, r.Events, r.Digest)
			}
		case "usage", "internal": // C8: exit 2 is usage or internal error
			fmt.Fprintf(stderr, "%s error: %s\n", r.Failure, r.Detail)
			return 2
		default:
			code = 1
			detail := r.Detail
			if r.Mix != nil { // the detail starts with the category and the main values of its configuration (R-07)
				detail = fmt.Sprintf("category=%s %s: %s", r.Mix.Category, r.Mix.Config, r.Detail)
			}
			fmt.Fprintf(stdout, "FAIL seed=%d scenario=%s invariant=%s\n  %s\n  repeat: go run -buildvcs=true ./cmd/sim -seed %d -scenario %s (%s, commit %s)\n",
				r.Seed, r.Scenario, r.Failure, detail, r.Seed, scenario, runtime.Version(), commit())
		}
	}
	if len(results) > 1 {
		summary(stdout, results)
		fmt.Fprintf(stdout, "%d seeds, %d events (mean %d per seed), exit %d\n", len(results), events, events/len(results), code)
	}
	return code
}

// commit is the revision of the build. Plain `go run` does not stamp it, so
// the repeat command and `make sim-full` use `go run -buildvcs=true`.
func commit() string { return revision(debug.ReadBuildInfo()) }

func revision(bi *debug.BuildInfo, ok bool) string {
	if ok {
		for _, s := range bi.Settings {
			if s.Key == "vcs.revision" {
				return s.Value
			}
		}
	}
	return "unknown"
}
