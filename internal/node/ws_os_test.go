package node_test

// AC-22 of task wal-signguard: restart of the node on the OS adapter with real
// files in t.TempDir(). Oracle: C2 §Restart, C5.

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/adverax/consensus/internal/consensus"
	"github.com/adverax/consensus/internal/node"
	"github.com/adverax/consensus/internal/types"
	"github.com/adverax/consensus/internal/wal"
)

func osDisk(t *testing.T) (string, *wal.OSDisk) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "data")
	d, err := wal.NewOSDisk(dir)
	if err != nil {
		t.Fatal(err)
	}
	return dir, d
}

func dirFiles(t *testing.T, dir string) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	for _, sub := range []string{"wal", "blocks"} {
		es, err := os.ReadDir(filepath.Join(dir, sub))
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range es {
			b, err := os.ReadFile(filepath.Join(dir, sub, e.Name()))
			if err != nil {
				t.Fatal(err)
			}
			out[sub+"/"+e.Name()] = b
		}
	}
	return out
}

func flipFileBit(t *testing.T, path string, off int) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	b[off] ^= 1
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestWS_AC22_a_LeftoverTempsAreRemoved(t *testing.T) {
	dir, d := osDisk(t)
	for _, p := range []string{"wal/4.wal.tmp", "blocks/9.blk.tmp"} {
		if err := os.WriteFile(filepath.Join(dir, p), []byte("partial"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	r := newReal(t, d, 1, nil)
	r.start()
	for name := range dirFiles(t, dir) {
		if strings.HasSuffix(name, ".tmp") {
			t.Errorf("%s is still there", name)
		}
	}
}

func TestWS_AC22_b_NoSegmentAboveTheLastBlock(t *testing.T) {
	_, d := osDisk(t)
	putChain(t, d, buildChain(t, 2), 2)
	r := newReal(t, d, 1, nil) // node 1 is not the proposer of height 3
	r.start()
	if r.n.Height() != 2 || r.restored != nil {
		t.Fatalf("height %d, restored %v", r.n.Height(), r.restored)
	}
	want := node.ConsensusTimeout{In: consensus.TimeoutIn{H: 3, R: 0, Step: consensus.StepPropose}}
	found := false
	for _, ev := range r.tm.evs {
		found = found || reflect.DeepEqual(ev, node.TimerEvent(want))
	}
	if !found {
		t.Errorf("no propose timer of height 3: %+v", r.tm.evs)
	}
}

func TestWS_AC22_c_GapInTheBlockFiles(t *testing.T) {
	dir, d := osDisk(t)
	putChain(t, d, buildChain(t, 3), 3)
	if err := os.Remove(filepath.Join(dir, "blocks", "2.blk")); err != nil {
		t.Fatal(err)
	}
	before := dirFiles(t, dir)
	r := newReal(t, d, 1, nil)
	if err := r.n.Start(); !errors.Is(err, node.ErrStopped) || len(r.log.errors()) != 1 {
		t.Fatalf("Start: %v, error lines %d", err, len(r.log.errors()))
	}
	if !reflect.DeepEqual(before, dirFiles(t, dir)) {
		t.Error("a file changed")
	}
}

func TestWS_AC22_d_DamagedFiles(t *testing.T) {
	t.Run("segment B+1", func(t *testing.T) {
		dir, d := osDisk(t)
		putChain(t, d, buildChain(t, 1), 1)
		persist(t, d, intentOf(t, types.KindPrevote, 2, 0, tagVal(1)))
		flipFileBit(t, filepath.Join(dir, "wal", "2.wal"), 20)
		before := dirFiles(t, dir)
		r := newReal(t, d, 1, nil)
		if err := r.n.Start(); !errors.Is(err, node.ErrStopped) || len(r.log.errors()) != 1 {
			t.Fatalf("Start: %v, error lines %d", err, len(r.log.errors()))
		}
		if !reflect.DeepEqual(before, dirFiles(t, dir)) {
			t.Error("a file changed")
		}
	})
	t.Run("block file", func(t *testing.T) {
		dir, d := osDisk(t)
		putChain(t, d, buildChain(t, 2), 2)
		flipFileBit(t, filepath.Join(dir, "blocks", "1.blk"), 30)
		before := dirFiles(t, dir)
		r := newReal(t, d, 1, nil)
		if err := r.n.Start(); !errors.Is(err, node.ErrStopped) || len(r.log.errors()) != 1 {
			t.Fatalf("Start: %v, error lines %d", err, len(r.log.errors()))
		}
		if !reflect.DeepEqual(before, dirFiles(t, dir)) {
			t.Error("a file changed")
		}
	})
}
