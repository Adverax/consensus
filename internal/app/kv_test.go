package app_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"maps"
	"math/rand"
	"slices"
	"testing"
	"testing/quick"

	"github.com/adverax/consensus/internal/app"
	"github.com/adverax/consensus/internal/types"
)

// refHash is the reference computation of the A-02 state hash (AC-05): it
// writes the byte layout from a plain key-value list and hashes it.
func refHash(kvs map[string]string) types.Hash {
	var b bytes.Buffer
	b.WriteString("consensus.kvs.v1")
	binary.Write(&b, binary.BigEndian, uint32(len(kvs)))
	for _, k := range slices.Sorted(maps.Keys(kvs)) {
		binary.Write(&b, binary.BigEndian, uint16(len(k)))
		b.WriteString(k)
		binary.Write(&b, binary.BigEndian, uint32(len(kvs[k])))
		b.WriteString(kvs[k])
	}
	return types.Hash(sha256.Sum256(b.Bytes()))
}

func blockOf(txs ...[]byte) types.Block {
	return types.Block{Header: types.Header{Height: 1}, Txs: txs}
}

// newState makes a key-value application that has the given pairs.
func newState(t testing.TB, kvs map[string]string) *app.KV {
	t.Helper()
	a := app.NewKV()
	var txs [][]byte
	for _, k := range slices.Sorted(maps.Keys(kvs)) {
		txs = append(txs, set(k, kvs[k]))
	}
	if err := a.Apply(blockOf(txs...)); err != nil {
		t.Fatal(err)
	}
	return a
}

// view is what a caller can see of the application, for the keys.
func view(a *app.KV, keys ...string) string {
	s := fmt.Sprintf("%x", a.StateHash())
	for _, k := range keys {
		v, ok := a.Get([]byte(k))
		s += fmt.Sprintf("|%s=%q,%v", k, v, ok)
	}
	return s
}

// AC-03 (R-02, A-01).
func TestAC03_ExecuteLists(t *testing.T) {
	base := map[string]string{"k1": "x", "k2": "y"}
	with := func(over map[string]string) map[string]string {
		m := maps.Clone(base)
		maps.Copy(m, over)
		return m
	}
	many := func(n int) ([][]byte, map[string]string) {
		var txs [][]byte
		m := maps.Clone(base)
		for i := range n {
			k := fmt.Sprintf("n%d", i)
			txs, m[k] = append(txs, set(k, "v")), "v"
		}
		return txs, m
	}
	t1000, m1000 := many(1000)
	t1001, _ := many(1001)
	valid := []struct {
		name string
		txs  [][]byte
		want map[string]string
	}{
		{"empty", nil, base},
		{"one set", [][]byte{set("k1", "a")}, with(map[string]string{"k1": "a"})},
		{"later set wins", [][]byte{set("k1", "a"), set("k1", "b")}, with(map[string]string{"k1": "b"})},
		{"new key and old key", [][]byte{set("k3", "c"), set("k1", "d")}, with(map[string]string{"k3": "c", "k1": "d"})},
		{"1000 transactions", t1000, m1000},
	}
	for _, c := range valid {
		t.Run(c.name, func(t *testing.T) {
			a := newState(t, base)
			h, err := a.Execute(blockOf(c.txs...))
			if err != nil || h != refHash(c.want) {
				t.Fatalf("Execute = %x, %v; want %x", h, err, refHash(c.want))
			}
			if c.name == "empty" && h != a.StateHash() {
				t.Fatal("empty list changes the hash")
			}
			if err := a.Apply(blockOf(c.txs...)); err != nil || a.StateHash() != h {
				t.Fatalf("Apply: %v, hash %x, want %x", err, a.StateHash(), h)
			}
			for k, v := range c.want {
				if got, ok := a.Get([]byte(k)); !ok || string(got) != v {
					t.Errorf("Get(%s) = %q, %v; want %q", k, got, ok, v)
				}
			}
		})
	}
	bad := map[string][]byte{
		"trailing byte": append(set("k3", "z"), 0), "key 65": enc(1, bytes.Repeat([]byte("k"), 65), nil),
		"op 2": enc(2, []byte("k3"), nil), "truncated": set("k3", "z")[:5], "empty tx": nil,
	}
	invalid := map[string][][]byte{"1001 transactions": t1001}
	for name, tx := range bad {
		for pos := range 3 {
			txs := [][]byte{set("k1", "a"), set("k3", "c"), set("k2", "b")}
			txs[pos] = tx
			invalid[fmt.Sprintf("%s at position %d", name, pos+1)] = txs
		}
	}
	for name, txs := range invalid {
		t.Run(name, func(t *testing.T) {
			a := newState(t, base)
			before := view(a, "k1", "k2", "k3")
			if h, err := a.Execute(blockOf(txs...)); err == nil {
				t.Fatalf("Execute accepted, hash %x", h)
			}
			if err := a.Apply(blockOf(txs...)); err == nil {
				t.Fatal("Apply accepted")
			}
			if after := view(a, "k1", "k2", "k3"); after != before {
				t.Fatalf("state changed: %s -> %s", before, after)
			}
		})
	}
}

