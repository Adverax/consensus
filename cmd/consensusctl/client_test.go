package main

// Tests of the client commands put, get, status and evidence list (task
// client-api, AC-10; R-09, A-08). The servers here give fixed bodies in the C6
// and C7 forms; the Evidence objects are built from the test keys of the
// evidence tests in this package.

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/api"
	"github.com/adverax/consensus/internal/evidence"
	"github.com/adverax/consensus/internal/types"
)

// fixedServer gives fixed bodies and records each request.
type fixedServer struct {
	*httptest.Server
	mu   sync.Mutex
	reqs []string // "METHOD path content-type body"
}

func (s *fixedServer) requests() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.reqs...)
}

func newFixedServer(tb testing.TB, h http.HandlerFunc) *fixedServer {
	tb.Helper()
	s := &fixedServer{}
	s.Server = httptest.NewUnstartedServer(nil)
	s.Server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		r.Body = io.NopCloser(bytes.NewReader(body)) // the handler reads the body again
		s.mu.Lock()
		s.reqs = append(s.reqs, fmt.Sprintf("%s %s %s %s", r.Method, r.URL.EscapedPath(), r.Header.Get("Content-Type"), body))
		s.mu.Unlock()
		h(w, r)
	})
	s.Server.Start()
	tb.Cleanup(s.Server.Close)
	return s
}

func addrOf(s *httptest.Server) string { return s.Listener.Addr().String() }

// evidenceBody is a GET /evidence body with two Evidence objects (C7 r19).
func evidenceBody(tb testing.TB) string {
	g := good(tb)
	pv := g
	pv.kind, pv.a, pv.b = "proposal", propMsg(tb, 2, 7, 3, types.NoRound, "x"), propMsg(tb, 2, 7, 3, types.NoRound, "y")
	return "[" + g.String() + "," + pv.String() + "]\n"
}

const statusBody = `{"validator_index":0,"height":7,"last_block_hash":"00","state_hash":"11"}` + "\n"

const txHashBody = `{"tx_hash":"0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"}` + "\n"

// fakeSource is the api.Source behind fixedAnswers: fixed values, no node.
type fakeSource struct{ ev []evidence.Evidence }

func (f fakeSource) Status(context.Context) (api.Status, error) {
	return api.Status{ValidatorIndex: 0, Height: 7, LastBlockHash: "00", StateHash: "11"}, nil
}
func (f fakeSource) Evidence(context.Context) ([]evidence.Evidence, error) { return f.ev, nil }
func (f fakeSource) SubmitTx(context.Context, []byte) (types.Hash, error) {
	var h types.Hash
	b, _ := hex.DecodeString(strings.TrimSuffix(strings.Split(txHashBody, `"`)[3], "\n"))
	copy(h[:], b)
	return h, nil
}
func (f fakeSource) Query(_ context.Context, key []byte) ([]byte, bool, types.Height, error) {
	if string(key) == "a" {
		return []byte("1"), true, 7, nil
	}
	return nil, false, 7, nil
}

// fixedAnswers is a test server with the real api.Handler over a fake source
// (AC-10 (a)); it records each request.
func fixedAnswers(tb testing.TB) *fixedServer {
	var raw []json.RawMessage
	if err := json.Unmarshal([]byte(evidenceBody(tb)), &raw); err != nil {
		tb.Fatal(err)
	}
	var list []evidence.Evidence
	for _, r := range raw {
		e, err := evidence.Decode(r)
		if err != nil {
			tb.Fatal(err)
		}
		list = append(list, e)
	}
	return newFixedServer(tb, api.Handler(fakeSource{ev: list}).ServeHTTP)
}

// AC-10 (a): a success answer gives its body on one line, nothing on stderr, exit 0.
func TestAC10_Success(t *testing.T) {
	srv := fixedAnswers(t)
	a := addrOf(srv.Server)
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"put", "--addr", a, "a", "1"}, txHashBody},
		{[]string{"get", "--addr", a, "a"}, `{"key":"a","value":"1","height":7}` + "\n"},
		{[]string{"status", "--addr", a}, statusBody},
		{[]string{"evidence", "list", "--addr", a}, evidenceBody(t)},
	} {
		code, out, errs := exec3(c.args...)
		if code != 0 || out != c.want || errs != "" || strings.Count(out, "\n") != 1 {
			t.Errorf("%v: exit %d, stdout %q, stderr %q", c.args, code, out, errs)
		}
	}
	want := []string{
		`POST /tx application/json {"key":"a","value":"1"}`,
		"GET /kv/a  ", "GET /status  ", "GET /evidence  ",
	}
	got := srv.requests()
	if len(got) != len(want) {
		t.Fatalf("requests %q", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("request %d: %q, want %q", i, got[i], want[i])
		}
	}
}

// The key is escaped in the path of get (A-08).
func TestAC10_GetEscapesKey(t *testing.T) {
	srv := fixedAnswers(t)
	exec3("get", "--addr", addrOf(srv.Server), "a/b c")
	if got := srv.requests(); len(got) != 1 || got[0] != "GET /kv/a%2Fb%20c  " {
		t.Errorf("requests %q", got)
	}
}

