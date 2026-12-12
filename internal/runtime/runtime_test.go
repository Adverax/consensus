package runtime

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/api"
	"github.com/adverax/consensus/internal/types"
)

const (
	nodes     = 4
	waitLimit = 30 * time.Second // the limit of every wait for a condition (AC-17)
)

// decisions records the `decided` log events of one node: height -> block hash.
type decisions struct {
	mu        sync.Mutex
	m         map[uint64]string
	rm        map[uint64]int // height -> commit round
	nsync     int            // `decided` lines with source = sync (block-sync A-07)
	decideMax uint64         // the highest height of a `decided` line with source = decide
	log       bytes.Buffer   // every record of the node, as the production JSON handler writes it (T-17)
	js        slog.Handler   // the production handler over log
}

func (d *decisions) Enabled(context.Context, slog.Level) bool { return true }
func (d *decisions) WithAttrs(as []slog.Attr) slog.Handler {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.js = d.js.WithAttrs(as)
	return d
}
func (d *decisions) WithGroup(g string) slog.Handler {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.js = d.js.WithGroup(g)
	return d
}
func (d *decisions) Handle(ctx context.Context, r slog.Record) error {
	var h uint64
	var round int
	var hash, source string
	d.mu.Lock()
	err := d.js.Handle(ctx, r)
	d.mu.Unlock()
	if err != nil {
		return err
	}
	r.Attrs(func(a slog.Attr) bool {
		if r.Message != "decided" {
			return true
		}
		switch a.Key {
		case "height":
			h = uint64(a.Value.Any().(types.Height))
		case "round":
			round = int(a.Value.Any().(types.Round))
		case "block_hash":
			hash = a.Value.String()
		case "source":
			source = a.Value.String()
		}
		return true
	})
	if r.Message != "decided" {
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.m[h] = hash
	d.rm[h] = round
	switch source {
	case "sync":
		d.nsync++
	case "decide":
		d.decideMax = max(d.decideMax, h)
	}
	return nil
}

// sources gives the number of `decided` lines with source = sync and the highest
// height of a line with source = decide.
func (d *decisions) sources() (nsync int, decideMax uint64) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.nsync, d.decideMax
}

func newDecisions() *decisions {
	d := &decisions{m: map[uint64]string{}, rm: map[uint64]int{}}
	d.js = slog.NewJSONHandler(&d.log, &slog.HandlerOptions{Level: slog.LevelDebug})
	return d
}

func (d *decisions) logText() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.log.String()
}

func (d *decisions) at(h uint64) string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.m[h]
}

// roundAt is the commit round of height h.
func (d *decisions) roundAt(h uint64) int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.rm[h]
}

type testNode struct {
	rt     *Runtime
	dec    *decisions
	cancel context.CancelFunc
	done   chan error
	http   *httptest.Server
}

type cluster struct {
	t     *testing.T
	g     Genesis
	keys  []ed25519.PrivateKey
	nodes [nodes]*testNode

	interval time.Duration            // Config.BlockInterval of the nodes
	dirs     [nodes]string            // the data directory of each node (wal-signguard C-04 (b)); made on first use
	hook     func(i int, cfg *Config) // a test hook that changes the Config of node i before New
}

// dir is the data directory of node i; a restart of node i uses the same one.
func (c *cluster) dir(i int) string {
	if c.dirs[i] == "" {
		c.dirs[i] = c.t.TempDir()
	}
	return c.dirs[i]
}

// newCluster makes the keys and the genesis for addresses that are already known.
func newCluster(t *testing.T, addrs [nodes]string) *cluster {
	c := &cluster{t: t, g: Genesis{ChainID: "test-chain", Timeouts: Timeouts{BaseMS: 1000, DeltaMS: 500}}}
	for i := 0; i < nodes; i++ {
		pub, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		c.keys = append(c.keys, priv)
		c.g.Validators = append(c.g.Validators, GenesisValidator{
			Index: i, PubkeyHex: hex.EncodeToString(pub), P2PAddr: addrs[i], HTTPAddr: "127.0.0.1:0",
		})
	}
	return c
}

