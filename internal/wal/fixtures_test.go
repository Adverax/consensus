package wal_test

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"testing"

	"github.com/adverax/consensus/internal/consensus"
	"github.com/adverax/consensus/internal/sim"
	"github.com/adverax/consensus/internal/types"
	"github.com/adverax/consensus/internal/wal"
)

// Fixtures and the hand-made byte builders. The builders write the bytes of
// contract C5 and its revision 18 layouts without the code under test: only
// hash/crc32 (Castagnoli) and encoding/binary are used for the layout. The
// sign bytes and the block and commit encodings come from the frozen types
// package (C3, C10).

const testChain = "wal-test"

var castagnoli = crc32.MakeTable(crc32.Castagnoli)

func be32(v uint32) []byte { return binary.BigEndian.AppendUint32(nil, v) }
func be64(v uint64) []byte { return binary.BigEndian.AppendUint64(nil, v) }

func cat(parts ...[]byte) []byte { return bytes.Join(parts, nil) }

func crcOf(b []byte) []byte { return be32(crc32.Checksum(b, castagnoli)) }

func lenBytes(b []byte) []byte { return cat(be32(uint32(len(b))), b) }

func fixedSig(seed byte) types.Signature {
	var s types.Signature
	for i := range s {
		s[i] = seed + byte(i)
	}
	return s
}

// mkBlock makes a real C10 block of height h on prev.
func mkBlock(t testing.TB, h types.Height, prev types.Hash, txs ...string) types.Block {
	t.Helper()
	var tx [][]byte
	for _, s := range txs {
		tx = append(tx, []byte(s))
	}
	b := types.Block{Header: types.Header{ChainID: testChain, Height: h, PrevHash: prev, TxsHash: types.TxsHash(tx)}, Txs: tx}
	b.Header.StateHash = types.HashBytes([]byte{byte(h)})
	if h > 1 {
		b.LastCommit = types.Commit{Height: h - 1, Round: 0, BlockHash: prev, Sigs: []types.CommitSig{
			{Validator: 0, Sig: fixedSig(1)}, {Validator: 1, Sig: fixedSig(2)}, {Validator: 3, Sig: fixedSig(3)}}}
		lc, err := b.LastCommit.Hash()
		if err != nil {
			t.Fatal(err)
		}
		b.Header.LastCommitHash = lc
	}
	return b
}

func mkCommit(h types.Height, round types.Round, blockHash types.Hash) types.Commit {
	return types.Commit{Height: h, Round: round, BlockHash: blockHash, Sigs: []types.CommitSig{
		{Validator: 0, Sig: fixedSig(10)}, {Validator: 2, Sig: fixedSig(11)}, {Validator: 3, Sig: fixedSig(12)}}}
}

func mustEnc(t testing.TB, b types.Block) []byte {
	t.Helper()
	enc, err := b.Encode()
	if err != nil {
		t.Fatal(err)
	}
	return enc
}

func mustCommitEnc(t testing.TB, c types.Commit) []byte {
	t.Helper()
	enc, err := c.Encode()
	if err != nil {
		t.Fatal(err)
	}
	return enc
}

// chainOf returns blocks 1..n with their commits.
func chainOf(t testing.TB, n int) ([]types.Block, []types.Commit) {
	var bs []types.Block
	var cs []types.Commit
	prev := genesisHash()
	for h := 1; h <= n; h++ {
		b := mkBlock(t, types.Height(h), prev, "tx-a", "tx-b")
		bs = append(bs, b)
		cs = append(cs, mkCommit(b.Header.Height, 0, b.Hash()))
		prev = b.Hash()
	}
	return bs, cs
}

func genesisHash() types.Hash { return types.HashBytes([]byte("wal-test genesis")) }

// --- the golden segment of height 3 ---

const goldenH = types.Height(3)

type goldenSet struct {
	block   types.Block
	intents []wal.Intent // Snap set on each intent
}

// golden returns the intents i1..i3 of height 3: a proposal with its block, a
// prevote and a precommit, with different Snaps.
func golden(t testing.TB) goldenSet {
	t.Helper()
	b1 := mkBlock(t, 1, genesisHash(), "x")
	b2 := mkBlock(t, 2, b1.Hash(), "y")
	blk := mkBlock(t, goldenH, b2.Hash(), "tx-1", "tx-2", "")
	prop, err := types.Proposal{Height: goldenH, Round: 0, ValidRound: types.NoRound, Value: blk.Hash(), Validator: 1}.SignBytes(testChain)
	if err != nil {
		t.Fatal(err)
	}
	pv, err := types.Vote{Kind: types.KindPrevote, Height: goldenH, Round: 0, Value: types.ValueOf(blk.Hash()), Validator: 1}.SignBytes(testChain)
	if err != nil {
		t.Fatal(err)
	}
	pc, err := types.Vote{Kind: types.KindPrecommit, Height: goldenH, Round: 0, Value: types.ValueOf(blk.Hash()), Validator: 1}.SignBytes(testChain)
	if err != nil {
		t.Fatal(err)
	}
	other := blk
	other.Header.StateHash = types.HashBytes([]byte("other"))
	snap := func(step consensus.Step, lr types.Round, lb *types.Block, vr types.Round, vb *types.Block) consensus.Snapshot {
		return consensus.Snapshot{H: goldenH, R: 0, Step: step, LockedRound: lr, LockedBlock: lb, ValidRound: vr, ValidBlock: vb}
	}
	return goldenSet{block: blk, intents: []wal.Intent{
		{H: goldenH, SignBytes: prop, ProposalBlock: &blk, Snap: snap(consensus.StepPropose, -1, nil, -1, nil)},
		{H: goldenH, SignBytes: pv, Snap: snap(consensus.StepPrevote, -1, nil, 0, &blk)},
		{H: goldenH, SignBytes: pc, Snap: snap(consensus.StepPrecommit, 0, &blk, 0, &other)},
	}}
}

