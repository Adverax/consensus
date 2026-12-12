package node_test

// AC-04 and AC-05 of task wal-signguard: the sign guard, the sign order, the
// fail-stop on a disk error, and the seven tests of T-15. The core is a test
// double that returns the scripted actions; the stores are the file WAL and the
// file block store on the sim disk. Oracles: C2 §Action processing, C5 "Sign
// guard", "Sign order", the C5 crash table, T-15.

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/adverax/consensus/internal/consensus"
	"github.com/adverax/consensus/internal/node"
	"github.com/adverax/consensus/internal/sim"
	"github.com/adverax/consensus/internal/types"
	"github.com/adverax/consensus/internal/wal"
)

func newDoubleRig(t tbi, d wal.Disk, sg *sigLog) *rig {
	t.Helper()
	return newRig(t, d, opts{self: 1, double: true, sig: sg})
}

// ---- AC-04 -----------------------------------------------------------------------

func TestWS_AC04_a_IdenticalIntentNotPersistedAgain(t *testing.T) {
	d := newDisk()
	r := newDoubleRig(t, d, nil)
	r.start()
	a := sendVote(types.KindPrevote, 1, 0, tagVal(1))
	if err := r.fire(a); err != nil {
		t.Fatal(err)
	}
	seg := readAll(t, d, "wal", "1.wal")
	ops := len(d.Log())
	if err := r.fire(a); err != nil {
		t.Fatal(err)
	}
	if got := readAll(t, d, "wal", "1.wal"); !bytes.Equal(got, seg) {
		t.Error("the segment changed after an identical intent")
	}
	for _, rec := range d.Log()[ops:] {
		if rec.Op != sim.OpReadFile {
			t.Errorf("disk operation %+v after an identical intent", rec)
		}
	}
	if len(r.sig.signs) != 2 || !bytes.Equal(r.sig.signs[0], r.sig.signs[1]) {
		t.Fatalf("sign calls %d, want 2 with the same bytes", len(r.sig.signs))
	}
	if len(r.net.frames) != 2 || !bytes.Equal(r.net.frames[0], r.net.frames[1]) {
		t.Errorf("the second signature differs from the first (%d frames)", len(r.net.frames))
	}
	if len(r.log.errors()) != 0 {
		t.Errorf("error lines for an identical intent: %v", r.log.errors())
	}
}

// refused checks that one scripted action is refused: no disk operation, no
// Sign call, no frame, one Error log line with H, R and step, and the node continues.
func refused(t *testing.T, r *rig, d *sim.Disk, name string, a consensus.Action) {
	t.Helper()
	ops, signs, frames, errs := len(d.Log()), len(r.sig.signs), len(r.net.frames), len(r.log.errors())
	if err := r.fire(a); err != nil {
		t.Fatalf("%s: the node stopped: %v", name, err)
	}
	if got := len(d.Log()); got != ops {
		t.Errorf("%s: %d disk operations after a refusal: %+v", name, got-ops, d.Log()[ops:])
	}
	if len(r.sig.signs) != signs {
		t.Errorf("%s: Sign called", name)
	}
	if len(r.net.frames) != frames {
		t.Errorf("%s: frame sent", name)
	}
	errsNow := r.log.errors()
	if len(errsNow) != errs+1 {
		t.Fatalf("%s: %d new Error lines, want 1", name, len(errsNow)-errs)
	}
	ln := errsNow[errs]
	if ln.attrs["event"] != "intent_refused" || ln.attrs["height"] == nil {
		t.Errorf("%s: refusal line %+v", name, ln.attrs)
	}
	if _, ok := ln.attrs["round"]; !ok {
		t.Errorf("%s: refusal line has no round: %+v", name, ln.attrs)
	}
	if _, ok := ln.attrs["step"]; !ok {
		t.Errorf("%s: refusal line has no step: %+v", name, ln.attrs)
	}
}

// accepted checks (e): a valid intent is persisted, signed and broadcast.
func accepted(t *testing.T, r *rig, name string, a consensus.Action) {
	t.Helper()
	signs, frames := len(r.sig.signs), len(r.net.frames)
	if err := r.fire(a); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if len(r.sig.signs) != signs+1 || len(r.net.frames) != frames+1 {
		t.Errorf("%s: signs %d -> %d, frames %d -> %d, want one more of each", name, signs, len(r.sig.signs), frames, len(r.net.frames))
	}
}

