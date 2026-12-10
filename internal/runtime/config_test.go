package runtime

import (
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func validGenesis(t testing.TB, n int) Genesis {
	t.Helper()
	g := Genesis{ChainID: "c", Timeouts: Timeouts{BaseMS: 1000, DeltaMS: 500}}
	for i := 0; i < n; i++ {
		pub := make([]byte, ed25519.PublicKeySize)
		pub[0] = byte(i)
		g.Validators = append(g.Validators, GenesisValidator{Index: i, PubkeyHex: hex.EncodeToString(pub), P2PAddr: "127.0.0.1:1", HTTPAddr: "127.0.0.1:2"})
	}
	return g
}

func marshal(t testing.TB, g Genesis) []byte {
	t.Helper()
	b, err := json.Marshal(g)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// C9: n = 3f+1 and the other genesis checks, at start (T-23).
func TestGenesisValidation(t *testing.T) {
	for _, n := range []int{4, 7, 10} {
		if _, err := ParseGenesis(marshal(t, validGenesis(t, n))); err != nil {
			t.Errorf("n=%d: %v", n, err)
		}
	}
	for _, n := range []int{0, 1, 3, 5, 6} {
		if _, err := ParseGenesis(marshal(t, validGenesis(t, n))); err == nil {
			t.Errorf("n=%d is not 3f+1 with f >= 1, but it was accepted", n)
		}
	}
	for name, mutate := range map[string]func(*Genesis){
		"empty chain id":  func(g *Genesis) { g.ChainID = "" },
		"long chain id":   func(g *Genesis) { g.ChainID = strings.Repeat("x", 65) },
		"wrong index":     func(g *Genesis) { g.Validators[1].Index = 2 },
		"short key":       func(g *Genesis) { g.Validators[0].PubkeyHex = "00" },
		"key not hex":     func(g *Genesis) { g.Validators[0].PubkeyHex = strings.Repeat("zz", 32) },
		"address no port": func(g *Genesis) { g.Validators[0].P2PAddr = "127.0.0.1" },
		"zero base":       func(g *Genesis) { g.Timeouts.BaseMS = 0 },
		"negative delta":  func(g *Genesis) { g.Timeouts.DeltaMS = -1 },
		"huge base":       func(g *Genesis) { g.Timeouts.BaseMS = 1 << 40 },
	} {
		g := validGenesis(t, 4)
		mutate(&g)
		if _, err := ParseGenesis(marshal(t, g)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	good := string(marshal(t, validGenesis(t, 4)))
	for name, in := range map[string]string{
		"unknown field": strings.Replace(good, `"chain_id"`, `"extra":1,"chain_id"`, 1),
		"trailing data": good + "{}",
		"not json":      "genesis",
	} {
		if _, err := ParseGenesis([]byte(in)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// T-17: the key file must have mode 0600, and an error never shows its content.
func TestLoadKey(t *testing.T) {
	seed := strings.Repeat("ab", 32)
	path := filepath.Join(t.TempDir(), "k")
	if err := os.WriteFile(path, []byte(seed+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadKey(path); err != nil {
		t.Fatalf("mode 0600: %v", err)
	}
	for _, mode := range []os.FileMode{0o640, 0o604, 0o644, 0o666} {
		os.Chmod(path, mode)
		if _, err := LoadKey(path); err == nil {
			t.Errorf("mode %v accepted", mode)
		}
	}
	os.Chmod(path, 0o600)
	for _, bad := range []string{"", "zz", seed[:62], seed + "00", "ab ab"} {
		_, err := ParseKey([]byte(bad))
		if err == nil {
			t.Errorf("%q accepted", bad)
		} else if bad != "" && strings.Contains(err.Error(), bad) {
			t.Errorf("the error shows the key content: %v", err)
		}
	}
}

func FuzzParseGenesis(f *testing.F) {
	f.Add(marshal(f, validGenesis(f, 4)))
	f.Add([]byte(`{}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		g, err := ParseGenesis(data) // must not panic
		if err == nil {
			g.Set()
			if _, err := g.Hash(); err != nil {
				t.Fatalf("valid genesis without a hash: %v", err)
			}
		}
	})
}

func FuzzParseKey(f *testing.F) {
	f.Add([]byte(strings.Repeat("ab", 32) + "\n"))
	f.Fuzz(func(t *testing.T, data []byte) {
		if k, err := ParseKey(data); err == nil && len(k) != ed25519.PrivateKeySize {
			t.Fatal("bad key size")
		}
	})
}
