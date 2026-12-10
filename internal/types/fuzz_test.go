package types

import (
	"bytes"
	"testing"
)

// Each decoder fuzz target checks two things: no panic, and the canonical
// property (a successful decode re-encodes to exactly the input bytes).

func addSeeds(f *testing.F, names ...string) {
	// The seed corpus comes from the golden vectors.
	for _, v := range goldenVectors(f) {
		for _, n := range names {
			if v.name == n {
				f.Add(v.data)
			}
		}
	}
}

func FuzzDecodeSignBytes(f *testing.F) {
	addSeeds(f, "signbytes_proposal", "signbytes_prevote", "signbytes_prevote_nil", "signbytes_precommit")
	f.Fuzz(func(t *testing.T, in []byte) {
		body, err := DecodeSignBytes(in)
		if err != nil {
			return
		}
		var again []byte
		if body.Proposal != nil {
			again, err = body.Proposal.SignBytes(body.ChainID)
		} else {
			again, err = body.Vote.SignBytes(body.ChainID)
		}
		if err != nil || !bytes.Equal(again, in) {
			t.Fatalf("not canonical: %x -> %x (%v)", in, again, err)
		}
	})
}

func FuzzDecodeFrame(f *testing.F) {
	addSeeds(f, "frame_vote", "frame_hello", "frame_proposal")
	f.Fuzz(func(t *testing.T, in []byte) {
		typ, body, err := DecodeFrame(in)
		if err != nil {
			return
		}
		again, err := EncodeFrame(typ, body)
		if err != nil || !bytes.Equal(again, in) {
			t.Fatalf("not canonical: %x -> %x (%v)", in, again, err)
		}
		// The stream reader agrees with the buffer decoder.
		typ2, body2, err := ReadFrame(bytes.NewReader(in))
		if err != nil || typ2 != typ || !bytes.Equal(body2, body) {
			t.Fatalf("ReadFrame differs: %v", err)
		}
	})
}

func FuzzReadFrame(f *testing.F) {
	addSeeds(f, "frame_vote", "frame_hello")
	f.Add([]byte{0xFF, 0xFF, 0xFF, 0xFF, 1})
	f.Fuzz(func(t *testing.T, in []byte) {
		// Reads at most one frame from an arbitrary stream; must not panic.
		_, _, _ = ReadFrame(bytes.NewReader(in))
	})
}

func FuzzDecodeProposal(f *testing.F) {
	addSeeds(f, "body_proposal")
	f.Fuzz(func(t *testing.T, in []byte) {
		m, err := DecodeProposal(in)
		if err != nil {
			return
		}
		again, err := m.Encode()
		if err != nil || !bytes.Equal(again, in) {
			t.Fatalf("not canonical: %x -> %x (%v)", in, again, err)
		}
	})
}

func FuzzDecodeVote(f *testing.F) {
	addSeeds(f, "body_vote")
	f.Fuzz(func(t *testing.T, in []byte) {
		m, err := DecodeVote(in)
		if err != nil {
			return
		}
		again, err := m.Encode()
		if err != nil || !bytes.Equal(again, in) {
			t.Fatalf("not canonical: %x -> %x (%v)", in, again, err)
		}
	})
}

func FuzzDecodeHello(f *testing.F) {
	addSeeds(f, "body_hello")
	f.Fuzz(func(t *testing.T, in []byte) {
		m, err := DecodeHello(in)
		if err != nil {
			return
		}
		again, err := m.Encode()
		if err != nil || !bytes.Equal(again, in) {
			t.Fatalf("not canonical: %x -> %x (%v)", in, again, err)
		}
	})
}

func FuzzDecodeBlock(f *testing.F) {
	addSeeds(f, "block1", "block2")
	f.Fuzz(func(t *testing.T, in []byte) {
		b, err := DecodeBlock(in)
		if err != nil {
			return
		}
		again, err := b.Encode()
		if err != nil || !bytes.Equal(again, in) {
			t.Fatalf("not canonical: %x -> %x (%v)", in, again, err)
		}
		_ = b.Hash()
	})
}

func FuzzDecodeCommit(f *testing.F) {
	addSeeds(f, "commit")
	f.Fuzz(func(t *testing.T, in []byte) {
		c, err := DecodeCommit(in)
		if err != nil {
			return
		}
		again, err := c.Encode()
		if err != nil || !bytes.Equal(again, in) {
			t.Fatalf("not canonical: %x -> %x (%v)", in, again, err)
		}
	})
}
