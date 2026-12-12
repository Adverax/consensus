package node_test

// AC-06, AC-07 and AC-08 of task wal-signguard: the restart steps 1-6 of C2 with
// the real core and the file stores on the sim disk. Oracles: C2 §Restart, the
// C2 WAL port text, the C5 crash table, T-08, T-16 and Algorithm 1 (lock rule).

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/adverax/consensus/internal/consensus"
	"github.com/adverax/consensus/internal/node"
	"github.com/adverax/consensus/internal/sim"
	"github.com/adverax/consensus/internal/types"
	"github.com/adverax/consensus/internal/wal"
)

func newReal(t tbi, d wal.Disk, self int, sg *sigLog) *rig {
	t.Helper()
	return newRig(t, d, opts{self: self, sig: sg})
}

// driveRound1 takes node 1 at height 1 to round 1: it prevotes nil and
// precommits nil in round 0, then proposes in round 1 and prevotes its own
// proposal. The segment then holds 4 intents.
func driveRound1(t *testing.T, r *rig) {
	t.Helper()
	nilV := types.Value{}
	r.timeout(1, 0, consensus.StepPropose)
	r.mustSend(voteFrame(t, 0, types.KindPrevote, 1, 0, nilV))
	r.mustSend(voteFrame(t, 2, types.KindPrevote, 1, 0, nilV))
	r.timeout(1, 0, consensus.StepPrevote)
	r.mustSend(voteFrame(t, 0, types.KindPrecommit, 1, 0, nilV))
	r.mustSend(voteFrame(t, 2, types.KindPrecommit, 1, 0, nilV))
	r.timeout(1, 0, consensus.StepPrecommit)
	if got := len(r.w.persisted); got != 4 {
		t.Fatalf("%d intents after the drive, want 4", got)
	}
}

func signBytesOf(is []wal.Intent) [][]byte {
	var out [][]byte
	for _, i := range is {
		out = append(out, i.SignBytes)
	}
	return out
}

func coreHeight(t *testing.T, r *rig) types.Height {
	t.Helper()
	h, ok := r.core.(interface{ Height() types.Height })
	if !ok {
		t.Fatal("the core has no Height")
	}
	return h.Height()
}

// noWalWrites fails if the disk operations from mark on write into wal/.
func noWalWrites(t *testing.T, d *sim.Disk, mark int, what string) {
	t.Helper()
	for _, rec := range d.Log()[mark:] {
		switch rec.Op {
		case sim.OpCreateExcl, sim.OpOpenWrite, sim.OpWrite, sim.OpRename, sim.OpRemove:
			if strings.HasPrefix(rec.Path, "wal/") {
				t.Errorf("%s: write operation %+v into wal/", what, rec)
			}
		}
	}
}

func tmpLeft(t *testing.T, d wal.Disk) []string {
	t.Helper()
	var out []string
	for _, dir := range []string{"wal", "blocks"} {
		names, err := d.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, n := range names {
			if strings.HasSuffix(n, ".tmp") {
				out = append(out, dir+"/"+n)
			}
		}
	}
	return out
}

// crashed makes the first run of AC-06 (d): intents of rounds 0 and 1, all durable.
func crashed(t *testing.T) (d *sim.Disk, first *rig) {
	t.Helper()
	d = newDisk()
	first = newReal(t, d, 1, nil)
	first.start()
	driveRound1(t, first)
	return d, first
}

