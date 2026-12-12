package evidence

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/adverax/consensus/internal/types"
)

const testChain = "ev-chain"

func testKey(i int) ed25519.PrivateKey {
	return ed25519.NewKeyFromSeed(bytes.Repeat([]byte{byte(i + 1)}, ed25519.SeedSize))
}

func testSet() types.ValidatorSet {
	vs := types.ValidatorSet{Keys: make([]types.PublicKey, 4)}
	for i := range vs.Keys {
		copy(vs.Keys[i][:], testKey(i).Public().(ed25519.PublicKey))
	}
	return vs
}

func hashOf(s string) types.Hash { return types.HashBytes([]byte(s)) }

// vote signs a vote of validator v (with the key of signer) and returns it as an
// observed message.
func vote(t testing.TB, signer, v int, kind types.Kind, h types.Height, r types.Round, val types.Value) Observed {
	t.Helper()
	sv, err := types.SignVote(testKey(signer), testChain, types.Vote{Kind: kind, Height: h, Round: r, Value: val, Validator: types.ValidatorIndex(v)})
	if err != nil {
		t.Fatal(err)
	}
	sb, err := sv.Vote.SignBytes(testChain)
	if err != nil {
		t.Fatal(err)
	}
	return Observed{Validator: sv.Vote.Validator, Kind: kind, Height: h, Round: r, SignBytes: sb, Sig: sv.Sig}
}

func proposal(t testing.TB, v int, h types.Height, r, validRound types.Round, val string) Observed {
	t.Helper()
	sp, err := types.SignProposal(testKey(v), testChain, types.Proposal{Height: h, Round: r, ValidRound: validRound, Value: hashOf(val), Validator: types.ValidatorIndex(v)})
	if err != nil {
		t.Fatal(err)
	}
	sb, err := sp.Proposal.SignBytes(testChain)
	if err != nil {
		t.Fatal(err)
	}
	return Observed{Validator: sp.Proposal.Validator, Kind: types.KindProposal, Height: h, Round: r, SignBytes: sb, Sig: sp.Sig}
}

// pair makes the Evidence that the detector must make for two observed messages
// of one key (oracle: C7, written here, not taken from the detector).
func pair(a, b Observed) Evidence {
	return Evidence{ChainID: testChain, Validator: a.Validator, Kind: a.Kind, Height: a.Height, Round: a.Round,
		A: Message{a.SignBytes, a.Sig}, B: Message{b.SignBytes, b.Sig}}
}

func val(s string) types.Value { return types.ValueOf(hashOf(s)) }

// AC-15 (R-01, C7): the same sign bytes with another 64-byte signature make no
// Evidence; the comparison is on the canonical sign bytes only.
func TestEV_AC15_SameSignBytesOtherSignatureMakeNoEvidence(t *testing.T) {
	d := NewDetector(testChain, 4)
	first := vote(t, 2, 2, types.KindPrevote, 5, 0, val("x"))
	second := first
	second.Sig[0] ^= 0xff // another signature (not valid: the detector gets only verified messages in the node)
	if _, ok := d.Observe(5, first); ok {
		t.Fatal("first message made Evidence")
	}
	if _, ok := d.Observe(5, second); ok {
		t.Fatal("same sign bytes with another signature made Evidence")
	}
	if d.Len() != 0 {
		t.Fatalf("%d Evidence", d.Len())
	}
	// A different value for the same key is an equivocation.
	if _, ok := d.Observe(5, vote(t, 2, 2, types.KindPrevote, 5, 0, val("y"))); !ok {
		t.Fatal("conflicting value made no Evidence")
	}
}

