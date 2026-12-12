package wal_test

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"runtime"
	"testing"

	"github.com/adverax/consensus/internal/consensus"
	"github.com/adverax/consensus/internal/sim"
	"github.com/adverax/consensus/internal/types"
	"github.com/adverax/consensus/internal/wal"
)

func sameOptBlock(t testing.TB, a, b *types.Block) bool {
	if (a == nil) != (b == nil) {
		return false
	}
	return a == nil || bytes.Equal(mustEnc(t, *a), mustEnc(t, *b))
}

func sameSnap(t testing.TB, a, b consensus.Snapshot) bool {
	return a.H == b.H && a.R == b.R && a.Step == b.Step &&
		a.LockedRound == b.LockedRound && a.ValidRound == b.ValidRound &&
		sameOptBlock(t, a.LockedBlock, b.LockedBlock) && sameOptBlock(t, a.ValidBlock, b.ValidBlock)
}

// TestWS_AC01_GoldenSegment: Persist(i1..i3) gives, after each call, exactly
// the hand-built segment of the recorded intents; Load gives them back.
func TestWS_AC01_GoldenSegment(t *testing.T) {
	g := golden(t)
	d := newWalDisk(t)
	w := wal.NewFileWAL(d)
	for n := 1; n <= 3; n++ {
		if err := w.Persist(g.intents[n-1]); err != nil {
			t.Fatalf("Persist(i%d): %v", n, err)
		}
		want := goldenSpec(t, g, n).build()
		if got := read(t, d, "wal", "3.wal"); !bytes.Equal(got, want) {
			t.Fatalf("after Persist(i%d) the file is not the golden segment:\n got %x\nwant %x", n, got, want)
		}
	}
	// A new object on the same disk reads the golden bytes.
	intents, snap, err := wal.NewFileWAL(d).Load(goldenH)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(intents) != 3 {
		t.Fatalf("Load gave %d intents, want 3", len(intents))
	}
	for k, i := range intents {
		if !sameIntent(i, g.intents[k]) {
			t.Errorf("intent %d differs from the golden intent", k+1)
		}
	}
	if !sameSnap(t, snap, g.intents[2].Snap) {
		t.Errorf("Snap = %+v, want the Snap of i3", snap)
	}
	if hs, err := wal.NewFileWAL(d).Segments(); err != nil || len(hs) != 1 || hs[0] != goldenH {
		t.Errorf("Segments() = %v, %v", hs, err)
	}
}

// TestWS_AC01_GoldenLoad: Load of the hand-built segment gives the golden
// intents, also for a disk that never saw Persist (no state in the object).
func TestWS_AC01_GoldenLoad(t *testing.T) {
	g := golden(t)
	d := newWalDisk(t)
	put(t, d, "wal", "3.wal", goldenSpec(t, g, 3).build())
	w := wal.NewFileWAL(d)
	intents, snap, err := w.Load(3)
	if err != nil || len(intents) != 3 || !sameSnap(t, snap, g.intents[2].Snap) {
		t.Fatalf("Load = %d intents, %v", len(intents), err)
	}
	if intents[0].ProposalBlock == nil || intents[1].ProposalBlock != nil || intents[2].ProposalBlock != nil {
		t.Errorf("proposal blocks: %v %v %v", intents[0].ProposalBlock, intents[1].ProposalBlock, intents[2].ProposalBlock)
	}
	// The next Persist of the height keeps the loaded intents.
	extra := g.intents[2]
	extra.Snap.R = 1
	extra.Snap.Step = consensus.StepPropose
	if err := w.Persist(extra); err != nil {
		t.Fatal(err)
	}
	if _, _, err := wal.NewFileWAL(d).Load(3); err != nil {
		t.Fatalf("Load after Persist: %v", err)
	}
}

// TestWS_AC01_PersistKeepsFileIntents: a WAL object that never loaded height h
// reads its file in Persist, so no recorded intent is dropped.
func TestWS_AC01_PersistKeepsFileIntents(t *testing.T) {
	g := golden(t)
	d := newWalDisk(t)
	put(t, d, "wal", "3.wal", goldenSpec(t, g, 2).build())
	if err := wal.NewFileWAL(d).Persist(g.intents[2]); err != nil {
		t.Fatal(err)
	}
	if got := read(t, d, "wal", "3.wal"); !bytes.Equal(got, goldenSpec(t, g, 3).build()) {
		t.Fatal("the segment lost an intent")
	}
}

