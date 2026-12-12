package node_test

// Test gap repairs of task wal-signguard: sign bytes that do not decode (C2
// §Action processing step 0), a segment whose Snap.H is not B+1 (C2 §Restart
// step 4, with the WAL test double), and no second Sync of a file whose Sync
// failed (C5 WriteAtomic, R-01).

import (
	"errors"
	"log/slog"
	"slices"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/app"
	"github.com/adverax/consensus/internal/chain"
	"github.com/adverax/consensus/internal/consensus"
	"github.com/adverax/consensus/internal/node"
	"github.com/adverax/consensus/internal/sim"
	"github.com/adverax/consensus/internal/types"
	"github.com/adverax/consensus/internal/wal"
)

// The guard refuses an intent whose sign bytes do not decode by C3, or whose
// decoded height is not the height of the intent: no disk operation, no Sign
// call, no frame, one Error line; the node continues with the next valid intent.
func TestWS_AC04_i_UndecodableSignBytesRefused(t *testing.T) {
	good, err := types.Vote{Kind: types.KindPrevote, Height: 1, Round: 0, Value: tagVal(1), Validator: 1}.SignBytes(chainID)
	if err != nil {
		t.Fatal(err)
	}
	otherH, err := types.Vote{Kind: types.KindPrevote, Height: 2, Round: 0, Value: tagVal(1), Validator: 1}.SignBytes(chainID)
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string][]byte{
		"garbage":           []byte("not a C3 message"),
		"empty":             nil,
		"truncated":         good[:len(good)-1],
		"trailing byte":     append(slices.Clone(good), 0),
		"height of another": otherH,
	}
	for name, sb := range cases {
		t.Run(name, func(t *testing.T) {
			d := newDisk()
			r := newDoubleRig(t, d, nil)
			r.start()
			ops, signs, frames, errs := len(d.Log()), len(r.sig.signs), len(r.net.frames), len(r.log.errors())
			snap := consensus.Snapshot{H: 1, LockedRound: types.NoRound, ValidRound: types.NoRound}
			if _, ok := node.PersistAndSign(r.n, wal.Intent{H: 1, SignBytes: sb, Snap: snap}); ok {
				t.Fatal("the intent was accepted")
			}
			if got := len(d.Log()); got != ops {
				t.Errorf("%d disk operations after a refusal: %+v", got-ops, d.Log()[ops:])
			}
			if len(r.sig.signs) != signs || len(r.net.frames) != frames {
				t.Errorf("Sign called or frame sent")
			}
			errsNow := r.log.errors()
			if len(errsNow) != errs+1 {
				t.Fatalf("%d new Error lines, want 1", len(errsNow)-errs)
			}
			if ln := errsNow[errs]; ln.attrs["event"] != "intent_refused" || ln.attrs["reason"] != "step 0: sign bytes" {
				t.Errorf("refusal line %+v", ln.attrs)
			}
			if err := r.n.Err(); err != nil {
				t.Fatalf("the node stopped: %v", err)
			}
			accepted(t, r, "next valid", sendVote(types.KindPrevote, 1, 0, tagVal(1)))
			if in, _, err := wal.NewFileWAL(d).Load(1); err != nil || len(in) != 1 {
				t.Errorf("the next valid intent is not in the segment: %d intents, %v", len(in), err)
			}
		})
	}
}