// checkRestored is the oracle of AC-06 (d) and (e): the restored core has the
// Snap of the last intent, each loaded intent is signed again with the same
// signature in segment order and without a WAL write, and the first
// retransmission tick sends the own proposal byte-equal to its first broadcast
// and the own re-signed votes.
func checkRestored(t *testing.T, d *sim.Disk, first, r *rig, mark int) {
	t.Helper()
	last := first.w.persisted[len(first.w.persisted)-1].Snap
	if r.restored == nil || !reflect.DeepEqual(*r.restored, last) {
		t.Fatalf("restored %+v, want the Snap of the last intent %+v", r.restored, last)
	}
	if h := coreHeight(t, r); h != 1 {
		t.Errorf("restored core height %d", h)
	}
	if !slices.EqualFunc(r.sig.signs, signBytesOf(first.w.persisted), bytes.Equal) {
		t.Errorf("re-signed %d intents, not the %d loaded ones in segment order", len(r.sig.signs), len(first.w.persisted))
	}
	noWalWrites(t, d, mark, "restart")
	got := r.tick()
	props := proposalsIn(t, got)
	firstProps := proposalsIn(t, first.net.frames)
	if len(props) != 1 || len(firstProps) != 1 {
		t.Fatalf("tick proposals %d, first broadcast proposals %d, want 1 each", len(props), len(firstProps))
	}
	var gotProp, firstProp []byte
	for _, f := range got {
		if typ, _, _ := types.DecodeFrame(f); typ == types.FrameProposal {
			gotProp = f
		}
	}
	for _, f := range first.net.frames {
		if typ, _, _ := types.DecodeFrame(f); typ == types.FrameProposal {
			firstProp = f
		}
	}
	if !bytes.Equal(gotProp, firstProp) {
		t.Error("the retransmitted proposal is not byte-equal to its first broadcast")
	}
	for _, f := range first.net.frames {
		if typ, _, _ := types.DecodeFrame(f); typ == types.FrameVote && !slices.ContainsFunc(got, func(g []byte) bool { return bytes.Equal(g, f) }) {
			t.Error("an own vote of the first run is not in the first tick")
		}
	}
}

func TestWS_AC06_d_RestartRestoresSnapAndResignsInSegmentOrder(t *testing.T) {
	d, first := crashed(t)
	d.ProcessCrash()
	mark := len(d.Log())
	r := newReal(t, d, 1, nil)
	r.start()
	if n := intsOf(r); n != 4 {
		t.Errorf("restart event: %d intents, want 4", n)
	}
	checkRestored(t, d, first, r, mark)
}

func TestWS_AC06_e_SecondCrashAndRestart(t *testing.T) {
	d, first := crashed(t)
	d.ProcessCrash()
	r2 := newReal(t, d, 1, nil)
	r2.start()
	for i, crash := range []func(){d.ProcessCrash, func() { d.PowerLoss(sim.PowerLossPlan{}) }} {
		crash()
		mark := len(d.Log())
		r := newReal(t, d, 1, nil)
		r.start()
		t.Run(fmt.Sprintf("restart %d", i+3), func(t *testing.T) { checkRestored(t, d, first, r, mark) })
	}
}

func TestWS_AC06_f_RestoredNodeDecidesTwoHeights(t *testing.T) {
	d, first := crashed(t)
	d.ProcessCrash()
	r := newReal(t, d, 1, nil)
	r.start()
	b1, ok := first.ownBlock(1)
	if !ok {
		t.Fatal("no own proposal of height 1")
	}
	v1 := types.ValueOf(b1.Hash())
	for _, from := range []int{0, 2} {
		r.mustSend(voteFrame(t, from, types.KindPrevote, 1, 1, v1))
	}
	for _, from := range []int{0, 2} {
		r.mustSend(voteFrame(t, from, types.KindPrecommit, 1, 1, v1))
	}
	if r.n.Height() != 1 {
		t.Fatalf("height %d, want 1", r.n.Height())
	}
	b2, ok := r.ownBlock(2)
	if !ok {
		t.Fatal("no own proposal of height 2")
	}
	r.decideWith(1, b2)
	if r.n.Height() != 2 {
		t.Fatalf("height %d, want 2", r.n.Height())
	}
	bs := wal.NewFileBlocks(d, genesis(t))
	if h, err := bs.Height(); err != nil || h != 2 {
		t.Fatalf("block files: height %d, error %v", h, err)
	}
	if got, _, err := bs.Load(1); err != nil || got.Hash() != b1.Hash() {
		t.Errorf("block 1 is not the proposal of round 1: %v", err)
	}
	noEquivocation(t, "f", r.sig)
}

// chainDisk is a disk with blocks 1..n.
func chainDisk(t *testing.T, n int) (*sim.Disk, chainFx) {
	t.Helper()
	d := newDisk()
	fx := buildChain(t, n)
	putChain(t, d, fx, n)
	return d, fx
}

