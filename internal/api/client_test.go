package api

// Tests of task client-api for the HTTP API: AC-01 .. AC-06, AC-13 (fuzz) and
// AC-17. The expected transaction bytes are written by hand (0x01 | u16 keyLen |
// key | u32 valueLen | value), the expected hashes are SHA-256 of those bytes;
// neither comes from the code under test.

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/app"
	"github.com/adverax/consensus/internal/evidence"
	"github.com/adverax/consensus/internal/node"
	"github.com/adverax/consensus/internal/types"
)

func handTx(key, value string) []byte {
	b := []byte{1}
	b = binary.BigEndian.AppendUint16(b, uint16(len(key)))
	b = append(b, key...)
	b = binary.BigEndian.AppendUint32(b, uint32(len(value)))
	return append(b, value...)
}

func hashHex(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

// recSource is a source that records each call of SubmitTx and Query.
type recSource struct {
	mu      sync.Mutex
	submits [][]byte
	queries []string
	submit  func(ctx context.Context, tx []byte) (types.Hash, error)
	query   func(ctx context.Context, key string) ([]byte, bool, types.Height, error)
}

func (s *recSource) Status(context.Context) (Status, error) { return Status{}, nil }
func (s *recSource) Evidence(context.Context) ([]evidence.Evidence, error) {
	return nil, nil
}
func (s *recSource) SubmitTx(ctx context.Context, tx []byte) (types.Hash, error) {
	s.mu.Lock()
	s.submits = append(s.submits, append([]byte{}, tx...))
	s.mu.Unlock()
	if s.submit != nil {
		return s.submit(ctx, tx)
	}
	return types.Hash(sha256.Sum256(tx)), nil
}
func (s *recSource) Query(ctx context.Context, key []byte) ([]byte, bool, types.Height, error) {
	s.mu.Lock()
	s.queries = append(s.queries, string(key))
	s.mu.Unlock()
	if s.query != nil {
		return s.query(ctx, string(key))
	}
	return nil, false, 0, nil
}
func (s *recSource) calls() (submits [][]byte, queries []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([][]byte{}, s.submits...), append([]string{}, s.queries...)
}

type answer struct {
	code int
	hdr  http.Header
	body []byte
}

func checkNoCORS(t *testing.T, a answer) {
	t.Helper()
	for k := range a.hdr {
		if strings.HasPrefix(strings.ToLower(k), "access-control-") {
			t.Errorf("answer has the header %s", k)
		}
	}
}

// raw sends the request bytes over a TCP connection to the server at addr and
// reads the answer while it writes (the server can close before it reads all).
func raw(t *testing.T, addr string, req []byte) answer {
	t.Helper()
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(15 * time.Second))
	go func() { conn.Write(req) }()
	br := bufio.NewReader(conn)
	resp, err := http.ReadResponse(br, nil)
	for err == nil && resp.StatusCode == http.StatusContinue { // the interim answer to Expect: 100-continue
		resp, err = http.ReadResponse(br, nil)
	}
	if err != nil {
		t.Fatalf("read answer: %v", err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	a := answer{resp.StatusCode, resp.Header, b}
	checkNoCORS(t, a)
	return a
}

func rawReq(method, path, host string, headers []string, body []byte) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "%s %s HTTP/1.1\r\nHost: %s\r\nConnection: close\r\n", method, path, host)
	for _, h := range headers {
		b.WriteString(h + "\r\n")
	}
	if body != nil {
		fmt.Fprintf(&b, "Content-Length: %d\r\n", len(body))
	}
	b.WriteString("\r\n")
	b.Write(body)
	return b.Bytes()
}

func newTestServer(t *testing.T, src Source) (*httptest.Server, string) {
	t.Helper()
	srv := httptest.NewServer(Handler(src))
	t.Cleanup(srv.Close)
	return srv, srv.Listener.Addr().String()
}

