package main

// Tests of "consensusctl evidence verify" (task evidence, AC-08, AC-09). The
// Evidence files are built here from signed test messages and written as text
// by this file, not by the encoder under test. The expected check names come
// from the goal (A-02, AC-08).

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/adverax/consensus/internal/evidence"
	"github.com/adverax/consensus/internal/runtime"
	"github.com/adverax/consensus/internal/types"
)

const genesisChain = "ev-cli-chain"

func cliKey(i int) ed25519.PrivateKey {
	return ed25519.NewKeyFromSeed(bytes.Repeat([]byte{byte(0x40 + i)}, ed25519.SeedSize))
}

func cliSet() types.ValidatorSet {
	vs := types.ValidatorSet{Keys: make([]types.PublicKey, 4)}
	for i := range vs.Keys {
		copy(vs.Keys[i][:], cliKey(i).Public().(ed25519.PublicKey))
	}
	return vs
}

// writeGenesis writes a genesis file for the keys of cliKey.
func writeGenesis(tb testing.TB, dir string) string {
	tb.Helper()
	g := runtime.Genesis{ChainID: genesisChain, Timeouts: runtime.Timeouts{BaseMS: 1000, DeltaMS: 500}}
	for i := range 4 {
		g.Validators = append(g.Validators, runtime.GenesisValidator{Index: i, PubkeyHex: hex.EncodeToString(cliKey(i).Public().(ed25519.PublicKey)),
			P2PAddr: net.JoinHostPort("127.0.0.1", strconv.Itoa(26000+i)), HTTPAddr: net.JoinHostPort("127.0.0.1", strconv.Itoa(27000+i))})
	}
	data, err := json.Marshal(g)
	if err != nil {
		tb.Fatal(err)
	}
	p := filepath.Join(dir, "genesis.json")
	if err := os.WriteFile(p, data, 0o600); err != nil {
		tb.Fatal(err)
	}
	return p
}

// msg is a signed message: sign bytes and signature.
type msg struct{ sb, sig []byte }

func voteMsg(tb testing.TB, chain string, signer, validator int, kind types.Kind, h types.Height, r types.Round, v types.Value) msg {
	tb.Helper()
	vote := types.Vote{Kind: kind, Height: h, Round: r, Value: v, Validator: types.ValidatorIndex(validator)}
	sb, err := vote.SignBytes(chain)
	if err != nil {
		tb.Fatal(err)
	}
	sig := types.Sign(cliKey(signer), sb)
	return msg{sb, sig[:]}
}

func propMsg(tb testing.TB, validator int, h types.Height, r, vr types.Round, v string) msg {
	tb.Helper()
	p := types.Proposal{Height: h, Round: r, ValidRound: vr, Value: types.HashBytes([]byte(v)), Validator: types.ValidatorIndex(validator)}
	sb, err := p.SignBytes(genesisChain)
	if err != nil {
		tb.Fatal(err)
	}
	sig := types.Sign(cliKey(validator), sb)
	return msg{sb, sig[:]}
}

func val(s string) types.Value { return types.ValueOf(types.HashBytes([]byte(s))) }

// file is an Evidence file as text. Each field can change by itself.
type file struct {
	chain string
	val   string // JSON number text
	kind  string
	h, r  string // JSON number text
	a, b  msg
}

func (f file) String() string {
	m := func(x msg) string {
		return fmt.Sprintf(`{"sign_bytes_hex":"%x","signature_hex":"%x"}`, x.sb, x.sig)
	}
	return fmt.Sprintf(`{"chain_id":%q,"validator_index":%s,"kind":%q,"height":%s,"round":%s,"a":%s,"b":%s}`,
		f.chain, f.val, f.kind, f.h, f.r, m(f.a), m(f.b))
}

