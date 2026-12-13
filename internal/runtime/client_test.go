package runtime

// Tests of task client-api for the runtime: AC-07 (fixed answer members, no key
// material), AC-09 (the HTTP path to the four nodes), AC-18 (calls and contexts).
// Transactions are written by hand (0x01 | u16 keyLen | key | u32 valueLen | value),
// hashes are SHA-256 of those bytes, and the state hash is written by hand from
// the kv-app A-02 layout (kvStateRef); none of them comes from the code under test.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/api"
	"github.com/adverax/consensus/internal/node"
	"github.com/adverax/consensus/internal/types"
)

func kvTx(key, value string) []byte {
	b := []byte{1}
	b = binary.BigEndian.AppendUint16(b, uint16(len(key)))
	b = append(b, key...)
	b = binary.BigEndian.AppendUint32(b, uint32(len(value)))
	return append(b, value...)
}

func sha256Hex(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

// kvStateRef is the kv-app A-02 state hash of the pairs: SHA-256 of the domain,
// u32 count and, in ascending key order, u16 keyLen | key | u32 valueLen | value.
func kvStateRef(m map[string]string) string {
	b := binary.BigEndian.AppendUint32([]byte("consensus.kvs.v1"), uint32(len(m)))
	for _, k := range slices.Sorted(maps.Keys(m)) {
		b = binary.BigEndian.AppendUint16(b, uint16(len(k)))
		b = append(b, k...)
		b = binary.BigEndian.AppendUint32(b, uint32(len(m[k])))
		b = append(b, m[k]...)
	}
	return sha256Hex(b)
}

type answer struct {
	code int
	hdr  http.Header
	body []byte
}

// do sends one request. host and ctype are set when not empty.
func do(t *testing.T, method, url, host, ctype string, body []byte) answer {
	t.Helper()
	req, err := http.NewRequest(method, url, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if host != "" {
		req.Host = host
	}
	if ctype != "" {
		req.Header.Set("Content-Type", ctype)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	return answer{resp.StatusCode, resp.Header, b}
}

func postTx(t *testing.T, base, key, value string) answer {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"key": key, "value": value})
	return do(t, "POST", base+"/tx", "", "application/json", body)
}

// members returns the sorted member names of the JSON object in body.
func members(t *testing.T, body []byte) []string {
	t.Helper()
	var m map[string]json.RawMessage
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatalf("body %q is not a JSON object: %v", body, err)
	}
	return slices.Sorted(maps.Keys(m))
}

func wantMembers(t *testing.T, what string, body []byte, want ...string) {
	t.Helper()
	slices.Sort(want)
	if got := members(t, body); !slices.Equal(got, want) {
		t.Errorf("%s: members %v, want %v (body %s)", what, got, want, body)
	}
}

func wantProblem(t *testing.T, what string, a answer, code int, extra ...string) {
	t.Helper()
	if a.code != code || !strings.HasPrefix(a.hdr.Get("Content-Type"), "application/problem+json") {
		t.Errorf("%s: %d %q, want a %d problem (body %s)", what, a.code, a.hdr.Get("Content-Type"), code, a.body)
		return
	}
	wantMembers(t, what, a.body, append([]string{"type", "title", "status", "detail"}, extra...)...)
	var p struct {
		Type, Title string
		Status      int
	}
	json.Unmarshal(a.body, &p)
	if p.Type != "about:blank" || p.Title != http.StatusText(code) || p.Status != code {
		t.Errorf("%s: problem %s", what, a.body)
	}
}

func startCluster(t *testing.T, interval time.Duration, only ...int) *cluster {
	t.Helper()
	var lns [nodes]net.Listener
	var addrs [nodes]string
	for i := range lns {
		lns[i] = listen(t, "127.0.0.1:0")
		addrs[i] = lns[i].Addr().String()
	}
	c := newCluster(t, addrs)
	c.interval = interval
	for i := range lns {
		if len(only) == 0 || slices.Contains(only, i) {
			c.start(i, lns[i], nil)
		} else {
			lns[i].Close()
		}
	}
	return c
}