func TestEV_Detector_KeyIsValidatorHeightRoundKind(t *testing.T) {
	d := NewDetector(testChain, 4)
	msgs := []Observed{
		vote(t, 2, 2, types.KindPrevote, 5, 0, val("x")),
		vote(t, 2, 2, types.KindPrecommit, 5, 0, val("y")), // other kind
		vote(t, 2, 2, types.KindPrevote, 5, 1, val("y")),   // other round
		vote(t, 2, 2, types.KindPrevote, 6, 0, val("y")),   // other height (h+1)
		vote(t, 3, 3, types.KindPrevote, 5, 0, val("y")),   // other validator
		vote(t, 2, 2, types.KindPrevote, 5, 0, val("x")),   // the same message
		proposal(t, 2, 5, 0, types.NoRound, "x"),           // other kind (proposal)
	}
	for _, m := range msgs {
		if _, ok := d.Observe(5, m); ok {
			t.Fatalf("message %+v made Evidence", m)
		}
	}
}

func TestEV_Detector_ProposalValidRoundDiffers(t *testing.T) {
	d := NewDetector(testChain, 4)
	a := proposal(t, 2, 5, 1, types.NoRound, "x")
	b := proposal(t, 2, 5, 1, 0, "x")
	d.Observe(5, a)
	ev, ok := d.Observe(5, b)
	if !ok || !ev.Equal(pair(a, b)) {
		t.Fatalf("ok=%v ev=%+v", ok, ev)
	}
}

func TestEV_Detector_OneEvidencePerKeyAcrossHeightChange(t *testing.T) {
	d := NewDetector(testChain, 4)
	d.Observe(5, vote(t, 2, 2, types.KindPrevote, 6, 0, val("x")))
	if _, ok := d.Observe(5, vote(t, 2, 2, types.KindPrevote, 6, 0, val("y"))); !ok {
		t.Fatal("no Evidence at h+1")
	}
	d.Advance(6)
	if _, ok := d.Observe(6, vote(t, 2, 2, types.KindPrevote, 6, 0, val("z"))); ok {
		t.Fatal("second Evidence for one key")
	}
	if d.Len() != 1 {
		t.Fatalf("%d Evidence", d.Len())
	}
}

func TestEV_Detector_AdvanceRemovesOldHeight(t *testing.T) {
	d := NewDetector(testChain, 4)
	d.Observe(5, vote(t, 2, 2, types.KindPrevote, 5, 0, val("x")))
	d.Observe(5, vote(t, 2, 2, types.KindPrevote, 6, 0, val("x")))
	if d.Records(5) != 1 || d.Records(6) != 1 {
		t.Fatalf("records %d %d", d.Records(5), d.Records(6))
	}
	d.Advance(6)
	if d.Records(5) != 0 || d.Records(6) != 1 {
		t.Fatalf("after the move: records %d %d, want 0 and 1", d.Records(5), d.Records(6))
	}
	d.Advance(9) // a jump: nothing is kept
	if d.Records(6) != 0 {
		t.Fatal("a jump kept a record")
	}
}

func TestEV_Detector_ListIsACopy(t *testing.T) {
	d := NewDetector(testChain, 4)
	d.Observe(5, vote(t, 2, 2, types.KindPrevote, 5, 0, val("x")))
	d.Observe(5, vote(t, 2, 2, types.KindPrevote, 5, 0, val("y")))
	l := d.List()
	want := l[0].Clone()
	l[0].A.SignBytes[0] ^= 1
	l[0].Round = 77
	l[0] = Evidence{}
	if got := d.List(); len(got) != 1 || !got[0].Equal(want) {
		t.Fatalf("the detector list changed through a copy: %+v", got)
	}
}

// ---- codec and verifier ---------------------------------------------------------

func goldenEvidence(t testing.TB) Evidence {
	t.Helper()
	return pair(vote(t, 2, 2, types.KindPrevote, 7, 3, val("x")), vote(t, 2, 2, types.KindPrevote, 7, 3, val("y")))
}

