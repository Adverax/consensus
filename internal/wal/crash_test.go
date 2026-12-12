package wal_test

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/adverax/consensus/internal/sim"
	"github.com/adverax/consensus/internal/wal"
)

// The AC-03 enumeration: for one operation of the file stores, the sim disk
// model crashes at each operation boundary with PC and with PL (each directory
// arrangement and each torn form of the unsynced bytes). At each state, restart
// step 1 runs (CleanTemps and the directory syncs); then the check reads the
// files. Oracle: the C5 crash table.

// tornsOf lists the pinned torn forms for the unsynced files of a state: zero,
// garbage and prefix k for k in {0, 1, length - 1}.
func tornsOf(d *sim.Disk) []sim.Torn {
	var torns []sim.Torn
	seen := map[sim.Torn]bool{}
	add := func(t sim.Torn) {
		if !seen[t] {
			seen[t] = true
			torns = append(torns, t)
		}
	}
	for _, dir := range []string{"wal", "blocks"} {
		names, _ := d.ReadDir(dir)
		for _, name := range names {
			u := d.UnsyncedLen(dir, name)
			if u == 0 {
				continue
			}
			add(sim.Torn{Form: sim.TornZero})
			add(sim.Torn{Form: sim.TornGarbage})
			for _, k := range []int{0, 1, u - 1} {
				if k >= 0 && k < u {
					add(sim.Torn{Form: sim.TornPrefix, K: k})
				}
			}
		}
	}
	return torns
}

// crashEnum runs proc on a disk from setup, crashes at each boundary, runs
// restart step 1 on each crash state and gives the state to check. It returns
// the number of boundaries and of PC and PL states.
func crashEnum(t *testing.T, setup func(*sim.Disk), proc func(wal.Disk) error, check func(k, n int, st sim.CrashState)) (boundaries, pc, pl int) {
	t.Helper()
	disks := sim.Boundaries(5, setup, proc)
	for k, d := range disks {
		for _, st := range sim.CrashStates(d, tornsOf(d)) {
			if st.Type == sim.CrashProcess {
				pc++
			} else {
				pl++
			}
			restartStep1(t, st.Disk)
			for _, dir := range []string{"wal", "blocks"} {
				names, err := st.Disk.ReadDir(dir)
				if err != nil {
					t.Fatalf("%s: %v", where(k, st), err)
				}
				for _, n := range names {
					if strings.HasSuffix(n, ".tmp") {
						t.Errorf("%s: %s/%s remains after CleanTemps", where(k, st), dir, n)
					}
				}
			}
			check(k, len(disks)-1, st)
		}
	}
	return len(disks), pc, pl
}

func where(k int, st sim.CrashState) string {
	return fmt.Sprintf("boundary %d, %v, plan %v, torn %+v", k, st.Type, st.Plan.Dirs, st.Torn)
}