// AC-07 (a) (R-04, R-08, T-22): the members of each answer of node 0 are fixed,
// and no answer has key material. Node 0 has Evidence (the setup of the evidence tests).
func TestCA_AC07a_FixedMembersAndNoKeyMaterial(t *testing.T) {
	var lns [nodes]net.Listener
	var addrs [nodes]string
	for i := 0; i < nodes-1; i++ {
		lns[i] = listen(t, "127.0.0.1:0")
		addrs[i] = lns[i].Addr().String()
	}
	spy := newSpyPeer(t)
	addrs[3] = spy.ln.Addr().String()
	c := newCluster(t, addrs)
	c.interval = 400 * time.Millisecond
	for i := 0; i < nodes-1; i++ {
		c.start(i, lns[i], nil)
	}
	c.waitFor("node 0 at height 1", func() bool { return c.nodes[0].rt.Diag().Height >= 1 })
	peer := dialPeer(t, c, addrs[0])
	var list []json.RawMessage
	for attempt := 0; attempt < 3 && len(list) == 0; attempt++ {
		base := c.status(0).Height
		h := types.Height(base + 2)
		peer.prevote(h, "x")
		peer.prevote(h, "y")
		deadline := time.Now().Add(10 * time.Second)
		for len(list) == 0 && time.Now().Before(deadline) {
			list = c.evidenceOf(0)
			time.Sleep(10 * time.Millisecond)
		}
	}
	if len(list) == 0 {
		t.Fatal("node 0 has no Evidence")
	}

	base := c.nodes[0].http.URL
	var all []answer
	get := func(path string) answer {
		a := do(t, "GET", base+path, "", "", nil)
		all = append(all, a)
		return a
	}
	keep := func(a answer) answer { all = append(all, a); return a }

	a := get("/status")
	if a.code != 200 {
		t.Fatalf("GET /status: %d", a.code)
	}
	wantMembers(t, "status", a.body, "validator_index", "height", "last_block_hash", "state_hash")
	a = get("/evidence")
	if a.code != 200 {
		t.Fatalf("GET /evidence: %d", a.code)
	}
	var objs []map[string]json.RawMessage
	if err := json.Unmarshal(a.body, &objs); err != nil || len(objs) == 0 {
		t.Fatalf("GET /evidence body %s: %v", a.body, err)
	}
	for _, o := range objs {
		ob, _ := json.Marshal(o)
		wantMembers(t, "evidence object", ob, "chain_id", "validator_index", "kind", "height", "round", "a", "b")
		for _, side := range []string{"a", "b"} {
			wantMembers(t, "evidence "+side, o[side], "sign_bytes_hex", "signature_hex")
		}
	}

	// A new transaction: 202, then it commits, then the same bytes give 409.
	tx := kvTx("ac07", "v")
	a = keep(postTx(t, base, "ac07", "v"))
	if a.code != 202 || a.hdr.Get("Content-Type") != "application/json" {
		t.Fatalf("POST /tx: %d %q %s", a.code, a.hdr.Get("Content-Type"), a.body)
	}
	wantMembers(t, "tx", a.body, "tx_hash")
	if !bytes.Contains(a.body, []byte(sha256Hex(tx))) {
		t.Errorf("POST /tx body %s, want hash %s", a.body, sha256Hex(tx))
	}
	c.waitFor("ac07 committed on node 0", func() bool { return do(t, "GET", base+"/kv/ac07", "", "", nil).code == 200 })
	a = get("/kv/ac07")
	wantMembers(t, "kv", a.body, "key", "value", "height")
	a = keep(postTx(t, base, "ac07", "v"))
	wantProblem(t, "committed duplicate", a, 409, "tx_hash")
	if !bytes.Contains(a.body, []byte(sha256Hex(tx))) {
		t.Errorf("409 body %s, want hash %s", a.body, sha256Hex(tx))
	}

	wantProblem(t, "absent key", get("/kv/absent"), 404)
	wantProblem(t, "key a/b", get("/kv/a%2Fb"), 400)
	wantProblem(t, "tx key ..", keep(postTx(t, base, "..", "v")), 400)
	wantProblem(t, "text/plain", keep(do(t, "POST", base+"/tx", "", "text/plain", []byte(`{"key":"a","value":"1"}`))), 415)
	wantProblem(t, "8193 bytes", keep(do(t, "POST", base+"/tx", "", "application/json",
		append([]byte(`{"key":"a","value":"1"}`), bytes.Repeat([]byte(" "), 8193-len(`{"key":"a","value":"1"}`))...))), 413)
	wantProblem(t, "foreign Host", keep(do(t, "GET", base+"/status", "evil.example", "", nil)), 421)
	wantProblem(t, "POST /status", keep(do(t, "POST", base+"/status", "", "", nil)), 405)
	wantProblem(t, "GET /nothing", get("/nothing"), 404)

	// No body and no header has the key material of any node.
	for _, a := range all {
		var text bytes.Buffer
		text.Write(a.body)
		for k, vs := range a.hdr {
			text.WriteString(k + ": " + strings.Join(vs, ",") + "\n")
		}
		s := text.String()
		for v, key := range c.keys {
			for _, secret := range [][]byte{key.Seed(), key} {
				hx := hex.EncodeToString(secret)
				for _, needle := range []string{hx, strings.ToUpper(hx), base64.StdEncoding.EncodeToString(secret)} {
					if strings.Contains(s, needle) {
						t.Errorf("an answer contains key material of validator %d", v)
					}
				}
			}
		}
	}
}

