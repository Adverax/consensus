package types

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// Decoder and encoder errors. Decoders return these (wrapped); they never panic.
var (
	ErrTruncated = errors.New("types: truncated input")
	ErrTrailing  = errors.New("types: trailing bytes")
	ErrDomain    = errors.New("types: wrong domain string")
	ErrKind      = errors.New("types: unknown or misplaced kind")
	ErrFlag      = errors.New("types: flag is not 0 or 1")
	ErrRange     = errors.New("types: value out of range")
	ErrFrameSize = errors.New("types: frame size out of range")
	ErrFrameType = errors.New("types: unknown frame type")
)

func rangeErr(field string) error { return fmt.Errorf("%w: %s", ErrRange, field) }

// reader is a strict big-endian reader. The first error sticks; later reads
// return zero values.
type reader struct {
	b   []byte
	err error
}

func (r *reader) fail(err error) {
	if r.err == nil {
		r.err = err
	}
}

func (r *reader) take(n int) []byte {
	if r.err != nil {
		return nil
	}
	if n < 0 || len(r.b) < n {
		r.fail(ErrTruncated)
		return nil
	}
	s := r.b[:n]
	r.b = r.b[n:]
	return s
}

func (r *reader) u8() uint8 {
	if s := r.take(1); s != nil {
		return s[0]
	}
	return 0
}

func (r *reader) u16() uint16 {
	if s := r.take(2); s != nil {
		return binary.BigEndian.Uint16(s)
	}
	return 0
}

func (r *reader) u32() uint32 {
	if s := r.take(4); s != nil {
		return binary.BigEndian.Uint32(s)
	}
	return 0
}

func (r *reader) u64() uint64 {
	if s := r.take(8); s != nil {
		return binary.BigEndian.Uint64(s)
	}
	return 0
}

func (r *reader) hash() (h Hash) {
	copy(h[:], r.take(len(h)))
	return h
}

func (r *reader) sig() (s Signature) {
	copy(s[:], r.take(len(s)))
	return s
}

// end returns the first error, or ErrTrailing if bytes are left.
func (r *reader) end() error {
	if r.err != nil {
		return r.err
	}
	if len(r.b) != 0 {
		return ErrTrailing
	}
	return nil
}

func (r *reader) domain(want string) {
	if string(r.take(len(want))) != want && r.err == nil {
		r.fail(ErrDomain)
	}
}

func appendU16(dst []byte, v uint16) []byte { return binary.BigEndian.AppendUint16(dst, v) }
func appendU32(dst []byte, v uint32) []byte { return binary.BigEndian.AppendUint32(dst, v) }
func appendU64(dst []byte, v uint64) []byte { return binary.BigEndian.AppendUint64(dst, v) }

func checkChainID(id string) error {
	if len(id) < 1 || len(id) > MaxChainIDLen {
		return rangeErr("chain id length")
	}
	return nil
}

// readChainID reads u16 length + bytes with the C3 range 1..64.
func (r *reader) chainID() string {
	n := int(r.u16())
	if r.err == nil && (n < 1 || n > MaxChainIDLen) {
		r.fail(rangeErr("chain id length"))
		return ""
	}
	return string(r.take(n))
}
