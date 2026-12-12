package types

import (
	"errors"
	"testing"
)

// streamReader gives a frame header and then an endless stream of bytes whose
// first payload byte is the given frame type. It counts the bytes it gave.
type streamReader struct {
	hdr  []byte
	typ  FrameType
	read int
}

func (s *streamReader) Read(p []byte) (int, error) {
	for i := range p {
		switch pos := s.read + i; {
		case pos < len(s.hdr):
			p[i] = s.hdr[pos]
		case pos == len(s.hdr):
			p[i] = byte(s.typ)
		default:
			p[i] = 0
		}
	}
	s.read += len(p)
	return len(p), nil
}

// AC-01 (d): a length above MaxFrameSize is refused after the 4 header bytes;
// the largest permitted length is read in full and not more.
func TestTT_AC01_ReadFrameBound(t *testing.T) {
	if MaxFrameSize != 2097152 {
		t.Fatalf("MaxFrameSize = %d, want 2097152 (A-01)", MaxFrameSize)
	}
	over := &streamReader{hdr: be32(MaxFrameSize + 1), typ: FrameTx}
	if _, _, err := ReadFrame(over); !errors.Is(err, ErrFrameSize) {
		t.Errorf("length MaxFrameSize+1: %v, want ErrFrameSize", err)
	}
	if over.read > 4 {
		t.Errorf("the reader gave %d bytes for an oversize length, want at most 4", over.read)
	}
	exact := &streamReader{hdr: be32(MaxFrameSize), typ: FrameTx}
	typ, body, err := ReadFrame(exact)
	if err != nil || typ != FrameTx || len(body) != MaxFrameSize-1 {
		t.Fatalf("length MaxFrameSize: type %d, body %d bytes, err %v", typ, len(body), err)
	}
	if exact.read != 4+MaxFrameSize {
		t.Errorf("the reader gave %d bytes, want exactly %d", exact.read, 4+MaxFrameSize)
	}
}
