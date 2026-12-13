package main

// Tests of "consensusctl load" (task client-api, AC-11 (a)-(d), (f1), (f2);
// R-10, A-09). The test server accepts each POST /tx and gives a key D after
// its 202; its height follows a function of the time.

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type loadServer struct {
	*httptest.Server
	d         time.Duration // a key is readable D after its 202 (404 before)
	hold      time.Duration // each answer is held this long
	failEvery int           // each n-th POST /tx gives 503 (0: never)
	hidden    string        // the key that is never readable ("first": the first accepted key)
	height    func(sinceFirst time.Duration, started bool) uint64

	inflight, maxInflight atomic.Int32

	mu       sync.Mutex
	first    time.Time
	posts    int
	rejected int
	keys     []string          // accepted keys in order
	values   map[string]string // key -> value
	at       map[string]time.Time
	postAt   []time.Duration // arrival of each POST since the first one
	kvAt     []time.Duration // arrival of each GET /kv since the first POST
	requests int
}

func newLoadServer(tb testing.TB, ls *loadServer) *loadServer {
	tb.Helper()
	ls.values, ls.at = map[string]string{}, map[string]time.Time{}
	if ls.height == nil {
		created := time.Now()
		ls.height = func(time.Duration, bool) uint64 { return uint64(time.Since(created) / (50 * time.Millisecond)) }
	}
	ls.Server = httptest.NewServer(http.HandlerFunc(ls.serve))
	tb.Cleanup(ls.Server.Close)
	return ls
}

func (s *loadServer) problem(w http.ResponseWriter, code int) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(code)
	fmt.Fprintf(w, `{"type":"about:blank","title":%q,"status":%d,"detail":"test"}`, http.StatusText(code), code)
}

func (s *loadServer) serve(w http.ResponseWriter, r *http.Request) {
	n := s.inflight.Add(1)
	defer s.inflight.Add(-1)
	for {
		m := s.maxInflight.Load()
		if n <= m || s.maxInflight.CompareAndSwap(m, n) {
			break
		}
	}
	now := time.Now()
	s.mu.Lock()
	s.requests++
	var since time.Duration
	started := !s.first.IsZero()
	if started {
		since = now.Sub(s.first)
	}
	switch {
	case r.Method == "POST" && r.URL.Path == "/tx":
		if !started {
			s.first, since = now, 0
		}
		s.posts++
		s.postAt = append(s.postAt, since)
	case strings.HasPrefix(r.URL.Path, "/kv/"):
		s.kvAt = append(s.kvAt, since)
	}
	s.mu.Unlock()
	if s.hold > 0 {
		time.Sleep(s.hold)
	}
	switch {
	case r.Method == "POST" && r.URL.Path == "/tx":
		var body struct{ Key, Value string }
		data, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(data, &body); err != nil {
			s.problem(w, 400)
			return
		}
		s.mu.Lock()
		if s.failEvery > 0 && s.posts%s.failEvery == 0 {
			s.rejected++
			s.mu.Unlock()
			s.problem(w, 503)
			return
		}
		s.keys = append(s.keys, body.Key)
		s.values[body.Key], s.at[body.Key] = body.Value, time.Now()
		s.mu.Unlock()
		w.WriteHeader(202)
		fmt.Fprint(w, txHashBody)
	case r.URL.Path == "/status":
		fmt.Fprintf(w, `{"validator_index":0,"height":%d,"last_block_hash":"00","state_hash":"11"}`+"\n", s.height(since, started))
	case strings.HasPrefix(r.URL.Path, "/kv/"):
		key := strings.TrimPrefix(r.URL.Path, "/kv/")
		s.mu.Lock()
		v, ok := s.values[key]
		readable := ok && time.Since(s.at[key]) >= s.d && !(s.hidden == "first" && key == s.keys[0])
		s.mu.Unlock()
		if !readable {
			s.problem(w, 404)
			return
		}
		fmt.Fprintf(w, `{"key":%q,"value":%q,"height":%d}`+"\n", key, v, s.height(since, started))
	default:
		s.problem(w, 404)
	}
}

var summaryRE = regexp.MustCompile(`^load: submitted=(\d+) accepted=(\d+) rejected=(\d+) committed=(\d+) duration_s=(\d+\.\d\d) tps=(\d+\.\d\d) mean_commit_ms=(\d+)$`)

type summary struct {
	submitted, accepted, rejected, committed int
	duration, tps                            float64
	meanMS                                   int
}

func runLoad(t *testing.T, args ...string) (code int, s summary, stderr string) {
	t.Helper()
	code, out, errs := exec3(append([]string{"load"}, args...)...)
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	m := summaryRE.FindStringSubmatch(lines[len(lines)-1])
	if m == nil {
		t.Fatalf("last stdout line %q does not have the A-09 form (stderr %q)", lines[len(lines)-1], errs)
	}
	n := func(i int) int { v, _ := strconv.Atoi(m[i]); return v }
	f := func(i int) float64 { v, _ := strconv.ParseFloat(m[i], 64); return v }
	return code, summary{n(1), n(2), n(3), n(4), f(5), f(6), n(7)}, errs
}

var loadKeyRE = regexp.MustCompile(`^load-[0-9a-f]{8}-[0-9]+$`)

func checkKeys(t *testing.T, s *loadServer) {
	t.Helper()
	seen := map[string]bool{}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, k := range s.keys {
		if seen[k] || !loadKeyRE.MatchString(k) {
			t.Errorf("key %q is repeated or not in the form", k)
		}
		seen[k] = true
		if i := k[strings.LastIndex(k, "-")+1:]; s.values[k] != i {
			t.Errorf("key %q has value %q, want %q", k, s.values[k], i)
		}
	}
}

