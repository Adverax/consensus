//go:build e2e

// Package e2e holds the process end-to-end tests: `make demo-smoke` (4 node
// processes on the local host) and `make compose-smoke` (4 containers). They
// need the e2e build tag, so that `go test ./...` stays fast and needs no Docker.
package e2e

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/runtime"
)

const nodes = 4

func root(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Dir(wd) // go test runs in the package directory
}

func run(t *testing.T, dir string, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s %s: %v\n%s", name, strings.Join(args, " "), err, out)
	}
}

// build compiles the binaries into dir and returns their paths.
func build(t *testing.T, dir string) (nodeBin, ctlBin string) {
	t.Helper()
	nodeBin, ctlBin = filepath.Join(dir, "node"), filepath.Join(dir, "consensusctl")
	run(t, root(t), "go", "build", "-o", nodeBin, "./cmd/node")
	run(t, root(t), "go", "build", "-o", ctlBin, "./cmd/consensusctl")
	return
}

// freePorts returns n distinct loopback ports that are free at this moment.
func freePorts(t *testing.T, n int) []int {
	t.Helper()
	var lns []net.Listener
	var ports []int
	for i := 0; i < n; i++ {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		lns = append(lns, ln)
		ports = append(ports, ln.Addr().(*net.TCPAddr).Port)
	}
	for _, ln := range lns {
		ln.Close()
	}
	return ports
}