// poolKeys are the keys of the random tests.
var poolKeys = []string{"ka", "kb", "kc", "kd", "ke", "kf"}

// randTxs makes n valid transactions with keys of the pool, and the state after them (model).
func randTxs(rng *rand.Rand, n int, model map[string]string) [][]byte {
	var txs [][]byte
	for range n {
		tx := randTx(rng, len(poolKeys))
		txs = append(txs, enc(1, tx.Key, tx.Value))
		model[string(tx.Key)] = string(tx.Value)
	}
	return txs
}

// AC-04 (R-02, R-06, NFR-03): Execute is deterministic and does not change the state; 200 cases.
func TestAC04_ExecuteDeterministicAndPure(t *testing.T) {
	prop := func(seed int64) bool {
		rng := rand.New(rand.NewSource(seed))
		model := map[string]string{}
		setup := blockOf(randTxs(rng, rng.Intn(8), model)...)
		b := blockOf(randTxs(rng, rng.Intn(8), map[string]string{})...)
		var hashes []types.Hash
		for range 2 {
			a := app.NewKV()
			if err := a.Apply(setup); err != nil {
				t.Error(err)
				return false
			}
			before := view(a, poolKeys...)
			for range 2 {
				h, err := a.Execute(b)
				if err != nil {
					t.Error(err)
					return false
				}
				hashes = append(hashes, h)
				if after := view(a, poolKeys...); after != before {
					t.Errorf("Execute changed the state: %s -> %s", before, after)
					return false
				}
			}
		}
		if hashes[0] != hashes[1] || hashes[0] != hashes[2] || hashes[0] != hashes[3] {
			t.Errorf("results differ: %x", hashes)
			return false
		}
		return true
	}
	if err := quick.Check(prop, &quick.Config{MaxCount: 200}); err != nil {
		t.Fatal(err)
	}
}

