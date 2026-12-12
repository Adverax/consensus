package node_test

// AC-21 of task wal-signguard: the crash enumeration of the commit path and of
// restart step 1 with the real core. Oracle: the C5 crash table rows "Decide,
// before or during the block write", "PC or PL after the block Rename ...",
// "Block h durable, before or during DropBelow", "Block h durable, before the
// first intent of h+1", "PC or PL during restart step 1", and C2.

import (
	"testing"

	"github.com/adverax/consensus/internal/sim"
	"github.com/adverax/consensus/internal/types"
	"github.com/adverax/consensus/internal/wal"
)

// setupPrecommit makes the segment of height 1 with the prevote for v and the
// precommit for v (the lock), durable, on a node with the real core (node 1).
func setupPrecommit(v types.Block) func(d *sim.Disk) *sigLog {
	return func(d *sim.Disk) *sigLog {
		initDisk(d)
		r := newReal(noFatal{}, d, 1, &sigLog{})
		if err := r.n.Start(); err != nil {
			panic(err)
		}
		r.mustSend(propFrame(noFatal{}, 0, 0, types.NoRound, v))
		for _, from := range []int{0, 2} {
			r.mustSend(voteFrame(noFatal{}, from, types.KindPrevote, 1, 0, types.ValueOf(v.Hash())))
		}
		if len(r.w.persisted) != 2 {
			panic("setup: want two intents")
		}
		return r.sig
	}
}

func TestWS_AC21_CommitPathAndRestartStepOneBoundaries(t *testing.T) {
	fx := buildChain(t, 1)
	v := fx.blocks[0]
	setup := setupPrecommit(v)
	base := setup(sim.NewDisk(1)).signs // the signatures of the setup, the same in each run
	if len(base) != 2 {
		t.Fatalf("setup signatures: %d", len(base))
	}
	deliver := func(r *rig) {
		_ = r.send(propFrame(noFatal{}, 0, 0, types.NoRound, v))
		for _, from := range []int{0, 2} {
			_ = r.send(voteFrame(noFatal{}, from, types.KindPrecommit, 1, 0, types.ValueOf(v.Hash())))
		}
	}
	proc := func(d wal.Disk, sg *sigLog) {
		r := newReal(noFatal{}, d, 1, sg)
		if r.n.Start() != nil {
			return
		}
		deliver(r)
	}
	var atZero, atOne int
	b, n := enumerate(t, func(d *sim.Disk) { setup(d) }, base, proc, func(k int, st sim.CrashState, pre *sigLog) {
		w := where(k, st)
		r := newReal(t, st.Disk, 1, pre)
		if err := r.n.Start(); err != nil {
			t.Fatalf("%s: the start failed: %v", w, err)
		}
		switch r.n.Height() {
		case 0: // block 1 is not durable: the lock is restored and the node decides v again
			atZero++
			if s := r.restored; s == nil || s.H != 1 || s.LockedRound != 0 || s.LockedBlock == nil || s.LockedBlock.Hash() != v.Hash() {
				t.Fatalf("%s: B = 0 and restored %+v, want the lock on v", w, r.restored)
			}
			deliver(r)
			if r.n.Height() != 1 {
				t.Fatalf("%s: the node did not decide height 1 again (height %d, error %v)", w, r.n.Height(), r.n.Err())
			}
		case 1: // block 1 is durable: the start is at height 2
			atOne++
			if s := r.restored; s != nil && s.H != 2 {
				t.Fatalf("%s: B = 1 and restored %+v", w, s)
			}
			deliver(r) // old messages of height 1: no effect
		default:
			t.Fatalf("%s: B = %d, want 0 or 1", w, r.n.Height())
		}
		if blk, _, err := r.bs.Load(1); err != nil || blk.Hash() != v.Hash() {
			t.Fatalf("%s: block 1 is not v: %v", w, err)
		}
		noEquivocation(t, w, pre)
	})
	t.Logf("%d boundaries, %d crash states; B = 0 in %d, B = 1 in %d", b, n, atZero, atOne)
	if atZero == 0 || atOne == 0 {
		t.Errorf("the enumeration reached B = 0 %d times and B = 1 %d times: both must occur", atZero, atOne)
	}
}
