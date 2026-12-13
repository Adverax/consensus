//go:build e2e

// Package e2e holds the process end-to-end tests: `make demo-smoke` (4 node
// processes on the local host) and `make compose-smoke` (4 containers). They
// need the e2e build tag, so that `go test ./...` stays fast and needs no Docker.
package e2e

import (
	"bufio"
	"encoding/json"
	"fmt"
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

// buildByznode compiles the Byzantine validator binary into dir (the demo composition).
func buildByznode(t *testing.T, dir string) string {
	t.Helper()
	byzBin := filepath.Join(dir, "byznode")
	run(t, root(t), "go", "build", "-o", byzBin, "./cmd/byznode")
	return byzBin
}

// ctl runs the consensusctl binary and gives its stdout, its stderr and its exit code.
func ctl(t *testing.T, ctlBin string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	cmd := exec.Command(ctlBin, args...)
	var o, e strings.Builder
	cmd.Stdout, cmd.Stderr = &o, &e
	err := cmd.Run()
	code = 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("%s %s: %v", ctlBin, strings.Join(args, " "), err)
	}
	return o.String(), e.String(), code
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