// intentPayload builds the payload of an intent record by hand.
func intentPayload(sign []byte, hasBlock byte, blk []byte) []byte {
	p := cat(lenBytes(sign), []byte{hasBlock})
	if blk != nil {
		p = cat(p, lenBytes(blk))
	}
	return p
}

func goldenIntentPayload(t testing.TB, i wal.Intent) []byte {
	if i.ProposalBlock != nil {
		return intentPayload(i.SignBytes, 1, mustEnc(t, *i.ProposalBlock))
	}
	return intentPayload(i.SignBytes, 0, nil)
}

type snapFields struct {
	h        uint64
	r        uint32
	step     byte
	lr       int32
	hasL     byte
	lblk     []byte
	vr       int32
	hasV     byte
	vblk     []byte
	trailing []byte
}

func snapFieldsOf(t testing.TB, s consensus.Snapshot) snapFields {
	f := snapFields{h: uint64(s.H), r: uint32(s.R), step: byte(s.Step), lr: int32(s.LockedRound), vr: int32(s.ValidRound)}
	if s.LockedBlock != nil {
		f.hasL, f.lblk = 1, mustEnc(t, *s.LockedBlock)
	}
	if s.ValidBlock != nil {
		f.hasV, f.vblk = 1, mustEnc(t, *s.ValidBlock)
	}
	return f
}

// payload builds the Snap record payload by hand (A-01).
func (f snapFields) payload() []byte {
	p := cat(be64(f.h), be32(f.r), []byte{f.step}, be32(uint32(f.lr)), []byte{f.hasL})
	if f.hasL == 1 {
		p = cat(p, lenBytes(f.lblk))
	}
	p = cat(p, be32(uint32(f.vr)), []byte{f.hasV})
	if f.hasV == 1 {
		p = cat(p, lenBytes(f.vblk))
	}
	return cat(p, f.trailing)
}

// record builds `u32 len | u32 CRC-32C | payload`.
func record(payload []byte) []byte { return cat(be32(uint32(len(payload))), crcOf(payload), payload) }

// segSpec is the content of a segment file before the trailer.
type segSpec struct {
	magic   string
	version byte
	h       uint64
	records [][]byte // complete records, the Snap record last
	count   uint32   // trailer count
}

func (s segSpec) bytesNoTrailer() []byte {
	b := cat([]byte(s.magic), []byte{s.version}, be64(s.h))
	for _, r := range s.records {
		b = cat(b, r)
	}
	return b
}

// build returns the file bytes with the trailer `u32 count | u32 CRC` over
// all bytes before the trailer.
func (s segSpec) build() []byte {
	body := s.bytesNoTrailer()
	return cat(body, be32(s.count), crcOf(body))
}

// goldenSpec is the correct segment of the first n golden intents.
func goldenSpec(t testing.TB, g goldenSet, n int) segSpec {
	s := segSpec{magic: "CNSWAL", version: 1, h: uint64(goldenH), count: uint32(n)}
	for _, i := range g.intents[:n] {
		s.records = append(s.records, record(goldenIntentPayload(t, i)))
	}
	s.records = append(s.records, record(snapFieldsOf(t, g.intents[n-1].Snap).payload()))
	return s
}

// --- the golden block file ---

// blockFileBytes builds a block file by hand (A-01 item 4).
func blockFileBytes(magic string, version byte, h uint64, blk, commit []byte) []byte {
	body := cat([]byte(magic), []byte{version}, be64(h), lenBytes(blk), lenBytes(commit))
	return cat(body, crcOf(body))
}

// --- sim disk helpers ---

func newWalDisk(t testing.TB) *sim.Disk {
	t.Helper()
	d := sim.NewDisk(7)
	for _, dir := range []string{"wal", "blocks"} {
		if err := d.Mkdir(dir); err != nil {
			t.Fatal(err)
		}
	}
	return d
}

// put writes a file with the given bytes under dir/name (no sync, no atomicity).
func put(t testing.TB, d wal.Disk, dir, name string, content []byte) {
	t.Helper()
	f, err := d.CreateExcl(dir, name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func read(t testing.TB, d wal.Disk, dir, name string) []byte {
	t.Helper()
	b, err := d.ReadFile(dir, name)
	if err != nil {
		t.Fatalf("ReadFile %s/%s: %v", dir, name, err)
	}
	return b
}

func sameIntent(a, b wal.Intent) bool {
	if a.H != b.H || !bytes.Equal(a.SignBytes, b.SignBytes) || (a.ProposalBlock == nil) != (b.ProposalBlock == nil) {
		return false
	}
	return a.ProposalBlock == nil || a.ProposalBlock.Hash() == b.ProposalBlock.Hash()
}