func TestWS_AC04_b_LowerIntentRefused(t *testing.T) {
	t.Run("lower round", func(t *testing.T) {
		d := newDisk()
		r := newDoubleRig(t, d, nil)
		r.start()
		accepted(t, r, "(h, 1, prevote)", sendVote(types.KindPrevote, 1, 1, tagVal(1)))
		refused(t, r, d, "(h, 0, precommit)", sendVote(types.KindPrecommit, 1, 0, tagVal(1)))
		accepted(t, r, "next valid (h, 1, precommit)", sendVote(types.KindPrecommit, 1, 1, tagVal(1)))
	})
	t.Run("lower step in the same round", func(t *testing.T) {
		d := newDisk()
		r := newDoubleRig(t, d, nil)
		r.start()
		accepted(t, r, "(h, 0, precommit)", sendVote(types.KindPrecommit, 1, 0, tagVal(1)))
		refused(t, r, d, "(h, 0, prevote)", sendVote(types.KindPrevote, 1, 0, tagVal(1)))
		accepted(t, r, "next valid (h, 1, prevote)", sendVote(types.KindPrevote, 1, 1, tagVal(1)))
	})
}

func TestWS_AC04_c_ConflictingIntentRefused(t *testing.T) {
	d := newDisk()
	r := newDoubleRig(t, d, nil)
	r.start()
	accepted(t, r, "prevote x", sendVote(types.KindPrevote, 1, 0, tagVal(1)))
	seg := readAll(t, d, "wal", "1.wal")
	refused(t, r, d, "prevote y", sendVote(types.KindPrevote, 1, 0, tagVal(2)))
	if !bytes.Equal(readAll(t, d, "wal", "1.wal"), seg) {
		t.Error("the segment changed after a refusal")
	}
	accepted(t, r, "next valid precommit", sendVote(types.KindPrecommit, 1, 0, tagVal(1)))
}

func TestWS_AC04_d_StepZeroHeightChecks(t *testing.T) {
	d := newDisk()
	r := newDoubleRig(t, d, nil)
	r.start()
	wrongH := sendVote(types.KindPrevote, 2, 0, tagVal(1)) // H != Height()+1
	refused(t, r, d, "H != Height()+1", wrongH)
	wrongSnap := sendVote(types.KindPrevote, 1, 0, tagVal(1)) // Snap.H != H
	wrongSnap.Snap.H = 2
	refused(t, r, d, "Snap.H != H", wrongSnap)
	accepted(t, r, "next valid", sendVote(types.KindPrevote, 1, 0, tagVal(1)))
}

// walSteps are the port operations of one WriteAtomic of wal/1.wal (C5 steps 1-7).
var walSteps = []struct {
	name string
	op   sim.Op
	path string
}{
	{"1 Remove of the temp", sim.OpRemove, "wal/1.wal.tmp"},
	{"2 create", sim.OpCreateExcl, "wal/1.wal.tmp"},
	{"3 write", sim.OpWrite, "wal/1.wal.tmp"},
	{"4 file Sync", sim.OpSync, "wal/1.wal.tmp"},
	{"5 Close", sim.OpClose, "wal/1.wal.tmp"},
	{"6 Rename", sim.OpRename, "wal/1.wal.tmp"},
	{"7 OpenDir", sim.OpOpenDir, "wal"},
	{"7 directory Sync", sim.OpDirSync, "wal"},
	{"7 Dir.Close", sim.OpDirClose, "wal"},
}