func readGenesis(t *testing.T, path string) runtime.Genesis {
	t.Helper()
	g, err := runtime.LoadGenesis(path)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func writeGenesis(t *testing.T, path string, g runtime.Genesis) {
	t.Helper()
	b, err := json.MarshalIndent(g, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(b, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}
}

type status struct {
	ValidatorIndex int    `json:"validator_index"`
	Height         uint64 `json:"height"`
	LastBlockHash  string `json:"last_block_hash"`
	StateHash      string `json:"state_hash"`
}

func getStatus(addr string) (status, error) {
	c := http.Client{Timeout: 2 * time.Second}
	resp, err := c.Get("http://" + addr + "/status")
	if err != nil {
		return status{}, err
	}
	defer resp.Body.Close()
	var st status
	if resp.StatusCode != http.StatusOK {
		return st, fmt.Errorf("status %d", resp.StatusCode)
	}
	return st, json.NewDecoder(resp.Body).Decode(&st)
}

// waitFor polls cond every 100 ms until it returns "" (done) or the limit passes.
func waitFor(t *testing.T, limit time.Duration, what string, cond func() string) {
	t.Helper()
	deadline := time.Now().Add(limit)
	for {
		why := cond()
		if why == "" {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("timeout (%v) waiting for %s: %s", limit, what, why)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// allHeightAtLeast reports "" when GET /status of every address shows height >= h.
func allHeightAtLeast(addrs []string, h uint64) func() string {
	return func() string {
		for i, a := range addrs {
			st, err := getStatus(a)
			if err != nil {
				return fmt.Sprintf("node %d (%s): %v", i, a, err)
			}
			if st.Height < h {
				return fmt.Sprintf("node %d (%s): height %d", i, a, st.Height)
			}
		}
		return ""
	}
}

type proc struct {
	cmd  *exec.Cmd
	log  string
	done chan struct{}
	err  error
}

func (p *proc) exited() bool {
	select {
	case <-p.done:
		return true
	default:
		return false
	}
}

// startNode starts one node process; its stderr goes to a log file.
func startNode(t *testing.T, nodeBin, dir string, i int, extra ...string) *proc {
	t.Helper()
	p := &proc{log: filepath.Join(dir, fmt.Sprintf("node%d.log", i)), done: make(chan struct{})}
	f, err := os.OpenFile(p.log, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	// wal-signguard C-04 (b): -data is required; each node has its own directory, and a
	// start again of node i uses the same one.
	args := append([]string{"-genesis", filepath.Join(dir, "genesis.json"), "-key", filepath.Join(dir, fmt.Sprintf("node%d.key", i)), "-index", fmt.Sprint(i),
		"-data", filepath.Join(dir, fmt.Sprintf("data%d", i))}, extra...)
	p.cmd = exec.Command(nodeBin, args...)
	p.cmd.Stderr = f
	if err := p.cmd.Start(); err != nil {
		t.Fatal(err)
	}
	f.Close()
	go func() { p.err = p.cmd.Wait(); close(p.done) }()
	return p
}

// stop sends SIGTERM and waits; after 10 s it kills the process. It is safe to call twice.
func (p *proc) stop() {
	if p.exited() {
		return
	}
	p.cmd.Process.Signal(syscall.SIGTERM)
	select {
	case <-p.done:
	case <-time.After(10 * time.Second):
		p.cmd.Process.Kill()
		<-p.done
	}
}

func logTail(path string) string {
	b, _ := os.ReadFile(path)
	if len(b) > 2000 {
		b = b[len(b)-2000:]
	}
	return string(b)
}

// decidedHash returns the block hash of the `decided` event of height h in a node log, or "".
func decidedHash(path string, h uint64) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		var l struct {
			Event     string `json:"event"`
			Height    uint64 `json:"height"`
			BlockHash string `json:"block_hash"`
		}
		if json.Unmarshal(sc.Bytes(), &l) == nil && l.Event == "decided" && l.Height == h {
			return l.BlockHash
		}
	}
	return ""
}

// AC-11: 4 processes start in a random order with random delays of 0-3 s. Within
// 60 s after the last start, each GET /status shows height >= 1 and the height-1
// `decided` events carry one block hash.
func TestDemoSmoke(t *testing.T) {
	seed := uint64(time.Now().UnixNano())
	t.Logf("start order seed %d", seed)
	rng := rand.New(rand.NewPCG(seed, 1))

	dir := t.TempDir()
	nodeBin, ctlBin := build(t, dir)
	run(t, dir, ctlBin, "keygen", "--n", fmt.Sprint(nodes), "--out", dir)
	g := readGenesis(t, filepath.Join(dir, "genesis.json"))
	ports := freePorts(t, 2*nodes) // other tools or a running demo can use the default ports
	var httpAddrs []string
	for i := range g.Validators {
		g.Validators[i].P2PAddr = fmt.Sprintf("127.0.0.1:%d", ports[i])
		g.Validators[i].HTTPAddr = fmt.Sprintf("127.0.0.1:%d", ports[nodes+i])
		httpAddrs = append(httpAddrs, g.Validators[i].HTTPAddr)
	}
	writeGenesis(t, filepath.Join(dir, "genesis.json"), g)

	procs := make([]*proc, nodes)
	t.Cleanup(func() { // also on failure: no process stays
		for _, p := range procs {
			if p != nil {
				p.stop()
			}
		}
	})
	for _, i := range rng.Perm(nodes) {
		d := time.Duration(rng.Int64N(int64(3 * time.Second)))
		t.Logf("start node %d after %v", i, d.Round(time.Millisecond))
		time.Sleep(d) // the scenario: a random start delay
		procs[i] = startNode(t, nodeBin, dir, i)
	}

	crashed := func() string {
		for i, p := range procs {
			if p.exited() {
				return fmt.Sprintf("node %d exited: %v\n%s", i, p.err, logTail(p.log))
			}
		}
		return ""
	}
	waitFor(t, 60*time.Second, "height >= 1 on every node", func() string {
		if c := crashed(); c != "" {
			t.Fatal(c)
		}
		return allHeightAtLeast(httpAddrs, 1)()
	})
	var want string
	for i, p := range procs {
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
	if c := crashed(); c != "" {
		t.Fatal(c)
	}
	// kv-app AC-14: no block has a transaction, so each node shows the A-02
	// hash of the empty state (written here by hand): SHA-256 of
	// "consensus.kvs.v1" and the u32 count 0.
	emptyState := sha256.Sum256(append([]byte("consensus.kvs.v1"), 0, 0, 0, 0))
	for i, a := range httpAddrs {
		st, err := getStatus(a)
		if err != nil {
			t.Fatalf("node %d: %v", i, err)
		}
		if want := hex.EncodeToString(emptyState[:]); st.StateHash != want {
			t.Errorf("node %d: state_hash %s, want the empty-state hash %s", i, st.StateHash, want)
		}
	}
	for i, p := range procs {
		p.stop()
		if p.err != nil {
			t.Errorf("node %d did not stop cleanly on SIGTERM: %v\n%s", i, p.err, logTail(p.log))
		}
	}
}
