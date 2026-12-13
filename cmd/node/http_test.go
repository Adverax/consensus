package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/runtime"
)

type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuf) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

func freePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}

// AC-11 (demo, regression for cmd/node; the same table as cmd/byznode): a genesis
// whose http_addr is not loopback is refused, with no HTTP listener; the same
// genesis with an explicit -http-listen starts. T-18, NFR-08.
func TestHTTPAddressRule(t *testing.T) {
	dir := t.TempDir()
	port := freePort(t)
	g := runtime.Genesis{ChainID: "c", Timeouts: runtime.Timeouts{BaseMS: 1000}}
	var seed3 []byte
	for i := 0; i < 4; i++ {
		pub, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		if i == 3 {
			seed3 = priv.Seed()
		}
		g.Validators = append(g.Validators, runtime.GenesisValidator{Index: i, PubkeyHex: hex.EncodeToString(pub),
			P2PAddr: fmt.Sprintf("127.0.0.1:%d", freePort(t)), HTTPAddr: fmt.Sprintf("127.0.0.1:%d", freePort(t))})
	}
	g.Validators[3].HTTPAddr = fmt.Sprintf("0.0.0.0:%d", port)
	b, _ := json.Marshal(g)
	genesis, key := filepath.Join(dir, "genesis.json"), filepath.Join(dir, "node3.key")
	if err := os.WriteFile(genesis, b, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(key, []byte(hex.EncodeToString(seed3)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	args := []string{"-genesis", genesis, "-key", key, "-index", "3", "-data", filepath.Join(dir, "data"), "-p2p-listen", "127.0.0.1:0"}

	var out syncBuf
	// A deadline: a removed guard makes the node start, and the test fails within the 5 s deadline with this message.
	refused, stop := context.WithTimeout(context.Background(), 5*time.Second)
	defer stop()
	if code := run(refused, args, &out); code != 2 {
		t.Fatalf("exit %d, want 2 (a guard that refuses the non-loopback HTTP address is missing): %s", code, out.String())
	}
	if !strings.Contains(out.String(), "not a loopback address") {
		t.Errorf("no error line about the address: %q", out.String())
	}
	if c, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 200*time.Millisecond); err == nil {
		c.Close()
		t.Error("an HTTP listener is open after the refusal")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var out2 syncBuf
	done := make(chan int, 1)
	go func() { done <- run(ctx, append(args, "-http-listen", "127.0.0.1:0"), &out2) }()
	deadline := time.Now().Add(10 * time.Second)
	for !strings.Contains(out2.String(), `"event":"listening"`) {
		select {
		case code := <-done:
			t.Fatalf("exit %d before the listening line: %s", code, out2.String())
		default:
		}
		if time.Now().After(deadline) {
			t.Fatalf("no listening line: %s", out2.String())
		}
		time.Sleep(20 * time.Millisecond)
	}
	cancel()
	select {
	case code := <-done:
		if code != 0 {
			t.Errorf("exit %d after the stop, want 0: %s", code, out2.String())
		}
	case <-time.After(10 * time.Second):
		t.Fatal("no stop after cancel")
	}
}
