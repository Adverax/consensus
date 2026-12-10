package sim

import (
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"testing"

	"github.com/adverax/consensus/internal/wal"
)

// The test-only copy of C5 WriteAtomic (steps 1-7) and its two mutants. This
// is test code of the sim-faults task; the product WriteAtomic is the
// wal-signguard task.
type atomicVariant int

const (
	atomicC5 atomicVariant = iota
	atomicW3               // write in place, no temp file
	atomicW2               // no temp Sync before Rename
)

func writeAtomic(v atomicVariant, d wal.Disk, dir, name string, content []byte) error {
	tmp := name + ".tmp"
	if v == atomicW3 {
		f, err := d.OpenWrite(dir, name, true)
		if err != nil {
			return err
		}
		if _, err := f.Write(content); err != nil {
			return err
		}
		if err := f.Sync(); err != nil {
			return err
		}
		return f.Close()
	}
	if err := d.Remove(dir, tmp); err != nil { // step 1: an absent temp is not an error
		if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	f, err := d.CreateExcl(dir, tmp) // step 2
	if err != nil {
		return err
	}
	if _, err := f.Write(content); err != nil { // step 3
		return err
	}
	if v != atomicW2 {
		if err := f.Sync(); err != nil { // step 4
			return err
		}
	}
	if err := f.Close(); err != nil { // step 5
		return err
	}
	if err := d.Rename(dir, tmp, name); err != nil { // step 6
		return err
	}
	h, err := d.OpenDir(dir) // step 7
	if err != nil {
		return err
	}
	if err := h.Sync(); err != nil {
		return err
	}
	return h.Close()
}

const (
	oldContent = "OLD-CONTENT-OLD"
	newContent = "NEW-CONTENT-NEW-LONGER"
)

// atomicSetup: file d/f with durable old content; optionally a leftover temp
// whose data is not durable.
func atomicSetup(leftover bool) func(*Disk) {
	return func(d *Disk) {
		must := func(err error) {
			if err != nil {
				panic(err)
			}
		}
		must(d.Mkdir("d"))
		f, err := d.CreateExcl("d", "f")
		must(err)
		_, err = f.Write([]byte(oldContent))
		must(err)
		must(f.Sync())
		must(f.Close())
		if leftover {
			g, err := d.CreateExcl("d", "f.tmp")
			must(err)
			_, err = g.Write([]byte("junk-junk"))
			must(err)
			must(g.Close())
		}
		h, err := d.OpenDir("d")
		must(err)
		must(h.Sync())
		must(h.Close())
	}
}

// c5Calls is the hand-written list of the disk port calls of C5 steps 1-7.
func c5Calls(leftover bool) []OpRecord {
	return []OpRecord{
		{Op: OpRemove, Path: "d/f.tmp", Failed: !leftover}, // step 1
		{Op: OpCreateExcl, Path: "d/f.tmp"},                // step 2
		{Op: OpWrite, Path: "d/f.tmp"},                     // step 3
		{Op: OpSync, Path: "d/f.tmp"},                      // step 4
		{Op: OpClose, Path: "d/f.tmp"},                     // step 5
		{Op: OpRename, Path: "d/f.tmp", To: "d/f"},         // step 6
		{Op: OpOpenDir, Path: "d"},                         // step 7
		{Op: OpDirSync, Path: "d"},
		{Op: OpDirClose, Path: "d"},
	}
}

// tornsOf lists the pinned torn forms for the unsynced files of a state: zero,
// garbage and prefix k for k in {0, 1, length - 1}, with 0 <= k < length.
func tornsOf(d *Disk) []Torn {
	var torns []Torn
	seen := map[Torn]bool{}
	add := func(t Torn) {
		if !seen[t] {
			seen[t] = true
			torns = append(torns, t)
		}
	}
	for _, name := range []string{"f", "f.tmp"} {
		u := d.UnsyncedLen("d", name)
		if u == 0 {
			continue
		}
		add(Torn{Form: TornZero})
		add(Torn{Form: TornGarbage})
		for _, k := range []int{0, 1, u - 1} {
			if k >= 0 && k < u {
				add(Torn{Form: TornPrefix, K: k})
			}
		}
	}
	return torns
}

// visit crashes at each operation boundary, with PC and with PL, and gives
// each state to check. It returns the boundary disks.
func visit(v atomicVariant, leftover bool, check func(k int, st CrashState)) []*Disk {
	disks := Boundaries(11, atomicSetup(leftover), func(d wal.Disk) error {
		return writeAtomic(v, d, "d", "f", []byte(newContent))
	})
	for k, d := range disks {
		for _, st := range CrashStates(d, tornsOf(d)) {
			check(k, st)
		}
	}
	return disks
}

func TestWriteAtomicBoundaries(t *testing.T) { // AC-12, the copy of C5
	for _, leftover := range []bool{false, true} {
		want := c5Calls(leftover)
		var states, pc, pl int
		disks := visit(atomicC5, leftover, func(k int, st CrashState) {
			states++
			if st.Type == CrashProcess {
				pc++
			} else {
				pl++
			}
			got, err := st.Disk.ReadFile("d", "f")
			if err != nil || (string(got) != oldContent && string(got) != newContent) {
				t.Errorf("leftover %v boundary %d %v plan %v torn %+v: final name holds %q, %v",
					leftover, k, st.Type, st.Plan.Dirs, st.Torn, got, err)
			}
		})
		if len(disks) != len(want)+1 {
			t.Fatalf("leftover %v: %d boundaries, want %d", leftover, len(disks), len(want)+1)
		}
		for k, d := range disks {
			if got := d.Log(); !slices.Equal(got, want[:k]) {
				t.Errorf("leftover %v boundary %d: log %v, want %v", leftover, k, got, want[:k])
			}
		}
		if pc != len(disks) || pl <= pc {
			t.Errorf("leftover %v: %d PC states, %d PL states", leftover, pc, pl)
		}
		// The last boundary is the full run: the new content, also after a power loss.
		last := disks[len(disks)-1]
		if got := dskRead(last, "d", "f"); got != newContent {
			t.Errorf("leftover %v: full run holds %q", leftover, got)
		}
	}
}

// bad reports the first visited state of a variant with other bytes, or no
// file, under the final name.
func bad(v atomicVariant, leftover bool) string {
	var first string
	visit(v, leftover, func(k int, st CrashState) {
		got, err := st.Disk.ReadFile("d", "f")
		if first == "" && (err != nil || (string(got) != oldContent && string(got) != newContent)) {
			first = fmt.Sprintf("boundary %d %v plan %v torn %+v: %q, %v", k, st.Type, st.Plan.Dirs, st.Torn, got, err)
		}
	})
	return first
}

func TestWriteAtomicMutantsAreFound(t *testing.T) { // AC-12, non-vacuity of the model
	for _, m := range []struct {
		name string
		v    atomicVariant
	}{{"W3 write in place", atomicW3}, {"W2 no temp Sync", atomicW2}} {
		for _, leftover := range []bool{false, true} {
			first := bad(m.v, leftover)
			if first == "" {
				t.Errorf("%s leftover %v: no visited state has other bytes", m.name, leftover)
				continue
			}
			t.Logf("%s leftover %v: found at %s", m.name, leftover, first)
		}
	}
}
