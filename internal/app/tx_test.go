package app_test

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/rand"
	"strings"
	"testing"
	"testing/quick"

	"github.com/adverax/consensus/internal/app"
)

// enc writes the A-01 transaction layout by hand (the oracle of these tests):
// u8 op | u16 keyLen | key | u32 valueLen | value, big-endian.
func enc(op byte, key, value []byte) []byte {
	b := []byte{op}
	b = binary.BigEndian.AppendUint16(b, uint16(len(key)))
	b = append(b, key...)
	b = binary.BigEndian.AppendUint32(b, uint32(len(value)))
	return append(b, value...)
}

func set(key, value string) []byte { return enc(1, []byte(key), []byte(value)) }

type txCase struct {
	name  string
	input []byte
	key   string // expected key and value of a valid case
	value string
	valid bool
}

// ac01Cases is the table of AC-01. The fuzz target takes it as its seed corpus.
func ac01Cases() []txCase {
	k64 := strings.Repeat("k", 64)
	v1024 := strings.Repeat("\x00\xff", 512)
	alphabet := "ABCXYZabcxyz0123456789._~-"
	ok := set("a", "x")
	var cs []txCase
	valid := func(name, key, value string) {
		cs = append(cs, txCase{name: name, input: set(key, value), key: key, value: value, valid: true})
	}
	bad := func(name string, in []byte) { cs = append(cs, txCase{name: name, input: in}) }

	valid("key 1 byte, empty value", "a", "")
	valid("key 64 bytes, value 1024 bytes", k64, v1024)
	valid("each permitted key byte class", alphabet, "v")
	valid("dots inside a key", "a.b", "v")
	valid("leading dot", ".a", "v")
	valid("binary value", "k", "\x00\x01\xff\x80")

	bad("empty input", nil)
	bad("op 0x00", enc(0, []byte("a"), nil))
	bad("op 0x02", enc(2, []byte("a"), nil))
	bad("key length 0", enc(1, nil, []byte("v")))
	bad("key length 65", enc(1, []byte(strings.Repeat("k", 65)), nil))
	for _, c := range []byte{'/', ' ', 0x00, 0x80, '\n', '%', '+'} {
		bad(fmt.Sprintf("key byte %#x outside the set", c), enc(1, []byte{'a', c, 'b'}, nil))
	}
	bad("key .", set(".", "v"))
	bad("key ..", set("..", "v"))
	bad("key ...", set("...", "v"))
	bad("key of 64 dots", set(strings.Repeat(".", 64), "v"))
	bad("value length 1025", enc(1, []byte("a"), make([]byte, 1025)))
	bad("key length prefix 0xFFFF, short body", append([]byte{1, 0xFF, 0xFF}, "abc"...))
	bad("value length prefix 0xFFFFFFFF, short body", append([]byte{1, 0, 1, 'a', 0xFF, 0xFF, 0xFF, 0xFF}, "abc"...))
	bad("value length prefix 0xFFFFFFFF, no body", []byte{1, 0, 1, 'a', 0xFF, 0xFF, 0xFF, 0xFF})
	bad("value length 2, body 1 byte", []byte{1, 0, 1, 'a', 0, 0, 0, 2, 'x'})
	bad("valid plus one trailing byte", append(append([]byte{}, ok...), 0))
	bad("valid plus one trailing byte, empty value", append(set("a", ""), 0))
	for n := 1; n < len(ok); n++ {
		bad(fmt.Sprintf("valid cut at length %d", n), ok[:n])
	}
	long := set("key", strings.Repeat("v", 30))
	for n := 1; n < len(long); n++ {
		bad("long valid cut", long[:n])
	}
	return cs
}