// AC-11 (a): rate, counts, mean time to commit, duration, tps and the in-flight bound.
func TestAC11_Rate(t *testing.T) {
	s := newLoadServer(t, &loadServer{d: 300 * time.Millisecond})
	code, r, errs := runLoad(t, "--addr", addrOf(s.Server), "--rate", "20", "--duration", "3s", "--wait", "5s")
	if code != 0 || errs != "" {
		t.Fatalf("exit %d, stderr %q", code, errs)
	}
	if r.submitted < 55 || r.submitted > 65 || r.accepted != r.submitted || r.committed != r.submitted || r.rejected != 0 {
		t.Errorf("counts %+v", r)
	}
	if r.meanMS < 290 || r.meanMS > 450 {
		t.Errorf("mean_commit_ms %d", r.meanMS)
	}
	if r.duration < 3.0 || r.duration > 4.5 {
		t.Errorf("duration_s %v", r.duration)
	}
	if math.Abs(r.tps-float64(r.committed)/r.duration) > 0.05 {
		t.Errorf("tps %v, committed %d, duration_s %v", r.tps, r.committed, r.duration)
	}
	if m := s.maxInflight.Load(); m > 8 {
		t.Errorf("%d requests in flight", m)
	}
	checkKeys(t, s)
}

// AC-11 (b): a key that never becomes readable gives exit 1 after the wait.
func TestAC11_NotCommitted(t *testing.T) {
	s := newLoadServer(t, &loadServer{d: 100 * time.Millisecond, hidden: "first"})
	start := time.Now()
	code, r, _ := runLoad(t, "--addr", addrOf(s.Server), "--rate", "10", "--duration", "1s", "--wait", "2s")
	if code != 1 || r.accepted == 0 || r.committed != r.accepted-1 {
		t.Errorf("exit %d, counts %+v", code, r)
	}
	if time.Since(start) < 3*time.Second {
		t.Errorf("the run ended before the wait: %v", time.Since(start))
	}
}

// AC-11 (c): 503 answers are counted as rejected; the accepted ones commit.
func TestAC11_Rejected(t *testing.T) {
	s := newLoadServer(t, &loadServer{d: 100 * time.Millisecond, failEvery: 5})
	code, r, _ := runLoad(t, "--addr", addrOf(s.Server), "--rate", "20", "--duration", "2s", "--wait", "5s")
	s.mu.Lock()
	rej := s.rejected
	s.mu.Unlock()
	if code != 0 || rej == 0 || r.rejected != rej || r.submitted != r.accepted+r.rejected || r.committed != r.accepted {
		t.Errorf("exit %d, counts %+v, server rejected %d", code, r, rej)
	}
}

// AC-11 (d): a usage error gives exit 2 and no request.
func TestAC11_Usage(t *testing.T) {
	s := newLoadServer(t, &loadServer{})
	a := addrOf(s.Server)
	for _, args := range [][]string{
		{"--rate", "0"}, {"--rate", "1001"}, {"--duration", "0s"}, {"--duration", "11m"},
		{"--wait", "0s"}, {"--wait", "11m"}, {"--nope"}, {"--rate", "x"}, {"extra"}, {"--addr", ""}, {"--addr", a + ","},
	} {
		code, out, errs := exec3(append([]string{"load", "--addr", a}, args...)...)
		if code != 2 || out != "" || !strings.Contains(errs, "usage: consensusctl") {
			t.Errorf("%q: exit %d, stdout %q, stderr %q", args, code, out, errs)
		}
	}
	if code, _, _ := exec3("load", "--addr", "", "--rate", "1"); code != 2 {
		t.Errorf("empty address: exit %d", code)
	}
	if s.requests != 0 {
		t.Errorf("%d requests, want none", s.requests)
	}
}

// AC-11 (f1): a slow server: at most 8 requests in flight and no submission after the duration.
func TestAC11_HeldAnswers(t *testing.T) {
	s := newLoadServer(t, &loadServer{hold: 200 * time.Millisecond})
	code, r, errs := runLoad(t, "--addr", addrOf(s.Server), "--rate", "100", "--duration", "2s", "--wait", "5s")
	if code != 0 {
		t.Errorf("exit %d, counts %+v, stderr %q", code, r, errs)
	}
	if m := s.maxInflight.Load(); m > 8 {
		t.Errorf("%d requests in flight", m)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, at := range s.postAt {
		if at > 2300*time.Millisecond {
			t.Errorf("a POST arrived %v after the first one", at)
		}
	}
	if r.submitted >= 200 {
		t.Errorf("submitted %d", r.submitted)
	}
}

// AC-11 (f2): no key is read before the height of the node increases.
func TestAC11_ReadsAfterHeightIncrease(t *testing.T) {
	s := newLoadServer(t, &loadServer{d: 300 * time.Millisecond, height: func(since time.Duration, started bool) uint64 {
		if started && since >= 2*time.Second {
			return 6
		}
		return 5
	}})
	code, r, errs := runLoad(t, "--addr", addrOf(s.Server), "--rate", "20", "--duration", "1s", "--wait", "5s")
	if code != 0 || r.accepted == 0 || r.committed != r.accepted {
		t.Errorf("exit %d, counts %+v, stderr %q", code, r, errs)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.kvAt) == 0 {
		t.Fatal("no GET /kv")
	}
	for _, at := range s.kvAt {
		if at < 2*time.Second {
			t.Errorf("GET /kv arrived %v after the first submission", at)
		}
	}
}
