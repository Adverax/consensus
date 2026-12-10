package types

import "encoding/binary"

// Body layouts of the Tx, BlockRequest and BlockResponse frames (contracts r14,
// "Body layouts"). Each decoder is strict: one encoding for each value, and no
// trailing bytes. The size is checked before any allocation.

// TxMsg is the body of a Tx frame: `u32 len | bytes`, with len = body length - 4
// and len >= 1. The content is opaque. The only upper limit is MaxFrameSize,
// which the frame layer checks.
type TxMsg struct {
	Tx []byte
}

// Encode returns the frame body.
func (m TxMsg) Encode() ([]byte, error) {
	if len(m.Tx) < 1 || uint64(len(m.Tx)) > 0xFFFFFFFF {
		return nil, rangeErr("tx length")
	}
	dst := make([]byte, 0, 4+len(m.Tx))
	dst = appendU32(dst, uint32(len(m.Tx)))
	return append(dst, m.Tx...), nil
}

// DecodeTx decodes a Tx frame body strictly. It compares the length prefix with
// the body size before it allocates.
func DecodeTx(body []byte) (TxMsg, error) {
	if len(body) < 4 {
		return TxMsg{}, ErrTruncated
	}
	n := uint64(binary.BigEndian.Uint32(body))
	switch have := uint64(len(body) - 4); {
	case n < 1:
		return TxMsg{}, ErrRange
	case n > have:
		return TxMsg{}, ErrTruncated
	case n < have:
		return TxMsg{}, ErrTrailing
	}
	return TxMsg{Tx: append([]byte(nil), body[4:]...)}, nil
}

// BlockRequestMsg is the body of a BlockRequest frame: `u64 height`, exactly 8
// bytes, any value.
type BlockRequestMsg struct {
	Height Height
}

// Encode returns the frame body.
func (m BlockRequestMsg) Encode() ([]byte, error) {
	return appendU64(nil, uint64(m.Height)), nil
}

// DecodeBlockRequest decodes a BlockRequest frame body strictly.
func DecodeBlockRequest(body []byte) (BlockRequestMsg, error) {
	r := &reader{b: body}
	m := BlockRequestMsg{Height: Height(r.u64())}
	if err := r.end(); err != nil {
		return BlockRequestMsg{}, err
	}
	return m, nil
}

// BlockResponseMsg is the body of a BlockResponse frame:
// `u64 height | u8 found`. With Found false nothing follows, and Height can be
// any value. With Found true, the C10 block and the C10 standalone commit
// follow, and both heights equal Height. The decoder checks the structure only:
// the sync rules of C2 check signatures, the hash link and VerifyCommit.
type BlockResponseMsg struct {
	Height Height
	Found  bool
	Block  Block  // only with Found
	Commit Commit // only with Found
}

// Encode returns the frame body.
func (m BlockResponseMsg) Encode() ([]byte, error) {
	dst := appendU64(nil, uint64(m.Height))
	if !m.Found {
		return append(dst, 0), nil
	}
	if m.Block.Header.Height != m.Height || m.Commit.Height != m.Height {
		return nil, rangeErr("block response height")
	}
	dst = append(dst, 1)
	dst, err := m.Block.appendTo(dst)
	if err != nil {
		return nil, err
	}
	return appendCommit(dst, m.Commit)
}

// DecodeBlockResponse decodes a BlockResponse frame body strictly.
func DecodeBlockResponse(body []byte) (BlockResponseMsg, error) {
	r := &reader{b: body}
	m := BlockResponseMsg{Height: Height(r.u64())}
	switch found := r.u8(); {
	case r.err != nil:
	case found == 0:
	case found == 1:
		m.Found = true
		m.Block = readBlock(r)
		m.Commit = readCommit(r)
		if r.err == nil && (m.Block.Header.Height != m.Height || m.Commit.Height != m.Height) {
			r.fail(rangeErr("block response height"))
		}
	default:
		r.fail(ErrFlag)
	}
	if err := r.end(); err != nil {
		return BlockResponseMsg{}, err
	}
	return m, nil
}
