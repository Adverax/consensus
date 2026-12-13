//go:build e2e

package e2e

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"testing"
	"time"
)

// demoPorts are the default ports of `make demo` (P2P 26000..26003, HTTP 27000..27003).
func demoPorts() []int {
	var p []int
	for i := 0; i < nodes; i++ {
		p = append(p, 26000+i)
	}
	for i := 0; i < nodes; i++ {
		p = append(p, 27000+i)
	}
	return p
}

func portOpen(port int) bool {
	c, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 300*time.Millisecond)
	if err != nil {
		return false
	}
	c.Close()
	return true
}

// demoProcessLines returns the command lines of the processes that run the demo genesis.
func demoProcessLines(t *testing.T) []string {
	t.Helper()
	out, err := exec.Command("ps", "-ax", "-o", "command=").Output()
	if err != nil {
		t.Fatalf("ps: %v", err)
	}
	var lines []string
	for _, l := range strings.Split(string(out), "\n") {
		l = strings.TrimSpace(l)
		// The recipe shell has the same text inside its script: take only the node processes.
		if (strings.HasPrefix(l, "bin/node ") || strings.HasPrefix(l, "bin/byznode ")) && strings.Contains(l, "-genesis .demo/genesis.json") {
			lines = append(lines, l)
		}
	}
	return lines
}

