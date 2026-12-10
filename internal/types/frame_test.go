package types

import (
	"bytes"
	"errors"
	"io"
	"math/rand/v2"
	"reflect"
	"runtime"
	"testing"
)

func TestProposalFrameRoundTripAndCanonical(t *testing.T) {
	check(t, func(r *rand.Rand) bool {
		blk := genBlock(r)
		blk.Header.ChainID = genChainID(r)
		m := ProposalMsg{ChainID: genChainID(r), Proposal: SignedProposal{Proposal: genProposal(r), Sig: genSig(r)}, Block: blk}
		body, err := m.Encode()
		if err != nil {
			t.Logf("encode: %v", err)
			return false
		}
		frame, err := EncodeFrame(FrameProposal, body)
		if err != nil {
			return false
		}
		typ, got, err := ReadFrame(bytes.NewReader(frame))
		if err != nil || typ != FrameProposal || !bytes.Equal(got, body) {
			return false
		}
		dec, err := DecodeProposal(got)
		if err != nil || !reflect.DeepEqual(dec, m) {
			t.Logf("round trip: err %v", err)
			return false
		}
		for i := 0; i < 8; i++ {
			mut := mutate(r, body)
			d, err := DecodeProposal(mut)
			if err != nil {
				continue
			}
			again, err := d.Encode()
			if err != nil || !bytes.Equal(again, mut) {
				t.Logf("non-canonical proposal body: %x", mut)
				return false
			}
		}
		return true
	})
}

func TestVoteAndHelloFrameRoundTripAndCanonical(t *testing.T) {
	check(t, func(r *rand.Rand) bool {
		vm := VoteMsg{ChainID: genChainID(r), Vote: SignedVote{Vote: genVote(r), Sig: genSig(r)}}
		hm := Hello{ChainID: genChainID(r), GenesisHash: genHash(r)}
		vb, err1 := vm.Encode()
		hb, err2 := hm.Encode()
		if err1 != nil || err2 != nil {
			return false
		}
		if d, err := DecodeVote(vb); err != nil || !reflect.DeepEqual(d, vm) {
			t.Logf("vote round trip: %v", err)
			return false
		}
		if d, err := DecodeHello(hb); err != nil || d != hm {
			t.Logf("hello round trip: %v", err)
			return false
		}
		for i := 0; i < 8; i++ {
			if mut := mutate(r, vb); true {
				if d, err := DecodeVote(mut); err == nil {
					if again, err := d.Encode(); err != nil || !bytes.Equal(again, mut) {
						t.Logf("non-canonical vote body: %x", mut)
						return false
					}
				}
			}
			if mut := mutate(r, hb); true {
				if d, err := DecodeHello(mut); err == nil {
					if again, err := d.Encode(); err != nil || !bytes.Equal(again, mut) {
						t.Logf("non-canonical hello body: %x", mut)
						return false
					}
				}
			}
		}
		return true
	})
}

func TestDecodeBodiesReject(t *testing.T) {
	vm := VoteMsg{ChainID: testChain, Vote: SignedVote{Vote: Vote{Kind: KindPrevote, Height: 1, Value: ValueOf(Hash{1})}}}
	vb := mustBytes(t, mustSignBytes(vm.Encode()), nil)
	if _, err := DecodeVote(append(vb, 0)); !errors.Is(err, ErrTrailing) {
		t.Errorf("vote trailing: %v", err)
	}
	if _, err := DecodeVote(vb[:len(vb)-1]); !errors.Is(err, ErrTruncated) {
		t.Errorf("vote truncated: %v", err)
	}
	pb := mustBytes(t, mustSignBytes(Proposal{Height: 1, ValidRound: NoRound, Value: Hash{1}}.SignBytes(testChain)), nil)
	if _, err := DecodeVote(append(pb, make([]byte, 64)...)); !errors.Is(err, ErrKind) {
		t.Errorf("proposal body as vote: %v", err)
	}
	if _, err := DecodeProposal(append(vb, make([]byte, 300)...)); !errors.Is(err, ErrKind) {
		t.Errorf("vote body as proposal: %v", err)
	}
	hb := mustBytes(t, mustSignBytes(Hello{ChainID: testChain}.Encode()), nil)
	if _, err := DecodeHello(append(hb, 0)); !errors.Is(err, ErrTrailing) {
		t.Errorf("hello trailing: %v", err)
	}
	if _, err := DecodeHello(append([]byte{0, 0}, hb[2+len(testChain):]...)); !errors.Is(err, ErrRange) {
		t.Errorf("hello empty chain id: %v", err)
	}
}

// countingReader counts the bytes that ReadFrame takes.
type countingReader struct {
	r io.Reader
	n int
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += n
	return n, err
}