// TestWS_AC01_MinimumLength: an intent record of exactly 40 bytes (the minimum
// of r18 item 3) parses; one byte less is damage.
func TestWS_AC01_MinimumLength(t *testing.T) {
	g := golden(t)
	mk := func(signLen int) []byte {
		s := goldenSpec(t, g, 1)
		s.records[0] = record(intentPayload(bytes.Repeat([]byte{0xAB}, signLen), 0, nil))
		return s.build()
	}
	d := newWalDisk(t)
	put(t, d, "wal", "3.wal", mk(35)) // payload 4 + 35 + 1 = 40
	if intents, _, err := wal.NewFileWAL(d).Load(3); err != nil || len(intents) != 1 {
		t.Fatalf("payload of 40 bytes: %v", err)
	}
	d2 := newWalDisk(t)
	put(t, d2, "wal", "3.wal", mk(34)) // 39 bytes
	if _, _, err := wal.NewFileWAL(d2).Load(3); !errors.Is(err, wal.ErrCorrupt) {
		t.Fatalf("payload of 39 bytes: %v, want ErrCorrupt", err)
	}
}

type variant struct {
	name  string
	build func(t *testing.T, g goldenSet) []byte
}

// variants lists one corrupted segment per validation item of AC-01. Each has
// recomputed record and trailer CRCs, except for the CRC items.
func variants() []variant {
	spec := func(t *testing.T, g goldenSet) segSpec { return goldenSpec(t, g, 3) }
	withRec := func(k int, f func(p []byte) []byte) func(t *testing.T, g goldenSet) []byte {
		return func(t *testing.T, g goldenSet) []byte {
			s := spec(t, g)
			s.records[k] = record(f(goldenPayloadOf(t, g, k)))
			return s.build()
		}
	}
	withSnap := func(f func(sf *snapFields)) func(t *testing.T, g goldenSet) []byte {
		return func(t *testing.T, g goldenSet) []byte {
			s := spec(t, g)
			sf := snapFieldsOf(t, g.intents[2].Snap)
			f(&sf)
			s.records[3] = record(sf.payload())
			return s.build()
		}
	}
	mod := func(f func(s *segSpec)) func(t *testing.T, g goldenSet) []byte {
		return func(t *testing.T, g goldenSet) []byte {
			s := spec(t, g)
			f(&s)
			return s.build()
		}
	}
	return []variant{
		{"wrong magic", mod(func(s *segSpec) { s.magic = "CNSWAX" })},
		{"wrong version", mod(func(s *segSpec) { s.version = 2 })},
		{"version 0", mod(func(s *segSpec) { s.version = 0 })},
		{"header H differs from the file name", func(t *testing.T, g goldenSet) []byte {
			s := spec(t, g)
			s.h = 4
			sf := snapFieldsOf(t, g.intents[2].Snap)
			sf.h = 4
			s.records[3] = record(sf.payload())
			return s.build()
		}},
		{"record of length 0", mod(func(s *segSpec) { s.records[1] = record(nil) })},
		{"record length past the end of the file", mod(func(s *segSpec) {
			r := s.records[1]
			copy(r[0:4], be32(0x7FFFFFFF))
		})},
		{"record length 2^32-1", mod(func(s *segSpec) {
			copy(s.records[1][0:4], be32(0xFFFFFFFF))
		})},
		{"record with a bad CRC", mod(func(s *segSpec) { s.records[1][4] ^= 1 })},
		{"Snap record with a bad CRC", mod(func(s *segSpec) { s.records[3][7] ^= 0x80 })},
		{"Snap record length past the end of the file", mod(func(s *segSpec) {
			copy(s.records[3][0:4], be32(0x00100000))
		})},
		{"trailer count below the number of records", mod(func(s *segSpec) { s.count = 2 })},
		{"trailer count above the number of records", mod(func(s *segSpec) { s.count = 4 })},
		{"count 0", mod(func(s *segSpec) { s.count = 0 })},
		{"count 2^32-1", mod(func(s *segSpec) { s.count = 0xFFFFFFFF })},
		{"Snap.H differs from the header H", withSnap(func(f *snapFields) { f.h = 4 })},
		{"bad trailer CRC", func(t *testing.T, g goldenSet) []byte {
			b := spec(t, g).build()
			b[len(b)-1] ^= 1
			return b
		}},
		{"one extra byte after the trailer", func(t *testing.T, g goldenSet) []byte {
			return append(spec(t, g).build(), 0)
		}},
		{"trailer removed, records and Snap kept (W7)", func(t *testing.T, g goldenSet) []byte {
			return spec(t, g).bytesNoTrailer()
		}},
		{"hasBlock 2", withRec(1, func(p []byte) []byte {
			p = bytes.Clone(p)
			p[len(p)-1] = 2
			return p
		})},
		{"hasBlock 2 with a block after it", withRec(0, func(p []byte) []byte {
			p = bytes.Clone(p)
			p[4+int(be32v(p[0:4]))] = 2 // the hasBlock byte follows the sign bytes
			return p
		})},
		{"intent payload with one extra byte", withRec(1, func(p []byte) []byte { return append(bytes.Clone(p), 0) })},
		{"intent sign bytes longer than the payload", withRec(1, func(p []byte) []byte {
			p = bytes.Clone(p)
			copy(p[0:4], be32(uint32(len(p))))
			return p
		})},
		{"Snap step 4", withSnap(func(f *snapFields) { f.step = 4 })},
		{"Snap step 0", withSnap(func(f *snapFields) { f.step = 0 })},
		{"Snap R of 2^31", withSnap(func(f *snapFields) { f.r = 1 << 31 })},
		{"Snap LockedRound -2", withSnap(func(f *snapFields) { f.lr = -2 })},
		{"Snap ValidRound -2", withSnap(func(f *snapFields) { f.vr = -2 })},
		{"Snap hasLocked 2", withSnap(func(f *snapFields) { f.hasL = 2 })},
		{"Snap hasValid 2", withSnap(func(f *snapFields) { f.hasV = 2 })},
		{"Snap payload with one extra byte", withSnap(func(f *snapFields) { f.trailing = []byte{0} })},
		{"Snap block that the C10 decoder refuses", withSnap(func(f *snapFields) { f.lblk = f.lblk[:len(f.lblk)-1] })},
		{"intent record of minimum length - 1 that otherwise parses", mod(func(s *segSpec) {
			s.records[1] = record(intentPayload(bytes.Repeat([]byte{1}, 34), 0, nil))
		})},
	}
}