func send(t *testing.T, method, url, ctype string, body []byte) answer {
	t.Helper()
	req, err := http.NewRequest(method, url, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if ctype != "" {
		req.Header.Set("Content-Type", ctype)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	a := answer{resp.StatusCode, resp.Header, b}
	checkNoCORS(t, a)
	return a
}

func jsonEqual(t *testing.T, got []byte, want string) bool {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(got))
	var g, w any
	if err := dec.Decode(&g); err != nil {
		return false
	}
	if _, err := dec.Token(); err != io.EOF {
		return false
	}
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatal(err)
	}
	return reflect.DeepEqual(g, w)
}

// wantProblem checks the problem form (A-04): the media type, exactly the A-04
// members, and the status.
func wantProblem(t *testing.T, what string, a answer, code int, extra ...string) {
	t.Helper()
	if a.code != code {
		t.Errorf("%s: status %d, want %d (body %s)", what, a.code, code, a.body)
		return
	}
	if a.hdr.Get("Content-Type") != "application/problem+json" {
		t.Errorf("%s: Content-Type %q", what, a.hdr.Get("Content-Type"))
	}
	var m map[string]any
	if err := json.Unmarshal(a.body, &m); err != nil {
		t.Errorf("%s: body %q: %v", what, a.body, err)
		return
	}
	want := map[string]bool{"type": true, "title": true, "status": true, "detail": true}
	for _, e := range extra {
		want[e] = true
	}
	for k := range m {
		if !want[k] {
			t.Errorf("%s: unexpected member %q", what, k)
		}
		delete(want, k)
	}
	if len(want) != 0 {
		t.Errorf("%s: missing members %v", what, want)
	}
	if m["type"] != "about:blank" || m["title"] != http.StatusText(code) || m["status"] != float64(code) {
		t.Errorf("%s: problem %s", what, a.body)
	}
	if d, _ := m["detail"].(string); d == "" {
		t.Errorf("%s: empty detail", what)
	}
}

const okBody = `{"key":"a","value":"1"}`