// Restart step 4 with the WAL test double: segment B+1 whose Snap.H is not B+1
// refuses the start (the file WAL refuses such a file earlier, at Load).
func TestWS_AC07_g_SegmentSnapHeightIsNotBPlusOneWithMemWAL(t *testing.T) {
	for _, snapH := range []types.Height{2, 0} {
		w := wal.NewMem()
		i := intentOf(t, types.KindPrevote, 1, 0, tagVal(1))
		i.Snap.H = snapH
		if err := w.Persist(i); err != nil {
			t.Fatal(err)
		}
		net, lg, sg := &netRec{}, &logRec{}, &sigLog{}
		n := node.New(
			node.Config{ChainID: chainID, Self: 1, BufferRounds: 4, Validators: validators(),
				Consensus: consensus.Config{ProposeBase: time.Second, PrevoteBase: time.Second, PrecommitBase: time.Second}},
			node.Deps{Net: net, Timers: &timerRec{}, Clock: fixedClock{}, WAL: w,
				Store: &wal.MemBlocks{MemStore: chain.NewMemStore(genesis(t))}, App: app.Stub{},
				Signer: signer{k: key(1), log: sg}, Log: slog.New(lg)})
		if err := n.Start(); !errors.Is(err, node.ErrStopped) {
			t.Fatalf("Snap.H %d: Start: %v, want ErrStopped", snapH, err)
		}
		if len(net.frames) != 0 || len(sg.signs) != 0 {
			t.Errorf("Snap.H %d: frames %d, signs %d", snapH, len(net.frames), len(sg.signs))
		}
		errs := lg.errors()
		if len(errs) != 1 || errs[0].attrs["event"] != "start_refused" || errs[0].attrs["reason"] != "restart step 4" {
			t.Errorf("Snap.H %d: error lines %+v, want one start_refused", snapH, errs)
		}
	}
}

// C5 WriteAtomic: after an error of Sync the same file gets no second Sync and
// no other call but Close; a new write removes the temp and creates a new file
// (step 1, step 2), which gets its own Sync.
func TestWS_AC04_j_NoSecondSyncOnAFailedFile(t *testing.T) {
	const tmp = "wal/1.wal.tmp"
	for _, sameObject := range []bool{true, false} {
		name := "new WAL object"
		if sameObject {
			name = "same WAL object"
		}
		t.Run(name, func(t *testing.T) {
			d := newDisk()
			w := wal.NewFileWAL(d)
			in := intentOf(t, types.KindPrevote, 1, 0, tagVal(1))
			d.Inject(sim.Fault{Op: sim.OpSync, Path: tmp, Mode: sim.SyncLost})
			if err := w.Persist(in); !errors.Is(err, sim.ErrInjected) {
				t.Fatalf("first Persist: %v, want the injected error", err)
			}
			if !sameObject {
				w = wal.NewFileWAL(d) // the node after a restart
			}
			if err := w.Persist(in); err != nil {
				t.Fatalf("second Persist: %v", err)
			}
			log := d.Log()
			failed := slices.IndexFunc(log, func(r sim.OpRecord) bool { return r.Op == sim.OpSync && r.Path == tmp })
			if failed < 0 || !log[failed].Failed {
				t.Fatalf("no failed Sync of the temp in %+v", log)
			}
			create := -1
			for k := failed + 1; k < len(log); k++ {
				if log[k].Op == sim.OpCreateExcl && log[k].Path == tmp {
					create = k
					break
				}
				if log[k].Op == sim.OpSync && log[k].Path == tmp {
					t.Fatalf("second Sync of the failed file (log index %d): %+v", k, log)
				}
			}
			if create < 0 {
				t.Fatalf("the next write did not create a new temp: %+v", log[failed+1:])
			}
			if !slices.ContainsFunc(log[failed+1:create], func(r sim.OpRecord) bool { return r.Op == sim.OpRemove && r.Path == tmp }) {
				t.Errorf("no Remove of the temp between the failed Sync and the new create: %+v", log[failed+1:create+1])
			}
			syncs := 0
			for k := create + 1; k < len(log); k++ {
				if log[k].Op == sim.OpSync && log[k].Path == tmp && !log[k].Failed {
					syncs++
				}
			}
			if syncs != 1 {
				t.Errorf("the new file got %d Sync calls, want 1", syncs)
			}
			if got, _, err := wal.NewFileWAL(d).Load(1); err != nil || len(got) != 1 {
				t.Errorf("segment after the second Persist: %d intents, %v", len(got), err)
			}
		})
	}
}
