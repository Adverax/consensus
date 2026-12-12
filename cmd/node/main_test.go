package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/adverax/consensus/internal/runtime"
)

// T-18: the HTTP address of the genesis is used only when it is a loopback IP.
func TestResolveHTTP(t *testing.T) {
	for _, c := range []struct {
		genesis, flag, want string
		ok                  bool
	}{
		{"127.0.0.1:27000", "", "127.0.0.1:27000", true},
		{"[::1]:27000", "", "[::1]:27000", true},
		{"0.0.0.0:27000", "", "", false},
		{"192.168.1.5:27000", "", "", false},
		{"node0:27000", "", "", false},
		{"bad", "", "", false},
		{"0.0.0.0:27000", ":8080", ":8080", true}, // an explicit choice (a container)
	} {
		got, err := resolveHTTP(c.genesis, c.flag)
		if (err == nil) != c.ok || got != c.want {
			t.Errorf("resolveHTTP(%q, %q) = %q, %v", c.genesis, c.flag, got, err)
		}
	}
}

func TestUsageErrors(t *testing.T) {
	dir := t.TempDir()
	for name, args := range map[string][]string{
		"no flags": {},
		"bad flag": {"-nope"},
		// wal-signguard C-04 (b): -data is required now, so the cases that test another
		// error give it (the old forms have no -data and would test the missing flag).
		"missing files":  {"-genesis", filepath.Join(dir, "g.json"), "-key", filepath.Join(dir, "k"), "-index", "0", "-data", filepath.Join(dir, "d")},
		"negative index": {"-genesis", "g", "-key", "k", "-index", "-1", "-data", filepath.Join(dir, "d")},
		"no data flag":   {"-genesis", "g", "-key", "k", "-index", "0"},
	} {
		var out bytes.Buffer
		if code := run(context.Background(), args, &out); code != 2 {
			t.Errorf("%s: exit %d, want 2 (%s)", name, code, strings.TrimSpace(out.String()))
		}
	}
}

// T-17: a key file with a loose mode is refused, and its content is never logged.
func TestKeyNotLogged(t *testing.T) {
	dir := t.TempDir()
	if code := keygenFor(t, dir); code != 0 {
		t.Fatal("keygen failed")
	}
	seed := strings.Repeat("cd", 32)
	key := filepath.Join(dir, "loose.key")
	if err := os.WriteFile(key, []byte(seed), 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if code := run(context.Background(), []string{"-genesis", filepath.Join(dir, "genesis.json"), "-key", key, "-index", "0", "-data", filepath.Join(dir, "d")}, &out); code != 2 {
		t.Fatalf("exit %d, want 2: %s", code, out.String())
	}
	if strings.Contains(out.String(), seed) || !strings.Contains(out.String(), "0600") {
		t.Fatalf("unexpected log: %s", out.String())
	}
}

// keygenFor writes a 4-validator genesis into dir without the consensusctl code.
func keygenFor(t *testing.T, dir string) int {
	t.Helper()
	g := runtime.Genesis{ChainID: "c", Timeouts: runtime.Timeouts{BaseMS: 1000}}
	for i := 0; i < 4; i++ {
		g.Validators = append(g.Validators, runtime.GenesisValidator{Index: i, PubkeyHex: strings.Repeat("0a", 32), P2PAddr: "127.0.0.1:1", HTTPAddr: "127.0.0.1:2"})
	}
	b, _ := json.Marshal(g)
	if err := os.WriteFile(filepath.Join(dir, "genesis.json"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	return 0
}

// A-02 (wal-signguard): without -data the program prints the usage line and exits with code 2.
func TestWS_NoDataFlagUsage(t *testing.T) {
	var out bytes.Buffer
	args := []string{"-genesis", "g", "-key", "k", "-index", "0"}
	if code := run(context.Background(), args, &out); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	if !strings.Contains(out.String(), "usage: node") || !strings.Contains(out.String(), "-data <dir>") {
		t.Errorf("no usage line with -data: %q", out.String())
	}
}