// start runs node i on the listener ln. onStart is the start-barrier hook.
func (c *cluster) start(i int, ln net.Listener, onStart func(*Runtime)) {
	dec := newDecisions()
	tn := &testNode{dec: dec, done: make(chan error, 1)}
	cfg := Config{
		Genesis: c.g, Self: types.ValidatorIndex(i), Key: c.keys[i], Listener: ln, Log: slog.New(dec), BlockInterval: c.interval,
		DataDir: c.dir(i),
		OnStart: func() {
			if onStart != nil {
				onStart(tn.rt)
			}
		},
	}
	if c.hook != nil {
		c.hook(i, &cfg)
	}
	rt, err := New(cfg)
	if err != nil {
		c.t.Fatal(err)
	}
	tn.rt = rt
	tn.http = httptest.NewServer(api.Handler(rt))
	ctx, cancel := context.WithCancel(context.Background())
	tn.cancel = cancel
	go func() { tn.done <- rt.Run(ctx) }()
	c.nodes[i] = tn
	c.t.Cleanup(func() {
		cancel()
		tn.http.Close()
		if err := <-tn.done; err != nil {
			c.t.Errorf("node %d stopped with an error: %v", i, err)
		}
	})
}

func (c *cluster) diag() string {
	s := ""
	for i, n := range c.nodes {
		if n == nil {
			s += fmt.Sprintf("\n  node %d: not started", i)
			continue
		}
		s += fmt.Sprintf("\n  node %d: %+v", i, n.rt.Diag())
	}
	return s
}