// good is the base file: validator 2, prevote, height 7, round 3.
func good(tb testing.TB) file {
	return file{genesisChain, "2", "prevote", "7", "3",
		voteMsg(tb, genesisChain, 2, 2, types.KindPrevote, 7, 3, val("x")), voteMsg(tb, genesisChain, 2, 2, types.KindPrevote, 7, 3, val("y"))}
}

func exec3(args ...string) (code int, stdout, stderr string) {
	var out, errb bytes.Buffer
	code = run(args, &out, &errb)
	return code, out.String(), errb.String()
}

type evCase struct {
	name string
	text string
	exit int
	line string // the exact line (valid), or the prefix of the line (invalid)
}

func evidenceCases(tb testing.TB) []evCase {
	g := good(tb)
	var cases []evCase
	add := func(name, text string, exit int, line string) { cases = append(cases, evCase{name, text, exit, line}) }

	// Valid files of each kind.
	add("valid prevote", g.String(), 0, "valid: validator 2 kind prevote height 7 round 3")
	pc := g
	pc.kind, pc.a, pc.b = "precommit", voteMsg(tb, genesisChain, 2, 2, types.KindPrecommit, 7, 3, val("x")), voteMsg(tb, genesisChain, 2, 2, types.KindPrecommit, 7, 3, types.Value{})
	add("valid precommit value and nil", pc.String(), 0, "valid: validator 2 kind precommit height 7 round 3")
	pv := g
	pv.kind, pv.a, pv.b = "proposal", propMsg(tb, 2, 7, 3, types.NoRound, "x"), propMsg(tb, 2, 7, 3, types.NoRound, "y")
	add("valid proposal value", pv.String(), 0, "valid: validator 2 kind proposal height 7 round 3")
	pr := pv
	pr.b = propMsg(tb, 2, 7, 3, 1, "x")
	pr.a = propMsg(tb, 2, 7, 3, types.NoRound, "x")
	add("valid proposal valid round", pr.String(), 0, "valid: validator 2 kind proposal height 7 round 3")

	same := func(name string, f file, want string) { add(name, f.String(), 1, "invalid: "+want) }
	f := g
	f.b = voteMsg(tb, genesisChain, 3, 3, types.KindPrevote, 7, 3, val("y"))
	same("1 other validator in b", f, "same-key")
	f = g
	f.b = voteMsg(tb, genesisChain, 2, 2, types.KindPrevote, 8, 3, val("y"))
	same("2 other height", f, "same-key")
	f = g
	f.b = voteMsg(tb, genesisChain, 2, 2, types.KindPrevote, 7, 4, val("y"))
	same("3 other round", f, "same-key")
	f = g
	f.b = voteMsg(tb, genesisChain, 2, 2, types.KindPrecommit, 7, 3, val("y"))
	same("4 other kind", f, "same-key")
	f = g
	f.b = f.a
	same("5 equal sign bytes, same signature", f, "equal")
	f = g
	f.b = msg{f.a.sb, voteMsg(tb, genesisChain, 3, 2, types.KindPrevote, 7, 3, val("x")).sig} // same bytes, another signature
	same("5b equal sign bytes, other signature", f, "equal")
	f = g
	f.a.sig = bytes.Clone(f.a.sig)
	f.a.sig[0] ^= 1
	same("6a bad signature in a", f, "signature-a")
	f = g
	f.b.sig = bytes.Clone(f.b.sig)
	f.b.sig[63] ^= 1
	same("6b bad signature in b", f, "signature-b")
	f = g
	f.a.sig = voteMsg(tb, genesisChain, 3, 2, types.KindPrevote, 7, 3, val("x")).sig // a signature of validator 3 over the same bytes
	same("7a signature of another validator in a", f, "signature-a")
	f = g
	f.b.sig = voteMsg(tb, genesisChain, 3, 2, types.KindPrevote, 7, 3, val("y")).sig
	same("7b signature of another validator in b", f, "signature-b")
	f = g
	f.chain = "other-chain"
	f.a, f.b = voteMsg(tb, "other-chain", 2, 2, types.KindPrevote, 7, 3, val("x")), voteMsg(tb, "other-chain", 2, 2, types.KindPrevote, 7, 3, val("y"))
	same("8 chain ID is not the genesis chain ID", f, "chain")
	f = g
	f.val = "9"
	f.a, f.b = voteMsg(tb, genesisChain, 2, 9, types.KindPrevote, 7, 3, val("x")), voteMsg(tb, genesisChain, 2, 9, types.KindPrevote, 7, 3, val("y"))
	same("9 validator index is not in the genesis", f, "validator")
	for name, mut := range map[string]func(*file){
		"10a chain_id": func(f *file) { f.chain = "x" }, "10b validator_index": func(f *file) { f.val = "3" },
		"10c kind": func(f *file) { f.kind = "precommit" }, "10d height": func(f *file) { f.h = "8" }, "10e round": func(f *file) { f.r = "4" },
	} {
		f = g
		mut(&f)
		same("fields "+name, f, "fields")
	}
	f = g
	f.b.sb = append(bytes.Clone(f.b.sb), 0)
	same("11a one extra byte", f, "sign-bytes")
	f = g
	f.a.sb = bytes.Clone(f.a.sb)
	f.a.sb[len(f.a.sb)-35] = 2 // the flag byte of the value: flag, 32 hash bytes, u16 validator index
	same("11b flag byte 2", f, "sign-bytes")

	// (12) strict JSON.
	text := g.String()
	sigA := fmt.Sprintf("%x", g.a.sig)
	js := func(name, t string) { add("12 "+name, t, 1, "invalid: json") }
	js("unknown field", strings.Replace(text, `{"chain_id"`, `{"extra":1,"chain_id"`, 1))
	js("missing field", strings.Replace(text, `"round":3,`, ``, 1))
	js("second value", text+"\n{}")
	js("bad hex", strings.Replace(text, `"sign_bytes_hex":"`, `"sign_bytes_hex":"zz`, 1))
	js("63-byte signature", strings.Replace(text, sigA, sigA[2:], 1))
	js("duplicate key", strings.Replace(text, `"validator_index":2,`, `"validator_index":2,"validator_index":2,`, 1))
	js("case-folded key", strings.Replace(text, `"validator_index"`, `"Validator_Index"`, 1))
	js("null", strings.Replace(text, `"round":3`, `"round":null`, 1))
	js("uppercase hex", strings.Replace(text, fmt.Sprintf("%x", g.a.sb), fmt.Sprintf("%X", g.a.sb), 1))
	js("1.0", strings.Replace(text, `"round":3`, `"round":1.0`, 1))
	js("1e3", strings.Replace(text, `"round":3`, `"round":1e3`, 1))
	js("-1", strings.Replace(text, `"round":3`, `"round":-1`, 1))

	// (13) a file above the limit, (14) an empty file.
	add("13 above the size limit", text+strings.Repeat(" ", evidence.MaxSize), 1, "invalid: size")
	add("13b exactly the limit plus one", text+strings.Repeat(" ", evidence.MaxSize+1-len(text)), 1, "invalid: size")
	add("14 empty file", "", 1, "invalid: json")
	return cases
}

