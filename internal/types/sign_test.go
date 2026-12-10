package types

import (
	"errors"
	"math/rand/v2"
	"reflect"
	"testing"
)

func TestSignBytesRoundTripAndCanonical(t *testing.T) {
	check(t, func(r *rand.Rand) bool {
		cid := genChainID(r)
		var sb []byte
		var err error
		var want SignBody
		if r.IntN(2) == 0 {
			p := genProposal(r)
			sb, err = p.SignBytes(cid)
			want = SignBody{ChainID: cid, Proposal: &p}
		} else {
			v := genVote(r)
			sb, err = v.SignBytes(cid)
			want = SignBody{ChainID: cid, Vote: &v}
		}
		if err != nil {
			t.Logf("encode: %v", err)
			return false
		}
		got, err := DecodeSignBytes(sb)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Logf("round trip: got %+v err %v", got, err)
			return false
		}
		// Unique canonical encoding: any mutated input that decodes re-encodes to itself.
		for i := 0; i < 8; i++ {
			m := mutate(r, sb)
			body, err := DecodeSignBytes(m)
			if err != nil {
				continue
			}
			var again []byte
			if body.Proposal != nil {
				again, err = body.Proposal.SignBytes(body.ChainID)
			} else {
				again, err = body.Vote.SignBytes(body.ChainID)
			}
			if err != nil || !reflect.DeepEqual(again, m) {
				t.Logf("non-canonical: %x decodes, re-encodes to %x (%v)", m, again, err)
				return false
			}
		}
		return true
	})
}

func mustSignBytes(b []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return b
}

func TestDecodeSignBytesRejects(t *testing.T) {
	prop := mustSignBytes(Proposal{Height: 5, Round: 2, ValidRound: 1, Value: Hash{1}, Validator: 3}.SignBytes(testChain))
	vote := mustSignBytes(Vote{Kind: KindPrevote, Height: 5, Round: 2, Value: ValueOf(Hash{1}), Validator: 3}.SignBytes(testChain))
	nilVote := mustSignBytes(Vote{Kind: KindPrecommit, Height: 5, Round: 2, Validator: 3}.SignBytes(testChain))

	// Offsets in the sign bytes of testChain (10 bytes): domain 0..15, len 16..17,
	// chain 18..27, kind 28, height 29..36, round 37..40, then proposal valid
	// round 41..44, flag 45; for a vote the flag is at 41.
	const kindOff, heightOff, roundOff, vrOff, propFlagOff, voteFlagOff = 28, 29, 37, 41, 45, 41
	with := func(b []byte, off int, v ...byte) []byte {
		c := append([]byte(nil), b...)
		copy(c[off:], v)
		return c
	}
	cases := []struct {
		name string
		in   []byte
		want error
	}{
		{"trailing byte", append(append([]byte(nil), prop...), 0), ErrTrailing},
		{"empty", nil, ErrTruncated},
		{"bad domain", with(prop, 0, 'x'), ErrDomain},
		{"chain id length 0", with(prop, 16, 0, 0), ErrRange},
		{"chain id length 65", with(prop, 16, 0, 65), ErrRange},
		{"kind 0", with(prop, kindOff, 0), ErrKind},
		{"kind 4", with(prop, kindOff, 4), ErrKind},
		{"height 0", with(prop, heightOff, 0, 0, 0, 0, 0, 0, 0, 0), ErrRange},
		{"round above 2^31-1", with(prop, roundOff, 0x80, 0, 0, 0), ErrRange},
		{"valid round equal to round", with(prop, vrOff, 0, 0, 0, 2), ErrRange},
		{"valid round below -1", with(prop, vrOff, 0x80, 0, 0, 0), ErrRange},
		{"proposal flag 2", with(prop, propFlagOff, 2), ErrFlag},
		{"proposal flag 0 (nil)", append(append(append([]byte(nil), prop[:propFlagOff]...), 0), prop[propFlagOff+33:]...), ErrRange},
		{"vote flag 2", with(vote, voteFlagOff, 2), ErrFlag},
		{"vote flag 0xFF", with(nilVote, voteFlagOff, 0xFF), ErrFlag},
	}
	for _, c := range cases {
		_, err := DecodeSignBytes(c.in)
		if err == nil || !errors.Is(err, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, err, c.want)
		}
	}
	for i := range prop { // every proper prefix is truncated
		if _, err := DecodeSignBytes(prop[:i]); !errors.Is(err, ErrTruncated) {
			t.Fatalf("prefix %d: %v", i, err)
		}
	}
	if _, err := DecodeSignBytes(vote); err != nil {
		t.Fatalf("valid vote: %v", err)
	}
}