// decidesNext starts node 1 on d (B = 1) and checks that it proposes at height 2 and decides it.
func decidesNext(t *testing.T, r *rig) {
	t.Helper()
	b2, ok := r.ownBlock(2)
	if !ok {
		t.Fatal("no own proposal of height 2")
	}
	r.decideWith(1, b2)
	if r.n.Height() != 2 {
		t.Fatalf("height %d, want 2", r.n.Height())
	}
}

// intentOf is a vote intent of node 1 with a valid Snap.
func intentOf(t testing.TB, kind types.Kind, h types.Height, round types.Round, val types.Value) wal.Intent {
	t.Helper()
	sb, err := types.Vote{Kind: kind, Height: h, Round: round, Value: val, Validator: 1}.SignBytes(chainID)
	if err != nil {
		t.Fatal(err)
	}
	return wal.Intent{H: h, SignBytes: sb, Snap: consensus.Snapshot{H: h, R: round, Step: stepOf(kind), LockedRound: types.NoRound, ValidRound: types.NoRound}}
}

func persist(t testing.TB, d wal.Disk, is ...wal.Intent) {
	t.Helper()
	w := wal.NewFileWAL(d)
	for _, i := range is {
		if err := w.Persist(i); err != nil {
			t.Fatal(err)
		}
	}
}

func TestWS_AC06_a_NoSegmentAboveTheLastBlock(t *testing.T) {
	d, _ := chainDisk(t, 1)
	r := newReal(t, d, 1, nil)
	r.start()
	if r.restored != nil || r.n.Height() != 1 {
		t.Fatalf("restored %v, height %d", r.restored, r.n.Height())
	}
	decidesNext(t, r)
}

func TestWS_AC06_b_SegmentsAtOrBelowTheLastBlockGo(t *testing.T) {
	d, _ := chainDisk(t, 1)
	persist(t, d, intentOf(t, types.KindPrevote, 1, 0, tagVal(1)))
	r := newReal(t, d, 1, nil)
	r.start()
	if names, _ := d.ReadDir("wal"); slices.Contains(names, "1.wal") {
		t.Error("segment 1 is still there after the restart")
	}
	if r.restored != nil {
		t.Error("restored from a segment of a decided height")
	}
	decidesNext(t, r)
}

func TestWS_AC06_c_DropBelowErrorIsLoggedAndTheStartContinues(t *testing.T) {
	d, _ := chainDisk(t, 1)
	persist(t, d, intentOf(t, types.KindPrevote, 1, 0, tagVal(1)))
	d.Inject(sim.Fault{Op: sim.OpRemove, Path: "wal/1.wal"})
	r := newReal(t, d, 1, nil)
	r.start()
	if len(r.log.event("wal_drop_below_failed")) != 1 {
		t.Errorf("DropBelow log lines: %d, want 1", len(r.log.event("wal_drop_below_failed")))
	}
	if len(r.log.errors()) != 0 {
		t.Errorf("error lines: %v", r.log.errors())
	}
	decidesNext(t, r)
}

func TestWS_AC06_g_LeftoverTempsOfThreeHeights(t *testing.T) {
	d, _ := chainDisk(t, 1)
	for _, n := range []string{"1.wal.tmp", "2.wal.tmp", "3.wal.tmp"} {
		leftoverTemp(t, d, n, 5000)
	}
	for _, n := range []string{"2.blk.tmp", "3.blk.tmp"} {
		f, err := d.CreateExcl("blocks", n)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write(bytes.Repeat([]byte{8}, 5000)); err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
	}
	r := newReal(t, d, 1, nil)
	r.start()
	if left := tmpLeft(t, d); len(left) != 0 {
		t.Errorf("temps left: %v", left)
	}
	// The next intent is the own proposal of height 2: its segment loads.
	if _, _, err := wal.NewFileWAL(d).Load(2); err != nil {
		t.Errorf("segment 2 does not load: %v", err)
	}
}