// AC-10 (b): an error answer gives one stderr line and exit 1.
func TestAC10_ErrorAnswers(t *testing.T) {
	for _, c := range []struct {
		args   []string
		status int
		detail string
	}{
		{[]string{"put", "a", "1"}, 409, "the transaction is already committed"},
		{[]string{"put", "a", "1"}, 400, "the key is not valid"},
		{[]string{"put", "a", "1"}, 503, "the pool is full"},
		{[]string{"get", "a"}, 404, "the key is not in the state"},
		{[]string{"get", "a"}, 400, "the key is not valid"},
		{[]string{"get", "a"}, 422, "the value is not valid UTF-8"},
		{[]string{"status"}, 503, "status is not available"},
		{[]string{"evidence", "list"}, 503, "evidence is not available"},
	} {
		srv := newFixedServer(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/problem+json")
			w.WriteHeader(c.status)
			json.NewEncoder(w).Encode(map[string]any{"type": "about:blank", "title": http.StatusText(c.status), "status": c.status, "detail": c.detail})
		})
		args := append([]string{c.args[0]}, "--addr", addrOf(srv.Server))
		args = append(args, c.args[1:]...)
		if c.args[0] == "evidence" {
			args = []string{"evidence", "list", "--addr", addrOf(srv.Server)}
		}
		code, out, errs := exec3(args...)
		want := fmt.Sprintf("%d %s: %s\n", c.status, http.StatusText(c.status), c.detail)
		if code != 1 || out != "" || errs != want {
			t.Errorf("%v %d: exit %d, stdout %q, stderr %q, want stderr %q", c.args, c.status, code, out, errs, want)
		}
	}
}

// AC-10 (c): a closed port gives exit 1 within 11 s.
func TestAC10_ConnectionError(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()
	start := time.Now()
	for _, args := range [][]string{{"put", "--addr", addr, "a", "1"}, {"get", "--addr", addr, "a"}, {"status", "--addr", addr}, {"evidence", "list", "--addr", addr}} {
		if code, out, errs := exec3(args...); code != 1 || out != "" || errs == "" {
			t.Errorf("%v: exit %d, stdout %q, stderr %q", args, code, out, errs)
		}
	}
	if d := time.Since(start); d > 11*time.Second {
		t.Errorf("took %v", d)
	}
}

// AC-10 (d): a usage error gives exit 2, the usage text and no request.
func TestAC10_Usage(t *testing.T) {
	srv := fixedAnswers(t)
	a := addrOf(srv.Server)
	for _, args := range [][]string{
		{"put", "a"},
		{"get"},
		{"put", "--addr", a, "a", "1", "extra"},
		{"status", "--addr", a, "extra"},
		{"evidence", "list", "--addr", a, "extra"},
		{"put", "--addr"},
		{"put", "--addr", a, "a", "\xff"},
		{"put", "--addr", a, "\xff", "1"},
		{"get", "--addr", a, "a", "b"},
		{"status", "--nope"},
	} {
		code, out, errs := exec3(args...)
		if code != 2 || out != "" || !strings.Contains(errs, "usage: consensusctl") {
			t.Errorf("%q: exit %d, stdout %q, stderr %q", args, code, out, errs)
		}
	}
	if got := srv.requests(); len(got) != 0 {
		t.Errorf("requests %q, want none", got)
	}
	_, _, errs := exec3()
	for _, w := range []string{"keygen", "evidence verify", "put", "get", "status", "evidence list", "load"} {
		if !strings.Contains(errs, "consensusctl "+w) {
			t.Errorf("usage text has no %q: %q", w, errs)
		}
	}
}

// AC-10 (e): each element of the evidence list, written to a file, passes evidence verify.
func TestAC10_EvidenceListVerifies(t *testing.T) {
	srv := fixedAnswers(t)
	code, out, errs := exec3("evidence", "list", "--addr", addrOf(srv.Server))
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errs)
	}
	var elems []json.RawMessage
	if err := json.Unmarshal([]byte(out), &elems); err != nil || len(elems) != 2 {
		t.Fatalf("output %q: %v", out, err)
	}
	dir := t.TempDir()
	gen := writeGenesis(t, dir)
	for i, e := range elems {
		p := filepath.Join(dir, fmt.Sprintf("list%d.json", i))
		if err := os.WriteFile(p, e, 0o600); err != nil {
			t.Fatal(err)
		}
		if code, out, errs := exec3("evidence", "verify", "--genesis", gen, p); code != 0 {
			t.Errorf("element %d: exit %d, stdout %q, stderr %q", i, code, out, errs)
		}
	}
}

// AC-10 (f): with no --addr the command uses 127.0.0.1:27000.
func TestAC10_DefaultAddress(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:27000")
	if err != nil {
		t.Skipf("(f) skipped: port 27000 is busy: %v", err)
	}
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, statusBody) }))
	srv.Listener.Close()
	srv.Listener = l
	srv.Start()
	defer srv.Close()
	if code, out, errs := exec3("status"); code != 0 || out != statusBody || errs != "" {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out, errs)
	}
}
