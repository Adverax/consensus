//go:build e2e

package e2e

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"
	"time"
)

// emptyStateHash is the kv-app A-02 hash of the empty state (written here by
// hand): SHA-256 of "consensus.kvs.v1" and the u32 count 0.
func emptyStateHash() string {
	h := sha256.Sum256(append([]byte("consensus.kvs.v1"), 0, 0, 0, 0))
	return hex.EncodeToString(h[:])
}

// equivocations returns the validator index of the evidence of each
// `equivocation_detected` line of a node log.
func equivocations(path string) []int {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []int
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		var l struct {
			Event    string `json:"event"`
			Evidence struct {
				ValidatorIndex int `json:"validator_index"`
			} `json:"evidence"`
		}
		if json.Unmarshal(sc.Bytes(), &l) == nil && l.Event == "equivocation_detected" {
			out = append(out, l.Evidence.ValidatorIndex)
		}
	}
	return out
}

// hasEvent reports whether a node log has a line with this `event` and, when attr is
// not "", this string attribute value.
func hasEvent(path, event, attr, value string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		var l map[string]any
		if json.Unmarshal(sc.Bytes(), &l) != nil || l["event"] != event {
			continue
		}
		if attr == "" || l[attr] == value {
			return true
		}
	}
	return false
}

var (
	putRe  = regexp.MustCompile(`"tx_hash"\s*:\s*"[0-9a-f]{64}"`)
	loadRe = regexp.MustCompile(`^load: submitted=(\d+) accepted=(\d+) rejected=(\d+) committed=(\d+) duration_s=([0-9.]+) tps=([0-9.]+) mean_commit_ms=(\d+)$`)
)

// loadResult is the last line of `consensusctl load` (C7 note r21).
type loadResult struct {
	accepted, committed int
	tps                 float64
	meanMS              int
}

func parseLoadLine(line string) (loadResult, bool) {
	m := loadRe.FindStringSubmatch(line)
	if m == nil {
		return loadResult{}, false
	}
	var r loadResult
	r.accepted, _ = strconv.Atoi(m[2])
	r.committed, _ = strconv.Atoi(m[4])
	r.tps, _ = strconv.ParseFloat(m[6], 64)
	r.meanMS, _ = strconv.Atoi(m[7])
	return r, true
}

// lastLine returns the last non-empty line of s.
func lastLine(s string) string {
	last := ""
	for _, l := range regexp.MustCompile(`\r?\n`).Split(s, -1) {
		if l != "" {
			last = l
		}
	}
	return last
}

type getResult struct {
	Key    string `json:"key"`
	Value  string `json:"value"`
	Height uint64 `json:"height"`
}

// demoCluster is 3 honest validator processes (0..2) and one Byzantine process (3) on free ports.
type demoCluster struct {
	dir, ctlBin string
	genesis     string
	httpAddrs   []string
	procs       []*proc
}

func (c *demoCluster) honestAddrs() []string { return c.httpAddrs[:nodes-1] }
func (c *demoCluster) honestLogs() []string {
	var l []string
	for _, p := range c.procs[:nodes-1] {
		l = append(l, p.log)
	}
	return l
}

// crashed names the first process that has exited, or "".
func (c *demoCluster) crashed() string {
	for i, p := range c.procs {
		if p.exited() {
			return fmt.Sprintf("node %d exited: %v\n%s", i, p.err, logTail(p.log))
		}
	}
	return ""
}

// startDemoCluster starts validators 0..2 with bin/node and validator 3 with bin/byznode, all with
// the default -block-interval, in a random order with random delays up to 3 s (the seed is logged).
func startDemoCluster(t *testing.T) *demoCluster {
	t.Helper()
	seed := uint64(time.Now().UnixNano())
	t.Logf("start order seed %d", seed)
	rng := rand.New(rand.NewPCG(seed, 1))

	c := &demoCluster{dir: t.TempDir()}
	nodeBin, ctlBin := build(t, c.dir)
	byzBin := buildByznode(t, c.dir)
	c.ctlBin = ctlBin
	run(t, c.dir, ctlBin, "keygen", "--n", fmt.Sprint(nodes), "--out", c.dir)
	c.genesis = filepath.Join(c.dir, "genesis.json")
	g := readGenesis(t, c.genesis)
	ports := freePorts(t, 2*nodes) // other tools or a running demo can use the default ports
	for i := range g.Validators {
		g.Validators[i].P2PAddr = fmt.Sprintf("127.0.0.1:%d", ports[i])
		g.Validators[i].HTTPAddr = fmt.Sprintf("127.0.0.1:%d", ports[nodes+i])
		c.httpAddrs = append(c.httpAddrs, g.Validators[i].HTTPAddr)
	}
	writeGenesis(t, c.genesis, g)

	c.procs = make([]*proc, nodes)
	t.Cleanup(func() { // also on failure: no process stays
		for _, p := range c.procs {
			if p != nil {
				p.stop()
			}
		}
	})
	for _, i := range rng.Perm(nodes) {
		d := time.Duration(rng.Int64N(int64(3 * time.Second)))
		t.Logf("start node %d after %v", i, d.Round(time.Millisecond))
		time.Sleep(d) // the scenario: a random start delay
		bin := nodeBin
		if i == nodes-1 {
			bin = byzBin
		}
		c.procs[i] = startNode(t, bin, c.dir, i)
	}
	return c
}