func TestSignBytesEncoderRejects(t *testing.T) {
	good := Proposal{Height: 1, Round: 0, ValidRound: NoRound, Value: Hash{1}}
	bad := []Proposal{
		{Height: 0, Round: 0, ValidRound: NoRound},
		{Height: 1, Round: -1, ValidRound: NoRound},
		{Height: 1, Round: Round(-2147483648), ValidRound: NoRound},
		{Height: 1, Round: 0, ValidRound: 0},
		{Height: 1, Round: 3, ValidRound: 3},
		{Height: 1, Round: 3, ValidRound: -2},
	}
	if _, err := good.SignBytes(testChain); err != nil {
		t.Fatal(err)
	}
	for _, p := range bad {
		if _, err := p.SignBytes(testChain); !errors.Is(err, ErrRange) {
			t.Errorf("%+v: got %v", p, err)
		}
	}
	if _, err := good.SignBytes(""); !errors.Is(err, ErrRange) {
		t.Errorf("empty chain id: %v", err)
	}
	if _, err := (Vote{Kind: KindProposal, Height: 1}).SignBytes(testChain); !errors.Is(err, ErrKind) {
		t.Errorf("vote of kind proposal: %v", err)
	}
	if _, err := (Vote{Kind: KindPrevote, Height: 1, Value: Value{Hash: Hash{1}}}).SignBytes(testChain); !errors.Is(err, ErrRange) {
		t.Errorf("nil value with a hash: %v", err)
	}
}

// T-02: each single-bit flip of the sign bytes or of the signature fails verification.
func TestBitFlipFailsVerification(t *testing.T) {
	vs := testSet(4)
	key := testKey(2)
	pub := vs.Keys[2]
	msgs := map[string][]byte{
		"proposal":  mustSignBytes(Proposal{Height: 7, Round: 3, ValidRound: 1, Value: Hash{9}, Validator: 2}.SignBytes(testChain)),
		"prevote":   mustSignBytes(Vote{Kind: KindPrevote, Height: 7, Round: 3, Value: ValueOf(Hash{9}), Validator: 2}.SignBytes(testChain)),
		"precommit": mustSignBytes(Vote{Kind: KindPrecommit, Height: 7, Round: 3, Validator: 2}.SignBytes(testChain)),
	}
	for name, sb := range msgs {
		sig := Sign(key, sb)
		if !VerifySig(pub, sb, sig) {
			t.Fatalf("%s: valid signature rejected", name)
		}
		for bit := 0; bit < len(sb)*8; bit++ {
			c := append([]byte(nil), sb...)
			c[bit/8] ^= 1 << (bit % 8)
			if VerifySig(pub, c, sig) {
				t.Fatalf("%s: flip of sign bytes bit %d verifies", name, bit)
			}
		}
		for bit := 0; bit < len(sig)*8; bit++ {
			c := sig
			c[bit/8] ^= 1 << (bit % 8)
			if VerifySig(pub, sb, c) {
				t.Fatalf("%s: flip of signature bit %d verifies", name, bit)
			}
		}
	}
}

// T-03: a signature does not verify as another kind, another chain, or for another validator.
func TestReplayFails(t *testing.T) {
	vs := testSet(4)
	prevote := Vote{Kind: KindPrevote, Height: 7, Round: 3, Value: ValueOf(Hash{9}), Validator: 2}
	sv, err := SignVote(testKey(2), testChain, prevote)
	if err != nil {
		t.Fatal(err)
	}
	if !sv.Verify(testChain, vs) {
		t.Fatal("valid vote rejected")
	}
	as := sv
	as.Vote.Kind = KindPrecommit
	if as.Verify(testChain, vs) {
		t.Error("prevote signature verifies as precommit")
	}
	if sv.Verify("other-chain", vs) {
		t.Error("signature verifies on another chain")
	}
	other := sv
	other.Vote.Validator = 1
	if other.Verify(testChain, vs) {
		t.Error("signature verifies for another validator")
	}
	out := sv
	out.Vote.Validator = 9
	if out.Verify(testChain, vs) {
		t.Error("index outside the set verifies")
	}

	p := Proposal{Height: 7, Round: 3, ValidRound: NoRound, Value: Hash{9}, Validator: 2}
	sp, err := SignProposal(testKey(2), testChain, p)
	if err != nil || !sp.Verify(testChain, vs) {
		t.Fatalf("valid proposal rejected: %v", err)
	}
	asVote := SignedVote{Vote: Vote{Kind: KindPrevote, Height: 7, Round: 3, Value: ValueOf(Hash{9}), Validator: 2}, Sig: sp.Sig}
	if asVote.Verify(testChain, vs) {
		t.Error("proposal signature verifies as prevote")
	}
	if sp.Verify("other-chain", vs) {
		t.Error("proposal signature verifies on another chain")
	}
}
