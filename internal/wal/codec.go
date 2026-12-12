package wal

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"

	"github.com/adverax/consensus/internal/consensus"
	"github.com/adverax/consensus/internal/types"
)

// The record codec of contract C5 and its revision 18 section "C5 record
// layouts". All integers are big-endian. The decoders refuse each byte form
// that the layouts do not permit and check each length against the remaining
// bytes before they allocate. They do not check semantic rules (the proposal
// Value, the consensus-core snapshot rules). Each accepted input has exactly
// one encoding: the encoders give the same bytes back (fuzz targets).

const (
	segMagic      = "CNSWAL"
	blkMagic      = "CNSBLK"
	formatVersion = 1
	headerLen     = len(segMagic) + 1 + 8
	recordHeadLen = 8 // u32 len + u32 CRC
	trailerLen    = 8 // segment: u32 count + u32 CRC
	// minIntentLen is the minimum length of an intent record payload: 4 + 35
	// (the shortest C3 sign bytes) + 1 (contract C5, revision 18, item 3).
	minIntentLen = 40
)

// ErrCorrupt is wrapped by each error of a decoder: the file is damaged or has
// a byte form that the layouts do not permit.
var ErrCorrupt = errors.New("wal: damaged file")

// crc is CRC-32C (Castagnoli). MakeTable returns the shared table for it. (A
// package-level table var is not allowed here: ADR-0002.)
func crc(b []byte) uint32 { return crc32.Checksum(b, crc32.MakeTable(crc32.Castagnoli)) }

func corrupt(format string, a ...any) error {
	return fmt.Errorf("%w: %s", ErrCorrupt, fmt.Sprintf(format, a...))
}

// rd is a strict reader. The first error sticks; later reads return zeros.
type rd struct {
	b   []byte
	err error
}

func (r *rd) fail(err error) {
	if r.err == nil {
		r.err = err
	}
}

// take returns the next n bytes. The length is compared with the remaining
// bytes first, so a large n never allocates.
func (r *rd) take(n uint64) []byte {
	if r.err != nil {
		return nil
	}
	if n > uint64(len(r.b)) {
		r.fail(corrupt("length %d past the end (%d bytes left)", n, len(r.b)))
		return nil
	}
	s := r.b[:n]
	r.b = r.b[n:]
	return s
}

func (r *rd) u8() uint8 {
	if s := r.take(1); s != nil {
		return s[0]
	}
	return 0
}

func (r *rd) u32() uint32 {
	if s := r.take(4); s != nil {
		return binary.BigEndian.Uint32(s)
	}
	return 0
}

func (r *rd) u64() uint64 {
	if s := r.take(8); s != nil {
		return binary.BigEndian.Uint64(s)
	}
	return 0
}

func (r *rd) flag(what string) bool {
	switch v := r.u8(); v {
	case 0:
		return false
	case 1:
		return true
	default:
		r.fail(corrupt("%s flag is %d", what, v))
		return false
	}
}

func (r *rd) end(what string) {
	if r.err == nil && len(r.b) != 0 {
		r.fail(corrupt("%d bytes after the end of %s", len(r.b), what))
	}
}

// lenBytes reads u32 len + bytes.
func (r *rd) lenBytes() []byte {
	n := r.u32()
	return r.take(uint64(n))
}

func (r *rd) round(what string) types.Round {
	v := int32(r.u32())
	if r.err == nil && v < int32(types.NoRound) {
		r.fail(corrupt("%s %d below -1", what, v))
	}
	return types.Round(v)
}

func appendU32(dst []byte, v uint32) []byte { return binary.BigEndian.AppendUint32(dst, v) }
func appendU64(dst []byte, v uint64) []byte { return binary.BigEndian.AppendUint64(dst, v) }

func appendLenBytes(dst, b []byte) ([]byte, error) {
	if uint64(len(b)) > 0xFFFFFFFF {
		return nil, errors.New("wal: field longer than 2^32-1 bytes")
	}
	return append(appendU32(dst, uint32(len(b))), b...), nil
}

func appendHeader(dst []byte, magic string, h types.Height) []byte {
	dst = append(dst, magic...)
	dst = append(dst, formatVersion)
	return appendU64(dst, uint64(h))
}

// readHeader reads magic, version and H.
func readHeader(r *rd, magic string) types.Height {
	if string(r.take(uint64(len(magic)))) != magic && r.err == nil {
		r.fail(corrupt("wrong magic"))
	}
	if v := r.u8(); r.err == nil && v != formatVersion {
		r.fail(corrupt("wrong version %d", v))
	}
	return types.Height(r.u64())
}

// decodeBlockCanon decodes a C10 block and refuses an input that is not the
// canonical encoding of the decoded block.
func decodeBlockCanon(b []byte) (types.Block, error) {
	blk, err := types.DecodeBlock(b)
	if err != nil {
		return types.Block{}, corrupt("block: %v", err)
	}
	enc, err := blk.Encode()
	if err != nil || !bytes.Equal(enc, b) {
		return types.Block{}, corrupt("block is not canonical")
	}
	return blk, nil
}