// restartStep1 is C2 restart step 1 on the stores: both CleanTemps, then the
// syncs of blocks/ and wal/.
func restartStep1(t *testing.T, d wal.Disk) {
	t.Helper()
	w, s := wal.NewFileWAL(d), wal.NewFileBlocks(d, genesisHash())
	for name, f := range map[string]func() error{"wal CleanTemps": w.CleanTemps, "blocks CleanTemps": s.CleanTemps} {
		if err := f(); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	if err := s.SyncDir(); err != nil {
		t.Fatalf("blocks SyncDir: %v", err)
	}
	if err := w.SyncDir(); err != nil {
		t.Fatalf("wal SyncDir: %v", err)
	}
}

func mustPersist(w *wal.FileWAL, i wal.Intent) {
	if err := w.Persist(i); err != nil {
		panic(err)
	}
}

func mkdirs(d *sim.Disk) {
	for _, dir := range []string{"wal", "blocks"} {
		if err := d.Mkdir(dir); err != nil {
			panic(err)
		}
	}
}

// syncedDirs makes the setup durable: it syncs both directories through the port.
func syncedDirs(d *sim.Disk) {
	for _, dir := range []string{"wal", "blocks"} {
		h, err := d.OpenDir(dir)
		if err != nil {
			panic(err)
		}
		if err := h.Sync(); err != nil {
			panic(err)
		}
		if err := h.Close(); err != nil {
			panic(err)
		}
	}
}

// TestWS_AC03_PersistSecondIntent: Persist of the second intent into an
// existing segment. Each state: the previous version or the new version.
func TestWS_AC03_PersistSecondIntent(t *testing.T) {
	g := golden(t)
	prev, next := goldenSpec(t, g, 1).build(), goldenSpec(t, g, 2).build()
	setup := func(d *sim.Disk) {
		mkdirs(d)
		mustPersist(wal.NewFileWAL(d), g.intents[0])
		syncedDirs(d)
	}
	proc := func(d wal.Disk) error { return wal.NewFileWAL(d).Persist(g.intents[1]) }
	var sawPrev, sawNext bool
	nb, pc, pl := crashEnum(t, setup, proc, func(k, n int, st sim.CrashState) {
		got := read(t, st.Disk, "wal", "3.wal")
		switch {
		case bytes.Equal(got, prev):
			sawPrev = true
			if k == n {
				t.Errorf("%s: the previous version after the last operation", where(k, st))
			}
		case bytes.Equal(got, next):
			sawNext = true
			if k == 0 {
				t.Errorf("%s: the new version before any operation", where(k, st))
			}
		default:
			t.Errorf("%s: segment holds other content (%d bytes)", where(k, st), len(got))
			return
		}
		// A new object loads it without a refusal.
		intents, snap, err := wal.NewFileWAL(st.Disk).Load(goldenH)
		if err != nil {
			t.Errorf("%s: Load: %v", where(k, st), err)
			return
		}
		want := 1
		if bytes.Equal(got, next) {
			want = 2
		}
		if len(intents) != want || !sameSnap(t, snap, g.intents[want-1].Snap) {
			t.Errorf("%s: Load gave %d intents", where(k, st), len(intents))
		}
	})
	t.Logf("%d boundaries, %d PC states, %d PL states", nb, pc, pl)
	if !sawPrev || !sawNext || pc != nb || pl <= pc {
		t.Errorf("enumeration is too small: prev %v next %v pc %d pl %d boundaries %d", sawPrev, sawNext, pc, pl, nb)
	}
}

// TestWS_AC03_PersistFirstIntentNewSegment: Persist of the first intent of a
// height. Each state: Segments() does not list the height, or Load gives the
// new version.
func TestWS_AC03_PersistFirstIntentNewSegment(t *testing.T) {
	g := golden(t)
	next := goldenSpec(t, g, 1).build()
	setup := func(d *sim.Disk) {
		mkdirs(d)
		syncedDirs(d)
	}
	proc := func(d wal.Disk) error { return wal.NewFileWAL(d).Persist(g.intents[0]) }
	var sawAbsent, sawNext bool
	nb, pc, pl := crashEnum(t, setup, proc, func(k, n int, st sim.CrashState) {
		w := wal.NewFileWAL(st.Disk)
		hs, err := w.Segments()
		if err != nil {
			t.Errorf("%s: Segments: %v", where(k, st), err)
			return
		}
		if len(hs) == 0 {
			sawAbsent = true
			if k == n {
				t.Errorf("%s: no segment after the last operation", where(k, st))
			}
			return
		}
		sawNext = true
		if len(hs) != 1 || hs[0] != goldenH {
			t.Errorf("%s: Segments() = %v", where(k, st), hs)
			return
		}
		if got := read(t, st.Disk, "wal", "3.wal"); !bytes.Equal(got, next) {
			t.Errorf("%s: segment holds other content (%d bytes)", where(k, st), len(got))
		}
		if _, _, err := w.Load(goldenH); err != nil {
			t.Errorf("%s: Load: %v", where(k, st), err)
		}
	})
	t.Logf("%d boundaries, %d PC states, %d PL states", nb, pc, pl)
	if !sawAbsent || !sawNext || pc != nb || pl <= pc {
		t.Errorf("enumeration is too small: absent %v next %v pc %d pl %d boundaries %d", sawAbsent, sawNext, pc, pl, nb)
	}
}

// TestWS_AC03_PersistWithLeftoverTemp: as the second intent, with a leftover
// temp of the same name (C5 step 1).
func TestWS_AC03_PersistWithLeftoverTemp(t *testing.T) {
	g := golden(t)
	prev, next := goldenSpec(t, g, 1).build(), goldenSpec(t, g, 2).build()
	setup := func(d *sim.Disk) {
		mkdirs(d)
		mustPersist(wal.NewFileWAL(d), g.intents[0])
		put(t, d, "wal", "3.wal.tmp", []byte("junk"))
		syncedDirs(d)
	}
	proc := func(d wal.Disk) error { return wal.NewFileWAL(d).Persist(g.intents[1]) }
	crashEnum(t, setup, proc, func(k, n int, st sim.CrashState) {
		got := read(t, st.Disk, "wal", "3.wal")
		if !bytes.Equal(got, prev) && !bytes.Equal(got, next) {
			t.Errorf("%s: segment holds other content (%d bytes)", where(k, st), len(got))
		}
	})
}

// TestWS_AC03_Append: Append of a block after one block. Each state: Height()
// succeeds with the previous or the new version.
func TestWS_AC03_Append(t *testing.T) {
	bs, cs := chainOf(t, 2)
	setup := func(d *sim.Disk) {
		mkdirs(d)
		if err := wal.NewFileBlocks(d, genesisHash()).Append(bs[0], cs[0]); err != nil {
			panic(err)
		}
		syncedDirs(d)
	}
	proc := func(d wal.Disk) error { return wal.NewFileBlocks(d, genesisHash()).Append(bs[1], cs[1]) }
	var sawPrev, sawNext bool
	nb, pc, pl := crashEnum(t, setup, proc, func(k, n int, st sim.CrashState) {
		s := wal.NewFileBlocks(st.Disk, genesisHash())
		h, err := s.Height()
		if err != nil {
			t.Errorf("%s: Height: %v", where(k, st), err)
			return
		}
		lh, err := s.LastHash()
		switch h {
		case 1:
			sawPrev = true
			if k == n {
				t.Errorf("%s: the previous version after the last operation", where(k, st))
			}
			if err != nil || lh != bs[0].Hash() {
				t.Errorf("%s: LastHash %x, %v", where(k, st), lh, err)
			}
		case 2:
			sawNext = true
			if k == 0 {
				t.Errorf("%s: the new version before any operation", where(k, st))
			}
			if err != nil || lh != bs[1].Hash() {
				t.Errorf("%s: LastHash %x, %v", where(k, st), lh, err)
			}
			if got := read(t, st.Disk, "blocks", "2.blk"); !bytes.Equal(got, goldenBlockFile(t, bs, cs, 2)) {
				t.Errorf("%s: block 2 holds other content", where(k, st))
			}
		default:
			t.Errorf("%s: Height %d", where(k, st), h)
		}
	})
	t.Logf("%d boundaries, %d PC states, %d PL states", nb, pc, pl)
	if !sawPrev || !sawNext || pc != nb || pl <= pc {
		t.Errorf("enumeration is too small: prev %v next %v pc %d pl %d boundaries %d", sawPrev, sawNext, pc, pl, nb)
	}
}

// TestWS_C5_DirSyncFaultClosesTheHandle: after a fault of Dir.Sync in step 7,
// the directory handle is closed and no second Dir.Sync is made.
func TestWS_C5_DirSyncFaultClosesTheHandle(t *testing.T) {
	g := golden(t)
	d := sim.NewDisk(1)
	mkdirs(d)
	syncedDirs(d)
	d.Inject(sim.Fault{Op: sim.OpDirSync, Path: "wal", Mode: sim.NoEffect})
	n := len(d.Log())
	err := wal.NewFileWAL(d).Persist(g.intents[0])
	if !errors.Is(err, sim.ErrInjected) {
		t.Fatalf("Persist: %v, want the injected fault", err)
	}
	var opens, syncs, closes int
	for _, r := range d.Log()[n:] {
		switch r.Op {
		case sim.OpOpenDir:
			opens++
		case sim.OpDirSync:
			syncs++
		case sim.OpDirClose:
			closes++
		}
	}
	if opens != 1 || syncs != 1 || closes != 1 {
		t.Errorf("OpenDir %d, Dir.Sync %d, Dir.Close %d; want 1, 1, 1", opens, syncs, closes)
	}
}
