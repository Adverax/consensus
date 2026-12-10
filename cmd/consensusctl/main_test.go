package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"testing"

	"github.com/adverax/consensus/internal/runtime"
)

func exec(args ...string) (int, string) {
	var out, errb bytes.Buffer
	code := run(args, &out, &errb)
	return code, errb.String()
}

// keygen writes a valid genesis and key files of mode 0600 (T-17), with loopback addresses (T-18).
func TestKeygen(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "out")
	if code, msg := exec("keygen", "--n", "4", "--out", dir); code != 0 {
		t.Fatalf("exit %d: %s", code, msg)
	}
	g, err := runtime.LoadGenesis(filepath.Join(dir, "genesis.json"))
	if err != nil {
		t.Fatal(err)
	}
	for i, v := range g.Validators {
		for _, a := range []string{v.P2PAddr, v.HTTPAddr} {
			if host, _, _ := net.SplitHostPort(a); host != "127.0.0.1" {
				t.Errorf("validator %d: address %q is not on 127.0.0.1", i, a)
			}
		}
		key, err := runtime.LoadKey(filepath.Join(dir, fmt.Sprintf("node%d.key", i))) // LoadKey also checks mode 0600
		if err != nil {
			t.Fatal(err)
		}
		if hex.EncodeToString(key.Public().(ed25519.PublicKey)) != v.PubkeyHex {
			t.Errorf("key %d does not match the genesis", i)
		}
	}
	fi, _ := os.Stat(filepath.Join(dir, "genesis.json"))
	if fi.Mode().Perm() != 0o600 {
		t.Errorf("genesis mode %v", fi.Mode().Perm())
	}
	if code, _ := exec("keygen", "--n", "4", "--out", dir); code != 1 {
		t.Errorf("second keygen into the same directory: exit %d, want 1 (no overwrite)", code)
	}
}

func TestUsage(t *testing.T) {
	for name, args := range map[string][]string{
		"no command": {},
		"unknown":    {"put"},
		"no flags":   {"keygen"},
		"no out":     {"keygen", "--n", "4"},
		"extra flag": {"keygen", "--n", "4", "--out", "x", "--base", "1"},
		"extra arg":  {"keygen", "--n", "4", "--out", "x", "y"},
	} {
		if code, _ := exec(args...); code != 2 {
			t.Errorf("%s: exit %d, want 2", name, code)
		}
	}
	for _, n := range []string{"3", "5", "1001", "-4"} { // n must be 3f+1 with f >= 1
		if code, _ := exec("keygen", "--n", n, "--out", filepath.Join(t.TempDir(), "o")); code != 1 {
			t.Errorf("n=%s: exit %d, want 1", n, code)
		}
	}
}