func decodeCommitCanon(b []byte) (types.Commit, error) {
	c, err := types.DecodeCommit(b)
	if err != nil {
		return types.Commit{}, corrupt("commit: %v", err)
	}
	enc, err := c.Encode()
	if err != nil || !bytes.Equal(enc, b) {
		return types.Commit{}, corrupt("commit is not canonical")
	}
	return c, nil
}

// --- intent and Snap records ---

func appendOptBlock(dst []byte, b *types.Block) ([]byte, error) {
	if b == nil {
		return append(dst, 0), nil
	}
	enc, err := b.Encode()
	if err != nil {
		return nil, err
	}
	return appendLenBytes(append(dst, 1), enc)
}

func (r *rd) optBlock(what string) *types.Block {
	if !r.flag(what) {
		return nil
	}
	enc := r.lenBytes()
	if r.err != nil {
		return nil
	}
	blk, err := decodeBlockCanon(enc)
	if err != nil {
		r.fail(err)
		return nil
	}
	return &blk
}

func intentPayload(i Intent) ([]byte, error) {
	p, err := appendLenBytes(nil, i.SignBytes)
	if err != nil {
		return nil, err
	}
	if p, err = appendOptBlock(p, i.ProposalBlock); err != nil {
		return nil, err
	}
	if len(p) < minIntentLen {
		return nil, fmt.Errorf("wal: intent record of %d bytes is below the minimum %d", len(p), minIntentLen)
	}
	return p, nil
}

func decodeIntentPayload(h types.Height, p []byte) (Intent, error) {
	r := &rd{b: p}
	sb := bytes.Clone(r.lenBytes())
	blk := r.optBlock("hasBlock")
	r.end("the intent payload")
	if r.err != nil {
		return Intent{}, r.err
	}
	return Intent{H: h, SignBytes: sb, ProposalBlock: blk}, nil
}

func snapPayload(s consensus.Snapshot) ([]byte, error) {
	if s.Step < consensus.StepPropose || s.Step > consensus.StepPrecommit {
		return nil, fmt.Errorf("wal: snapshot step %d", s.Step)
	}
	if s.R < 0 || s.R > types.MaxRound {
		return nil, fmt.Errorf("wal: snapshot round %d", s.R)
	}
	if s.LockedRound < types.NoRound || s.ValidRound < types.NoRound {
		return nil, fmt.Errorf("wal: snapshot locked round %d or valid round %d below -1", s.LockedRound, s.ValidRound)
	}
	p := appendU64(nil, uint64(s.H))
	p = appendU32(p, uint32(s.R))
	p = append(p, byte(s.Step))
	p = appendU32(p, uint32(s.LockedRound))
	p, err := appendOptBlock(p, s.LockedBlock)
	if err != nil {
		return nil, err
	}
	p = appendU32(p, uint32(s.ValidRound))
	return appendOptBlock(p, s.ValidBlock)
}

func decodeSnapPayload(p []byte) (consensus.Snapshot, error) {
	r := &rd{b: p}
	var s consensus.Snapshot
	s.H = types.Height(r.u64())
	if round := r.u32(); r.err == nil {
		if round > uint32(types.MaxRound) {
			r.fail(corrupt("snapshot round %d above 2^31-1", round))
		}
		s.R = types.Round(round)
	}
	if step := r.u8(); r.err == nil {
		if step < uint8(consensus.StepPropose) || step > uint8(consensus.StepPrecommit) {
			r.fail(corrupt("snapshot step %d", step))
		}
		s.Step = consensus.Step(step)
	}
	s.LockedRound = r.round("LockedRound")
	s.LockedBlock = r.optBlock("hasLocked")
	s.ValidRound = r.round("ValidRound")
	s.ValidBlock = r.optBlock("hasValid")
	r.end("the Snap payload")
	if r.err != nil {
		return consensus.Snapshot{}, r.err
	}
	return s, nil
}

func appendRecord(dst, payload []byte) []byte {
	dst = appendU32(dst, uint32(len(payload)))
	dst = appendU32(dst, crc(payload))
	return append(dst, payload...)
}

// readRecord reads `u32 len | u32 CRC | payload` and checks the length and the
// CRC. A payload shorter than min is damage.
func (r *rd) readRecord(min uint32, what string) []byte {
	n := r.u32()
	sum := r.u32()
	if r.err != nil {
		return nil
	}
	if n < min {
		r.fail(corrupt("%s of length %d (minimum %d)", what, n, min))
		return nil
	}
	p := r.take(uint64(n))
	if r.err != nil {
		return nil
	}
	if crc(p) != sum {
		r.fail(corrupt("%s with a bad CRC", what))
		return nil
	}
	return p
}

