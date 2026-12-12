package wal_test

import (
	"bytes"
	"errors"
	"io/fs"
	"testing"

	"github.com/adverax/consensus/internal/sim"
	"github.com/adverax/consensus/internal/types"
	"github.com/adverax/consensus/internal/wal"
)

// goldenBlockFile builds the golden file of block h by hand (A-01 item 4).
func goldenBlockFile(t testing.TB, bs []types.Block, cs []types.Commit, h int) []byte {
	return blockFileBytes("CNSBLK", 1, uint64(h), mustEnc(t, bs[h-1]), mustCommitEnc(t, cs[h-1]))
}

// diskWithBlocks returns a disk with the golden files 1..n.
func diskWithBlocks(t testing.TB, n int) (*sim.Disk, []types.Block, []types.Commit) {
	bs, cs := chainOf(t, 3)
	d := newWalDisk(t)
	for h := 1; h <= n; h++ {
		put(t, d, "blocks", fileName(h), goldenBlockFile(t, bs, cs, h))
	}
	return d, bs, cs
}

func fileName(h int) string { return string(rune('0'+h)) + ".blk" }

// TestWS_AC02_GoldenAppend: Append of blocks 1..3 gives the hand-built golden
// files; a new store on the disk gives Height 3, the same blocks and commits,
// and the hash of block 3.
func TestWS_AC02_GoldenAppend(t *testing.T) {
	bs, cs := chainOf(t, 3)
	d := newWalDisk(t)
	s := wal.NewFileBlocks(d, genesisHash())
	if h, err := s.Height(); err != nil || h != 0 {
		t.Fatalf("empty store: Height %d, %v", h, err)
	}
	for h := 1; h <= 3; h++ {
		if err := s.Append(bs[h-1], cs[h-1]); err != nil {
			t.Fatalf("Append(%d): %v", h, err)
		}
		if got, want := read(t, d, "blocks", fileName(h)), goldenBlockFile(t, bs, cs, h); !bytes.Equal(got, want) {
			t.Fatalf("file %d differs from the golden file:\n got %x\nwant %x", h, got, want)
		}
		if got, err := s.Height(); err != nil || got != types.Height(h) {
			t.Fatalf("Height after Append(%d) = %d, %v", h, got, err)
		}
	}
	for _, store := range []*wal.FileBlocks{s, wal.NewFileBlocks(d, genesisHash())} {
		if h, err := store.Height(); err != nil || h != 3 {
			t.Fatalf("Height = %d, %v", h, err)
		}
		if lh, err := store.LastHash(); err != nil || lh != bs[2].Hash() {
			t.Fatalf("LastHash = %x, %v", lh, err)
		}
		for h := 1; h <= 3; h++ {
			b, c, err := store.Load(types.Height(h))
			if err != nil || !bytes.Equal(mustEnc(t, b), mustEnc(t, bs[h-1])) || !bytes.Equal(mustCommitEnc(t, c), mustCommitEnc(t, cs[h-1])) {
				t.Fatalf("Load(%d) differs from the appended block: %v", h, err)
			}
		}
		for _, h := range []types.Height{0, 4, 100} {
			if _, _, err := store.Load(h); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("Load(%d) = %v, want fs.ErrNotExist", h, err)
			}
		}
	}
}

// TestWS_AC02_GoldenLoad: a store on the hand-built files gives the blocks.
func TestWS_AC02_GoldenLoad(t *testing.T) {
	d, bs, _ := diskWithBlocks(t, 3)
	s := wal.NewFileBlocks(d, genesisHash())
	if h, err := s.Height(); err != nil || h != 3 {
		t.Fatalf("Height = %d, %v", h, err)
	}
	if lh, err := s.LastHash(); err != nil || lh != bs[2].Hash() {
		t.Fatalf("LastHash = %x, %v", lh, err)
	}
}

// TestWS_AC02_Empty: variant (e).
func TestWS_AC02_Empty(t *testing.T) {
	s := wal.NewFileBlocks(newWalDisk(t), genesisHash())
	if h, err := s.Height(); err != nil || h != 0 {
		t.Fatalf("Height = %d, %v", h, err)
	}
	if lh, err := s.LastHash(); err != nil || lh != genesisHash() {
		t.Fatalf("LastHash = %x, %v", lh, err)
	}
}

