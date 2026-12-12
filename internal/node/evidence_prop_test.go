package node

// AC-16 of task evidence (R-10, PC-14): the property test, and the helper for
// the key material check of AC-11.

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/hex"
	"math/rand/v2"
	"reflect"
	"testing"

	"github.com/adverax/consensus/internal/consensus"
	"github.com/adverax/consensus/internal/evidence"
	"github.com/adverax/consensus/internal/types"
)

// secrets returns the usual text forms of the seed and the private key.
func secrets(k ed25519.PrivateKey) []string {
	var out []string
	for _, b := range [][]byte{k.Seed(), k} {
		out = append(out, hex.EncodeToString(b), base64.StdEncoding.EncodeToString(b), base64.RawStdEncoding.EncodeToString(b),
			base64.URLEncoding.EncodeToString(b), base64.RawURLEncoding.EncodeToString(b))
	}
	return out
}

type evKey struct {
	v    types.ValidatorIndex
	h    types.Height
	r    types.Round
	kind types.Kind
}

// advanceFrames are the frames that make node 0 decide height h (round 0): the
// proposal of the proposer (if it is not node 0) and the votes of 1 and 2.
func advanceFrames(t *testing.T, tc *testChain, h types.Height) [][]byte {
	var out [][]byte
	if p := consensus.Proposer(validators(4), h, 0); p != 0 {
		out = append(out, prop(t, int(p), 0, tc.blocks[h-1]))
	}
	v := types.ValueOf(tc.hash(h))
	for _, k := range []types.Kind{types.KindPrevote, types.KindPrecommit} {
		for _, from := range []int{1, 2} {
			out = append(out, vote(t, from, k, h, 0, v))
		}
	}
	return out
}

// frameKey returns the key and the sign bytes of the vote or proposal in a frame.
func frameKey(t *testing.T, f []byte) (evKey, []byte) {
	t.Helper()
	typ, body, err := types.DecodeFrame(f)
	if err != nil {
		t.Fatal(err)
	}
	if typ == types.FrameProposal {
		m, err := types.DecodeProposal(body)
		if err != nil {
			t.Fatal(err)
		}
		p := m.Proposal.Proposal
		sb, _ := p.SignBytes(chainID)
		return evKey{p.Validator, p.Height, p.Round, types.KindProposal}, sb
	}
	m, err := types.DecodeVote(body)
	if err != nil {
		t.Fatal(err)
	}
	v := m.Vote.Vote
	sb, _ := v.SignBytes(chainID)
	return evKey{v.Validator, v.Height, v.Round, v.Kind}, sb
}

// AC-16 (R-10; PC-14): random sequences of signed messages of validators 1..3
// (equivocations, duplicates, kinds, rounds, heights h and h+1, bad signatures
// and height changes). Properties: not more than one Evidence per key; each
// Evidence is made of messages that the test sent, and passes the verifier (after
// the JSON round trip); and the node with the detector and the node whose
// detector gets no messages have the same core inputs, actions, frames, timers
// and buffer.
func TestEV_AC16_PropertyRandomSequences(t *testing.T) {
	tc := buildChain(t, 4)
	vs := validators(4)
	total, made, heights := 0, 0, 0
	checkSeeds(t, 200, func(rnd *rand.Rand) bool {
		a := newRealRig(t, 0, 4)
		if err := a.n.Start(); err != nil {
			t.Fatal(err)
		}
		sent := map[evKey]map[string]bool{} // key -> sign bytes of the valid messages that reached step 4 or 5
		var seq [][]byte
		deliver := func(f []byte) {
			seq = append(seq, f)
			a.send(t, f)
		}
		steps := 12 + rnd.IntN(24)
		for range steps {
			cur := a.n.Height() + 1
			if rnd.IntN(10) == 0 && cur <= 4 {
				for _, f := range advanceFrames(t, tc, cur) {
					k, sb := frameKey(t, f)
					if sent[k] == nil {
						sent[k] = map[string]bool{}
					}
					sent[k][string(sb)] = true
					deliver(f)
				}
				continue
			}
			h := cur
			switch rnd.IntN(20) {
			case 0:
				h = cur + 2
			case 1, 2, 3, 4, 5, 6:
				h = cur + 1
			case 7:
				if cur > 1 {
					h = cur - 1
				}
			}
			from := 2
			if rnd.IntN(3) == 0 {
				from = 1 + rnd.IntN(3)
			}
			round := types.Round(rnd.IntN(6))
			var m sentMsg
			var k evKey
			if rnd.IntN(5) == 0 {
				vr := types.NoRound
				if round > 0 && rnd.IntN(2) == 0 {
					vr = types.Round(rnd.IntN(int(round)))
				}
				m = evProp(t, from, h, round, vr, byte(1+rnd.IntN(3)))
				k = evKey{types.ValidatorIndex(from), h, round, types.KindProposal}
			} else {
				kind := types.KindPrevote
				if rnd.IntN(2) == 0 {
					kind = types.KindPrecommit
				}
				val := types.Value{}
				if n := rnd.IntN(4); n < 3 {
					val = tagValue(string(rune('x' + n)))
				}
				m = evVote(t, from, kind, h, round, val)
				if rnd.IntN(12) == 0 {
					bad := bytes.Clone(m.frame)
					bad[len(bad)-1] ^= 1 // a bad signature: no step 2, no Evidence
					deliver(bad)
					continue
				}
				k = evKey{types.ValidatorIndex(from), h, round, kind}
			}
			if h == cur || h == cur+1 {
				if sent[k] == nil {
					sent[k] = map[string]bool{}
				}
				sent[k][string(m.msg.SignBytes)] = true
			}
			deliver(m.frame)
			if rnd.IntN(8) == 0 { // a duplicate
				deliver(m.frame)
			}
		}
		ok := true
		fail := func(format string, args ...any) { ok = false; t.Errorf(format, args...) }
		seen := map[evKey]bool{}
		for _, ev := range a.n.Evidence() {
			k := evKey{ev.Validator, ev.Height, ev.Round, ev.Kind}
			if seen[k] {
				fail("two Evidence for key %+v", k)
			}
			seen[k] = true
			if !sent[k][string(ev.A.SignBytes)] || !sent[k][string(ev.B.SignBytes)] || bytes.Equal(ev.A.SignBytes, ev.B.SignBytes) {
				fail("Evidence %+v is not made of two different sent messages of its key", k)
			}
			j, err := ev.MarshalJSON()
			if err != nil {
				t.Fatal(err)
			}
			dec, err := evidence.Decode(j)
			if err != nil {
				fail("decode: %v", err)
				continue
			}
			if res, ce := evidence.Verify(dec, chainID, vs); ce != nil || res.Validator != ev.Validator || res.Height != ev.Height || res.Round != ev.Round || res.Kind != ev.Kind {
				fail("verifier: %+v %v", res, ce)
			}
		}
		b := newRealRig(t, 0, 4)
		b.n.noDetect = true
		if err := b.n.Start(); err != nil {
			t.Fatal(err)
		}
		for _, f := range seq {
			b.send(t, f)
		}
		if !reflect.DeepEqual(traceOf(a), traceOf(b)) {
			fail("the node with the detector differs from the node without it")
		}
		if b.n.EvidenceCount() != 0 {
			fail("the node without detection made Evidence")
		}
		total++
		made += a.n.EvidenceCount()
		heights += int(a.n.Height())
		return ok
	})
	t.Logf("%d sequences, %d Evidence, %d height changes in total", total, made, heights)
	if made == 0 || heights == 0 {
		t.Fatalf("non-vacuity: %d Evidence, %d height changes", made, heights)
	}
}
