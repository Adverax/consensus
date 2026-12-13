//go:build e2e

package e2e

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"time"

	"testing"
)

// logEvent is the subset of a node log line that AC-06 reads.
type logEvent struct {
	Event     string `json:"event"`
	Height    uint64 `json:"height"`
	BlockHash string `json:"block_hash"`
	Source    string `json:"source"`
}

// readEvents returns the JSON log lines of a node log (lines that are not JSON are skipped).
func readEvents(path string) []logEvent {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []logEvent
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		var l logEvent
		if json.Unmarshal(sc.Bytes(), &l) == nil && l.Event != "" {
			out = append(out, l)
		}
	}
	return out
}

// lowestOtherHeight returns the lowest /status height of the nodes except skip.
func lowestOtherHeight(addrs []string, skip int) (uint64, error) {
	var low uint64
	first := true
	for i, a := range addrs {
		if i == skip {
			continue
		}
		st, err := getStatus(a)
		if err != nil {
			return 0, fmt.Errorf("node %d: %w", i, err)
		}
		if first || st.Height < low {
			low, first = st.Height, false
		}
	}
	return low, nil
}

// AC-06 (demo goal r3, R-08, RISK-35): 4 honest processes with the default 1 s pause; one
// validator is killed with SIGKILL, stays down for D, starts again with the same data folder
// and catches up by block sync.
func TestDemoAC06_KillRestartCatchUp(t *testing.T) {
	const down = 15 * time.Second // D (A-05 permits up to 30 s; 15 s keeps a margin for H_r >= H_k + 5)
	seed := uint64(time.Now().UnixNano())
	rng := rand.New(rand.NewPCG(seed, 6))
	v := rng.IntN(nodes)
	t.Logf("seed %d: chosen validator %d, D = %v", seed, v, down)

	// No -block-interval flag: the default 1 s pause (C-02).
	dir, nodeBin, procs, httpAddrs := startCluster(t)
	waitFor(t, 90*time.Second, "height >= 3 on every node", allHeightAtLeast(httpAddrs, 3))
	waitFor(t, 30*time.Second, "a WAL segment above the last block on the chosen node", func() string {
		if segmentAhead(filepath.Join(dir, fmt.Sprintf("data%d", v))) {
			return ""
		}
		return "no segment B+1"
	})
	before, err := getStatus(httpAddrs[v])
	if err != nil {
		t.Fatal(err)
	}
	hk := before.Height
	if err := procs[v].cmd.Process.Kill(); err != nil { // SIGKILL
		t.Fatal(err)
	}
	<-procs[v].done
	killedAt := time.Now()
	time.Sleep(down)
	hr, err := lowestOtherHeight(httpAddrs, v)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("H_k = %d, H_r = %d, D = %v", hk, hr, time.Since(killedAt).Round(time.Millisecond))
	// (a)
	if hr < hk+5 {
		t.Fatalf("(a) H_r = %d is below H_k + 5 = %d: the cluster did not progress while the node was down; the check is void", hr, hk+5)
	}
	oldLog := filepath.Join(dir, fmt.Sprintf("node%d.before.log", v))
	if err := os.Rename(procs[v].log, oldLog); err != nil {
		t.Fatal(err)
	}
	procs[v] = startNode(t, nodeBin, dir, v) // same data folder, same flags
	startedAt := time.Now()

	// (b)
	var ev restartLine
	waitFor(t, 10*time.Second, "the restart_done line", func() string {
		var found bool
		if ev, found, _ = restartDone(procs[v].log); !found {
			return "no restart_done line\n" + logTail(procs[v].log)
		}
		return ""
	})
	if ev.Height < hk {
		t.Errorf("(b) restart_done height %d is below H_k %d", ev.Height, hk)
	}
	if _, _, stopped := restartDone(procs[v].log); stopped {
		t.Errorf("(b) node_stopped line in the log\n%s", logTail(procs[v].log))
	}
	// (c)
	// The window of 60 s starts at the process start, not at restart_done.
	waitFor(t, 60*time.Second-time.Since(startedAt), "(c) height >= H_r", func() string {
		if procs[v].exited() {
			t.Fatalf("restarted node exited: %v\n%s", procs[v].err, logTail(procs[v].log))
		}
		st, err := getStatus(httpAddrs[v])
		if err != nil {
			return err.Error()
		}
		if st.Height < hr {
			return fmt.Sprintf("height %d, want %d", st.Height, hr)
		}
		return ""
	})
	tc := time.Since(startedAt)
	if tc > 60*time.Second {
		t.Fatalf("AC-06 (c): height >= H_r = %d after %v from the process start, bound 60 s", hr, tc.Round(time.Millisecond))
	}
	// (d)
	tcAt := startedAt.Add(tc)
	waitFor(t, 120*time.Second-time.Since(tcAt), "(d) height >= the lowest other height - 1", func() string {
		low, err := lowestOtherHeight(httpAddrs, v)
		if err != nil {
			return err.Error()
		}
		st, err := getStatus(httpAddrs[v])
		if err != nil {
			return err.Error()
		}
		if st.Height+1 < low {
			return fmt.Sprintf("height %d, lowest other %d", st.Height, low)
		}
		return ""
	})
	td := time.Since(startedAt) - tc
	if td > 120*time.Second {
		t.Fatalf("AC-06 (d): height >= the lowest other height - 1 after %v from (c), bound 120 s", td.Round(time.Millisecond))
	}
	// (e), (g)
	var syncN, decideN int
	for _, e := range readEvents(procs[v].log) {
		if e.Event == "decided" && e.Height > hk && e.Height <= hr {
			switch e.Source {
			case "sync":
				syncN++
			case "decide":
				decideN++
			}
		}
	}
	t.Logf("H_k = %d, H_r = %d, D = %v, (c) after %v, (d) %v after (c), decided in (H_k, H_r]: source=sync %d, source=decide %d",
		hk, hr, down, tc.Round(time.Millisecond), td.Round(time.Millisecond), syncN, decideN)
	if syncN == 0 {
		t.Errorf("(e) no decided line with source=sync at a height in (%d, %d] (RISK-36)", hk, hr)
	}
	// (f)
	logs := make([]string, nodes)
	for i, p := range procs {
		logs[i] = p.log
	}
	for _, l := range append([]string{oldLog}, logs...) {
		for _, e := range readEvents(l) {
			if e.Event == "equivocation_detected" {
				t.Errorf("(f) equivocation_detected line in %s", l)
				break
			}
		}
	}
	hashes := func(paths ...string) map[uint64]string {
		m := map[uint64]string{}
		for _, p := range paths {
			for _, e := range readEvents(p) {
				if e.Event == "decided" {
					m[e.Height] = e.BlockHash
				}
			}
		}
		return m
	}
	mine := hashes(oldLog, procs[v].log)
	for i, p := range procs {
		if i == v {
			continue
		}
		for h, bh := range hashes(p.log) {
			if m, ok := mine[h]; ok && m != bh {
				t.Errorf("(f) height %d: node %d decided %s, node %d decided %s", h, v, m, i, bh)
			}
		}
	}
	for i, p := range procs {
		if p.exited() {
			t.Errorf("node %d exited: %v\n%s", i, p.err, logTail(p.log))
		}
	}
}
