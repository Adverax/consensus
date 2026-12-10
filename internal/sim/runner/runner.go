// Package runner runs many seeds of the sim in parallel: one goroutine per
// seed, results in seed order (contract C8). Each seed itself is single-threaded.
package runner

import (
	"runtime"
	"sync"

	"github.com/adverax/consensus/internal/sim"
)

// Run runs the seeds base, base+1, ..., base+count-1 and returns the results in
// seed order. At most GOMAXPROCS seeds run at the same time.
func Run(base uint64, count int, cfg sim.Config) []sim.Result {
	results := make([]sim.Result, count)
	limit := make(chan struct{}, runtime.GOMAXPROCS(0))
	var wg sync.WaitGroup
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			limit <- struct{}{}
			defer func() { <-limit }()
			c := cfg
			c.Seed = base + uint64(i)
			results[i] = sim.Run(c)
		}()
	}
	wg.Wait()
	return results
}