// AC-08 (R-06, R-07; C7; T-07; A-02): each valid file, each variant and the
// check names.
func TestEV_AC08_VerifyFiles(t *testing.T) {
	dir := t.TempDir()
	gen := writeGenesis(t, dir)
	for i, c := range evidenceCases(t) {
		p := filepath.Join(dir, fmt.Sprintf("e%d.json", i))
		if err := os.WriteFile(p, []byte(c.text), 0o600); err != nil {
			t.Fatal(err)
		}
		code, out, errs := exec3("evidence", "verify", "--genesis", gen, p)
		if code != c.exit {
			t.Errorf("%s: exit %d, want %d (stdout %q, stderr %q)", c.name, code, c.exit, out, errs)
			continue
		}
		lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
		if len(lines) != 1 {
			t.Errorf("%s: %d lines: %q", c.name, len(lines), out)
			continue
		}
		if c.exit == 0 && lines[0] != c.line {
			t.Errorf("%s: line %q, want %q", c.name, lines[0], c.line)
		}
		// The name is followed by a space and a detail, or by nothing.
		if c.exit == 1 && lines[0] != c.line && !strings.HasPrefix(lines[0], c.line+" ") {
			t.Errorf("%s: line %q, want prefix %q", c.name, lines[0], c.line)
		}
	}
}

