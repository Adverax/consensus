//go:build e2e

package e2e

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// startCluster makes the keys and the genesis in a new directory and starts the
// 4 node processes with -data directories. extra flags go to each node.
func startCluster(t *testing.T, extra ...string) (dir, nodeBin string, procs []*proc, httpAddrs []string) {
	t.Helper()
	dir = t.TempDir()
	nodeBin, ctlBin := build(t, dir)
	run(t, dir, ctlBin, "keygen", "--n", fmt.Sprint(nodes), "--out", dir)
	g := readGenesis(t, filepath.Join(dir, "genesis.json"))
	ports := freePorts(t, 2*nodes)
	for i := range g.Validators {
		g.Validators[i].P2PAddr = fmt.Sprintf("127.0.0.1:%d", ports[i])
		g.Validators[i].HTTPAddr = fmt.Sprintf("127.0.0.1:%d", ports[nodes+i])
		httpAddrs = append(httpAddrs, g.Validators[i].HTTPAddr)
	}
	writeGenesis(t, filepath.Join(dir, "genesis.json"), g)
	procs = make([]*proc, nodes)
	t.Cleanup(func() {
		for _, p := range procs {
			if p != nil {
				p.stop()
			}
		}
	})
	for i := 0; i < nodes; i++ {
		procs[i] = startNode(t, nodeBin, dir, i, extra...)
	}
	return dir, nodeBin, procs, httpAddrs
}

// AC-13 (a): a node without -data prints a usage line and exits with code 2.
func TestWS_AC13a_NoDataFlag(t *testing.T) {
	dir := t.TempDir()
	nodeBin, ctlBin := build(t, dir)
	run(t, dir, ctlBin, "keygen", "--n", fmt.Sprint(nodes), "--out", dir)
	cmd := exec.Command(nodeBin, "-genesis", filepath.Join(dir, "genesis.json"), "-key", filepath.Join(dir, "node0.key"), "-index", "0")
	out, err := cmd.CombinedOutput()
	ee, ok := err.(*exec.ExitError)
	if !ok || ee.ExitCode() != 2 {
		t.Fatalf("exit %v, want code 2\n%s", err, out)
	}
	if !strings.Contains(string(out), "usage: node") || !strings.Contains(string(out), "-data <dir>") {
		t.Errorf("no usage line with -data: %s", out)
	}
}

type restartLine struct {
	Event   string `json:"event"`
	Height  uint64 `json:"height"`
	Intents int    `json:"intents"`
}

// restartDone returns the restart_done event of a node log, and whether the log has a node_stopped event.
func restartDone(path string) (ev restartLine, found, stopped bool) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		var l restartLine
		if json.Unmarshal(sc.Bytes(), &l) != nil {
			continue
		}
		switch l.Event {
		case "restart_done":
			ev, found = l, true
		case "node_stopped":
			stopped = true
		}
	}
	return
}

// segmentAhead reports whether the data directory has a segment above the
// highest block file (the node has persisted an intent of the current height).
func segmentAhead(dataDir string) bool {
	blocks, err1 := os.ReadDir(filepath.Join(dataDir, "blocks"))
	segs, err2 := os.ReadDir(filepath.Join(dataDir, "wal"))
	if err1 != nil || err2 != nil {
		return false
	}
	var b uint64
	var names []string
	for _, e := range blocks {
		names = append(names, e.Name())
	}
	for slices.Contains(names, strconv.FormatUint(b+1, 10)+".blk") {
		b++
	}
	for _, e := range segs {
		if e.Name() == strconv.FormatUint(b+1, 10)+".wal" {
			return true
		}
	}
	return false
}

// AC-13 (b) (R-05, S-06): kill -9 of node 3 and a start again with the same arguments. The
// restart event gives B at least the height before the kill; the status shows a height of at
// least B within 10 s; the process stays up; no node_stopped event. One or more restarts load
// at least one intent (the test kills when a segment above the last block is on the disk).
func TestWS_AC13b_KillRestart(t *testing.T) {
	dir, nodeBin, procs, httpAddrs := startCluster(t, "-block-interval", "300ms")
	waitFor(t, 60*time.Second, "height >= 2 on every node", allHeightAtLeast(httpAddrs, 2))
	data3 := filepath.Join(dir, "data3")
	withIntents := 0
	for attempt := 1; attempt <= 3 && withIntents == 0; attempt++ {
		waitFor(t, 20*time.Second, "a segment above the last block on node 3", func() string {
			if segmentAhead(data3) {
				return ""
			}
			return "no segment B+1"
		})
		before, err := getStatus(httpAddrs[3])
		if err != nil {
			t.Fatal(err)
		}
		if err := procs[3].cmd.Process.Kill(); err != nil { // SIGKILL
			t.Fatal(err)
		}
		<-procs[3].done
		procs[3] = startNode(t, nodeBin, dir, 3, "-block-interval", "300ms")
		var ev restartLine
		waitFor(t, 10*time.Second, "the restart event of node 3", func() string {
			var found bool
			if ev, found, _ = restartDone(procs[3].log); !found {
				return "no restart_done line\n" + logTail(procs[3].log)
			}
			return ""
		})
		t.Logf("attempt %d: height before the kill %d, restart_done B=%d intents=%d", attempt, before.Height, ev.Height, ev.Intents)
		if ev.Height < before.Height {
			t.Errorf("restart B = %d, below the height %d before the kill", ev.Height, before.Height)
		}
		waitFor(t, 10*time.Second, "node 3 at height >= B", func() string {
			st, err := getStatus(httpAddrs[3])
			if err != nil {
				return err.Error()
			}
			if st.Height < ev.Height {
				return fmt.Sprintf("height %d, want %d", st.Height, ev.Height)
			}
			return ""
		})
		time.Sleep(5 * time.Second)
		if procs[3].exited() {
			t.Fatalf("node 3 exited after the restart: %v\n%s", procs[3].err, logTail(procs[3].log))
		}
		if _, _, stopped := restartDone(procs[3].log); stopped {
			t.Errorf("node 3 logged node_stopped\n%s", logTail(procs[3].log))
		}
		if ev.Intents >= 1 {
			withIntents++
		}
	}
	if withIntents == 0 {
		t.Error("no restart loaded an intent in 3 attempts")
	}
	for i, p := range procs {
		if p.exited() {
			t.Errorf("node %d exited: %v\n%s", i, p.err, logTail(p.log))
		}
	}
}
