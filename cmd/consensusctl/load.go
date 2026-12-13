package main

import (
	"crypto/rand"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// The load generator (task client-api, A-09, NFR-10). It sends distinct
// transactions at a set rate to the given nodes, finds the commit of each
// accepted transaction by reading the key at the accepting node, and prints
// the counts, the committed transactions per second and the mean time to commit.

const (
	loadInFlight = 8                      // requests of the generator in flight, submissions included
	loadRound    = 100 * time.Millisecond // period of the status reads
	loadMaxTime  = 10 * time.Minute
)

var defaultLoadAddrs = "127.0.0.1:27000,127.0.0.1:27001,127.0.0.1:27002,127.0.0.1:27003"

// loadKey is an accepted transaction that waits for its commit.
type loadKey struct {
	addr       int
	key, value string
	acceptedAt time.Time
	ref        uint64 // the height of the node that the next read must exceed
	hasRef     bool
	done       bool
}

type loader struct {
	hc    *http.Client
	addrs []string
	sem   chan struct{}

	mu                                  sync.Mutex
	height                              []uint64
	haveHeight                          []bool
	pending                             []*loadKey
	submitted, accepted, rejected, comm int
	sumCommit                           time.Duration
	lastCommit                          time.Time
	submitDone                          bool
	waitUntil                           time.Time
	t0                                  time.Time
	submitSeeded                        []bool // used by the submit loop only
}

func loadCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("load", flag.ContinueOnError)
	fs.SetOutput(stderr)
	addrList := fs.String("addr", defaultLoadAddrs, "node HTTP addresses, separated by commas")
	rate := fs.Int("rate", 20, "transactions per second (1..1000)")
	duration := fs.Duration("duration", 10*time.Second, "time of the submissions")
	wait := fs.Duration("wait", 30*time.Second, "time to wait for commits after the last submission")
	if err := fs.Parse(args); err != nil {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	addrs := strings.Split(*addrList, ",")
	ok := fs.NArg() == 0 && *rate >= 1 && *rate <= 1000 &&
		*duration > 0 && *duration <= loadMaxTime && *wait > 0 && *wait <= loadMaxTime
	for _, a := range addrs {
		ok = ok && a != ""
	}
	if !ok {
		fmt.Fprintln(stderr, usage)
		return 2
	}

	l := &loader{
		hc: newHTTPClient(), addrs: addrs, sem: make(chan struct{}, loadInFlight),
		height: make([]uint64, len(addrs)), haveHeight: make([]bool, len(addrs)), submitSeeded: make([]bool, len(addrs)),
	}
	defer l.hc.CloseIdleConnections()
	var prefix [4]byte
	if _, err := rand.Read(prefix[:]); err != nil {
		fmt.Fprintln(stderr, "load:", err)
		return 1
	}

	go l.submit(fmt.Sprintf("load-%x", prefix), *rate, *duration, *wait)
	// The poll rounds run until each accepted transaction is committed or the wait ends.
	for tick := time.NewTicker(loadRound); ; <-tick.C {
		l.round()
		l.mu.Lock()
		fin := l.submitDone && (l.accepted == l.comm || !time.Now().Before(l.waitUntil))
		l.mu.Unlock()
		if fin {
			tick.Stop()
			break
		}
	}

	l.mu.Lock()
	defer l.mu.Unlock()
	end := time.Now()
	if l.comm > 0 {
		end = l.lastCommit
	}
	dur, tps, mean := 0.0, 0.0, 0
	if !l.t0.IsZero() {
		dur = end.Sub(l.t0).Seconds()
	}
	if dur > 0 {
		tps = float64(l.comm) / dur
	}
	if l.comm > 0 {
		mean = int(math.Round(float64(l.sumCommit.Milliseconds()) / float64(l.comm)))
	}
	fmt.Fprintf(stdout, "load: submitted=%d accepted=%d rejected=%d committed=%d duration_s=%.2f tps=%.2f mean_commit_ms=%d\n",
		l.submitted, l.accepted, l.rejected, l.comm, dur, tps, mean)
	if l.accepted == 0 || l.comm != l.accepted {
		return 1
	}
	return 0
}

// acquire takes one of the request slots; the caller calls release.
func (l *loader) acquire() { l.sem <- struct{}{} }
func (l *loader) release() { <-l.sem }

// readHeight reads GET /status of an address and keeps the height.
func (l *loader) readHeight(a int) {
	l.acquire()
	code, data, err := call(l.hc, http.MethodGet, l.addrs[a], "/status", nil)
	l.release()
	var st struct {
		Height uint64 `json:"height"`
	}
	if err != nil || code != http.StatusOK || json.Unmarshal(data, &st) != nil {
		return
	}
	l.mu.Lock()
	l.height[a], l.haveHeight[a] = st.Height, true
	l.mu.Unlock()
}

// submit sends the transactions: one every 1/rate s, none after duration.
func (l *loader) submit(prefix string, rate int, duration, wait time.Duration) {
	var wg sync.WaitGroup
	interval := time.Second / time.Duration(rate)
	for i := 0; ; i++ {
		a := i % len(l.addrs)
		if !l.submitSeeded[a] { // a height before the first submission to the address
			l.submitSeeded[a] = true
			l.readHeight(a)
		}
		if i == 0 {
			l.mu.Lock()
			l.t0 = time.Now()
			l.mu.Unlock()
		}
		if d := time.Until(l.t0.Add(time.Duration(i) * interval)); d > 0 {
			time.Sleep(d)
		}
		l.acquire() // a held submission waits here
		if time.Since(l.t0) >= duration {
			l.release()
			break
		}
		k := &loadKey{addr: a, key: prefix + "-" + strconv.Itoa(i), value: strconv.Itoa(i)}
		l.mu.Lock()
		l.submitted++
		k.ref, k.hasRef = l.height[a], l.haveHeight[a]
		l.mu.Unlock()
		wg.Add(1)
		go func() {
			defer wg.Done()
			body, _ := json.Marshal(map[string]string{"key": k.key, "value": k.value})
			code, _, err := call(l.hc, http.MethodPost, l.addrs[k.addr], "/tx", body)
			at := time.Now()
			l.release()
			l.mu.Lock()
			defer l.mu.Unlock()
			switch {
			case err != nil:
			case code == http.StatusAccepted:
				k.acceptedAt = at
				l.accepted++
				l.pending = append(l.pending, k)
			default:
				l.rejected++
			}
		}()
	}
	wg.Wait()
	l.mu.Lock()
	l.submitDone, l.waitUntil = true, time.Now().Add(wait)
	l.mu.Unlock()
}

// round reads the status of each address and then, for each pending key whose
// node has a greater height than at the last look, the key.
func (l *loader) round() {
	var wg sync.WaitGroup
	for a := range l.addrs {
		wg.Add(1)
		go func() { defer wg.Done(); l.readHeight(a) }()
	}
	wg.Wait()
	var todo []*loadKey
	l.mu.Lock()
	live := l.pending[:0]
	for _, k := range l.pending {
		if k.done {
			continue
		}
		live = append(live, k)
		h := l.height[k.addr]
		switch {
		case !l.haveHeight[k.addr]:
		case !k.hasRef:
			k.ref, k.hasRef = h, true
		case h > k.ref:
			k.ref = h
			todo = append(todo, k)
		}
	}
	l.pending = live
	l.mu.Unlock()
	for _, k := range todo {
		wg.Add(1)
		go func() { defer wg.Done(); l.readKey(k) }()
	}
	wg.Wait()
}

// readKey reads a key at its accepting node; the first answer with the value is the commit.
func (l *loader) readKey(k *loadKey) {
	l.acquire()
	code, data, err := call(l.hc, http.MethodGet, l.addrs[k.addr], "/kv/"+url.PathEscape(k.key), nil)
	l.release()
	obs := time.Now()
	var kv struct {
		Value string `json:"value"`
	}
	if err != nil || code != http.StatusOK || json.Unmarshal(data, &kv) != nil || kv.Value != k.value {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	k.done = true
	l.comm++
	l.sumCommit += obs.Sub(k.acceptedAt)
	if obs.After(l.lastCommit) {
		l.lastCommit = obs
	}
}