// T-08: the length is checked before the payload buffer is allocated or read.
func TestReadFrameChecksSizeFirst(t *testing.T) {
	for _, n := range []uint32{0, MaxFrameSize + 1, 0xFFFFFFFF} {
		in := &countingReader{r: bytes.NewReader(append(be32(n), make([]byte, 64)...))}
		if _, _, err := ReadFrame(in); !errors.Is(err, ErrFrameSize) {
			t.Errorf("length %d: %v", n, err)
		}
		if in.n != 4 {
			t.Errorf("length %d: ReadFrame consumed %d bytes before it rejected the size", n, in.n)
		}
	}
	allocs := testing.AllocsPerRun(10, func() {
		_, _, _ = ReadFrame(bytes.NewReader(be32(0xFFFFFFFF)))
	})
	if allocs > 3 {
		t.Errorf("%v allocations for an oversize frame", allocs)
	}
	if _, _, err := DecodeFrame(be32(MaxFrameSize + 1)); !errors.Is(err, ErrFrameSize) {
		t.Errorf("DecodeFrame oversize: %v", err)
	}
}

func TestFrameRejects(t *testing.T) {
	good := mustBytes(t, mustSignBytes(EncodeFrame(FrameHello, []byte{1, 2, 3})), nil)
	if typ, body, err := DecodeFrame(good); err != nil || typ != FrameHello || !bytes.Equal(body, []byte{1, 2, 3}) {
		t.Fatalf("good frame: %v", err)
	}
	if _, _, err := DecodeFrame(append(append([]byte(nil), good...), 0)); !errors.Is(err, ErrTrailing) {
		t.Errorf("trailing: %v", err)
	}
	if _, _, err := DecodeFrame(good[:len(good)-1]); !errors.Is(err, ErrTruncated) {
		t.Errorf("truncated: %v", err)
	}
	for _, typ := range []byte{0, 7, 255} {
		f := append(be32(1), typ)
		if _, _, err := DecodeFrame(f); !errors.Is(err, ErrFrameType) {
			t.Errorf("type %d in DecodeFrame: %v", typ, err)
		}
		if _, _, err := ReadFrame(bytes.NewReader(f)); !errors.Is(err, ErrFrameType) {
			t.Errorf("type %d in ReadFrame: %v", typ, err)
		}
	}
	if _, err := EncodeFrame(FrameType(0), nil); !errors.Is(err, ErrFrameType) {
		t.Errorf("encode unknown type: %v", err)
	}
	if _, err := EncodeFrame(FrameTx, make([]byte, MaxFrameSize)); !errors.Is(err, ErrFrameSize) {
		t.Errorf("encode oversize: %v", err)
	}
	if _, _, err := ReadFrame(bytes.NewReader(nil)); err != io.EOF {
		t.Errorf("empty stream: %v", err)
	}
	if _, _, err := ReadFrame(bytes.NewReader(good[:3])); err != io.ErrUnexpectedEOF {
		t.Errorf("partial header: %v", err)
	}
	if _, _, err := ReadFrame(bytes.NewReader(good[:len(good)-1])); err != io.ErrUnexpectedEOF {
		t.Errorf("partial payload: %v", err)
	}
	// Two frames in one stream.
	two := bytes.NewReader(append(append([]byte(nil), good...), good...))
	for i := 0; i < 2; i++ {
		if _, _, err := ReadFrame(two); err != nil {
			t.Fatalf("frame %d: %v", i, err)
		}
	}
	if _, _, err := ReadFrame(two); err != io.EOF {
		t.Errorf("after the last frame: %v", err)
	}
}

// WS-R1-04: a length above the limit is refused after the 4-byte header, with
// no payload allocation and no payload read.
func TestReadFrameMaxBoundsAllocation(t *testing.T) {
	hdr := []byte{0, 0x10, 0, 0} // 1 MiB: valid for ReadFrame, above MaxHelloFrame
	r := bytes.NewReader(append(hdr, make([]byte, 64)...))
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	_, _, err := ReadFrameMax(r, MaxHelloFrame)
	runtime.ReadMemStats(&after)
	if !errors.Is(err, ErrFrameSize) || r.Len() != 64 {
		t.Fatalf("err %v, %d bytes left, want ErrFrameSize and 64", err, r.Len())
	}
	if d := after.TotalAlloc - before.TotalAlloc; d > 64<<10 {
		t.Errorf("allocated %d bytes for a refused frame", d)
	}
	// The largest Hello passes the bound.
	body, err := Hello{ChainID: string(bytes.Repeat([]byte{'a'}, MaxChainIDLen))}.Encode()
	if err != nil {
		t.Fatal(err)
	}
	frame, _ := EncodeFrame(FrameHello, body)
	if typ, _, err := ReadFrameMax(bytes.NewReader(frame), MaxHelloFrame); err != nil || typ != FrameHello {
		t.Errorf("largest Hello: %v", err)
	}
}