// AC-07 (b) (T-31, mempool A-01): on a node with no quorum, 5000 distinct valid
// transactions get 202, and the next gets a 503 problem with Retry-After: 1.
func TestCA_AC07b_FullPoolGives503(t *testing.T) {
	c := startCluster(t, time.Second, 0)
	base := c.nodes[0].http.URL
	const total = 5000
	var wg sync.WaitGroup
	var next, bad atomic.Int64
	var first atomic.Value
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				i := int(next.Add(1)) - 1
				if i >= total {
					return
				}
				a := postTx(t, base, fmt.Sprintf("p%05d", i), "v")
				if a.code != 202 {
					bad.Add(1)
					first.CompareAndSwap(nil, fmt.Sprintf("POST %d: %d %s", i, a.code, a.body))
				}
			}
		}()
	}
	wg.Wait()
	if bad.Load() != 0 {
		t.Fatalf("%d of %d answers are not 202; first: %v", bad.Load(), total, first.Load())
	}
	a := postTx(t, base, "overflow", "v")
	wantProblem(t, "5001st transaction", a, 503)
	if a.hdr.Get("Retry-After") != "1" {
		t.Errorf("Retry-After %q, want 1", a.hdr.Get("Retry-After"))
	}
}

// buildCtl builds the consensusctl binary (package main; a runtime test cannot
// import it) and gives a function that runs it: stdout, stderr and exit code.
func buildCtl(t *testing.T) func(args ...string) (string, string, int) {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "consensusctl")
	if out, err := exec.Command("go", "build", "-o", bin, "github.com/adverax/consensus/cmd/consensusctl").CombinedOutput(); err != nil {
		t.Fatalf("go build consensusctl: %v\n%s", err, out)
	}
	return func(args ...string) (string, string, int) {
		var so, se bytes.Buffer
		cmd := exec.Command(bin, args...)
		cmd.Stdout, cmd.Stderr = &so, &se
		err := cmd.Run()
		code := 0
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else if err != nil {
			t.Fatalf("consensusctl %v: %v", args, err)
		}
		return so.String(), se.String(), code
	}
}

// hostPort is the host:port of the URL of a test HTTP server.
func hostPort(url string) string { return strings.TrimPrefix(url, "http://") }