// TestWS_AC02_Damaged: variants (a)-(d), (f)-(h) and the file-name cases. Each
// gives an error from Height(), LastHash() and Load, and the bytes of the
// files stay as they were.
func TestWS_AC02_Damaged(t *testing.T) {
	type tc struct {
		name  string
		setup func(t *testing.T) *sim.Disk
	}
	rewrite2 := func(f func(bs []types.Block, cs []types.Commit) []byte) func(t *testing.T) *sim.Disk {
		return func(t *testing.T) *sim.Disk {
			d, bs, cs := diskWithBlocks(t, 3)
			if err := d.Delete("blocks", "2.blk"); err != nil {
				t.Fatal(err)
			}
			put(t, d, "blocks", "2.blk", f(bs, cs))
			return d
		}
	}
	cases := []tc{
		{"(a) block 2 removed", func(t *testing.T) *sim.Disk {
			d, _, _ := diskWithBlocks(t, 3)
			if err := d.Delete("blocks", "2.blk"); err != nil {
				t.Fatal(err)
			}
			return d
		}},
		{"(b) one bit flipped in block 2", func(t *testing.T) *sim.Disk {
			d, _, _ := diskWithBlocks(t, 3)
			if err := d.FlipBit("blocks", "2.blk", 40, 3); err != nil {
				t.Fatal(err)
			}
			return d
		}},
		{"(c) block 3 cut at a record boundary", func(t *testing.T) *sim.Disk {
			d, bs, _ := diskWithBlocks(t, 3)
			if err := d.Cut("blocks", "3.blk", int64(15+4+len(mustEnc(t, bs[2])))); err != nil {
				t.Fatal(err)
			}
			return d
		}},
		{"(c) block 3 cut before the trailer", func(t *testing.T) *sim.Disk {
			d, bs, cs := diskWithBlocks(t, 3)
			if err := d.Cut("blocks", "3.blk", int64(len(goldenBlockFile(t, bs, cs, 3))-4)); err != nil {
				t.Fatal(err)
			}
			return d
		}},
		{"(d) 2.blk holds the file of height 3", rewrite2(func(bs []types.Block, cs []types.Commit) []byte {
			return goldenBlockFile(t, bs, cs, 3)
		})},
		{"(f) block 2 with a wrong magic", rewrite2(func(bs []types.Block, cs []types.Commit) []byte {
			return blockFileBytes("CNSBLX", 1, 2, mustEnc(t, bs[1]), mustCommitEnc(t, cs[1]))
		})},
		{"(f) block 2 with a wrong version", rewrite2(func(bs []types.Block, cs []types.Commit) []byte {
			return blockFileBytes("CNSBLK", 2, 2, mustEnc(t, bs[1]), mustCommitEnc(t, cs[1]))
		})},
		{"(g) one extra byte after the trailer of block 2", rewrite2(func(bs []types.Block, cs []types.Commit) []byte {
			return append(goldenBlockFile(t, bs, cs, 2), 0)
		})},
		{"(h) header H 2, block record of height 3", rewrite2(func(bs []types.Block, cs []types.Commit) []byte {
			return blockFileBytes("CNSBLK", 1, 2, mustEnc(t, bs[2]), mustCommitEnc(t, cs[1]))
		})},
		{"block record that the C10 decoder refuses", rewrite2(func(bs []types.Block, cs []types.Commit) []byte {
			enc := mustEnc(t, bs[1])
			return blockFileBytes("CNSBLK", 1, 2, enc[:len(enc)-1], mustCommitEnc(t, cs[1]))
		})},
		{"commit record that the C10 decoder refuses", rewrite2(func(bs []types.Block, cs []types.Commit) []byte {
			enc := mustCommitEnc(t, cs[1])
			return blockFileBytes("CNSBLK", 1, 2, mustEnc(t, bs[1]), append(enc, 0))
		})},
		{"record length past the end", rewrite2(func(bs []types.Block, cs []types.Commit) []byte {
			body := cat([]byte("CNSBLK"), []byte{1}, be64(2), be32(0xFFFFFFFF), []byte("xx"))
			return cat(body, crcOf(body))
		})},
		{"a file above a gap", func(t *testing.T) *sim.Disk {
			d, bs, cs := diskWithBlocks(t, 2)
			put(t, d, "blocks", "4.blk", blockFileBytes("CNSBLK", 1, 4, mustEnc(t, bs[2]), mustCommitEnc(t, cs[2])))
			return d
		}},
		{"A-08: 05.blk", func(t *testing.T) *sim.Disk {
			d, _, _ := diskWithBlocks(t, 2)
			put(t, d, "blocks", "05.blk", []byte("x"))
			return d
		}},
		{"A-08: 3.blk.bak", func(t *testing.T) *sim.Disk {
			d, _, _ := diskWithBlocks(t, 2)
			put(t, d, "blocks", "3.blk.bak", []byte("x"))
			return d
		}},
		{"A-08: a segment name in blocks/", func(t *testing.T) *sim.Disk {
			d, _, _ := diskWithBlocks(t, 2)
			put(t, d, "blocks", "3.wal", []byte("x"))
			return d
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := c.setup(t)
			before := snapshotDir(t, d, "blocks")
			s := wal.NewFileBlocks(d, genesisHash())
			if _, err := s.Height(); err == nil {
				t.Error("Height returned nil")
			}
			if _, err := s.LastHash(); err == nil {
				t.Error("LastHash returned nil")
			}
			if _, _, err := s.Load(1); err == nil {
				t.Error("Load returned nil")
			}
			if err := s.Append(types.Block{}, types.Commit{}); err == nil {
				t.Error("Append returned nil")
			}
			after := snapshotDir(t, d, "blocks")
			if before != after {
				t.Error("the files changed")
			}
		})
	}
}