func TestEV_Codec_RoundTripAllKinds(t *testing.T) {
	list := []Evidence{
		goldenEvidence(t),
		pair(vote(t, 2, 2, types.KindPrecommit, 7, 0, val("x")), vote(t, 2, 2, types.KindPrecommit, 7, 0, types.Value{})),
		pair(proposal(t, 2, 7, 4, types.NoRound, "x"), proposal(t, 2, 7, 4, 2, "x")),
	}
	for _, ev := range list {
		j, err := ev.MarshalJSON()
		if err != nil {
			t.Fatal(err)
		}
		got, err := Decode(j)
		if err != nil || !got.Equal(ev) {
			t.Fatalf("%s: err=%v got=%+v", j, err, got)
		}
		if res, ce := Verify(got, testChain, testSet()); ce != nil || res.Validator != 2 || res.Kind != ev.Kind || res.Height != 7 || res.Round != ev.Round {
			t.Fatalf("verify: %+v %v", res, ce)
		}
	}
	b, err := EncodeList(nil)
	if err != nil || string(b) != "[]" {
		t.Fatalf("empty list: %q %v", b, err)
	}
}

// The strict decoder (R-07). The inputs are written here, as text.
func TestEV_Codec_StrictDecoder(t *testing.T) {
	good, _ := goldenEvidence(t).MarshalJSON()
	g := string(good)
	a := goldenEvidence(t)
	sbA, sigA := hex.EncodeToString(a.A.SignBytes), hex.EncodeToString(a.A.Sig[:])
	replace := func(old, new string) string {
		if !strings.Contains(g, old) {
			t.Fatalf("%q is not in %s", old, g)
		}
		return strings.Replace(g, old, new, 1)
	}
	cases := map[string]string{
		"unknown field":       replace(`{"chain_id"`, `{"extra":1,"chain_id"`),
		"missing field":       replace(`"round":3,`, ``),
		"missing a field":     replace(`"signature_hex":"`+sigA+`"`, `"x":"00"`),
		"duplicate key":       replace(`"validator_index":2,`, `"validator_index":2,"validator_index":2,`),
		"case folded key":     replace(`"validator_index"`, `"Validator_Index"`),
		"null number":         replace(`"round":3`, `"round":null`),
		"null string":         replace(`"kind":"prevote"`, `"kind":null`),
		"null object":         replace(`"b":{`, `"b":null,"c":{`),
		"second value":        g + ` {}`,
		"second value junk":   g + `x`,
		"bad hex":             replace(sbA, "zz"+sbA[2:]),
		"odd hex":             replace(sbA, sbA[1:]),
		"uppercase hex":       replace(sbA, strings.ToUpper(sbA)),
		"float":               replace(`"round":3`, `"round":3.0`),
		"exponent":            replace(`"round":3`, `"round":3e0`),
		"negative":            replace(`"round":3`, `"round":-1`),
		"leading zero":        replace(`"round":3`, `"round":03`),
		"string number":       replace(`"round":3`, `"round":"3"`),
		"round too big":       replace(`"round":3`, `"round":2147483648`),
		"validator too big":   replace(`"validator_index":2`, `"validator_index":65536`),
		"short signature":     replace(sigA, sigA[2:]),
		"long signature":      replace(sigA, sigA+"00"),
		"unknown kind":        replace(`"prevote"`, `"vote"`),
		"numeric kind":        replace(`"kind":"prevote"`, `"kind":2`),
		"upper kind":          replace(`"prevote"`, `"Prevote"`),
		"array":               `[` + g + `]`,
		"empty":               ``,
		"white space only":    " \n",
		"truncated":           g[:len(g)-1],
		"not an object":       `1`,
		"object member array": replace(`"a":{`, `"a":[{`),
	}
	for name, in := range cases {
		_, err := Decode([]byte(in))
		var ce *CheckError
		if !errors.As(err, &ce) || ce.Check != CheckJSON {
			t.Errorf("%s: err = %v, want check json", name, err)
		}
	}
	// Free key order and white space are accepted.
	free := "\n {\"b\": " + g[strings.Index(g, `"b":`)+4:len(g)-1] + ",\n\"a\":" + g[strings.Index(g, `"a":`)+4:strings.Index(g, `,"b":`)] +
		`, "round": 3, "height":7,"kind":"prevote","validator_index":2,"chain_id":"` + testChain + "\"}\n"
	if got, err := Decode([]byte(free)); err != nil || !got.Equal(goldenEvidence(t)) {
		t.Fatalf("free order: %v %s", err, free)
	}
}