// AC-09 (R-01, R-02, R-03, R-09, R-12; S-05): transactions sent by HTTP to node 2
// and by `consensusctl put` to node 1 commit on all four nodes in order, and the
// state hashes agree; `consensusctl get` reads k1 at node 0.
func TestCA_AC09_TransactionCommitsOnAllNodes(t *testing.T) {
	ctl := buildCtl(t)
	c := startCluster(t, time.Second)
	url := func(i int) string { return c.nodes[i].http.URL }

	hashes := map[string]string{}
	for _, s := range []struct {
		node int
		k, v string
	}{{2, "k1", "v1"}, {2, "k2", "v2"}, {2, "k1", "v4"}, {1, "k3", "v3"}} { // the last goes by the CLI
		var body []byte
		if s.k == "k3" {
			out, errOut, code := ctl("put", "--addr", hostPort(url(s.node)), s.k, s.v)
			if code != 0 {
				t.Fatalf("put %s=%s at node %d: exit %d, stderr %q", s.k, s.v, s.node, code, errOut)
			}
			body = []byte(out)
		} else {
			a := postTx(t, url(s.node), s.k, s.v)
			if a.code != 202 {
				t.Fatalf("POST %s=%s to node %d: %d %s", s.k, s.v, s.node, a.code, a.body)
			}
			body = a.body
		}
		var r struct {
			TxHash string `json:"tx_hash"`
		}
		wantMembers(t, "tx", body, "tx_hash")
		json.Unmarshal(body, &r)
		if want := sha256Hex(kvTx(s.k, s.v)); r.TxHash != want {
			t.Fatalf("tx_hash %s, want %s", r.TxHash, want)
		}
		hashes[s.k+"="+s.v] = r.TxHash
	}

	want := map[string]string{"k1": "v4", "k2": "v2", "k3": "v3"}
	type kvAnswer struct {
		Key, Value string
		Height     uint64
	}
	readAll := func(i int) (map[string]string, map[string]uint64) {
		vals, hs := map[string]string{}, map[string]uint64{}
		for k := range want {
			a := do(t, "GET", url(i)+"/kv/"+k, "", "", nil)
			if a.code != 200 {
				continue
			}
			var r kvAnswer
			if err := json.Unmarshal(a.body, &r); err != nil {
				t.Fatalf("GET /kv/%s: %s", k, a.body)
			}
			vals[k], hs[k] = r.Value, r.Height
		}
		return vals, hs
	}
	deadline := time.Now().Add(60 * time.Second)
	for {
		ok := true
		for i := range nodes {
			vals, hs := readAll(i)
			if !maps.Equal(vals, want) {
				ok = false
				continue
			}
			st := c.status(i)
			for k, h := range hs {
				if h > st.Height {
					t.Errorf("node %d: GET /kv/%s height %d is above the later status height %d", i, k, h, st.Height)
				}
			}
			if ref := kvStateRef(want); st.StateHash != ref {
				ok = false // a status read after the poll; wait for the same state
			}
		}
		if ok {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the four nodes did not reach the state %v within 60 s%s", want, c.diag())
		}
		time.Sleep(100 * time.Millisecond)
	}

	// (c) the same bytes again, to node 3: committed window, 409 with the same hash.
	a := postTx(t, url(3), "k2", "v2")
	wantProblem(t, "repeat of k2=v2", a, 409, "tx_hash")
	var p struct {
		TxHash string `json:"tx_hash"`
	}
	json.Unmarshal(a.body, &p)
	if p.TxHash != hashes["k2=v2"] {
		t.Errorf("409 tx_hash %s, want %s", p.TxHash, hashes["k2=v2"])
	}
	out, errOut, code := ctl("get", "--addr", hostPort(url(0)), "k1")
	var r kvAnswer
	if code != 0 || json.Unmarshal([]byte(out), &r) != nil || r.Key != "k1" || r.Value != "v4" || r.Height < 1 {
		t.Errorf("get k1 at node 0: exit %d, stdout %q, stderr %q", code, out, errOut)
	}
	wantMembers(t, "get", []byte(out), "key", "value", "height")
}