// AC-01 (R-01, A-01).
func TestAC01_DecodeTable(t *testing.T) {
	for _, c := range ac01Cases() {
		tx, err := app.DecodeTx(c.input)
		if !c.valid {
			if err == nil {
				t.Errorf("%s: accepted %x", c.name, c.input)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if string(tx.Key) != c.key || string(tx.Value) != c.value {
			t.Errorf("%s: decoded %q = %q", c.name, tx.Key, tx.Value)
		}
		if got, err := tx.Encode(); err != nil || !bytes.Equal(got, c.input) {
			t.Errorf("%s: encoding %x (%v), want %x", c.name, got, err, c.input)
		}
	}
}

// AC-01: the encoder refuses a transaction out of the limits.
func TestAC01_EncodeRefusesOutOfLimits(t *testing.T) {
	for name, tx := range map[string]app.Tx{
		"empty key": {Value: []byte("v")}, "key 65": {Key: bytes.Repeat([]byte("k"), 65)},
		"bad byte": {Key: []byte("a/b")}, "dot": {Key: []byte(".")}, "value 1025": {Key: []byte("a"), Value: make([]byte, 1025)},
	} {
		if b, err := tx.Encode(); err == nil {
			t.Errorf("%s: encoded %x", name, b)
		}
	}
}

const keyAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789._~-"

// randTx makes a valid transaction; the key pool is small when pool > 0, so that keys repeat.
func randTx(rng *rand.Rand, pool int) app.Tx {
	var key []byte
	if pool > 0 {
		key = []byte{'k', byte('a' + rng.Intn(pool))}
	} else {
		for {
			key = make([]byte, 1+rng.Intn(64))
			for i := range key {
				key[i] = keyAlphabet[rng.Intn(len(keyAlphabet))]
			}
			if strings.Trim(string(key), ".") != "" {
				break
			}
		}
	}
	value := make([]byte, rng.Intn(1+rng.Intn(1025)))
	rng.Read(value)
	return app.Tx{Key: key, Value: value}
}

// AC-02 (R-01, ADR-0004): round trip and the bit-flip property, 1000 cases.
func TestAC02_RoundTripAndBitFlips(t *testing.T) {
	prop := func(seed int64) bool {
		rng := rand.New(rand.NewSource(seed))
		tx := randTx(rng, 0)
		e1, err := tx.Encode()
		if err != nil || !bytes.Equal(e1, enc(1, tx.Key, tx.Value)) {
			t.Errorf("encode: %v", err)
			return false
		}
		back, err := app.DecodeTx(e1)
		if err != nil || !bytes.Equal(back.Key, tx.Key) || !bytes.Equal(back.Value, tx.Value) {
			t.Errorf("decode %x: %v", e1, err)
			return false
		}
		if e2, err := back.Encode(); err != nil || !bytes.Equal(e1, e2) {
			t.Errorf("second encoding differs")
			return false
		}
		for i := range e1 {
			for bit := range 8 {
				f := append([]byte{}, e1...)
				f[i] ^= 1 << bit
				got, err := app.DecodeTx(f)
				if err != nil {
					continue
				}
				if again, err := got.Encode(); err != nil || !bytes.Equal(again, f) {
					t.Errorf("flip of bit %d of byte %d: accepted, but its encoding is %x", bit, i, again)
					return false
				}
			}
		}
		return true
	}
	if err := quick.Check(prop, &quick.Config{MaxCount: 1000}); err != nil {
		t.Fatal(err)
	}
}

// AC-13 (R-08, T-21): the fuzz target of the decoder. Each accepted input
// encodes again to the same bytes and is in the A-01 limits.
func FuzzDecodeTx(f *testing.F) {
	for _, c := range ac01Cases() {
		f.Add(c.input)
	}
	f.Fuzz(func(t *testing.T, in []byte) {
		tx, err := app.DecodeTx(in)
		if err != nil {
			return
		}
		if n := len(tx.Key); n < 1 || n > 64 || len(tx.Value) > 1024 || strings.Trim(string(tx.Key), ".") == "" {
			t.Fatalf("accepted %x out of the limits", in)
		}
		for _, c := range tx.Key {
			if !strings.ContainsRune(keyAlphabet, rune(c)) {
				t.Fatalf("accepted key byte %#x", c)
			}
		}
		if again, err := tx.Encode(); err != nil || !bytes.Equal(again, in) {
			t.Fatalf("accepted %x, encodes to %x (%v)", in, again, err)
		}
	})
}