func TestEV_Codec_DecodeNeverPanicsOnBadBytes(t *testing.T) {
	good, _ := goldenEvidence(t).MarshalJSON()
	for i := range good { // each prefix and each single-byte change
		Decode(good[:i])
		c := bytes.Clone(good)
		c[i] ^= 0x55
		Decode(c)
	}
	Decode([]byte(strings.Repeat("[", 100000)))
	Decode([]byte(strings.Repeat(`{"a":`, 10000)))
}

// countReader gives endless bytes and counts what it gave.
type countReader struct{ n int64 }

func (c *countReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = ' '
	}
	c.n += int64(len(p))
	return len(p), nil
}

// AC-08 (13): the decoder reads not more than the limit + 1 bytes of a 1 GiB input.
func TestEV_AC08_DecoderReadsNotMoreThanLimitPlusOne(t *testing.T) {
	c := &countReader{}
	_, err := Read(io.LimitReader(c, 1<<30))
	var ce *CheckError
	if !errors.As(err, &ce) || ce.Check != CheckSize {
		t.Fatalf("err = %v, want check size", err)
	}
	if c.n > MaxSize+1 {
		t.Fatalf("the decoder read %d bytes, limit+1 = %d", c.n, MaxSize+1)
	}
	// An input of exactly the limit is not a size failure.
	_, err = Decode(bytes.Repeat([]byte(" "), MaxSize))
	if !errors.As(err, &ce) || ce.Check != CheckJSON {
		t.Fatalf("limit-size input: %v, want json", err)
	}
}

// Verifier: one case per check (the CLI test covers the files).
func TestEV_Verify_ChecksInOrder(t *testing.T) {
	vs := testSet()
	good := goldenEvidence(t)
	check := func(name string, ev Evidence, chain string, want string) {
		t.Helper()
		_, ce := Verify(ev, chain, vs)
		if want == "" {
			if ce != nil {
				t.Errorf("%s: %v", name, ce)
			}
			return
		}
		if ce == nil || ce.Check != want {
			t.Errorf("%s: %v, want %s", name, ce, want)
		}
	}
	check("valid", good, testChain, "")
	e := good
	e.B.SignBytes = append(bytes.Clone(e.B.SignBytes), 0)
	check("extra byte", e, testChain, CheckSignBytes)
	e = pair(vote(t, 2, 2, types.KindPrevote, 7, 3, val("x")), vote(t, 2, 2, types.KindPrecommit, 7, 3, val("y")))
	check("kind", e, testChain, CheckSameKey)
	e = good
	e.Round = 4
	check("fields", e, testChain, CheckFields)
	check("chain", good, "other", CheckChain)
	e = pair(vote(t, 2, 9, types.KindPrevote, 7, 3, val("x")), vote(t, 2, 9, types.KindPrevote, 7, 3, val("y")))
	check("validator", e, testChain, CheckValidator)
	e = good
	e.B = e.A
	check("equal", e, testChain, CheckEqual)
	e = good
	e.A.Sig[5] ^= 1
	check("signature-a", e, testChain, CheckSignatureA)
	e = good
	e.B.Sig[5] ^= 1
	check("signature-b", e, testChain, CheckSignatureB)
	// Two checks fail: the earlier one is named.
	e = good
	e.A.Sig[5] ^= 1
	e.B.Sig[5] ^= 1
	check("both", e, testChain, CheckSignatureA)
}