// waitStateHashesEqual waits up to 60 s until the four nodes have the same
// state hash at the same height.
func waitStateHashesEqual(t *testing.T, c *cluster) {
	t.Helper()
	deadline := time.Now().Add(60 * time.Second)
	for {
		st := make([]api.Status, nodes)
		same := true
		for i := range nodes {
			st[i] = c.status(i)
			same = same && st[i].Height == st[0].Height && st[i].StateHash == st[0].StateHash
		}
		if same {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("the four nodes have no equal state hash within 60 s: %+v", st)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// AC-11 (e) (R-10, A-09, NFR-10): `consensusctl load` on the four nodes of a real
// cluster commits what it accepts, and the nodes agree after the run.
func TestCA_AC11e_LoadOnFourNodes(t *testing.T) {
	ctl := buildCtl(t)
	c := startCluster(t, time.Second)
	var addrs []string
	for i := range nodes {
		addrs = append(addrs, hostPort(c.nodes[i].http.URL))
	}
	out, errOut, code := ctl("load", "--addr", strings.Join(addrs, ","), "--rate", "20", "--duration", "5s", "--wait", "60s")
	if code != 0 {
		t.Fatalf("load: exit %d\nstdout %s\nstderr %s%s", code, out, errOut, c.diag())
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	last := lines[len(lines)-1]
	f := map[string]string{}
	for _, kv := range strings.Fields(strings.TrimPrefix(last, "load: ")) {
		k, v, _ := strings.Cut(kv, "=")
		f[k] = v
	}
	num := func(k string) float64 {
		v, err := strconv.ParseFloat(f[k], 64)
		if err != nil {
			t.Fatalf("last line %q: member %s: %v", last, k, err)
		}
		return v
	}
	if num("accepted") <= 0 || num("committed") != num("accepted") || num("tps") <= 0 || num("mean_commit_ms") <= 0 {
		t.Errorf("last line %q: want committed = accepted > 0, tps > 0, mean_commit_ms > 0", last)
	}
	waitStateHashesEqual(t, c)
}

// AC-12 (b) (R-11, A-07, RISK-28, NFR-02): node 3 is down while 6000 transactions
// go to node 0; consensus frames are not dropped at node 0, and node 3 catches up.
func TestCA_AC12b_BurstWithOneNodeDown(t *testing.T) {
	begin := time.Now()
	var lns [nodes]net.Listener
	var addrs [nodes]string
	for i := range lns {
		lns[i] = listen(t, "127.0.0.1:0")
		addrs[i] = lns[i].Addr().String()
	}
	c := newCluster(t, addrs)
	c.interval = time.Second
	for i := range nodes - 1 {
		c.start(i, lns[i], nil)
	}
	lns[nodes-1].Close()
	base := c.nodes[0].http.URL

	const total = 6000
	var next, ok202 atomic.Int64
	var mu sync.Mutex
	var accepted []string
	var bad atomic.Value
	var wg sync.WaitGroup
	sendEnd := time.Now().Add(30 * time.Second)
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				i := int(next.Add(1)) - 1
				if i >= total || time.Now().After(sendEnd) {
					return
				}
				key := fmt.Sprintf("q%05d", i)
				a := postTx(t, base, key, "v")
				switch a.code {
				case 202:
					ok202.Add(1)
					mu.Lock()
					accepted = append(accepted, key)
					mu.Unlock()
				case 503:
				default:
					bad.CompareAndSwap(nil, fmt.Sprintf("POST %s: %d %s", key, a.code, a.body))
				}
			}
		}()
	}
	wg.Wait()
	if v := bad.Load(); v != nil {
		t.Fatalf("an answer is neither 202 nor 503: %v", v)
	}
	if next.Load() < total {
		t.Fatalf("the run is not valid: %d of %d transactions sent within 30 s", next.Load(), total)
	}
	if n := ok202.Load(); n < 4500 {
		t.Fatalf("the run is not valid: %d answers are 202, want 4500 or more", n)
	}

	// Node 3 stays down until node 0 has committed 2 more heights after the burst:
	// the consensus frames for node 3 of these heights meet the queue that the
	// burst has filled, so a shared queue would drop them (CA-CODE-02).
	tr := c.nodes[0].rt.tr
	hBurst := c.nodes[0].rt.Diag().Height
	growEnd := time.Now().Add(30 * time.Second)
	for c.nodes[0].rt.Diag().Height < hBurst+2 {
		if time.Now().After(growEnd) {
			t.Fatalf("node 0 stays below height %d within 30 s after the burst%s", hBurst+2, c.diag())
		}
		time.Sleep(50 * time.Millisecond)
	}
	if n := tr.Dropped() - tr.TxDropped(); n != 0 {
		t.Errorf("node 0 dropped %d frames that are not Tx frames", n)
	}
	if d := time.Since(begin); d > 60*time.Second {
		t.Fatalf("the run is not valid: node 3 would start %v after the start of the cluster, limit 60 s", d)
	}
	h0 := c.nodes[0].rt.Diag().Height
	c.start(nodes-1, listen(t, addrs[nodes-1]), nil)

	deadline := time.Now().Add(120 * time.Second)
	for i := range nodes {
		for c.nodes[i].rt.Diag().Height < h0+2 {
			if time.Now().After(deadline) {
				t.Fatalf("node %d is below height %d within 120 s%s", i, h0+2, c.diag())
			}
			time.Sleep(50 * time.Millisecond)
		}
	}
	missing := accepted
	url3 := c.nodes[nodes-1].http.URL
	for len(missing) > 0 {
		var still []string
		for _, k := range missing {
			if a := do(t, "GET", url3+"/kv/"+k, "", "", nil); a.code != 200 || !bytes.Contains(a.body, []byte(`"value":"v"`)) {
				still = append(still, k)
			}
		}
		missing = still
		if len(missing) > 0 {
			if time.Now().After(deadline) {
				t.Fatalf("node 3 lacks %d of %d accepted keys within 120 s (for example %s)%s", len(missing), len(accepted), missing[0], c.diag())
			}
			time.Sleep(200 * time.Millisecond)
		}
	}
}

// goroutinesSettle waits up to 2 s for the goroutine count to fall to want or below.
func goroutinesSettle(want int) int {
	n := runtime.NumGoroutine()
	for end := time.Now().Add(2 * time.Second); n > want && time.Now().Before(end); n = runtime.NumGoroutine() {
		time.Sleep(20 * time.Millisecond)
	}
	return n
}

// callsAll makes 1000 concurrent SubmitTx and Query calls with a 200 ms context
// each and returns their errors.
func callsAll(t *testing.T, rt *Runtime) []error {
	const calls = 1000 // more than the capacity of the request channel (0: unbuffered)
	errs := make([]error, calls)
	var wg sync.WaitGroup
	for i := range calls {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
			defer cancel()
			if i%2 == 0 {
				_, errs[i] = rt.SubmitTx(ctx, kvTx(fmt.Sprintf("c%d", i), "v"))
			} else {
				_, _, _, errs[i] = rt.Query(ctx, []byte("a"))
			}
		}()
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(10 * time.Second): // a call that ignores its context
		t.Fatal("the calls did not return within 10 s")
	}
	return errs
}