func be32v(b []byte) uint32 {
	return uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])
}

// goldenPayloadOf returns the payload of record k of the golden segment.
func goldenPayloadOf(t *testing.T, g goldenSet, k int) []byte {
	return goldenIntentPayload(t, g.intents[k])
}

// TestWS_AC01_Corrupted: Load of each corrupted variant returns an error, and
// the file bytes are the same after the call.
func TestWS_AC01_Corrupted(t *testing.T) {
	g := golden(t)
	for _, v := range variants() {
		t.Run(v.name, func(t *testing.T) {
			content := v.build(t, g)
			d := newWalDisk(t)
			put(t, d, "wal", "3.wal", content)
			_, _, err := wal.NewFileWAL(d).Load(3)
			if err == nil {
				t.Fatal("Load returned nil")
			}
			if !errors.Is(err, wal.ErrCorrupt) {
				t.Errorf("error %v does not wrap ErrCorrupt", err)
			}
			if got := read(t, d, "wal", "3.wal"); !bytes.Equal(got, content) {
				t.Error("the file changed")
			}
		})
	}
}

// TestWS_AC01_LoadAbsent: an absent segment gives fs.ErrNotExist.
func TestWS_AC01_LoadAbsent(t *testing.T) {
	_, _, err := wal.NewFileWAL(newWalDisk(t)).Load(5)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Load of an absent segment: %v", err)
	}
}

// TestWS_AC01_PersistRefusesBadIntent: an intent that Load would refuse is not
// written.
func TestWS_AC01_PersistRefusesBadIntent(t *testing.T) {
	g := golden(t)
	d := newWalDisk(t)
	w := wal.NewFileWAL(d)
	bad := g.intents[1]
	bad.Snap.H = 4
	if err := w.Persist(bad); err == nil {
		t.Error("Persist with Snap.H != H returned nil")
	}
	bad = g.intents[1]
	bad.SignBytes = []byte("short")
	if err := w.Persist(bad); err == nil {
		t.Error("Persist of a record below the minimum length returned nil")
	}
	bad = g.intents[1]
	bad.Snap.Step = 4
	if err := w.Persist(bad); err == nil {
		t.Error("Persist with step 4 returned nil")
	}
	if names, _ := d.ReadDir("wal"); len(names) != 0 {
		t.Errorf("wal/ holds %v", names)
	}
}