func TestWS_AC06_h_TwoSendsOfOneHandleThenCrashBetweenPersists(t *testing.T) {
	d := newDisk()
	fx := buildChain(t, 1)
	r := newReal(t, d, 1, nil)
	r.start()
	v := types.ValueOf(fx.blocks[0].Hash())
	r.w.afterPersist = func(n int, err error) {
		if n == 1 {
			d.Inject(sim.Fault{Op: sim.OpCreateExcl, Path: "wal/1.wal.tmp"}) // the second Persist fails
		}
	}
	for _, from := range []int{0, 2, 3} { // 2f+1 prevotes for v, before the proposal
		r.mustSend(voteFrame(t, from, types.KindPrevote, 1, 0, v))
	}
	err := r.send(propFrame(t, 0, 0, types.NoRound, fx.blocks[0])) // one Handle: prevote v, then precommit v
	if !errors.Is(err, node.ErrStopped) || len(r.w.persisted) != 2 {
		t.Fatalf("error %v, %d Persist calls, want ErrStopped after the second", err, len(r.w.persisted))
	}
	d.ProcessCrash()
	r2 := newReal(t, d, 1, r.sig)
	r2.start()
	if n := intsOf(r2); n != 1 {
		t.Errorf("restored %d intents, want 1 (the prevote)", n)
	}
	if r2.restored == nil || r2.restored.Step != consensus.StepPrecommit || r2.restored.LockedRound != 0 {
		t.Errorf("restored %+v, want the Snap of the whole Handle (precommit step, locked at round 0)", r2.restored)
	}
	noEquivocation(t, "h", r.sig)
}

func TestWS_AC06_i_FaultsOnRestartStepOne(t *testing.T) {
	type step struct {
		op   sim.Op
		path string
	}
	steps := []step{
		{sim.OpReadDir, "wal"}, {sim.OpRemove, "wal/2.wal.tmp"},
		{sim.OpReadDir, "blocks"}, {sim.OpRemove, "blocks/2.blk.tmp"},
		{sim.OpOpenDir, "blocks"}, {sim.OpDirSync, "blocks"}, {sim.OpDirClose, "blocks"},
		{sim.OpOpenDir, "wal"}, {sim.OpDirSync, "wal"}, {sim.OpDirClose, "wal"},
	}
	for _, st := range steps {
		for _, mode := range []sim.FaultMode{sim.NoEffect, sim.EffectOccurred} {
			t.Run(fmt.Sprintf("op %d %s mode %d", st.op, st.path, mode), func(t *testing.T) {
				d, _ := chainDisk(t, 1)
				persist(t, d, intentOf(t, types.KindPrevote, 2, 0, tagVal(1)))
				leftoverTemp(t, d, "2.wal.tmp", 100)
				f, _ := d.CreateExcl("blocks", "2.blk.tmp")
				_ = f.Close()
				d.Inject(sim.Fault{Op: st.op, Path: st.path, Mode: mode})
				mark := len(d.Log())
				r := newReal(t, d, 1, nil)
				if err := r.n.Start(); !errors.Is(err, node.ErrStopped) {
					t.Fatalf("Start: %v, want ErrStopped", err)
				}
				for _, rec := range d.Log()[mark:] {
					if rec.Op == sim.OpReadFile {
						t.Errorf("ReadFile %s before the syncs of restart step 1 finished", rec.Path)
					}
				}
				if len(r.net.frames) != 0 || len(r.sig.signs) != 0 || len(r.log.errors()) != 1 {
					t.Errorf("frames %d, signs %d, error lines %d", len(r.net.frames), len(r.sig.signs), len(r.log.errors()))
				}
			})
		}
	}
}

func TestWS_AC06_j_DamagedSegmentAtOrBelowTheLastBlockIsIgnored(t *testing.T) {
	d, _ := chainDisk(t, 1)
	persist(t, d, intentOf(t, types.KindPrevote, 1, 0, tagVal(1)))
	if err := d.FlipBit("wal", "1.wal", 20, 3); err != nil {
		t.Fatal(err)
	}
	r := newReal(t, d, 1, nil)
	r.start()
	decidesNext(t, r)
}