// TestDemo_AC01_MakeDemo runs the real `make demo` (default ports, own process group) and
// checks R-01, R-02, R-04, R-05, C-02, C-04, C-05 (demo AC-01), then sends SIGINT to the group.
func TestDemo_AC01_MakeDemo(t *testing.T) {
	r := root(t)
	for _, p := range demoPorts() {
		if portOpen(p) {
			t.Fatalf("the default demo port %d is in use before the start: stop the process that uses it (no skip)", p)
		}
	}
	demoDir := filepath.Join(r, ".demo")
	outPath := filepath.Join(t.TempDir(), "make.out")
	outFile, err := os.Create(outPath)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("make", "demo")
	cmd.Dir = r
	cmd.Stdout, cmd.Stderr = outFile, outFile
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	outFile.Close()
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	exited := false
	t.Cleanup(func() {
		if !exited {
			syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
			select {
			case <-done:
			case <-time.After(10 * time.Second):
				syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
			}
		}
		if t.Failed() {
			b, _ := os.ReadFile(outPath)
			if len(b) > 3000 {
				b = b[len(b)-3000:]
			}
			t.Logf("make output tail:\n%s", b)
		}
		os.RemoveAll(demoDir)
	})
	makeOut := func() string { b, _ := os.ReadFile(outPath); return string(b) }
	logPath := func(i int) string { return filepath.Join(demoDir, fmt.Sprintf("node%d.log", i)) }
	httpAddrs := []string{"127.0.0.1:27000", "127.0.0.1:27001", "127.0.0.1:27002", "127.0.0.1:27003"}
	honest := httpAddrs[:nodes-1]

	// (c): within 60 s of the first line of the 4 logs, the status of each honest node shows height >= 1.
	var firstLine time.Time
	waitFor(t, 180*time.Second, "the first line of the 4 logs (after the build)", func() string {
		select {
		case err := <-done:
			exited = true
			t.Fatalf("make demo exited early: %v\n%s", err, makeOut())
		default:
		}
		empty := ""
		for i := 0; i < nodes; i++ {
			if fi, err := os.Stat(logPath(i)); err != nil || fi.Size() == 0 {
				empty = fmt.Sprintf("log %d is empty", i)
			} else if firstLine.IsZero() {
				firstLine = time.Now() // the first non-empty log
			}
		}
		return empty
	})
	waitFor(t, 60*time.Second-time.Since(firstLine), "(c) height >= 1 on each honest node", allHeightAtLeast(honest, 1))
	tc := time.Now()
	t.Logf("(c) height >= 1 on each honest node %v after the first log line", tc.Sub(firstLine).Round(time.Millisecond))
	if d := tc.Sub(firstLine); d > 60*time.Second {
		t.Fatalf("AC-01 (c): height >= 1 on each honest node after %v from the first log line, bound 60 s", d.Round(time.Millisecond))
	}
	atC := map[string]uint64{}
	for _, a := range honest {
		st, err := getStatus(a)
		if err != nil {
			t.Fatal(err)
		}
		atC[a] = st.Height
	}

	// (a) files and modes; addresses.
	for i := 0; i < nodes; i++ {
		fi, err := os.Stat(filepath.Join(demoDir, fmt.Sprintf("node%d.key", i)))
		if err != nil || fi.Mode().Perm() != 0o600 {
			t.Errorf("(a) node%d.key: %v, %v, want mode 0600", i, fi, err)
		}
	}
	g := readGenesis(t, filepath.Join(demoDir, "genesis.json"))
	for i, v := range g.Validators {
		if v.HTTPAddr != fmt.Sprintf("127.0.0.1:%d", 27000+i) || v.P2PAddr != fmt.Sprintf("127.0.0.1:%d", 26000+i) {
			t.Errorf("(a) validator %d addresses p2p %s http %s", i, v.P2PAddr, v.HTTPAddr)
		}
	}

	// (i) the command lines have no -block-interval; (b) validators 0..2 run bin/node, validator 3 bin/byznode.
	lines := demoProcessLines(t)
	if len(lines) != nodes {
		t.Errorf("(i) %d demo processes in ps, want %d: %q", len(lines), nodes, lines)
	}
	for _, l := range lines {
		if strings.Contains(l, "-block-interval") {
			t.Errorf("(i) the command line has -block-interval: %s", l)
		}
		i := regexp.MustCompile(`-index (\d)`).FindStringSubmatch(l)
		want := "bin/node "
		if i != nil && i[1] == "3" {
			want = "bin/byznode "
		}
		if i == nil || !strings.HasPrefix(l, want) {
			t.Errorf("(b) process %q, want a command that starts with %q", l, want)
		}
	}
	for i := 0; i < nodes; i++ {
		got := hasEvent(logPath(i), "byzantine_start", "behavior", "double-vote")
		if got != (i == nodes-1) {
			t.Errorf("(b) validator %d: byzantine_start line present = %v", i, got)
		}
	}

	// (e) within 60 s after (c), an honest log has an equivocation_detected line for validator 3.
	waitFor(t, 60*time.Second-time.Since(tc), "(e) an equivocation_detected line for validator 3", func() string {
		for i := 0; i < nodes-1; i++ {
			for _, v := range equivocations(logPath(i)) {
				if v == nodes-1 {
					return ""
				}
			}
		}
		return "no line yet"
	})
	te := time.Since(tc)
	t.Logf("(e) detection %v after (c)", te.Round(time.Millisecond))
	if te > 60*time.Second {
		t.Fatalf("AC-01 (e): equivocation_detected line for validator 3 after %v from (c), bound 60 s", te.Round(time.Millisecond))
	}

	// (d) the client step: put, get on each honest node, the load line; the recipe runs load without --addr.
	waitFor(t, 180*time.Second, "(d) the load line in the make output", func() string {
		select {
		case err := <-done:
			exited = true
			t.Fatalf("make demo exited before the load line: %v\n%s", err, makeOut())
		default:
		}
		if !strings.Contains(makeOut(), "load: submitted=") {
			return "no load line yet"
		}
		return ""
	})
	out := makeOut()
	if !putRe.MatchString(out) {
		t.Errorf("(d) no put JSON with a 64-hex tx_hash in the make output")
	}
	gets := 0
	for _, l := range strings.Split(out, "\n") {
		var gr getResult
		if json.Unmarshal([]byte(l), &gr) == nil && gr.Key == "demo-key" && gr.Value == "demo-value" && gr.Height >= 1 {
			gets++
		}
	}
	if gets != nodes-1 {
		t.Errorf("(d) %d get JSON lines with the value of the put, want %d", gets, nodes-1)
	}
	var loadLine string
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, "load: submitted=") {
			loadLine = l
		}
	}
	if lr, ok := parseLoadLine(loadLine); !ok || lr.committed < 1 {
		t.Errorf("(d) load line %q: %+v ok=%v, want the C7 form with committed >= 1", loadLine, lr, ok)
	}
	t.Logf("make output load line: %s", loadLine)
	mk, err := os.ReadFile(filepath.Join(r, "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	loadInRecipe := 0
	inDemo := false
	for _, l := range strings.Split(string(mk), "\n") {
		if strings.HasPrefix(l, "demo:") {
			inDemo = true
			continue
		}
		if inDemo && l != "" && l[0] != '\t' {
			break
		}
		if inDemo && regexp.MustCompile(`(consensusctl|\$\$ctl) load\b`).MatchString(l) {
			loadInRecipe++
			if strings.Contains(l, "--addr") || strings.Contains(l, "-addr") {
				t.Errorf("(d) the demo recipe passes --addr to load: %s", strings.TrimSpace(l))
			}
		}
	}
	if loadInRecipe != 1 {
		t.Errorf("(d) the demo recipe has %d `consensusctl load` commands, want 1", loadInRecipe)
	}

	// (e) no honest log names an honest validator (the detection itself was checked above).
	for i := 0; i < nodes-1; i++ {
		for _, v := range equivocations(logPath(i)) {
			if v != nodes-1 {
				t.Errorf("(e) honest log %d has an equivocation_detected line for validator %d", i, v)
			}
		}
	}

	// (f) each honest height increases by >= 5 between (c) and the SIGINT.
	waitFor(t, 60*time.Second, "(f) height >= (height at (c)) + 5 on each honest node", func() string {
		for _, a := range honest {
			st, err := getStatus(a)
			if err != nil {
				return err.Error()
			}
			if st.Height < atC[a]+5 {
				return fmt.Sprintf("%s: height %d, at (c) %d", a, st.Height, atC[a])
			}
		}
		return ""
	})

	// RISK-33 data: the Evidence count and the log sizes of the run.
	ctlBin := filepath.Join(r, "bin", "consensusctl")
	for i, a := range honest {
		out, _, code := ctl(t, ctlBin, "evidence", "list", "--addr", a)
		var items []json.RawMessage
		if code == 0 && json.Unmarshal([]byte(out), &items) == nil {
			t.Logf("RISK-33: node %d Evidence items %d", i, len(items))
		}
	}
	for i := 0; i < nodes; i++ {
		fi, _ := os.Stat(logPath(i))
		t.Logf("RISK-33: log node%d.log size %d bytes, equivocation_detected lines %d", i, fi.Size(), len(equivocations(logPath(i))))
	}

	// (h) the key seeds are in no log file and not in the make output (read before the stop).
	var seeds []string
	for i := 0; i < nodes; i++ {
		b, err := os.ReadFile(filepath.Join(demoDir, fmt.Sprintf("node%d.key", i)))
		if err != nil {
			t.Fatal(err)
		}
		seeds = append(seeds, strings.TrimSpace(string(b)))
	}

	// (g) SIGINT to the process group of make: make exits and the 8 ports close within 10 s.
	if err := syscall.Kill(-cmd.Process.Pid, syscall.SIGINT); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
		exited = true
	case <-time.After(10 * time.Second):
		t.Fatal("(g) make did not exit within 10 s after SIGINT")
	}
	waitFor(t, 10*time.Second, "(g) the 8 default ports closed", func() string {
		for _, p := range demoPorts() {
			if portOpen(p) {
				return fmt.Sprintf("port %d accepts a connection", p)
			}
		}
		return ""
	})
	if l := demoProcessLines(t); len(l) != 0 {
		t.Errorf("(g) demo processes remain: %q", l)
	}
	all := makeOut()
	for i := 0; i < nodes; i++ {
		b, _ := os.ReadFile(logPath(i))
		all += "\n" + string(b)
	}
	for i, s := range seeds {
		if s == "" || len(s) < 32 {
			t.Fatalf("(h) key %d seed is not read", i)
		}
		if strings.Contains(all, s) {
			t.Errorf("(h) the hex seed of key %d is in a log file or in the make output", i)
		}
	}
}
