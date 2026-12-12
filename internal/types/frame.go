package types

import (
	"encoding/binary"
	"io"
)

// MaxFrameSize bounds the payload (type byte + body) of a frame. It is checked
// before any allocation. It is 2 MiB (C4, revision 20): it holds the largest
// permitted block (about 1.23 MB in a BlockResponse frame, with 1000 validators).
const MaxFrameSize = 2 << 20

// FrameType is the u8 type of a frame (C4). The codes follow the order of the
// type list in C4.
type FrameType uint8

// Frame types.
const (
	FrameProposal      FrameType = 1
	FrameVote          FrameType = 2
	FrameTx            FrameType = 3
	FrameBlockRequest  FrameType = 4
	FrameBlockResponse FrameType = 5
	FrameHello         FrameType = 6
)

func (t FrameType) valid() bool { return t >= FrameProposal && t <= FrameHello }

// Frame layout: `u32 length | u8 type | body`, where length counts the type
// byte and the body (1..MaxFrameSize).

// EncodeFrame returns the frame of the given type and body.
func EncodeFrame(t FrameType, body []byte) ([]byte, error) {
	if !t.valid() {
		return nil, ErrFrameType
	}
	if 1+len(body) > MaxFrameSize {
		return nil, ErrFrameSize
	}
	dst := make([]byte, 0, 5+len(body))
	dst = appendU32(dst, uint32(1+len(body)))
	dst = append(dst, byte(t))
	return append(dst, body...), nil
}

func checkLength(n uint32) error {
	if n < 1 || n > MaxFrameSize {
		return ErrFrameSize
	}
	return nil
}

// MaxHelloFrame is the largest payload of a Hello frame: type byte, u16 chain
// ID length, the longest chain ID, and the 32-byte genesis hash.
const MaxHelloFrame = 1 + 2 + MaxChainIDLen + 32

// ReadFrame reads one frame from r. The length is checked before the buffer is
// allocated. A clean end of stream before the first byte gives io.EOF.
func ReadFrame(r io.Reader) (FrameType, []byte, error) { return ReadFrameMax(r, MaxFrameSize) }

// ReadFrameMax is ReadFrame with a payload limit of max bytes (at most
// MaxFrameSize). The transport uses MaxHelloFrame for the first frame of an
// inbound connection, so that a peer that did not say Hello cannot make the
// node allocate a large buffer.
func ReadFrameMax(r io.Reader, max uint32) (FrameType, []byte, error) {
	var hdr [4]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return 0, nil, err // io.EOF, or io.ErrUnexpectedEOF for a partial header
	}
	n := binary.BigEndian.Uint32(hdr[:])
	if err := checkLength(n); err != nil || n > max {
		return 0, nil, ErrFrameSize
	}
	payload := make([]byte, n)
	if _, err := io.ReadFull(r, payload); err != nil {
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		return 0, nil, err
	}
	t := FrameType(payload[0])
	if !t.valid() {
		return 0, nil, ErrFrameType
	}
	return t, payload[1:], nil
}

// DecodeFrame decodes exactly one frame held in b.
func DecodeFrame(b []byte) (FrameType, []byte, error) {
	if len(b) < 4 {
		return 0, nil, ErrTruncated
	}
	n := binary.BigEndian.Uint32(b)
	if err := checkLength(n); err != nil {
		return 0, nil, err
	}
	if uint64(len(b)-4) < uint64(n) {
		return 0, nil, ErrTruncated
	}
	if uint64(len(b)-4) > uint64(n) {
		return 0, nil, ErrTrailing
	}
	t := FrameType(b[4])
	if !t.valid() {
		return 0, nil, ErrFrameType
	}
	return t, b[5:], nil
}

// ProposalMsg is the body of a Proposal frame: the C3 sign bytes of the
// proposal, the block (C10), and the signature.
type ProposalMsg struct {
	ChainID  string
	Proposal SignedProposal
	Block    Block
}

// Encode returns the frame body.
func (m ProposalMsg) Encode() ([]byte, error) {
	dst, err := appendSign(nil, m.ChainID, KindProposal, m.Proposal.Proposal.Height, m.Proposal.Proposal.Round,
		m.Proposal.Proposal.ValidRound, ValueOf(m.Proposal.Proposal.Value), m.Proposal.Proposal.Validator)
	if err != nil {
		return nil, err
	}
	if dst, err = m.Block.appendTo(dst); err != nil {
		return nil, err
	}
	return append(dst, m.Proposal.Sig[:]...), nil
}

// DecodeProposal decodes a Proposal frame body strictly.
func DecodeProposal(body []byte) (ProposalMsg, error) {
	r := &reader{b: body}
	sb, err := readSign(r)
	if err != nil {
		return ProposalMsg{}, err
	}
	if sb.Proposal == nil {
		return ProposalMsg{}, ErrKind
	}
	blk := readBlock(r)
	sig := r.sig()
	if err := r.end(); err != nil {
		return ProposalMsg{}, err
	}
	return ProposalMsg{ChainID: sb.ChainID, Proposal: SignedProposal{Proposal: *sb.Proposal, Sig: sig}, Block: blk}, nil
}

// VoteMsg is the body of a Vote frame: the C3 sign bytes of the vote and the
// signature.
type VoteMsg struct {
	ChainID string
	Vote    SignedVote
}

// Encode returns the frame body.
func (m VoteMsg) Encode() ([]byte, error) {
	dst, err := m.Vote.Vote.SignBytes(m.ChainID)
	if err != nil {
		return nil, err
	}
	return append(dst, m.Vote.Sig[:]...), nil
}

// DecodeVote decodes a Vote frame body strictly.
func DecodeVote(body []byte) (VoteMsg, error) {
	r := &reader{b: body}
	sb, err := readSign(r)
	if err != nil {
		return VoteMsg{}, err
	}
	if sb.Vote == nil {
		return VoteMsg{}, ErrKind
	}
	sig := r.sig()
	if err := r.end(); err != nil {
		return VoteMsg{}, err
	}
	return VoteMsg{ChainID: sb.ChainID, Vote: SignedVote{Vote: *sb.Vote, Sig: sig}}, nil
}

// Hello is the body of a Hello frame.
type Hello struct {
	ChainID     string
	GenesisHash Hash
}

// Encode returns the frame body: u16 length + chain ID, 32-byte genesis hash.
func (h Hello) Encode() ([]byte, error) {
	if err := checkChainID(h.ChainID); err != nil {
		return nil, err
	}
	dst := appendU16(nil, uint16(len(h.ChainID)))
	dst = append(dst, h.ChainID...)
	return append(dst, h.GenesisHash[:]...), nil
}

// DecodeHello decodes a Hello frame body strictly.
func DecodeHello(body []byte) (Hello, error) {
	r := &reader{b: body}
	h := Hello{ChainID: r.chainID()}
	h.GenesisHash = r.hash()
	if err := r.end(); err != nil {
		return Hello{}, err
	}
	return h, nil
}