// TestDemoSmoke is the process end-to-end test of the demo composition (AC-02..AC-05, AC-09):
// 3 honest validators and one Byzantine validator (byznode) on real processes.
func TestDemoSmoke(t *testing.T) {
	c := startDemoCluster(t)
	honest := c.honestAddrs()

	waitFor(t, 60*time.Second, "height >= 1 on each honest node", func() string {
		if s := c.crashed(); s != "" {
			t.Fatal(s)
		}
		return allHeightAtLeast(honest, 1)()
	})
	t0 := time.Now()
	var want string
	for i, p := range c.procs[:nodes-1] {
		var got string
		waitFor(t, 60*time.Second, fmt.Sprintf("the height-1 decided event of node %d", i), func() string {
			if got = decidedHash(p.log, 1); got == "" {
				return "no decided line yet"
			}
			return ""
		})
		if i == 0 {
			want = got
		} else if got != want {
			t.Errorf("node %d decided %s at height 1, node 0 decided %s", i, got, want)
		}
	}
	// kv-app AC-14 (AC-02 (e)): before the first transaction each honest node shows the empty-state hash.
	for i, a := range honest {
		st, err := getStatus(a)
		if err != nil {
			t.Fatalf("node %d: %v", i, err)
		}
		if st.StateHash != emptyStateHash() {
			t.Errorf("AC-02 (e) node %d: state_hash %s, want the empty-state hash %s", i, st.StateHash, emptyStateHash())
		}
	}
	// Validator 3 can start after the 3 honest nodes decided height 1 (RISK-46): wait for its start line.
	waitFor(t, 30*time.Second, "the byzantine_start line of validator 3", func() string {
		if hasEvent(c.procs[nodes-1].log, "byzantine_start", "behavior", "double-vote") {
			return ""
		}
		return "validator 3 log has no byzantine_start line with behavior double-vote\n" + logTail(c.procs[nodes-1].log)
	})

	// AC-02 (a): detection of validator 3.
	// The window of 60 s starts at t0 (all honest heights >= 1), not here.
	waitFor(t, 60*time.Second-time.Since(t0), "(a) an equivocation_detected line for validator 3 in an honest log", func() string {
		if s := c.crashed(); s != "" {
			t.Fatal(s)
		}
		for _, l := range c.honestLogs() {
			for _, v := range equivocations(l) {
				if v == nodes-1 {
					return ""
				}
			}
		}
		return "no line yet"
	})
	td := time.Since(t0)
	t.Logf("AC-02 (a): first detection %v after the honest height >= 1", td.Round(time.Millisecond))
	if td > 60*time.Second {
		t.Fatalf("AC-02 (a): detection of validator 3 after %v from the honest height >= 1, bound 60 s", td.Round(time.Millisecond))
	}

	t.Run("AC-02_evidence", func(t *testing.T) {
		// (b) no line names an honest validator.
		for i, l := range c.honestLogs() {
			for _, v := range equivocations(l) {
				if v != nodes-1 {
					t.Errorf("(b) honest log %d has an equivocation_detected line for validator %d", i, v)
				}
			}
		}
		// (c) the evidence list of each honest node names only validator 3; the sum is >= 1.
		total := 0
		for i, a := range honest {
			out, errs, code := ctl(t, c.ctlBin, "evidence", "list", "--addr", a)
			if code != 0 {
				t.Errorf("(c) evidence list on node %d: exit %d: %s", i, code, errs)
				continue
			}
			var items []json.RawMessage
			if err := json.Unmarshal([]byte(out), &items); err != nil {
				t.Errorf("(c) node %d: not a JSON array: %v", i, err)
				continue
			}
			for k, it := range items {
				var e struct {
					ValidatorIndex int `json:"validator_index"`
				}
				if err := json.Unmarshal(it, &e); err != nil || e.ValidatorIndex != nodes-1 {
					t.Errorf("(c) node %d item %d: validator_index %d (%v), want %d", i, k, e.ValidatorIndex, err, nodes-1)
				}
				// (d) the item passes the offline verifier.
				f := filepath.Join(t.TempDir(), fmt.Sprintf("ev%d-%d.json", i, k))
				if err := os.WriteFile(f, it, 0o600); err != nil {
					t.Fatal(err)
				}
				if _, errs, code := ctl(t, c.ctlBin, "evidence", "verify", "--genesis", c.genesis, f); code != 0 {
					t.Errorf("(d) node %d item %d: verify exit %d: %s", i, k, code, errs)
				}
			}
			total += len(items)
		}
		t.Logf("evidence items on the 3 honest nodes: %d", total)
		if total < 1 {
			t.Error("(c) no Evidence item on the honest nodes")
		}
	})

	t.Run("AC-03_progress", func(t *testing.T) {
		before := make([]uint64, len(honest))
		for i, a := range honest {
			st, err := getStatus(a)
			if err != nil {
				t.Fatal(err)
			}
			before[i] = st.Height
		}
		time.Sleep(60 * time.Second)
		for i, a := range honest {
			st, err := getStatus(a)
			if err != nil {
				t.Fatal(err)
			}
			if st.Height < before[i]+5 {
				t.Errorf("node %d: height %d after 60 s, was %d (want +5)", i, st.Height, before[i])
			}
			// a decided line for each height from 1 to the status height, in order
			var hs []uint64
			for _, e := range readEvents(c.procs[i].log) {
				if e.Event == "decided" {
					hs = append(hs, e.Height)
				}
			}
			if uint64(len(hs)) < st.Height {
				t.Errorf("node %d: %d decided lines, status height %d", i, len(hs), st.Height)
				continue
			}
			for k := uint64(0); k < st.Height; k++ {
				if hs[k] != k+1 {
					t.Errorf("node %d: decided line %d has height %d, want %d", i, k, hs[k], k+1)
					break
				}
			}
		}
	})

	t.Run("AC-04_put_get_load", func(t *testing.T) {
		out, errs, code := ctl(t, c.ctlBin, "put", "--addr", honest[0], "demo-key", "demo-value")
		if code != 0 || !putRe.MatchString(out) {
			t.Fatalf("(a) put: exit %d, stdout %q, stderr %q", code, out, errs)
		}
		for i, a := range honest {
			var got getResult
			waitFor(t, 30*time.Second, fmt.Sprintf("(b) get on node %d", i), func() string {
				out, errs, code := ctl(t, c.ctlBin, "get", "--addr", a, "demo-key")
				if code != 0 {
					return fmt.Sprintf("exit %d: %s", code, errs)
				}
				if err := json.Unmarshal([]byte(out), &got); err != nil {
					return err.Error()
				}
				return ""
			})
			if got.Key != "demo-key" || got.Value != "demo-value" || got.Height < 1 {
				t.Errorf("(b) node %d: get gave %+v", i, got)
			}
		}
		out, errs, code = ctl(t, c.ctlBin, "load", "--addr", joinAddrs(c.httpAddrs), "--rate", "20", "--duration", "10s")
		if code != 0 {
			t.Fatalf("(c) load: exit %d: %s %s", code, out, errs)
		}
		line := lastLine(out)
		r, ok := parseLoadLine(line)
		if !ok || r.accepted < 1 || r.committed < 1 || !(r.tps > 0) || r.meanMS <= 0 {
			t.Errorf("(c) load line %q: %+v ok=%v", line, r, ok)
		}
		t.Logf("load: %s", line)
	})

	t.Run("AC-05_agreement", func(t *testing.T) {
		// (b) one poll round gives the same height, state hash and last block hash.
		var st0 status
		waitFor(t, 30*time.Second, "(b) one poll round with equal height on the honest nodes", func() string {
			var round []status
			for _, a := range honest {
				st, err := getStatus(a)
				if err != nil {
					return err.Error()
				}
				round = append(round, st)
			}
			for i := 1; i < len(round); i++ {
				if round[i].Height != round[0].Height {
					return fmt.Sprintf("heights %d %d %d", round[0].Height, round[1].Height, round[2].Height)
				}
			}
			st0 = round[0]
			for i, st := range round {
				if st.StateHash != st0.StateHash || st.LastBlockHash != st0.LastBlockHash {
					t.Errorf("(b) node %d: state %s block %s, node 0: state %s block %s", i, st.StateHash, st.LastBlockHash, st0.StateHash, st0.LastBlockHash)
				}
			}
			return ""
		})
		// (c) not the empty state.
		if st0.StateHash == emptyStateHash() {
			t.Errorf("(c) the state hash %s is the empty-state hash after the transactions", st0.StateHash)
		}
		// (a) the same block hash at each height 1..lowest height.
		low := st0.Height
		for h := uint64(1); h <= low; h++ {
			var first string
			for i, l := range c.honestLogs() {
				got := decidedHash(l, h)
				if got == "" {
					t.Errorf("(a) honest log %d has no decided line for height %d", i, h)
				} else if i == 0 {
					first = got
				} else if got != first {
					t.Errorf("(a) height %d: node %d decided %s, node 0 decided %s", h, i, got, first)
				}
			}
		}
	})

	// R-09: a clean stop on SIGTERM of each process, also byznode.
	if s := c.crashed(); s != "" {
		t.Fatal(s)
	}
	for i, p := range c.procs {
		p.stop()
		if p.err != nil {
			t.Errorf("node %d did not stop cleanly on SIGTERM: %v\n%s", i, p.err, logTail(p.log))
		}
	}
}

func joinAddrs(a []string) string {
	s := ""
	for i, x := range a {
		if i > 0 {
			s += ","
		}
		s += x
	}
	return s
}