// AC-05 (R-03, A-02): the state hash is a function of the state.
func TestAC05_StateHash(t *testing.T) {
	t.Run("a empty state", func(t *testing.T) {
		want := sha256.Sum256(append([]byte("consensus.kvs.v1"), 0, 0, 0, 0))
		if got := app.NewKV().StateHash(); got != types.Hash(want) || got != refHash(nil) {
			t.Fatalf("hash %x, want %x", got, want)
		}
	})
	t.Run("b two keys, one with an empty value", func(t *testing.T) {
		// Written by hand: domain, count 2, "a"="1", "b"="".
		raw := []byte("consensus.kvs.v1\x00\x00\x00\x02" + "\x00\x01a\x00\x00\x00\x011" + "\x00\x01b\x00\x00\x00\x00")
		want := sha256.Sum256(raw)
		kvs := map[string]string{"a": "1", "b": ""}
		if got := newState(t, kvs).StateHash(); got != types.Hash(want) || got != refHash(kvs) {
			t.Fatalf("hash %x, want %x", got, want)
		}
	})
	t.Run("c order of the transactions", func(t *testing.T) {
		prop := func(seed int64) bool {
			rng := rand.New(rand.NewSource(seed))
			kvs := map[string]string{}
			want := 2 + rng.Intn(9) // at least 2 distinct keys
			for len(kvs) < want {
				tx := randTx(rng, 0)
				kvs[string(tx.Key)] = string(tx.Value)
			}
			keys := slices.Collect(maps.Keys(kvs))
			var hs []types.Hash
			for pass := range 2 {
				if pass == 0 {
					rng.Shuffle(len(keys), func(i, j int) { keys[i], keys[j] = keys[j], keys[i] })
				} else {
					slices.Reverse(keys) // the second order is the reverse of the first, so the two differ
				}
				var txs [][]byte
				for _, k := range keys {
					txs = append(txs, set(k, kvs[k]))
				}
				a := app.NewKV()
				if err := a.Apply(blockOf(txs...)); err != nil {
					t.Error(err)
					return false
				}
				hs = append(hs, a.StateHash())
			}
			if hs[0] != hs[1] || hs[0] != refHash(kvs) {
				t.Errorf("hashes %x, reference %x", hs, refHash(kvs))
				return false
			}
			return true
		}
		if err := quick.Check(prop, &quick.Config{MaxCount: 200}); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("d states that differ", func(t *testing.T) {
		for name, pair := range map[string][2]map[string]string{
			"one value":              {{"a": "1", "b": "2"}, {"a": "1", "b": "3"}},
			"one key":                {{"a": "1", "b": "2"}, {"a": "1", "c": "2"}},
			"key with empty value":   {{"a": "1"}, {"a": "1", "c": ""}},
			"value moved to the key": {{"a": "1", "b": "2"}, {"a": "2", "b": "1"}},
			"empty value, not key":   {{"a": "1", "b": "2"}, {"a": "1", "b": ""}},
			"key and value joined":   {{"a": "bc"}, {"ab": "c"}},
		} {
			if newState(t, pair[0]).StateHash() == newState(t, pair[1]).StateHash() {
				t.Errorf("%s: equal hashes", name)
			}
		}
		if newState(t, map[string]string{"a": "1"}).StateHash() == app.NewKV().StateHash() {
			t.Error("the empty state and a state with a key have the same hash")
		}
	})
}

// invalidTx makes one transaction that DecodeTx rejects.
func invalidTx(rng *rand.Rand) []byte {
	switch rng.Intn(4) {
	case 0:
		return append(set("kx", "v"), 0)
	case 1:
		return enc(1, bytes.Repeat([]byte("k"), 65), nil)
	case 2:
		return enc(2, []byte("kx"), nil)
	}
	return set("kx", "value")[:6]
}

// AC-06 (R-06, R-10, A-04, A-07): Execute then Apply, valid or invalid blocks; 200 cases.
func TestAC06_ExecuteThenApply(t *testing.T) {
	prop := func(seed int64) bool {
		rng := rand.New(rand.NewSource(seed))
		model := map[string]string{}
		a := app.NewKV()
		if err := a.Apply(blockOf(randTxs(rng, rng.Intn(8), model)...)); err != nil {
			t.Error(err)
			return false
		}
		after := maps.Clone(model)
		txs := randTxs(rng, 1+rng.Intn(8), after)
		invalid := rng.Intn(2) == 0
		if invalid {
			txs[rng.Intn(len(txs))] = invalidTx(rng)
			after = model
		}
		b := blockOf(txs...)
		before := view(a, poolKeys...)
		h, execErr := a.Execute(b)
		applyErr := a.Apply(b)
		if invalid {
			if execErr == nil || applyErr == nil || view(a, poolKeys...) != before {
				t.Errorf("invalid block: Execute %v, Apply %v, view %s -> %s", execErr, applyErr, before, view(a, poolKeys...))
				return false
			}
		} else if execErr != nil || applyErr != nil || h != refHash(after) || a.StateHash() != h {
			t.Errorf("valid block: Execute %v, Apply %v, hash %x, Execute hash %x, reference %x", execErr, applyErr, a.StateHash(), h, refHash(after))
			return false
		}
		// Change the bytes of the block and of each slice that Get gave.
		var got [][]byte
		for _, k := range poolKeys {
			if v, ok := a.Get([]byte(k)); ok {
				got = append(got, v)
			}
		}
		for _, s := range append(slices.Clone(b.Txs), got...) {
			for i := range s {
				s[i] ^= 0xFF
			}
		}
		if a.StateHash() != refHash(after) {
			t.Errorf("a byte change moved the hash")
			return false
		}
		for _, k := range poolKeys {
			v, ok := a.Get([]byte(k))
			w, wok := after[k]
			if ok != wok || string(v) != w {
				t.Errorf("Get(%s) = %q, %v; want %q, %v", k, v, ok, w, wok)
				return false
			}
		}
		return true
	}
	if err := quick.Check(prop, &quick.Config{MaxCount: 200}); err != nil {
		t.Fatal(err)
	}
}

// AC-15 (R-10, C6): Get.
func TestAC15_Get(t *testing.T) {
	a := newState(t, map[string]string{"a": "1", "b": ""})
	h := a.StateHash()
	if v, ok := a.Get([]byte("a")); !ok || string(v) != "1" {
		t.Errorf("a = %q, %v", v, ok)
	}
	if v, ok := a.Get([]byte("b")); !ok || len(v) != 0 {
		t.Errorf("b = %q, %v", v, ok)
	}
	if v, ok := a.Get([]byte("c")); ok || len(v) != 0 {
		t.Errorf("c = %q, %v", v, ok)
	}
	if a.StateHash() != h {
		t.Fatal("Get changed the hash")
	}
	if err := a.Apply(blockOf(set("a", "2"))); err != nil {
		t.Fatal(err)
	}
	if v, ok := a.Get([]byte("a")); !ok || string(v) != "2" {
		t.Errorf("a after the set = %q, %v", v, ok)
	}
	if a.StateHash() == h {
		t.Error("the hash did not change after the set")
	}
}