func idleRuntime(t *testing.T) *Runtime {
	t.Helper()
	var lns [nodes]net.Listener
	var addrs [nodes]string
	for i := range lns {
		lns[i] = listen(t, "127.0.0.1:0")
		addrs[i] = lns[i].Addr().String()
		if i > 0 {
			lns[i].Close()
		}
	}
	t.Cleanup(func() { lns[0].Close() })
	c := newCluster(t, addrs)
	rt, err := New(Config{Genesis: c.g, Self: 0, Key: c.keys[0], Listener: lns[0], DataDir: t.TempDir(), Log: slog.New(slog.NewTextHandler(io.Discard, nil))})
	if err != nil {
		t.Fatal(err)
	}
	return rt
}

// AC-18 (a): a runtime that was built and not run: each call ends with the context error.
func TestCA_AC18a_NotRunYet(t *testing.T) {
	rt := idleRuntime(t)
	before := runtime.NumGoroutine()
	start := time.Now()
	for i, err := range callsAll(t, rt) {
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("call %d: %v, want a deadline error", i, err)
		}
	}
	if d := time.Since(start); d > time.Second {
		t.Errorf("the calls took %v, want not more than 1 s", d)
	}
	if n := goroutinesSettle(before); n > before {
		t.Errorf("%d goroutines after the calls, %d before", n, before)
	}
}

