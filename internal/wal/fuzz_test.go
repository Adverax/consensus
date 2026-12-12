package wal_test

import (
	"bytes"
	"testing"

	"github.com/adverax/consensus/internal/wal"
)

// FuzzSegmentDecode: the segment decoder never panics, and an input that
// decodes encodes again to the same bytes (one canonical encoding, T-08). The
// seeds are the AC-01 golden segments.
func FuzzSegmentDecode(f *testing.F) {
	g := golden(f)
	for n := 1; n <= 3; n++ {
		f.Add(goldenSpec(f, g, n).build())
	}
	s := goldenSpec(f, g, 3)
	f.Add(s.bytesNoTrailer())
	s.count = 0
	f.Add(s.build())
	f.Add([]byte("CNSWAL"))
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		// The input as it is, and with the record and trailer CRCs repaired, so
		// that a mutation reaches the payload decoders.
		for _, in := range [][]byte{data, fixSegmentCRCs(data)} {
			h, intents, snap, err := wal.DecodeSegment(in)
			if err != nil {
				continue
			}
			out, err := wal.EncodeSegment(h, intents, snap)
			if err != nil {
				t.Fatalf("a decoded segment does not encode: %v", err)
			}
			if !bytes.Equal(out, in) {
				t.Fatalf("decode then encode differs:\n in  %x\n out %x", in, out)
			}
		}
	})
}

// fixSegmentCRCs returns a copy of b with the CRC of each record that fits in
// the file and the trailer CRC recomputed (best effort; the framing is not
// checked).
func fixSegmentCRCs(b []byte) []byte {
	out := bytes.Clone(b)
	if len(out) < 15+8 {
		return out
	}
	end := len(out) - 8
	for off := 15; off+8 <= end; {
		n := uint64(be32v(out[off : off+4]))
		if n > uint64(end-off-8) {
			break
		}
		copy(out[off+4:off+8], crcOf(out[off+8:off+8+int(n)]))
		off += 8 + int(n)
	}
	copy(out[end+4:], crcOf(out[:end]))
	return out
}

// fixBlockFileCRC returns a copy of b with the trailer CRC recomputed.
func fixBlockFileCRC(b []byte) []byte {
	out := bytes.Clone(b)
	if len(out) >= 4 {
		copy(out[len(out)-4:], crcOf(out[:len(out)-4]))
	}
	return out
}

// FuzzBlockFileDecode: as FuzzSegmentDecode for block files. The seeds are the
// AC-02 golden files.
func FuzzBlockFileDecode(f *testing.F) {
	bs, cs := chainOf(f, 3)
	for h := 1; h <= 3; h++ {
		f.Add(goldenBlockFile(f, bs, cs, h))
	}
	f.Add(blockFileBytes("CNSBLK", 1, 2, mustEnc(f, bs[2]), mustCommitEnc(f, cs[1])))
	f.Add([]byte("CNSBLK"))
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		for _, in := range [][]byte{data, fixBlockFileCRC(data)} {
			h, b, c, err := wal.DecodeBlockFile(in)
			if err != nil {
				continue
			}
			out, err := wal.EncodeBlockFile(h, b, c)
			if err != nil {
				t.Fatalf("a decoded block file does not encode: %v", err)
			}
			if !bytes.Equal(out, in) {
				t.Fatalf("decode then encode differs:\n in  %x\n out %x", in, out)
			}
		}
	})
}