func TestWS_AC06_k_DropBelowErrorInTheCommitPath(t *testing.T) {
	d := newDisk()
	fx := buildChain(t, 1)
	r := newReal(t, d, 1, nil)
	r.start()
	r.mustSend(propFrame(t, 0, 0, types.NoRound, fx.blocks[0]))
	d.Inject(sim.Fault{Op: sim.OpRemove, Path: "wal/1.wal"})
	r.quorumFor(1, 1, 0, types.ValueOf(fx.blocks[0].Hash()))
	if r.n.Height() != 1 {
		t.Fatalf("height %d, want 1", r.n.Height())
	}
	if len(r.log.event("wal_drop_below_failed")) != 1 || r.n.Err() != nil {
		t.Errorf("DropBelow lines %d, node error %v", len(r.log.event("wal_drop_below_failed")), r.n.Err())
	}
	b2, ok := r.ownBlock(2)
	if !ok {
		t.Fatal("the node does not continue: no proposal of height 2")
	}
	r.decideWith(1, b2)
	if r.n.Height() != 2 {
		t.Errorf("height %d, want 2", r.n.Height())
	}
}

func TestWS_AC06_l_FaultOnSegmentsStopsTheNode(t *testing.T) {
	d, _ := chainDisk(t, 1)
	r := newReal(t, d, 1, nil)
	r.w.beforeSegment = func() { d.Inject(sim.Fault{Op: sim.OpReadDir, Path: "wal"}) }
	if err := r.n.Start(); !errors.Is(err, node.ErrStopped) {
		t.Fatalf("Start: %v, want ErrStopped", err)
	}
	if len(r.net.frames) != 0 || len(r.sig.signs) != 0 {
		t.Errorf("frames %d, signs %d", len(r.net.frames), len(r.sig.signs))
	}
}

// ---- AC-07 ------------------------------------------------------------------------

// files reads all the files of wal/ and blocks/.
func files(t *testing.T, d wal.Disk) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	for _, dir := range []string{"wal", "blocks"} {
		names, err := d.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, n := range names {
			out[dir+"/"+n] = readAll(t, d, dir, n)
		}
	}
	return out
}

// refusesStart checks the result of AC-07: ErrStopped, no frame, no Sign call,
// one Error line, and (when keep is set) the files unchanged.
func refusesStart(t *testing.T, d wal.Disk, keep bool) *rig {
	t.Helper()
	var before map[string][]byte
	if keep {
		before = files(t, d)
	}
	r := newReal(t, d, 1, nil)
	err := r.n.Start()
	if !errors.Is(err, node.ErrStopped) {
		t.Fatalf("Start: %v, want ErrStopped", err)
	}
	if len(r.net.frames) != 0 || len(r.sig.signs) != 0 {
		t.Errorf("frames %d, signs %d", len(r.net.frames), len(r.sig.signs))
	}
	if errs := r.log.errors(); len(errs) != 1 || errs[0].attrs["reason"] == nil {
		t.Errorf("error lines %+v, want one with a reason", errs)
	}
	if keep && !reflect.DeepEqual(before, files(t, d)) {
		t.Error("a file changed (truncation or repair)")
	}
	return r
}

func TestWS_AC07_a_SegmentAboveTheNextHeight(t *testing.T) {
	d := newDisk()
	persist(t, d, intentOf(t, types.KindPrevote, 2, 0, tagVal(1))) // B = 0: segment 2 is above B+1
	refusesStart(t, d, true)
}

func TestWS_AC07_b_DamagedSegmentIsNeverTruncated(t *testing.T) {
	base := newDisk()
	persist(t, base, intentOf(t, types.KindPrevote, 1, 0, tagVal(1)), intentOf(t, types.KindPrecommit, 1, 0, tagVal(1)))
	good := readAll(t, base, "wal", "1.wal")
	cases := 0
	for off := 0; off < len(good); off++ {
		d := base.Clone()
		if err := d.FlipBit("wal", "1.wal", int64(off), 0); err != nil {
			t.Fatal(err)
		}
		refusesStart(t, d, true)
		d = base.Clone()
		if err := d.Cut("wal", "1.wal", int64(off)); err != nil {
			t.Fatal(err)
		}
		refusesStart(t, d, true)
		cases += 2
	}
	d := base.Clone()
	if err := d.Remove("wal", "1.wal"); err != nil {
		t.Fatal(err)
	}
	put(t, d, "wal", "1.wal", append(bytes.Clone(good), 0)) // one extra byte after the trailer
	refusesStart(t, d, true)
	t.Logf("%d damaged variants", cases+1)
}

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

