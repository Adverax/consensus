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
		// Reads at most one frame from an arbitrary stream. It must not panic, and
		// an accepted frame encodes again to the bytes that the reader consumed.
		rd := bytes.NewReader(in)
		typ, body, err := ReadFrame(rd)
		if err != nil {
			return
		}
		consumed := in[:len(in)-rd.Len()]
		again, err := EncodeFrame(typ, body)
		if err != nil || !bytes.Equal(again, consumed) {
			t.Fatalf("not canonical: %x -> %x (%v)", consumed, again, err)
		}
		// The bounded reader accepts the same frame under a limit that holds it.
		rd2 := bytes.NewReader(in)
		typ2, body2, err := ReadFrameMax(rd2, uint32(1+len(body)))
		if err != nil || typ2 != typ || !bytes.Equal(body2, body) || rd2.Len() != rd.Len() {
			t.Fatalf("ReadFrameMax differs: %v", err)
		}
	})
}

func FuzzDecodeTx(f *testing.F) {
	addSeeds(f, "body_tx")
	f.Add(append(be32(0xFFFFFFFF), 1))
	f.Fuzz(func(t *testing.T, in []byte) {
		m, err := DecodeTx(in)
		if err != nil {
			return
		}
		again, err := m.Encode()
		if err != nil || !bytes.Equal(again, in) {
			t.Fatalf("not canonical: %x -> %x (%v)", in, again, err)
		}
	})
}

func FuzzDecodeBlockRequest(f *testing.F) {
	addSeeds(f, "body_block_request")
	f.Fuzz(func(t *testing.T, in []byte) {
		m, err := DecodeBlockRequest(in)
		if err != nil {
			return
		}
		again, err := m.Encode()
		if err != nil || !bytes.Equal(again, in) {
			t.Fatalf("not canonical: %x -> %x (%v)", in, again, err)
		}
	})
}

func FuzzDecodeBlockResponse(f *testing.F) {
	addSeeds(f, "body_block_response_notfound", "body_block_response_found")
	f.Fuzz(func(t *testing.T, in []byte) {
		m, err := DecodeBlockResponse(in)
		if err != nil {
			return
		}
		again, err := m.Encode()
		if err != nil || !bytes.Equal(again, in) {
			t.Fatalf("not canonical: %x -> %x (%v)", in, again, err)
		}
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