// AC-08: the usage cases and the file and genesis errors give exit 2.
func TestEV_AC08_UsageAndFileErrors(t *testing.T) {
	dir := t.TempDir()
	gen := writeGenesis(t, dir)
	ev := filepath.Join(dir, "e.json")
	if err := os.WriteFile(ev, []byte(good(t).String()), 0o600); err != nil {
		t.Fatal(err)
	}
	badGen := filepath.Join(dir, "bad-genesis.json")
	if err := os.WriteFile(badGen, []byte(`{"chain_id":"x"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, args := range map[string][]string{
		"no arguments":       {"evidence"},
		"unknown subcommand": {"evidence", "list"},
		"no genesis":         {"evidence", "verify", ev},
		"no file":            {"evidence", "verify", "--genesis", gen},
		"two files":          {"evidence", "verify", "--genesis", gen, ev, ev},
		"missing file":       {"evidence", "verify", "--genesis", gen, filepath.Join(dir, "none.json")},
		"directory":          {"evidence", "verify", "--genesis", gen, dir},
		"missing genesis":    {"evidence", "verify", "--genesis", filepath.Join(dir, "none.json"), ev},
		"genesis not valid":  {"evidence", "verify", "--genesis", badGen, ev},
		"unknown flag":       {"evidence", "verify", "--genesis", gen, "--x", ev},
	} {
		if code, out, errs := exec3(args...); code != 2 || out != "" || errs == "" {
			t.Errorf("%s: exit %d, stdout %q, stderr %q, want exit 2, no stdout and a message", name, code, out, errs)
		}
	}
	// The control: the same arguments with the good file give exit 0.
	if code, _, errs := exec3("evidence", "verify", "--genesis", gen, ev); code != 0 {
		t.Fatalf("control: exit %d: %s", code, errs)
	}
	// The usage text names the new command, and keygen is the same.
	if _, _, errs := exec3(); !strings.Contains(errs, "evidence verify --genesis <file> <evidence.json>") || !strings.Contains(errs, "keygen --n <n> --out <dir>") {
		t.Errorf("usage text: %q", errs)
	}
}

// The files of AC-08 are the seeds of the fuzz target (AC-09).
//
// The target: the decoder never panics; the verifier never panics on a decoded
// value; a decode that succeeds, encoded again and decoded again, gives the same
// Evidence; and the encoder output is in the A-01 form (lowercase hex, plain
// integers), so it decodes again.
func FuzzEvidenceFile(f *testing.F) {
	for _, c := range evidenceCases(f) {
		if len(c.text) <= 4096 { // the oversize seeds are in the unit test
			f.Add([]byte(c.text))
		}
	}
	vs := cliSet()
	f.Fuzz(func(t *testing.T, data []byte) {
		ev, err := evidence.Decode(data)
		if err != nil {
			return
		}
		evidence.Verify(ev, genesisChain, vs)
		j, err := ev.MarshalJSON()
		if err != nil {
			t.Fatalf("decoded Evidence does not encode: %v", err)
		}
		again, err := evidence.Decode(j)
		if err != nil || !again.Equal(ev) {
			t.Fatalf("encode and decode again gives %+v (%v), want %+v", again, err, ev)
		}
	})
}