// AC-18 (b): after Run returned: each call ends with the context error or ErrStopped.
func TestCA_AC18b_AfterRun(t *testing.T) {
	rt := idleRuntime(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- rt.Run(ctx) }()
	time.Sleep(200 * time.Millisecond)
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	before := goroutinesSettle(0)
	start := time.Now()
	for i, err := range callsAll(t, rt) {
		if !errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, node.ErrStopped) {
			t.Fatalf("call %d: %v, want a deadline error or ErrStopped", i, err)
		}
	}
	if d := time.Since(start); d > time.Second {
		t.Errorf("the calls took %v, want not more than 1 s", d)
	}
	if n := goroutinesSettle(before); n > before {
		t.Errorf("%d goroutines after the calls, %d before", n, before)
	}
}

// AC-18 (c): the loop holds a request after it took it; the caller leaves; the
// loop does not block on the answer, and the node goes on (M24).
func TestCA_AC18c_GoneCallerDoesNotBlockTheLoop(t *testing.T) {
	var lns [nodes]net.Listener
	var addrs [nodes]string
	for i := range lns {
		lns[i] = listen(t, "127.0.0.1:0")
		addrs[i] = lns[i].Addr().String()
	}
	c := newCluster(t, addrs)
	c.interval = time.Second
	var armed atomic.Bool
	taken, release := make(chan struct{}), make(chan struct{})
	for i := range lns {
		c.start(i, lns[i], func(rt *Runtime) {
			if rt.cfg.Self != 0 {
				return
			}
			rt.afterTake = func(bool) { // on the loop goroutine
				if armed.CompareAndSwap(true, false) {
					taken <- struct{}{}
					<-release
				}
			}
		})
	}
	c.waitFor("every node at height 1", func() bool { return c.allAtLeast(1) })
	rt := c.nodes[0].rt

	armed.Store(true)
	ctx, cancel := context.WithCancel(context.Background())
	res := make(chan error, 1)
	go func() { _, _, _, err := rt.Query(ctx, []byte("a")); res <- err }()
	select {
	case <-taken:
	case <-time.After(10 * time.Second):
		t.Fatal("the loop did not take the request")
	}
	cancel()
	select {
	case err := <-res:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("the cancelled call gave %v, want the context error", err)
		}
	case <-time.After(time.Second):
		t.Fatal("the cancelled call did not return")
	}
	h0 := c.status(0).Height
	close(release)
	ctx2, cancel2 := context.WithTimeout(context.Background(), time.Second)
	defer cancel2()
	start := time.Now()
	if _, ok, _, err := rt.Query(ctx2, []byte("a")); err != nil || ok {
		t.Fatalf("the new Query = %v, %v; want (absent, no error) within 1 s", ok, err)
	}
	if d := time.Since(start); d > time.Second {
		t.Errorf("the new Query took %v", d)
	}
	c.waitFor("the height of node 0 above its value at the release", func() bool { return c.status(0).Height > h0 })
}