// TestWS_AC01_SegmentsAndNames: A-08 names. Segments lists the canonical names
// in numeric order, skips *.tmp, and refuses any other entry.
func TestWS_AC01_SegmentsAndNames(t *testing.T) {
	d := newWalDisk(t)
	for _, n := range []string{"10.wal", "2.wal", "9.wal", "7.wal.tmp"} {
		put(t, d, "wal", n, []byte("x"))
	}
	hs, err := wal.NewFileWAL(d).Segments()
	if err != nil || fmt.Sprint(hs) != "[2 9 10]" {
		t.Fatalf("Segments() = %v, %v", hs, err)
	}
	for _, bad := range []string{"05.wal", "x.wal", "0.wal", "3.wal.bak", "3.blk", "+3.wal", "-3.wal", ".wal", "99999999999999999999.wal", "3.WAL"} {
		d := newWalDisk(t)
		put(t, d, "wal", "1.wal", []byte("x"))
		put(t, d, "wal", bad, []byte("x"))
		if _, err := wal.NewFileWAL(d).Segments(); !errors.Is(err, wal.ErrBadName) {
			t.Errorf("entry %q: Segments error %v, want ErrBadName", bad, err)
		}
	}
}

// TestWS_AC01_CleanTempsAndDropBelow.
func TestWS_AC01_CleanTempsAndDropBelow(t *testing.T) {
	d := newWalDisk(t)
	for _, n := range []string{"1.wal", "2.wal", "3.wal", "4.wal", "2.wal.tmp", "9.wal.tmp"} {
		put(t, d, "wal", n, []byte("x"))
	}
	w := wal.NewFileWAL(d)
	if err := w.CleanTemps(); err != nil {
		t.Fatal(err)
	}
	if names, _ := d.ReadDir("wal"); fmt.Sprint(names) != "[1.wal 2.wal 3.wal 4.wal]" {
		t.Fatalf("after CleanTemps: %v", names)
	}
	before := len(d.Log())
	if err := w.DropBelow(3); err != nil {
		t.Fatal(err)
	}
	if names, _ := d.ReadDir("wal"); fmt.Sprint(names) != "[3.wal 4.wal]" {
		t.Fatalf("after DropBelow(3): %v", names)
	}
	for _, op := range d.Log()[before:] {
		if op.Op == sim.OpOpenDir || op.Op == sim.OpDirSync {
			t.Errorf("DropBelow made a directory operation: %+v", op)
		}
	}
	if err := w.DropBelow(10); err != nil {
		t.Fatal(err)
	}
	if names, _ := d.ReadDir("wal"); len(names) != 0 {
		t.Fatalf("after DropBelow(10): %v", names)
	}
}

// TestWS_AC14_HugeLengthNoAllocation: a record length of 2^32-1 in a 100-byte
// file gives an error, and the call allocates less than 1 MiB. Not parallel.
func TestWS_AC14_HugeLengthNoAllocation(t *testing.T) {
	// Header (15 bytes), one record head with len 2^32-1 and a CRC, zero padding
	// to 92 bytes, and a valid trailer: 100 bytes with a correct trailer CRC, so
	// that the length check is the one that refuses the file.
	body := cat([]byte("CNSWAL"), []byte{1}, be64(3), be32(0xFFFFFFFF), be32(0))
	body = cat(body, make([]byte, 92-len(body)))
	file := cat(body, be32(1), crcOf(body))
	if len(file) != 100 {
		t.Fatalf("test file of %d bytes", len(file))
	}
	segment := func() error { _, _, _, err := wal.DecodeSegment(file); return err }
	blockFile := func() error {
		bf := cat([]byte("CNSBLK"), []byte{1}, be64(3), be32(0xFFFFFFFF))
		bf = cat(bf, make([]byte, 96-len(bf)))
		_, _, _, err := wal.DecodeBlockFile(cat(bf, crcOf(bf)))
		return err
	}
	for name, f := range map[string]func() error{"segment": segment, "block file": blockFile} {
		var m0, m1 runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&m0)
		err := f()
		runtime.ReadMemStats(&m1)
		if !errors.Is(err, wal.ErrCorrupt) {
			t.Errorf("%s: error %v", name, err)
		}
		if got := m1.TotalAlloc - m0.TotalAlloc; got >= 1<<20 {
			t.Errorf("%s: %d bytes allocated, want < 1 MiB", name, got)
		}
	}
}
