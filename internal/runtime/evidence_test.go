package runtime

// AC-07 and AC-11 of task evidence: the real runtime, three honest nodes on real
// TCP, and a test peer that has the key of validator 3. The oracles are F-05,
// C7 and T-17.

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/evidence"
	"github.com/adverax/consensus/internal/types"
)

// evPeer is a connection of the test peer to one honest node: Hello first, then
// signed frames of validator 3.
type evPeer struct {
	t  *testing.T
	c  *cluster
	cn net.Conn
}

func dialPeer(t *testing.T, c *cluster, addr string) *evPeer {
	t.Helper()
	cn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cn.Close() })
	gh, err := c.g.Hash()
	if err != nil {
		t.Fatal(err)
	}
	body, err := types.Hello{ChainID: c.g.ChainID, GenesisHash: gh}.Encode()
	if err != nil {
		t.Fatal(err)
	}
	p := &evPeer{t: t, c: c, cn: cn}
	p.write(types.FrameHello, body)
	return p
}

func (p *evPeer) write(typ types.FrameType, body []byte) {
	p.t.Helper()
	f, err := types.EncodeFrame(typ, body)
	if err != nil {
		p.t.Fatal(err)
	}
	if _, err := p.cn.Write(f); err != nil {
		p.t.Fatal(err)
	}
}

// prevote sends a prevote of validator 3 and returns the message that it sent.
func (p *evPeer) prevote(h types.Height, tag string) evidence.Message {
	p.t.Helper()
	sv, err := types.SignVote(p.c.keys[3], p.c.g.ChainID, types.Vote{Kind: types.KindPrevote, Height: h, Round: 0,
		Value: types.ValueOf(types.HashBytes([]byte(tag))), Validator: 3})
	if err != nil {
		p.t.Fatal(err)
	}
	body, err := types.VoteMsg{ChainID: p.c.g.ChainID, Vote: sv}.Encode()
	if err != nil {
		p.t.Fatal(err)
	}
	p.write(types.FrameVote, body)
	sb, err := sv.Vote.SignBytes(p.c.g.ChainID)
	if err != nil {
		p.t.Fatal(err)
	}
	return evidence.Message{SignBytes: sb, Sig: sv.Sig}
}

// evidenceOf reads GET /evidence of node i as raw objects.
func (c *cluster) evidenceOf(i int) []json.RawMessage {
	c.t.Helper()
	resp, err := http.Get(c.nodes[i].http.URL + "/evidence")
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "application/json" {
		c.t.Fatalf("GET /evidence: %d %q %v", resp.StatusCode, resp.Header.Get("Content-Type"), err)
	}
	var list []json.RawMessage
	if err := json.Unmarshal(body, &list); err != nil {
		c.t.Fatalf("GET /evidence body %q: %v", body, err)
	}
	return list
}

func buildCLI(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "consensusctl")
	if out, err := exec.Command("go", "build", "-o", bin, "github.com/adverax/consensus/cmd/consensusctl").CombinedOutput(); err != nil {
		t.Fatalf("go build consensusctl: %v\n%s", err, out)
	}
	return bin
}