// --- segment ---

// encodeSegment returns the bytes of the segment of height h: the header, the
// intent records, the Snap record of snap and the trailer.
func encodeSegment(h types.Height, intents []Intent, snap consensus.Snapshot) ([]byte, error) {
	if len(intents) == 0 {
		return nil, errors.New("wal: segment without intents")
	}
	if snap.H != h {
		return nil, fmt.Errorf("wal: Snap height %d in the segment of height %d", snap.H, h)
	}
	out := appendHeader(nil, segMagic, h)
	for _, i := range intents {
		if i.H != h {
			return nil, fmt.Errorf("wal: intent of height %d in the segment of height %d", i.H, h)
		}
		p, err := intentPayload(i)
		if err != nil {
			return nil, err
		}
		out = appendRecord(out, p)
	}
	sp, err := snapPayload(snap)
	if err != nil {
		return nil, err
	}
	out = appendRecord(out, sp)
	out = appendU32(out, uint32(len(intents)))
	return appendU32(out, crc(out[:len(out)-4])), nil
}

// decodeSegment decodes a whole segment file. The intents carry the header
// height; the Snap is the one of the last intent.
func decodeSegment(data []byte) (types.Height, []Intent, consensus.Snapshot, error) {
	fail := func(err error) (types.Height, []Intent, consensus.Snapshot, error) {
		return 0, nil, consensus.Snapshot{}, err
	}
	if len(data) < headerLen+trailerLen {
		return fail(corrupt("segment of %d bytes", len(data)))
	}
	body := data[:len(data)-trailerLen]
	count := binary.BigEndian.Uint32(data[len(data)-8:])
	if crc(body) != binary.BigEndian.Uint32(data[len(data)-4:]) {
		return fail(corrupt("bad trailer CRC"))
	}
	r := &rd{b: body}
	h := readHeader(r, segMagic)
	if r.err != nil {
		return fail(r.err)
	}
	if count == 0 {
		return fail(corrupt("trailer count is 0"))
	}
	// Each intent record needs its head and the minimum payload.
	if uint64(count) > uint64(len(r.b))/(recordHeadLen+minIntentLen) {
		return fail(corrupt("trailer count %d does not fit in the file", count))
	}
	intents := make([]Intent, 0, count)
	for k := uint32(0); k < count; k++ {
		p := r.readRecord(minIntentLen, "intent record")
		if r.err != nil {
			return fail(r.err)
		}
		i, err := decodeIntentPayload(h, p)
		if err != nil {
			return fail(err)
		}
		intents = append(intents, i)
	}
	sp := r.readRecord(0, "Snap record")
	r.end("the Snap record (trailer count differs from the number of records)")
	if r.err != nil {
		return fail(r.err)
	}
	snap, err := decodeSnapPayload(sp)
	if err != nil {
		return fail(err)
	}
	if snap.H != h {
		return fail(corrupt("Snap height %d, header height %d", snap.H, h))
	}
	return h, intents, snap, nil
}

// --- block file ---

func encodeBlockFile(h types.Height, b types.Block, c types.Commit) ([]byte, error) {
	benc, err := b.Encode()
	if err != nil {
		return nil, err
	}
	cenc, err := c.Encode()
	if err != nil {
		return nil, err
	}
	if b.Header.Height != h {
		return nil, fmt.Errorf("wal: block of height %d in the file of height %d", b.Header.Height, h)
	}
	out := appendHeader(nil, blkMagic, h)
	if out, err = appendLenBytes(out, benc); err != nil {
		return nil, err
	}
	if out, err = appendLenBytes(out, cenc); err != nil {
		return nil, err
	}
	return appendU32(out, crc(out)), nil
}

// decodeBlockFile decodes a whole block file. It returns the header height.
func decodeBlockFile(data []byte) (types.Height, types.Block, types.Commit, error) {
	fail := func(err error) (types.Height, types.Block, types.Commit, error) {
		return 0, types.Block{}, types.Commit{}, err
	}
	if len(data) < headerLen+4 {
		return fail(corrupt("block file of %d bytes", len(data)))
	}
	body := data[:len(data)-4]
	if crc(body) != binary.BigEndian.Uint32(data[len(data)-4:]) {
		return fail(corrupt("bad trailer CRC"))
	}
	r := &rd{b: body}
	h := readHeader(r, blkMagic)
	benc := r.lenBytes()
	cenc := r.lenBytes()
	r.end("the commit record")
	if r.err != nil {
		return fail(r.err)
	}
	b, err := decodeBlockCanon(benc)
	if err != nil {
		return fail(err)
	}
	c, err := decodeCommitCanon(cenc)
	if err != nil {
		return fail(err)
	}
	if b.Header.Height != h {
		return fail(corrupt("block height %d, header height %d", b.Header.Height, h))
	}
	return h, b, c, nil
}