// waitFor polls cond until it holds. It fails the test after the limit.
func (c *cluster) waitFor(what string, cond func() bool) {
	c.t.Helper()
	deadline := time.Now().Add(waitLimit)
	for !cond() {
		if time.Now().After(deadline) {
			c.t.Fatalf("timeout (%v) waiting for %s%s", waitLimit, what, c.diag())
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func (c *cluster) allAtLeast(h uint64) bool {
	for _, n := range c.nodes {
		if n == nil || n.rt.Diag().Height < h {
			return false
		}
	}
	return true
}

// agree checks that all nodes decided the same block at each height 1..h.
func (c *cluster) agree(h uint64) {
	c.t.Helper()
	for k := uint64(1); k <= h; k++ {
		want := c.nodes[0].dec.at(k)
		if want == "" {
			c.t.Fatalf("node 0 has no decision at height %d", k)
		}
		for i, n := range c.nodes {
			if got := n.dec.at(k); got != want {
				c.t.Fatalf("height %d: node %d decided %q, node 0 decided %q", k, i, got, want)
			}
		}
	}
}

// status reads GET /status of node i.
func (c *cluster) status(i int) api.Status {
	c.t.Helper()
	resp, err := http.Get(c.nodes[i].http.URL + "/status")
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	var st api.Status
	if err := json.NewDecoder(resp.Body).Decode(&st); err != nil || resp.StatusCode != http.StatusOK {
		c.t.Fatalf("GET /status: %d, %v", resp.StatusCode, err)
	}
	return st
}

func listen(t *testing.T, addr string) net.Listener {
	t.Helper()
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	return ln
}

// AC-17 case (a): all links come up; while the nodes run, several goroutines
// call GET /status on each node. Run under -race.
func TestInProcessCluster(t *testing.T) {
	var lns [nodes]net.Listener
	var addrs [nodes]string
	for i := range lns {
		lns[i] = listen(t, "127.0.0.1:0")
		addrs[i] = lns[i].Addr().String()
	}
	c := newCluster(t, addrs)
	for i := range lns {
		c.start(i, lns[i], nil)
	}

	stop := make(chan struct{})
	var wg sync.WaitGroup
	var calls, bad atomic.Int64
	var firstBad atomic.Value
	for _, n := range c.nodes {
		for k := 0; k < 3; k++ {
			wg.Add(1)
			go func(url string) {
				defer wg.Done()
				for {
					select {
					case <-stop:
						return
					default:
					}
					resp, err := http.Get(url + "/status")
					if err != nil {
						bad.Add(1)
						firstBad.CompareAndSwap(nil, err.Error())
						continue
					}
					var st api.Status
					err = json.NewDecoder(resp.Body).Decode(&st)
					resp.Body.Close()
					calls.Add(1)
					if resp.StatusCode != http.StatusOK || err != nil {
						bad.Add(1)
						firstBad.CompareAndSwap(nil, fmt.Sprintf("status %d, decode error %v", resp.StatusCode, err))
					}
				}
			}(n.http.URL)
		}
	}
	c.waitFor("every node at height 3", func() bool { return c.allAtLeast(3) })
	close(stop)
	wg.Wait()
	c.agree(3)
	// WS-R1-07: after a commit, last_block_hash is the block hash of the
	// `decided` event at the status height (the event is logged before the
	// snapshot is published, so the height of a status has its event).
	for i := range c.nodes {
		st := c.status(i)
		if st.Height < 1 || st.LastBlockHash != c.nodes[i].dec.at(st.Height) {
			t.Errorf("node %d: height %d last_block_hash %s, decided %q", i, st.Height, st.LastBlockHash, c.nodes[i].dec.at(st.Height))
		}
	}
	// WS-R1-10, WS-R2-04 (T-17): no log record, as the production JSON handler
	// writes it, contains the key seed or the private key in any usual form.
	for i, n := range c.nodes {
		text := n.dec.logText()
		if text == "" {
			t.Errorf("node %d: no log records, the key scan checks nothing", i)
		}
		for what, secret := range map[string][]byte{"seed": c.keys[i].Seed(), "private key": c.keys[i]} {
			forms := map[string]string{
				"hex":           hex.EncodeToString(secret),
				"base64":        base64.StdEncoding.EncodeToString(secret),
				"base64-raw":    base64.RawStdEncoding.EncodeToString(secret),
				"base64-url":    base64.URLEncoding.EncodeToString(secret),
				"base64-rawurl": base64.RawURLEncoding.EncodeToString(secret),
				"raw bytes":     string(secret),
			}
			for form, needle := range forms {
				if strings.Contains(text, needle) {
					t.Errorf("node %d: the log contains the %s in %s form", i, what, form)
				}
			}
		}
	}
	if bad.Load() != 0 || calls.Load() == 0 {
		t.Fatalf("GET /status: %d calls, %d not 200 (first: %v)", calls.Load(), bad.Load(), firstBad.Load())
	}
}

// AC-12 (a) (block-sync R-09, A-05; it replaces TestStartBarrier, C-04 (a)): one
// runtime of a 4-validator genesis, and no peer runs (the three peer ports are
// not bound, so each dial is refused). node.Start is called within 1 s: the
// OnStart hook shows it. The HTTP status cannot tell this at height 0, so the
// WS-R1-07 check stays: at height 0 last_block_hash is the genesis hash.
func TestAC12a_NodeStartsWithNoPeerRunning(t *testing.T) {
	var lns [nodes]net.Listener
	var addrs [nodes]string
	for i := range lns {
		lns[i] = listen(t, "127.0.0.1:0")
		addrs[i] = lns[i].Addr().String()
	}
	for i := 1; i < nodes; i++ {
		lns[i].Close() // nobody listens on the address of a peer
	}
	c := newCluster(t, addrs)
	began := time.Now()
	startedAt := make(chan time.Duration, 1)
	c.start(0, lns[0], func(*Runtime) { startedAt <- time.Since(began) })
	select {
	case d := <-startedAt:
		if d > time.Second {
			t.Errorf("node.Start after %v with no peer running, want within 1 s", d)
		}
		t.Logf("node.Start after %v", d)
	case <-time.After(time.Second):
		t.Fatalf("node.Start not called within 1 s with no peer running%s", c.diag())
	}
	c.waitFor("the runtime shows the start", func() bool { return c.nodes[0].rt.Diag().Started })
	if d := c.nodes[0].rt.Diag(); d.Up != 0 || d.Height != 0 {
		t.Errorf("diag %+v, want no connection up and height 0", d)
	}
	gh, err := c.g.Hash()
	if err != nil {
		t.Fatal(err)
	}
	// WS-R1-07: at height 0 last_block_hash is the genesis hash.
	if st := c.status(0); st.Height != 0 || st.LastBlockHash != hex.EncodeToString(gh[:]) {
		t.Errorf("status at height 0: %+v, genesis hash %x", st, gh)
	}
}

// BlockInterval: a node pauses after each commit, so that three heights need
// at least two pauses. (A lower bound cannot be flaky.)
func TestBlockInterval(t *testing.T) {
	var lns [nodes]net.Listener
	var addrs [nodes]string
	for i := range lns {
		lns[i] = listen(t, "127.0.0.1:0")
		addrs[i] = lns[i].Addr().String()
	}
	c := newCluster(t, addrs)
	c.interval = 150 * time.Millisecond
	begin := time.Now()
	for i := range lns {
		c.start(i, lns[i], nil)
	}
	c.waitFor("every node at height 3", func() bool { return c.allAtLeast(3) })
	c.agree(3)
	if took := time.Since(begin); took < 2*c.interval {
		t.Fatalf("height 3 after %v, want at least %v", took, 2*c.interval)
	}
}

// AC-16 (R-12, A-07): the pause after a commit does not break rounds. With no
// fault and the timeouts of the genesis (base 1000 ms, delta 500 ms), each of
// the heights 1..5 is decided in round 0, with the pause (a) and without it
// (b, the control: without the pause a node can fall behind, RISK-21, so only 3
// nodes must reach height 5).
func TestAC16_BlockIntervalKeepsRoundZero(t *testing.T) {
	const target, limit = 5, 60 * time.Second
	for _, tc := range []struct {
		name     string
		interval time.Duration
		reach    int
	}{{"a_pause_1s", time.Second, nodes}, {"b_control_no_pause", 0, 3}} {
		t.Run(tc.name, func(t *testing.T) {
			var lns [nodes]net.Listener
			var addrs [nodes]string
			for i := range lns {
				lns[i] = listen(t, "127.0.0.1:0")
				addrs[i] = lns[i].Addr().String()
			}
			c := newCluster(t, addrs)
			c.interval = tc.interval
			for i := range lns {
				c.start(i, lns[i], nil)
			}
			reached := func() int {
				n := 0
				for _, tn := range c.nodes {
					if tn.dec.at(target) != "" {
						n++
					}
				}
				return n
			}
			deadline := time.Now().Add(limit)
			for reached() < tc.reach {
				if time.Now().After(deadline) {
					t.Fatalf("only %d nodes reach height %d within %v, want %d%s", reached(), target, limit, tc.reach, c.diag())
				}
				time.Sleep(10 * time.Millisecond)
			}
			for h := uint64(1); h <= target; h++ {
				var hash string
				var rounds []int
				for i, tn := range c.nodes {
					got := tn.dec.at(h)
					if got == "" {
						continue
					}
					if hash == "" {
						hash = got
					} else if got != hash {
						t.Errorf("height %d: node %d decided a different block", h, i)
					}
					rounds = append(rounds, tn.dec.roundAt(h))
					if r := tn.dec.roundAt(h); r != 0 {
						t.Errorf("height %d: node %d decided in round %d, want 0", h, i, r)
					}
				}
				t.Logf("height %d: commit rounds %v", h, rounds)
			}
		})
	}
}