// AC-07 (R-01, R-03, R-04, R-06; F-05; S-F2; T-06) and AC-11 (R-04, T-17).
func TestEV_AC07_RuntimeMakesVerifiableEvidenceOverTCP(t *testing.T) {
	var lns [nodes]net.Listener
	var addrs [nodes]string
	for i := 0; i < nodes-1; i++ {
		lns[i] = listen(t, "127.0.0.1:0")
		addrs[i] = lns[i].Addr().String()
	}
	spy := newSpyPeer(t) // the address of validator 3: the honest nodes dial it, and it reads
	addrs[3] = spy.ln.Addr().String()
	c := newCluster(t, addrs)
	c.interval = 400 * time.Millisecond
	for i := 0; i < nodes-1; i++ {
		c.start(i, lns[i], nil)
	}
	c.waitFor("every honest node at height 1", func() bool {
		for i := 0; i < nodes-1; i++ {
			if c.nodes[i].rt.Diag().Height < 1 {
				return false
			}
		}
		return true
	})
	genesis, err := json.Marshal(c.g)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	genPath := filepath.Join(dir, "genesis.json")
	if err := os.WriteFile(genPath, genesis, 0o600); err != nil {
		t.Fatal(err)
	}
	cli := buildCLI(t)

	for i := 0; i < nodes-1; i++ {
		peer := dialPeer(t, c, addrs[i])
		var sent []evidence.Message
		var list []json.RawMessage
		for attempt := 0; attempt < 3 && len(list) == 0; attempt++ {
			base := c.status(i).Height // c
			h := types.Height(base + 2)
			sent = append(sent, peer.prevote(h, "x"), peer.prevote(h, "y"))
			deadline := time.Now().Add(10 * time.Second)
			for len(list) == 0 && time.Now().Before(deadline) {
				if list = c.evidenceOf(i); len(list) > 0 {
					break
				}
				if c.status(i).Height >= base+2 { // the node left height c+2 before the Evidence: repeat
					list = c.evidenceOf(i)
					break
				}
				time.Sleep(10 * time.Millisecond)
			}
		}
		if len(list) == 0 {
			t.Fatalf("node %d: no Evidence after 3 attempts", i)
		}
		for k, raw := range list {
			ev, err := evidence.Decode(raw)
			if err != nil {
				t.Fatalf("node %d object %d: %v", i, k, err)
			}
			if ev.Validator != 3 || ev.Kind != types.KindPrevote || ev.ChainID != c.g.ChainID {
				t.Errorf("node %d: Evidence %+v", i, ev)
			}
			if !containsMsg(sent, ev.A) || !containsMsg(sent, ev.B) {
				t.Errorf("node %d: Evidence %d holds a message that the test peer did not send", i, k)
			}
		}
		// The first object goes to a file, and the CLI verifies it.
		file := filepath.Join(dir, "evidence-"+string(rune('0'+i))+".json")
		if err := os.WriteFile(file, list[0], 0o600); err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command(cli, "evidence", "verify", "--genesis", genPath, file).CombinedOutput()
		first, _ := evidence.Decode(list[0])
		want := "valid: validator 3 kind prevote height " + itoa(uint64(first.Height)) + " round 0\n"
		if err != nil || string(out) != want {
			t.Errorf("node %d: verify gave %q (%v), want exit 0 and %q", i, out, err, want)
		}
		// The log has one equivocation_detected line for each Evidence, in full (AC-11).
		lines := detectionLines(t, c.nodes[i].dec.logText())
		if len(lines) != len(list) {
			t.Errorf("node %d: %d log lines, %d Evidence", i, len(lines), len(list))
		}
		for k := range min(len(lines), len(list)) {
			if lines[k]["node"] != float64(i) {
				t.Errorf("node %d: line %d has node %v", i, k, lines[k]["node"])
			}
			obj, _ := json.Marshal(lines[k]["evidence"])
			var a, b any
			json.Unmarshal(obj, &a)
			json.Unmarshal(list[k], &b)
			if !jsonEqual(a, b) {
				t.Errorf("node %d: log line %d: evidence %s, API %s", i, k, obj, list[k])
			}
		}
		// No key material in the log (T-17): the seed or the private key of any validator.
		text := c.nodes[i].dec.logText()
		for v, key := range c.keys {
			for _, secret := range [][]byte{key.Seed(), key} {
				for _, needle := range []string{hex.EncodeToString(secret), base64.StdEncoding.EncodeToString(secret),
					base64.RawStdEncoding.EncodeToString(secret), base64.URLEncoding.EncodeToString(secret), base64.RawURLEncoding.EncodeToString(secret)} {
					if strings.Contains(text, needle) {
						t.Errorf("node %d: the log contains key material of validator %d", i, v)
					}
				}
			}
		}
	}
}

func itoa(v uint64) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func containsMsg(list []evidence.Message, m evidence.Message) bool {
	for _, x := range list {
		if x.Sig == m.Sig && bytes.Equal(x.SignBytes, m.SignBytes) {
			return true
		}
	}
	return false
}

func jsonEqual(a, b any) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return bytes.Equal(x, y)
}

// detectionLines returns the equivocation_detected lines of a JSON log.
func detectionLines(t *testing.T, log string) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, l := range strings.Split(strings.TrimSpace(log), "\n") {
		if l == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("log line %q: %v", l, err)
		}
		if m["event"] == "equivocation_detected" {
			if _, ok := m["evidence"].(map[string]any); !ok {
				t.Fatalf("evidence attribute of %q is not a JSON object", l)
			}
			out = append(out, m)
		}
	}
	return out
}