func TestWS_AC07_c_DamagedBlockFileAndGap(t *testing.T) {
	t.Run("bit flip", func(t *testing.T) {
		d, _ := chainDisk(t, 3)
		if err := d.FlipBit("blocks", "2.blk", 30, 1); err != nil {
			t.Fatal(err)
		}
		refusesStart(t, d, true)
	})
	t.Run("gap", func(t *testing.T) {
		d, _ := chainDisk(t, 3)
		if err := d.Delete("blocks", "2.blk"); err != nil {
			t.Fatal(err)
		}
		refusesStart(t, d, true)
	})
}

func TestWS_AC07_d_SnapBreaksACoreRule(t *testing.T) {
	blk := buildChain(t, 1).blocks[0]
	blk5 := buildChain(t, 5).blocks[4]
	base := intentOf(t, types.KindPrevote, 1, 0, tagVal(1))
	with := func(f func(s *consensus.Snapshot)) wal.Intent {
		i := base
		f(&i.Snap)
		return i
	}
	cases := map[string]wal.Intent{
		"LockedRound without LockedBlock": with(func(s *consensus.Snapshot) { s.LockedRound = 0 }),
		"ValidRound without ValidBlock":   with(func(s *consensus.Snapshot) { s.ValidRound = 0 }),
		"LockedBlock of another height": with(func(s *consensus.Snapshot) {
			s.LockedRound, s.LockedBlock, s.ValidRound, s.ValidBlock = 0, &blk5, 0, &blk5
		}),
		"LockedRound above R": with(func(s *consensus.Snapshot) {
			s.LockedRound, s.LockedBlock, s.ValidRound, s.ValidBlock = 1, &blk, 1, &blk
		}),
		"ValidRound below LockedRound":      with(func(s *consensus.Snapshot) { s.LockedRound, s.LockedBlock = 0, &blk }),
		"LockedBlock with LockedRound = -1": with(func(s *consensus.Snapshot) { s.LockedBlock = &blk }),
	}
	for name, i := range cases {
		t.Run(name, func(t *testing.T) {
			d := newDisk()
			persist(t, d, i)
			r := refusesStart(t, d, true)
			if got := fmt.Sprint(r.log.errors()[0].attrs["reason"]); !strings.Contains(got, "snapshot") {
				t.Errorf("reason %q does not name the snapshot", got)
			}
		})
	}
}

func TestWS_AC07_e_IntentBreaksAnA07Rule(t *testing.T) {
	blk1 := buildChain(t, 1).blocks[0]
	blk2 := buildChain(t, 2).blocks[1]
	propIntent := func(h types.Height, val types.Hash, b *types.Block, validator types.ValidatorIndex, chain string) wal.Intent {
		sb, err := types.Proposal{Height: h, Round: 0, ValidRound: types.NoRound, Value: val, Validator: validator}.SignBytes(chain)
		if err != nil {
			t.Fatal(err)
		}
		return wal.Intent{H: 1, SignBytes: sb, ProposalBlock: b, Snap: consensus.Snapshot{H: 1, R: 0, Step: consensus.StepPropose, LockedRound: types.NoRound, ValidRound: types.NoRound}}
	}
	voteWith := func(kind types.Kind, h types.Height, validator types.ValidatorIndex, chain string, val types.Value) wal.Intent {
		sb, err := types.Vote{Kind: kind, Height: h, Round: 0, Value: val, Validator: validator}.SignBytes(chain)
		if err != nil {
			t.Fatal(err)
		}
		i := intentOf(t, kind, 1, 0, val)
		i.SignBytes = sb
		return i
	}
	x, y := tagVal(1), tagVal(2)
	below := intentOf(t, types.KindPrevote, 1, 1, x)
	below.Snap.R, below.Snap.Step = 0, consensus.StepPrecommit
	cases := []struct {
		name    string
		intents []wal.Intent
	}{
		{"sign bytes do not decode", []wal.Intent{{H: 1, SignBytes: bytes.Repeat([]byte{9}, 40), Snap: intentOf(t, types.KindPrevote, 1, 0, x).Snap}}},
		{"proposal with hasBlock = 0", []wal.Intent{propIntent(1, blk1.Hash(), nil, 1, chainID)}},
		{"vote with hasBlock = 1", []wal.Intent{func() wal.Intent { i := intentOf(t, types.KindPrevote, 1, 0, x); i.ProposalBlock = &blk1; return i }()}},
		{"sign-bytes H is not B+1", []wal.Intent{voteWith(types.KindPrevote, 2, 1, chainID, x)}},
		{"chain ID is not the genesis chain ID", []wal.Intent{voteWith(types.KindPrevote, 1, 1, "other-chain", x)}},
		{"validator is not self", []wal.Intent{voteWith(types.KindPrevote, 1, 2, chainID, x)}},
		{"hash(block) is not the proposal value", []wal.Intent{propIntent(1, types.Hash{9}, &blk1, 1, chainID)}},
		{"proposal block height is not H", []wal.Intent{propIntent(1, blk2.Hash(), &blk2, 1, chainID)}},
		{"two prevotes (1, 0) for x and y", []wal.Intent{intentOf(t, types.KindPrevote, 1, 0, x), intentOf(t, types.KindPrevote, 1, 0, y)}},
		{"precommit then prevote at (1, 0)", []wal.Intent{intentOf(t, types.KindPrecommit, 1, 0, x), intentOf(t, types.KindPrevote, 1, 0, x)}},
		{"Snap (R, step) below the last intent", []wal.Intent{below}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := newDisk()
			persist(t, d, c.intents...)
			refusesStart(t, d, true)
		})
	}
}