// bs is one backslash; the bodies below write JSON escapes as bs + "uXXXX", so
// that the 6-character escape stays in the source and is not turned into a character.
const bs = `\`

// AC-01 (R-01, A-01, A-06): valid bodies give 202 and one SubmitTx call with the A-01 bytes.
func TestCA_AC01_ValidBodies(t *testing.T) {
	cases := []struct {
		name, ctype, body, key, value string
	}{
		{"a", "application/json", okBody, "a", "1"},
		{"b", "application/json; charset=UTF-8", `{"value":"","key":"k-1._~"}`, "k-1._~", ""},
		{"c", "application/json", `{"key":"a","value":"` + strings.Repeat(bs+"u00e9", 512) + `"}`, "a", strings.Repeat("\xC3\xA9", 512)}, // 512 six-character escapes
		{"d", "application/json", `{"key":"` + strings.Repeat("k", 64) + `","value":"` + strings.Repeat("v", 1024) + `"}`, strings.Repeat("k", 64), strings.Repeat("v", 1024)},
		{"e1 pair", "application/json", `{"key":"a","value":"` + bs + "ud83d" + bs + "ude00" + `"}`, "a", "\xF0\x9F\x98\x80"},
		{"e2 escape fffd", "application/json", `{"key":"a","value":"` + bs + "ufffd" + `"}`, "a", "\xEF\xBF\xBD"},
		{"e3 raw fffd", "application/json", "{\"key\":\"a\",\"value\":\"\xEF\xBF\xBD\"}", "a", "\xEF\xBF\xBD"},
		{"escaped solidus and quote", "application/json", `{"key":"a","value":"x\"\\\/\n"}`, "a", "x\"\\/\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			src := &recSource{}
			srv, _ := newTestServer(t, src)
			a := send(t, "POST", srv.URL+"/tx", c.ctype, []byte(c.body))
			want := handTx(c.key, c.value)
			if a.code != 202 || a.hdr.Get("Content-Type") != "application/json" || !jsonEqual(t, a.body, `{"tx_hash":"`+hashHex(want)+`"}`) {
				t.Fatalf("answer %d %q %s", a.code, a.hdr.Get("Content-Type"), a.body)
			}
			if s, _ := src.calls(); len(s) != 1 || !bytes.Equal(s[0], want) {
				t.Fatalf("SubmitTx calls %x, want exactly one with %x", s, want)
			}
		})
	}
}

// AC-02 (R-02, A-04; RAT-68): each SubmitTx result has its own answer.
func TestCA_AC02_SubmitResults(t *testing.T) {
	h := types.Hash{1, 2, 3}
	cases := []struct {
		name  string
		err   error
		hash  types.Hash
		check func(t *testing.T, a answer)
	}{
		{"a committed", node.ErrAlreadyCommitted, h, func(t *testing.T, a answer) {
			wantProblem(t, "committed", a, 409, "tx_hash")
			var m map[string]any
			json.Unmarshal(a.body, &m)
			if m["tx_hash"] != hex.EncodeToString(h[:]) {
				t.Errorf("tx_hash %v", m["tx_hash"])
			}
		}},
		{"b invalid", fmt.Errorf("%w: x", node.ErrInvalidTx), types.Hash{}, func(t *testing.T, a answer) { wantProblem(t, "invalid", a, 400) }},
		{"c full", node.ErrMempoolFull, types.Hash{}, func(t *testing.T, a answer) {
			wantProblem(t, "full", a, 503)
			if a.hdr.Get("Retry-After") != "1" {
				t.Errorf("Retry-After %q", a.hdr.Get("Retry-After"))
			}
		}},
		{"d stopped", fmt.Errorf("%w: wal", node.ErrStopped), types.Hash{}, func(t *testing.T, a answer) {
			wantProblem(t, "stopped", a, 503)
			if a.hdr.Get("Retry-After") != "" {
				t.Errorf("Retry-After %q on a stopped node", a.hdr.Get("Retry-After"))
			}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			srv, _ := newTestServer(t, &recSource{submit: func(context.Context, []byte) (types.Hash, error) { return c.hash, c.err }})
			c.check(t, send(t, "POST", srv.URL+"/tx", "application/json", []byte(okBody)))
		})
	}
	t.Run("e blocked", func(t *testing.T) {
		t.Parallel()
		srv, _ := newTestServer(t, &recSource{submit: func(ctx context.Context, _ []byte) (types.Hash, error) {
			<-ctx.Done()
			return types.Hash{}, ctx.Err()
		}})
		start := time.Now()
		a := send(t, "POST", srv.URL+"/tx", "application/json", []byte(okBody))
		wantProblem(t, "blocked", a, 503)
		if d := time.Since(start); d > 6*time.Second || d < 4*time.Second {
			t.Errorf("answered after %v, want about 5 s", d)
		}
	})
}

// AC-03 (R-05, R-06, R-07; T-19, T-20, T-21): media type, size and form checks.
func TestCA_AC03_RejectedRequests(t *testing.T) {
	src := &recSource{}
	_, addr := newTestServer(t, src)
	post := func(ctype string, body []byte) answer {
		var hs []string
		if ctype != "" {
			hs = append(hs, "Content-Type: "+ctype)
		}
		return raw(t, addr, rawReq("POST", "/tx", "127.0.0.1", hs, body))
	}
	t.Run("a media type", func(t *testing.T) {
		for _, ct := range []string{"", "text/plain", "application/x-www-form-urlencoded", "multipart/form-data; boundary=x", "application/json; charset=latin1", "application/jsonx", "application/json;;", "application/json; charset=utf-16"} {
			body := []byte(okBody)
			if ct == "application/x-www-form-urlencoded" {
				body = []byte("key=a&value=1")
			}
			wantProblem(t, "Content-Type "+ct, post(ct, body), 415)
		}
	})
	pad := func(n int) []byte { return append([]byte(okBody), bytes.Repeat([]byte(" "), n-len(okBody))...) }
	t.Run("b size", func(t *testing.T) {
		wantProblem(t, "8193 bytes", post("application/json", pad(8193)), 413)
		wantProblem(t, "1 MiB", post("application/json", pad(1<<20)), 413)
		a := post("application/json", pad(8192))
		if a.code != 202 {
			t.Errorf("8192 bytes: %d %s", a.code, a.body)
		}
	})
	t.Run("c form", func(t *testing.T) {
		bodies := []string{
			``, `{`, `[]`, `"a"`, `null`, `{"key":"a"}`, `{"value":"1"}`,
			`{"key":"a","value":"1","x":1}`, `{"key":"a","key":"b","value":"1"}`, `{"key":"a","value":null}`,
			`{"key":"a","value":1}`, `{"key":1,"value":"1"}`, `{"key":"a","value":"1"}{}`, `{"key":"a","value":"1"} x`,
			`{"key":"a/b","value":"1"}`, `{"key":"` + strings.Repeat("a", 65) + `","value":"1"}`, `{"key":"..","value":"1"}`,
			`{"key":"é","value":"1"}`, `{"key":"a","value":"` + strings.Repeat("v", 1025) + `"}`,
			`{"key":"a","value":"` + strings.Repeat("é", 513) + `"}`, "{\"key\":\"a\",\"value\":\"\xFF\"}",
			`{"KEY":"a","value":"1"}`, `{"key":"a","Value":"1"}`, `{"key":"a","KEY":"b","value":"1"}`,
			`{"key":"a","value":"\ud800"}`, `{"key":"a","value":"\udc00\ud800"}`,
			// more cases of the same classes
			`{"key":"a","value":"\ud800x"}`, `{"key":"a","value":"\udc00"}`, `{"key":"a","value":"\ud800\ud800"}`,
			`{"key":"a","value":"1",}`, `{"key":"a" "value":"1"}`, `{"key":"a","value":"1"}}`, `{"key":"a","value":["1"]}`,
			`{"key":"a","value":{"x":"1"}}`, `{"key":"a","value":true}`, `{"key":"","value":"1"}`, `{"key":"a","value":"\u00"}`,
			`{"key":"a","value":"\x"}`, `{"key":"a","value":"1","value":"2"}`, "\xEF\xBB\xBF" + okBody,
		}
		for _, b := range bodies {
			wantProblem(t, fmt.Sprintf("body %q", b), post("application/json", []byte(b)), 400)
		}
	})
	t.Run("d order", func(t *testing.T) {
		wantProblem(t, "POST /status", raw(t, addr, rawReq("POST", "/status", "127.0.0.1", nil, []byte("x"))), 405)
	})
	t.Run("e chunked body", func(t *testing.T) { // CA-SEC-03: no Content-Length, 1 MiB of spaces
		var b bytes.Buffer
		b.WriteString("POST /tx HTTP/1.1\r\nHost: 127.0.0.1\r\nConnection: close\r\nContent-Type: application/json\r\nTransfer-Encoding: chunked\r\n\r\n")
		chunk := bytes.Repeat([]byte(" "), 1<<16)
		for range 16 {
			fmt.Fprintf(&b, "%x\r\n", len(chunk))
			b.Write(chunk)
			b.WriteString("\r\n")
		}
		b.WriteString("0\r\n\r\n")
		wantProblem(t, "chunked 1 MiB", raw(t, addr, b.Bytes()), 413)
	})
	t.Run("f expect continue", func(t *testing.T) { // CA-SEC-03: the answer comes while the client writes
		req := rawReq("POST", "/tx", "127.0.0.1", []string{"Content-Type: application/json", "Expect: 100-continue"}, bytes.Repeat([]byte(" "), 1<<20))
		wantProblem(t, "Expect 100-continue, 1 MiB", raw(t, addr, req), 413)
	})
	t.Run("g escaped duplicate and charset", func(t *testing.T) { // CA-SEC-03
		wantProblem(t, "duplicate key", post("application/json", []byte(`{"key":"a","key":"b","value":"1"}`)), 400)
		wantProblem(t, "duplicate key by escape", post("application/json", []byte(`{"key":"a","k`+bs+`u0065y":"b","value":"1"}`)), 400)
		wantProblem(t, "duplicate charset", post("application/json;charset=utf-8;charset=latin1", []byte(okBody)), 415)
	})
	if s, _ := src.calls(); len(s) != 1 || !bytes.Equal(s[0], handTx("a", "1")) {
		t.Fatalf("SubmitTx got %d calls, want exactly one (the 8192-byte body)", len(s))
	}
}

// AC-04 (R-05, A-05; T-19): the Host rule on each endpoint, and no CORS header.
func TestCA_AC04_Host(t *testing.T) {
	src := &recSource{
		query: func(_ context.Context, key string) ([]byte, bool, types.Height, error) {
			return []byte("1"), key == "a", 7, nil
		},
	}
	_, addr := newTestServer(t, src)
	type ep struct {
		method, path string
		ctype        string
		body         []byte
		ok           int
	}
	eps := []ep{
		{"GET", "/status", "", nil, 200}, {"GET", "/evidence", "", nil, 200}, {"GET", "/kv/a", "", nil, 200},
		{"POST", "/tx", "application/json", []byte(okBody), 202}, {"GET", "/nothing", "", nil, 404},
	}
	do := func(e ep, host string, nohost bool) answer {
		var hs []string
		if e.ctype != "" {
			hs = append(hs, "Content-Type: "+e.ctype)
		}
		if nohost {
			var b bytes.Buffer
			fmt.Fprintf(&b, "%s %s HTTP/1.0\r\n", e.method, e.path)
			for _, h := range hs {
				b.WriteString(h + "\r\n")
			}
			if e.body != nil {
				fmt.Fprintf(&b, "Content-Length: %d\r\n", len(e.body))
			}
			b.WriteString("\r\n")
			b.Write(e.body)
			return raw(t, addr, b.Bytes())
		}
		return raw(t, addr, rawReq(e.method, e.path, host, hs, e.body))
	}
	foreign := []string{"evil.example", "127.0.0.1.evil.example", "localhost.evil.example", "10.0.0.1:27000", "0.0.0.0:27000",
		"[::2]:27000", "[::ffff:127.0.0.1]", "127.1", "2130706433", "127.000.000.001", "[::1%25lo0]"}
	for _, e := range eps {
		for _, h := range foreign {
			wantProblem(t, e.method+" "+e.path+" Host "+h, do(e, h, false), 421)
		}
		wantProblem(t, e.method+" "+e.path+" HTTP/1.0 no Host", do(e, "", true), 421)
		for _, h := range []string{"127.0.0.1:27000", "127.5.6.7", "localhost", "LOCALHOST:27000", "[::1]:27000", "[0:0:0:0:0:0:0:1]"} {
			if a := do(e, h, false); a.code != e.ok {
				t.Errorf("%s %s Host %s: %d, want %d", e.method, e.path, h, a.code, e.ok)
			}
		}
	}
	// (d) a foreign Host and a wrong content type: 421, not 415.
	wantProblem(t, "foreign Host and text/plain", raw(t, addr, rawReq("POST", "/tx", "evil.example", []string{"Content-Type: text/plain"}, []byte(okBody))), 421)
	// (e) a preflight is a 405 with Allow: POST.
	a := raw(t, addr, rawReq("OPTIONS", "/tx", "127.0.0.1", []string{"Origin: http://evil.example", "Access-Control-Request-Method: POST"}, nil))
	wantProblem(t, "OPTIONS /tx", a, 405)
	if a.hdr.Get("Allow") != "POST" {
		t.Errorf("Allow %q, want POST", a.hdr.Get("Allow"))
	}
	// The source got calls only for the (c) requests, never for a foreign Host.
	s, q := src.calls()
	if len(s) != 6 { // POST /tx with each of the six loopback Hosts
		t.Errorf("%d SubmitTx calls, want 6", len(s))
	}
	if len(q) != 6 { // GET /kv/a with each of them
		t.Errorf("%d Query calls, want 6", len(q))
	}
}

// AC-05 (R-03, A-01, A-04, A-06): GET /kv/{key}.
func TestCA_AC05_Kv(t *testing.T) {
	src := &recSource{query: func(ctx context.Context, key string) ([]byte, bool, types.Height, error) {
		switch key {
		case "a":
			return []byte("1"), true, 7, nil
		case "b":
			return nil, false, 7, nil
		case "bin":
			return []byte{0xFF, 0}, true, 7, nil
		case "err":
			return nil, false, 0, fmt.Errorf("%w: x", node.ErrStopped)
		case "slow":
			<-ctx.Done()
			return nil, false, 0, ctx.Err()
		}
		t.Errorf("Query(%q)", key)
		return nil, false, 0, nil
	}}
	_, addr := newTestServer(t, src)
	get := func(path string) answer { return raw(t, addr, rawReq("GET", path, "127.0.0.1", nil, nil)) }

	a := get("/kv/a")
	if a.code != 200 || a.hdr.Get("Content-Type") != "application/json" || !jsonEqual(t, a.body, `{"key":"a","value":"1","height":7}`) {
		t.Errorf("/kv/a: %d %q %s", a.code, a.hdr.Get("Content-Type"), a.body)
	}
	wantProblem(t, "/kv/b", get("/kv/b"), 404)
	wantProblem(t, "/kv/bin", get("/kv/bin"), 422)
	wantProblem(t, "/kv/err", get("/kv/err"), 503)
	for _, p := range []string{"/kv/a%2Fb", "/kv/" + strings.Repeat("a", 65), "/kv/%C3%A9", "/kv/", "/kv/.", "/kv/..", "/kv/%2E%2E", "/kv/a%00", "/kv/a%20b"} {
		wantProblem(t, p, get(p), 400) // the handler gives 400; the node is never called (checked below)
	}
	t.Run("slow", func(t *testing.T) {
		start := time.Now()
		wantProblem(t, "/kv/slow", get("/kv/slow"), 503)
		if d := time.Since(start); d > 6*time.Second {
			t.Errorf("answered after %v", d)
		}
	})
	if _, q := src.calls(); !reflect.DeepEqual(q, []string{"a", "b", "bin", "err", "slow"}) {
		t.Errorf("Query calls %v", q)
	}
}

// AC-06 (R-08, A-04): each error is a problem; 404, 405 with Allow, source errors.
func TestCA_AC06_Problems(t *testing.T) {
	_, addr := newTestServer(t, &recSource{})
	wantProblem(t, "GET /nothing", raw(t, addr, rawReq("GET", "/nothing", "127.0.0.1", nil, nil)), 404)
	for _, c := range []struct{ method, path, allow string }{
		{"POST", "/status", "GET, HEAD"}, {"GET", "/tx", "POST"}, {"DELETE", "/kv/a", "GET, HEAD"}, {"PUT", "/evidence", "GET, HEAD"},
		{"POST", "/kv/a", "GET, HEAD"}, {"GET", "/tx/", ""},
	} {
		a := raw(t, addr, rawReq(c.method, c.path, "127.0.0.1", nil, nil))
		if c.allow == "" {
			wantProblem(t, c.method+" "+c.path, a, 404)
			continue
		}
		wantProblem(t, c.method+" "+c.path, a, 405)
		if a.hdr.Get("Allow") != c.allow {
			t.Errorf("%s %s: Allow %q, want %q", c.method, c.path, a.hdr.Get("Allow"), c.allow)
		}
	}
	srv := httptest.NewServer(Handler(fakeSource{err: errors.New("down")}))
	defer srv.Close()
	for _, p := range []string{"/status", "/evidence"} {
		wantProblem(t, p, raw(t, srv.Listener.Addr().String(), rawReq("GET", p, "127.0.0.1", nil, nil)), 503)
	}
}

// AC-17 (R-07, A-03; T-20): the server limits.
func TestCA_AC17_ServerLimits(t *testing.T) {
	src := &recSource{}
	srv := NewServer(Handler(src))
	if srv.ReadHeaderTimeout != 5*time.Second || srv.ReadTimeout != 10*time.Second || srv.WriteTimeout != 10*time.Second ||
		srv.IdleTimeout != 60*time.Second || srv.MaxHeaderBytes != 8192 {
		t.Fatalf("server limits %v %v %v %v %d", srv.ReadHeaderTimeout, srv.ReadTimeout, srv.WriteTimeout, srv.IdleTimeout, srv.MaxHeaderBytes)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go srv.Serve(ln)
	t.Cleanup(func() { srv.Close() })
	addr := ln.Addr().String()
	closedWithin := func(t *testing.T, conn net.Conn, from time.Time) time.Duration {
		conn.SetReadDeadline(time.Now().Add(15 * time.Second))
		io.Copy(io.Discard, conn) // until the server closes
		return time.Since(from)
	}
	t.Run("b slow body", func(t *testing.T) {
		t.Parallel()
		conn, err := net.Dial("tcp", addr)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		start := time.Now()
		fmt.Fprintf(conn, "POST /tx HTTP/1.1\r\nHost: 127.0.0.1\r\nContent-Type: application/json\r\nContent-Length: 30\r\n\r\n")
		// A valid request body, padded with spaces to the declared length.
		body := []byte(`{"key":"a","value":"1"}`)
		for len(body) < 30 {
			body = append(body, ' ')
		}
		// The reader notes when the server closes the connection or the read fails.
		type end struct{ at time.Time }
		ended := make(chan end, 1)
		go func() {
			io.Copy(io.Discard, conn)
			ended <- end{time.Now()}
		}()
		// Send 1 byte per second until the server closes or all 30 bytes are sent.
		tick := time.NewTicker(time.Second)
		defer tick.Stop()
		var e end
		done := false
	send:
		for i := range body {
			select {
			case e = <-ended:
				done = true
				break send
			case <-tick.C:
			}
			if _, err := conn.Write(body[i : i+1]); err != nil {
				break
			}
		}
		if !done {
			// All bytes sent (or a write error): read the answer for about 5 s.
			conn.SetReadDeadline(time.Now().Add(5 * time.Second))
			e = <-ended
		}
		if d := e.at.Sub(start); d > 12*time.Second {
			t.Errorf("the connection was not closed (and no error answer came) within 12 s of the first byte: it lived %v", d)
		}
	})
	t.Run("c silent client", func(t *testing.T) {
		t.Parallel()
		conn, err := net.Dial("tcp", addr)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		if d := closedWithin(t, conn, time.Now()); d > 7*time.Second {
			t.Errorf("the connection lived %v", d)
		}
	})
	t.Run("d big header", func(t *testing.T) {
		a := raw(t, addr, rawReq("GET", "/status", "127.0.0.1", []string{"X-Big: " + strings.Repeat("a", 20000)}, nil))
		if a.code != 431 {
			t.Errorf("answer %d, want 431", a.code)
		}
	})
	t.Cleanup(func() {
		if s, _ := src.calls(); len(s) != 0 {
			t.Errorf("SubmitTx got %d calls, want none", len(s))
		}
	})
}

// FuzzTxRequest (AC-13, R-06, T-21): the body decoder never panics, and an
// accepted body gives a transaction that app.DecodeTx accepts and that
// re-encodes to the same bytes.
func FuzzTxRequest(f *testing.F) {
	for _, s := range []string{
		okBody, `{"value":"","key":"k-1._~"}`, `{"key":"a","value":"` + strings.Repeat(`é`, 512) + `"}`,
		`{"key":"a","value":"` + strings.Repeat(bs+"u00e9", 512) + `"}`,
		`{"key":"a","value":"` + bs + "ud83d" + bs + "ude00" + `"}`, `{"key":"a","value":"` + bs + "ufffd" + `"}`,
		`{"key":"` + strings.Repeat("k", 64) + `","value":"` + strings.Repeat("v", 1024) + `"}`,
		`{"key":"a","value":"😀"}`, `{"key":"a","value":"�"}`, "{\"key\":\"a\",\"value\":\"\xEF\xBF\xBD\"}",
		``, `{`, `[]`, `"a"`, `null`, `{"key":"a"}`, `{"value":"1"}`, `{"key":"a","value":"1","x":1}`,
		`{"key":"a","key":"b","value":"1"}`, `{"key":"a","value":null}`, `{"key":"a","value":1}`, `{"key":1,"value":"1"}`,
		`{"key":"a","value":"1"}{}`, `{"key":"a","value":"1"} x`, `{"key":"a/b","value":"1"}`, `{"key":"..","value":"1"}`,
		`{"key":"é","value":"1"}`, "{\"key\":\"a\",\"value\":\"\xFF\"}", `{"KEY":"a","value":"1"}`, `{"key":"a","Value":"1"}`,
		`{"key":"a","KEY":"b","value":"1"}`, `{"key":"a","value":"\ud800"}`, `{"key":"a","value":"\udc00\ud800"}`,
	} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, body []byte) {
		tx, err := decodeTxRequest(body)
		if err != nil {
			return
		}
		d, err := app.DecodeTx(tx)
		if err != nil {
			t.Fatalf("body %q gave %x that app.DecodeTx rejects: %v", body, tx, err)
		}
		again, err := d.Encode()
		if err != nil || !bytes.Equal(again, tx) {
			t.Fatalf("body %q: re-encode %x, %v; want %x", body, again, err, tx)
		}
		var m map[string]string
		if err := json.Unmarshal(body, &m); err != nil || len(m) != 2 || m["key"] != string(d.Key) || m["value"] != string(d.Value) {
			t.Fatalf("body %q: not exactly the two members of the transaction (%v, %v)", body, m, err)
		}
	})
}

// A-05 (CA-SEC-04): the "localhost" compare is ASCII-only and not case-sensitive.
func TestCA_LoopbackHostLocalhostASCII(t *testing.T) {
	for h, want := range map[string]bool{
		"localhost":        true,
		"LocalHost":        true,
		"LOCALHOST:27000":  true,
		"localhost.":       false,
		"localhost.:27000": false,
		"localhoſt":        false, // U+017F LATIN SMALL LETTER LONG S folds to "s"
		"LOCALHOſT":        false,
		"localhos":         false,
		"xlocalhost":       false,
	} {
		if got := loopbackHost(h); got != want {
			t.Errorf("loopbackHost(%q) = %v, want %v", h, got, want)
		}
	}
}

// HEAD (CA-CODE-06, RFC 9110 9.3.2): on the GET endpoints HEAD is GET without a
// body, with the same status and headers; the common rules (Host) come first.
func TestCA_HeadIsGetWithoutBody(t *testing.T) {
	src := &recSource{query: func(_ context.Context, key string) ([]byte, bool, types.Height, error) {
		return []byte("1"), key == "a", 7, nil
	}}
	srv, _ := newTestServer(t, src)
	do := func(method, path, host string) *http.Response {
		req, err := http.NewRequest(method, srv.URL+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		if host != "" {
			req.Host = host
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { resp.Body.Close() })
		return resp
	}
	for _, p := range []string{"/status", "/evidence", "/kv/a", "/kv/b", "/kv/a%2Fb"} {
		g, h := do("GET", p, ""), do("HEAD", p, "")
		body, _ := io.ReadAll(h.Body)
		if h.StatusCode != g.StatusCode || len(body) != 0 {
			t.Errorf("HEAD %s: status %d (GET %d), body %q", p, h.StatusCode, g.StatusCode, body)
		}
		if h.Header.Get("Content-Type") != g.Header.Get("Content-Type") || h.Header.Get("Content-Length") != g.Header.Get("Content-Length") {
			t.Errorf("HEAD %s: headers %v, GET %v", p, h.Header, g.Header)
		}
	}
	if h := do("HEAD", "/status", ""); h.StatusCode != 200 {
		t.Errorf("HEAD /status: %d, want 200", h.StatusCode)
	}
	for _, p := range []string{"/status", "/evidence", "/kv/a", "/nothing"} {
		resp := do("HEAD", p, "evil.example")
		if resp.StatusCode != 421 {
			t.Errorf("HEAD %s with a foreign Host: %d, want 421", p, resp.StatusCode)
		}
	}
	if resp := do("HEAD", "/tx", ""); resp.StatusCode != 405 || resp.Header.Get("Allow") != "POST" {
		t.Errorf("HEAD /tx: %d Allow %q, want 405 and POST", resp.StatusCode, resp.Header.Get("Allow"))
	}
}