func snapshotDir(t testing.TB, d wal.Disk, dir string) string {
	names, err := d.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []byte
	for _, n := range names {
		out = append(out, n...)
		out = append(out, 0)
		out = append(out, read(t, d, dir, n)...)
		out = append(out, 0)
	}
	return string(out)
}

// TestWS_AC02_TempsIgnored: a *.tmp entry is not a block file; CleanTemps
// removes it.
func TestWS_AC02_TempsIgnored(t *testing.T) {
	d, _, _ := diskWithBlocks(t, 2)
	put(t, d, "blocks", "3.blk.tmp", []byte("partial"))
	s := wal.NewFileBlocks(d, genesisHash())
	if h, err := s.Height(); err != nil || h != 2 {
		t.Fatalf("Height = %d, %v", h, err)
	}
	if err := s.CleanTemps(); err != nil {
		t.Fatal(err)
	}
	if names, _ := d.ReadDir("blocks"); len(names) != 2 {
		t.Fatalf("blocks/ holds %v", names)
	}
}

// TestWS_AC02_AppendOrder: Append refuses a block that is not Height()+1, and
// the store does not change.
func TestWS_AC02_AppendOrder(t *testing.T) {
	bs, cs := chainOf(t, 3)
	d := newWalDisk(t)
	s := wal.NewFileBlocks(d, genesisHash())
	if err := s.Append(bs[1], cs[1]); err == nil {
		t.Fatal("Append of block 2 on an empty store returned nil")
	}
	if err := s.Append(bs[0], cs[0]); err != nil {
		t.Fatal(err)
	}
	if err := s.Append(bs[0], cs[0]); err == nil {
		t.Fatal("Append of block 1 again returned nil")
	}
	if h, _ := s.Height(); h != 1 {
		t.Fatalf("Height = %d", h)
	}
	if names, _ := d.ReadDir("blocks"); len(names) != 1 {
		t.Fatalf("blocks/ holds %v", names)
	}
}

// TestWS_AC02_NoReadAfterOpen: the store checks the files once. Height(),
// LastHash() and Append do no disk read after that.
func TestWS_AC02_NoReadAfterOpen(t *testing.T) {
	bs, cs := chainOf(t, 3)
	d, _, _ := diskWithBlocks(t, 2)
	s := wal.NewFileBlocks(d, genesisHash())
	if _, err := s.Height(); err != nil {
		t.Fatal(err)
	}
	n := len(d.Log())
	_, _ = s.Height()
	_, _ = s.LastHash()
	if err := s.Append(bs[2], cs[2]); err != nil {
		t.Fatal(err)
	}
	_, _ = s.LastHash()
	for _, op := range d.Log()[n:] {
		if op.Op == sim.OpReadFile || op.Op == sim.OpReadDir {
			t.Errorf("disk read after the open: %+v", op)
		}
	}
	if lh, _ := s.LastHash(); lh != bs[2].Hash() {
		t.Error("LastHash after Append")
	}
}