func TestWS_AC07_f_NonCanonicalNames(t *testing.T) {
	for _, c := range []struct{ dir, name string }{
		{"wal", "05.wal"}, {"wal", "x.wal"}, {"wal", "1.wal.bak"}, {"blocks", "3.blk.bak"}, {"blocks", "01.blk"}, {"blocks", "0.blk"},
	} {
		t.Run(c.dir+"/"+c.name, func(t *testing.T) {
			d := newDisk()
			put(t, d, c.dir, c.name, []byte("not a file of the node"))
			refusesStart(t, d, true)
		})
	}
}

// ---- AC-08 ------------------------------------------------------------------------

func TestWS_AC08_LockSurvivesARestart(t *testing.T) {
	for _, crash := range []string{"PC", "PL"} {
		t.Run(crash, func(t *testing.T) {
			const self = 2 // not the proposer of round 0 (validator 0) or of round 1 (validator 1)
			d := newDisk()
			fx := buildChain(t, 1)
			v := fx.blocks[0]
			r := newReal(t, d, self, nil)
			r.start()
			r.mustSend(propFrame(t, 0, 0, types.NoRound, v))
			for _, from := range []int{0, 1} {
				r.mustSend(voteFrame(t, from, types.KindPrevote, 1, 0, types.ValueOf(v.Hash())))
			}
			if got := len(r.w.persisted); got != 2 { // prevote v, precommit v
				t.Fatalf("%d intents, want 2", got)
			}
			if crash == "PC" {
				d.ProcessCrash()
			} else {
				d.PowerLoss(sim.PowerLossPlan{})
			}
			r2 := newReal(t, d, self, r.sig)
			r2.start()
			if s := r2.restored; s == nil || s.LockedRound != 0 || s.LockedBlock == nil || s.LockedBlock.Hash() != v.Hash() {
				t.Fatalf("restored %+v, want the lock on v at round 0", s)
			}
			// Round 1: the timeout moves the node on; the proposal v' != v of round 1 has validRound -1.
			r2.timeout(1, 0, consensus.StepPrecommit)
			v2 := blockOn(t, 1, genesis(t), types.Commit{}, "other block")
			if v2.Hash() == v.Hash() {
				t.Fatal("fixture: v' = v")
			}
			r2.mustSend(propFrame(t, 1, 1, types.NoRound, v2))
			var round1 []types.Vote
			for _, m := range votesIn(t, r2.net.frames) {
				if vt := m.Vote.Vote; vt.Kind == types.KindPrevote && vt.Round == 1 && vt.Validator == self {
					round1 = append(round1, vt)
				}
			}
			if len(round1) != 1 || round1[0].Value.Present {
				t.Fatalf("round 1 prevotes %+v, want one prevote for nil", round1)
			}
			noEquivocation(t, "AC-08", r.sig)
		})
	}
}