// leftoverTemp puts a temp file of wal/ on the disk (through the port).
func leftoverTemp(t *testing.T, d wal.Disk, name string, n int) {
	t.Helper()
	f, err := d.CreateExcl("wal", name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write(bytes.Repeat([]byte{7}, n)); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestWS_AC04_f_FaultOnEachWriteAtomicStep(t *testing.T) {
	for _, st := range walSteps {
		for _, mode := range []sim.FaultMode{sim.NoEffect, sim.EffectOccurred} {
			t.Run(fmt.Sprintf("%s/mode %d", st.name, mode), func(t *testing.T) {
				d := newDisk()
				r := newDoubleRig(t, d, nil)
				r.start()
				accepted(t, r, "A", sendVote(types.KindPrevote, 1, 0, tagVal(1)))
				leftoverTemp(t, d, "1.wal.tmp", 300)
				d.Inject(sim.Fault{Op: st.op, Path: st.path, Mode: mode, Prefix: 10})
				signs, frames := len(r.sig.signs), len(r.net.frames)
				err := r.fire(sendVote(types.KindPrecommit, 1, 0, tagVal(1))) // B
				if !errors.Is(err, node.ErrStopped) {
					t.Fatalf("error %v, want ErrStopped", err)
				}
				if len(r.sig.signs) != signs || len(r.net.frames) != frames {
					t.Errorf("signs %d -> %d, frames %d -> %d after a fault: want none", signs, len(r.sig.signs), frames, len(r.net.frames))
				}
				if err := r.fire(sendVote(types.KindPrecommit, 2, 0, tagVal(1))); !errors.Is(err, node.ErrStopped) {
					t.Errorf("a later input gave %v, want ErrStopped", err)
				}
				if len(r.sig.signs) != signs || len(r.net.frames) != frames {
					t.Error("a later input gave a signature or a frame")
				}
				// A restart: the segment is the previous or the new version.
				d.ProcessCrash()
				r2 := newDoubleRig(t, d, r.sig)
				r2.start()
				n := intsOf(r2)
				if n != 1 && n != 2 {
					t.Errorf("restored %d intents, want the previous (1) or the new (2) version", n)
				}
				noEquivocation(t, "after restart", r.sig)
			})
		}
	}
}

func TestWS_AC04_g_NoSignatureBeforeDirectorySync(t *testing.T) {
	t.Run("order", func(t *testing.T) {
		d := newDisk()
		r := newDoubleRig(t, d, nil)
		r.start()
		accepted(t, r, "A", sendVote(types.KindPrevote, 1, 0, tagVal(1)))
		log := d.Log()[:r.sig.opCount[0]]
		rename, sync := -1, -1
		for i, rec := range log {
			switch {
			case rec.Op == sim.OpRename && rec.Path == "wal/1.wal.tmp":
				rename = i
			case rec.Op == sim.OpDirSync && rec.Path == "wal" && rename >= 0 && !rec.Failed:
				sync = i
			}
		}
		if rename < 0 || sync < rename {
			t.Fatalf("at the Sign call the log has the Rename at %d and no successful directory Sync after it (%d)", rename, sync)
		}
	})
	for _, mode := range []sim.FaultMode{sim.NoEffect, sim.EffectOccurred} {
		t.Run(fmt.Sprintf("fault mode %d", mode), func(t *testing.T) {
			d := newDisk()
			r := newDoubleRig(t, d, nil)
			r.start()
			d.Inject(sim.Fault{Op: sim.OpDirSync, Path: "wal", Mode: mode})
			if err := r.fire(sendVote(types.KindPrevote, 1, 0, tagVal(1))); !errors.Is(err, node.ErrStopped) {
				t.Fatalf("error %v, want ErrStopped", err)
			}
			if len(r.sig.signs) != 0 || len(r.net.frames) != 0 {
				t.Errorf("signs %d, frames %d after a failed directory Sync", len(r.sig.signs), len(r.net.frames))
			}
		})
	}
}

func TestWS_AC04_h_BlockStoreErrorStopsTheNode(t *testing.T) {
	t.Run("Append of a Decide", func(t *testing.T) {
		fx := buildChain(t, 1)
		d := newDisk()
		r := newDoubleRig(t, d, nil)
		r.start()
		d.Inject(sim.Fault{Op: sim.OpWrite, Path: "blocks/1.blk.tmp", Mode: sim.NoEffect})
		err := r.fire(consensus.Decide{H: 1, R: 0, Block: fx.blocks[0], Commit: fx.commits[0]})
		if !errors.Is(err, node.ErrStopped) || len(r.log.event("node_stopped")) != 1 {
			t.Fatalf("error %v, node_stopped lines %d", err, len(r.log.event("node_stopped")))
		}
		if err := r.fire(sendVote(types.KindPrevote, 1, 0, tagVal(1))); !errors.Is(err, node.ErrStopped) || len(r.net.frames) != 0 || len(r.sig.signs) != 0 {
			t.Errorf("a later input: error %v, frames %d, signs %d", err, len(r.net.frames), len(r.sig.signs))
		}
	})
	t.Run("Load after the start", func(t *testing.T) {
		// Node 2 decides block 2 and then proposes at height 3: its GetValue reads
		// block file 2 (C2 commit path, then the core port).
		fx := buildChain(t, 2)
		d := newDisk()
		putChain(t, d, fx, 1)
		r := newRig(t, d, opts{self: 2})
		r.start()
		d.Inject(sim.Fault{Op: sim.OpReadFile, Path: "blocks/2.blk", Mode: sim.NoEffect})
		var err error
		for _, f := range [][]byte{
			propFrame(t, 1, 0, types.NoRound, fx.blocks[1]),
			voteFrame(t, 0, types.KindPrevote, 2, 0, types.ValueOf(fx.blocks[1].Hash())),
			voteFrame(t, 1, types.KindPrevote, 2, 0, types.ValueOf(fx.blocks[1].Hash())),
			voteFrame(t, 0, types.KindPrecommit, 2, 0, types.ValueOf(fx.blocks[1].Hash())),
			voteFrame(t, 1, types.KindPrecommit, 2, 0, types.ValueOf(fx.blocks[1].Hash())),
		} {
			if err = r.send(f); err != nil {
				break
			}
		}
		if !errors.Is(err, node.ErrStopped) || len(r.log.event("node_stopped")) != 1 {
			t.Fatalf("error %v, node_stopped lines %d", err, len(r.log.event("node_stopped")))
		}
		for _, m := range proposalsIn(t, r.net.frames) {
			if m.Proposal.Proposal.Height == 3 {
				t.Error("the node proposed at height 3 after the store error")
			}
		}
		if err := r.send(voteFrame(t, 0, types.KindPrevote, 3, 0, types.Value{})); !errors.Is(err, node.ErrStopped) {
			t.Errorf("a later input gave %v", err)
		}
	})
	// Height() and LastHash() of the file store do no disk read after the open:
	// the check of the files 1..B is part of restart step 2 and B and the last
	// hash stay in memory. The read case of AC-04 (h) for them is not applicable.
	t.Run("Height and LastHash read nothing", func(t *testing.T) {
		d := newDisk()
		putChain(t, d, buildChain(t, 2), 2)
		r := newRig(t, d, opts{self: 3})
		r.start()
		ops := len(d.Log())
		if r.n.Height() != 2 {
			t.Fatalf("Height %d", r.n.Height())
		}
		if _, err := r.bs.LastHash(); err != nil {
			t.Fatal(err)
		}
		if len(d.Log()) != ops {
			t.Errorf("Height or LastHash read the disk: %+v", d.Log()[ops:])
		}
	})
}

// ---- AC-05 (T-15 (a)-(g)) --------------------------------------------------------

func TestWS_AC05_a_RefusedIntentLeavesNoRecordAndNoSecondSignature(t *testing.T) {
	d := newDisk()
	r := newDoubleRig(t, d, nil)
	r.start()
	accepted(t, r, "A", sendVote(types.KindPrevote, 1, 0, tagVal(1)))
	seg := readAll(t, d, "wal", "1.wal")
	refused(t, r, d, "A'", sendVote(types.KindPrevote, 1, 0, tagVal(2)))
	d.ProcessCrash()
	r2 := newDoubleRig(t, d, r.sig)
	r2.start()
	if !bytes.Equal(readAll(t, d, "wal", "1.wal"), seg) {
		t.Error("the refused intent changed the segment")
	}
	sbA, _ := types.Vote{Kind: types.KindPrevote, Height: 1, Round: 0, Value: tagVal(1), Validator: 1}.SignBytes(chainID)
	for _, sb := range r.sig.signs {
		if !bytes.Equal(sb, sbA) {
			t.Error("a signature other than A")
		}
	}
	noEquivocation(t, "a", r.sig)
}

func TestWS_AC05_b_SyncErrorOnTheTempThenConflict(t *testing.T) {
	d := newDisk()
	r := newDoubleRig(t, d, nil)
	r.start()
	d.Inject(sim.Fault{Op: sim.OpSync, Path: "wal/1.wal.tmp", Mode: sim.SyncLost})
	if err := r.fire(sendVote(types.KindPrevote, 1, 0, tagVal(1))); !errors.Is(err, node.ErrStopped) { // A
		t.Fatalf("A: %v, want ErrStopped", err)
	}
	if err := r.fire(sendVote(types.KindPrevote, 1, 0, tagVal(2))); !errors.Is(err, node.ErrStopped) { // A'
		t.Fatalf("A': %v, want ErrStopped", err)
	}
	if len(r.sig.signs) != 0 || len(r.net.frames) != 0 {
		t.Fatalf("signs %d, frames %d: the node signed after a Sync error", len(r.sig.signs), len(r.net.frames))
	}
	// A power loss and a restart: nothing was signed, so A' is free to be signed.
	d.PowerLoss(sim.PowerLossPlan{})
	r2 := newDoubleRig(t, d, r.sig)
	r2.start()
	if err := r2.fire(sendVote(types.KindPrevote, 1, 0, tagVal(2))); err != nil {
		t.Fatal(err)
	}
	noEquivocation(t, "b", r.sig)
}

func TestWS_AC05_c_ConflictAfterRestartIsRefused(t *testing.T) {
	d := newDisk()
	r := newDoubleRig(t, d, nil)
	r.start()
	accepted(t, r, "A", sendVote(types.KindPrevote, 1, 0, tagVal(1)))
	d.ProcessCrash()
	r2 := newDoubleRig(t, d, r.sig)
	r2.start()
	if r2.restored == nil {
		t.Fatal("no restored snapshot")
	}
	refused(t, r2, d, "A' after the restart", sendVote(types.KindPrevote, 1, 0, tagVal(2)))
	noEquivocation(t, "c", r.sig)
}

// restartAndProbe is a restart on disk d with the signatures so far, then a
// probe: the scripted intents are fired. It checks the start and the lost-lock
// rule, then that no (H, R, step) has two sign bytes. signedBefore says that
// the node signed an intent at height 1 before the crash.
func restartAndProbe(t *testing.T, where string, d *sim.Disk, sg *sigLog, signedBefore bool, probe ...consensus.Action) *rig {
	t.Helper()
	r := newDoubleRig(t, d, sg)
	if err := r.n.Start(); err != nil {
		t.Fatalf("%s: the start failed: %v", where, err)
	}
	if signedBefore && r.n.Height() == 0 && r.restored == nil {
		t.Errorf("%s: an intent was signed, and the restart has neither the segment nor the block", where)
	}
	for _, a := range probe {
		if err := r.fire(a); err != nil {
			t.Fatalf("%s: the probe stopped the node: %v", where, err)
		}
	}
	noEquivocation(t, where, sg)
	return r
}

func cloneSigs(sg *sigLog) *sigLog { return &sigLog{signs: slices.Clone(sg.signs)} }

// enumerate runs proc on each operation boundary of the sim disk and gives each
// crash state (PC, and PL with each arrangement and torn form) to check. pre is
// the signatures that the process made before the crash.
func enumerate(t *testing.T, setup func(*sim.Disk), base [][]byte, proc func(d wal.Disk, sg *sigLog), check func(k int, st sim.CrashState, pre *sigLog)) (boundaries, states int) {
	t.Helper()
	var logs []*sigLog
	disks := sim.Boundaries(5, setup, func(d wal.Disk) error {
		sg := &sigLog{signs: slices.Clone(base)}
		logs = append(logs, sg)
		proc(d, sg)
		return nil
	})
	for k, d := range disks {
		for _, st := range sim.CrashStates(d, tornsOf(d)) {
			states++
			check(k, st, cloneSigs(logs[k+1]))
		}
	}
	return len(disks), states
}

func where(k int, st sim.CrashState) string {
	return fmt.Sprintf("boundary %d, %v, plan %v, torn %+v", k, st.Type, st.Plan.Dirs, st.Torn)
}

// procA starts a node and signs one prevote x at (1, 0).
func procA(d wal.Disk, sg *sigLog) {
	r := newDoubleRigNoT(d, sg)
	if r.n.Start() != nil {
		return
	}
	_ = r.fire(sendVote(types.KindPrevote, 1, 0, tagVal(1)))
}

func newDoubleRigNoT(d wal.Disk, sg *sigLog) *rig {
	return newRig(noFatal{}, d, opts{self: 1, double: true, sig: sg})
}

// intsOf is the number of loaded intents that the restart event reported.
func intsOf(r *rig) int { return asInt(r.log.event("restart_done")[0].attrs["intents"]) }

func TestWS_AC05_d_PowerLossAfterRenameBeforeDirectorySync(t *testing.T) {
	b, n := enumerate(t, initDisk, nil, procA, func(k int, st sim.CrashState, pre *sigLog) {
		w := where(k, st)
		signed := len(pre.signs) > 0
		restartAndProbe(t, w, st.Disk, pre, signed, sendVote(types.KindPrevote, 1, 0, tagVal(2)))
	})
	t.Logf("%d boundaries, %d crash states", b, n)
}

func TestWS_AC05_e_ProcessCrashRestartResignsThenPowerLoss(t *testing.T) {
	boundaries, plStates := 0, 0
	enumerate(t, initDisk, nil, procA, func(k int, st sim.CrashState, pre *sigLog) {
		if st.Type != sim.CrashProcess {
			return
		}
		boundaries++
		w := where(k, st)
		signed := len(pre.signs) > 0
		r2 := restartAndProbe(t, w, st.Disk, pre, signed) // restart re-signs; no probe yet
		for _, pl := range sim.CrashStates(st.Disk, tornsOf(st.Disk)) {
			if pl.Type != sim.CrashPower {
				continue
			}
			plStates++
			w2 := w + " then " + where(k, pl)
			// An intent that the restart signed again must be durable now.
			resigned := len(r2.sig.signs) > 0
			restartAndProbe(t, w2, pl.Disk, cloneSigs(r2.sig), resigned, sendVote(types.KindPrevote, 1, 0, tagVal(2)))
		}
	})
	t.Logf("%d process crashes, %d later power losses", boundaries, plStates)
}

// The block steps (f), (g): segment 1 holds the precommit x; the node decides
// height 1 (Append, DropBelow, StartHeight(2)).

var precommitX = func() []byte {
	sb, err := types.Vote{Kind: types.KindPrecommit, Height: 1, Round: 0, Value: tagVal(1), Validator: 1}.SignBytes(chainID)
	if err != nil {
		panic(err)
	}
	return sb
}()

func setupSegment(d *sim.Disk) {
	initDisk(d)
	r := newDoubleRigNoT(d, &sigLog{})
	if r.n.Start() != nil || r.fire(sendVote(types.KindPrecommit, 1, 0, tagVal(1))) != nil {
		panic("setup failed")
	}
}

func procDecide(fx chainFx) func(d wal.Disk, sg *sigLog) {
	return func(d wal.Disk, sg *sigLog) {
		r := newDoubleRigNoT(d, sg)
		if r.n.Start() != nil {
			return
		}
		_ = r.fire(consensus.Decide{H: 1, R: 0, Block: fx.blocks[0], Commit: fx.commits[0]})
	}
}

func TestWS_AC05_f_PowerLossAfterBlockRenameBeforeDirectorySync(t *testing.T) {
	fx := buildChain(t, 1)
	b, n := enumerate(t, setupSegment, [][]byte{precommitX}, procDecide(fx), func(k int, st sim.CrashState, pre *sigLog) {
		restartAndProbe(t, where(k, st), st.Disk, pre, true, sendVote(types.KindPrecommit, 1, 0, tagVal(2)))
	})
	t.Logf("%d boundaries, %d crash states", b, n)
}

func TestWS_AC05_g_ProcessCrashAfterBlockRenameRestartThenPowerLoss(t *testing.T) {
	fx := buildChain(t, 1)
	var logs []*sigLog
	disks := sim.Boundaries(5, setupSegment, func(d wal.Disk) error {
		sg := &sigLog{signs: [][]byte{precommitX}}
		logs = append(logs, sg)
		procDecide(fx)(d, sg)
		return nil
	})
	states, picked := 0, 0
	for k, d := range disks {
		log := d.Log()
		if len(log) == 0 || log[len(log)-1].Op != sim.OpRename || log[len(log)-1].Path != "blocks/1.blk.tmp" {
			continue // the boundary right after the block Rename
		}
		picked++
		for _, pc := range sim.CrashStates(d, tornsOf(d)) {
			if pc.Type != sim.CrashProcess {
				continue
			}
			w := where(k, pc)
			r2 := newDoubleRig(t, pc.Disk, cloneSigs(logs[k+1]))
			r2.start() // restart step 1 syncs blocks/ and wal/
			if r2.n.Height() != 1 {
				t.Fatalf("%s: B = %d after the restart, want 1 (block 1 is visible)", w, r2.n.Height())
			}
			before := pc.Disk.Clone() // before the first Persist of height 2
			if err := r2.fire(sendVote(types.KindPrevote, 2, 0, tagVal(3))); err != nil {
				t.Fatal(err)
			}
			after := pc.Disk.Clone() // after it
			for name, snap := range map[string]*sim.Disk{"before the first h+1 Persist": before, "after the first h+1 Persist": after} {
				for _, pl := range sim.CrashStates(snap, tornsOf(snap)) {
					if pl.Type != sim.CrashPower {
						continue
					}
					states++
					restartAndProbe(t, w+" "+name+" "+where(k, pl), pl.Disk, cloneSigs(r2.sig), true,
						sendVote(types.KindPrecommit, 1, 0, tagVal(2)))
				}
			}
		}
	}
	if picked != 1 {
		t.Fatalf("%d boundaries end with the block Rename, want 1", picked)
	}
	t.Logf("%d later power-loss states", states)
}
