package node_test

// Helpers of the wal-signguard tests (AC-04 .. AC-08, AC-21, AC-22). They are in
// an external package because they use the sim disk (C11 import rule). The
// oracles come from the C2 and C5 texts and the threat model (T-15), not from
// the code under test.

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/adverax/consensus/internal/app"
	"github.com/adverax/consensus/internal/consensus"
	"github.com/adverax/consensus/internal/node"
	"github.com/adverax/consensus/internal/sim"
	"github.com/adverax/consensus/internal/types"
	"github.com/adverax/consensus/internal/wal"
)

const chainID = "ws-chain"

// tbi is the part of testing.TB that the helpers use, so that setup code that
// runs inside sim.Boundaries (no *testing.T there) can use them too.
type tbi interface {
	Helper()
	Fatal(args ...any)
	Fatalf(format string, args ...any)
	Errorf(format string, args ...any)
}

// noFatal panics on a failure: for the code that runs in a boundary enumeration.
type noFatal struct{}

func (noFatal) Helper()                           {}
func (noFatal) Fatal(args ...any)                 { panic(fmt.Sprint(args...)) }
func (noFatal) Fatalf(format string, args ...any) { panic(fmt.Sprintf(format, args...)) }
func (noFatal) Errorf(format string, args ...any) { panic(fmt.Sprintf(format, args...)) }

func asInt(v any) int {
	switch v := v.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case uint64:
		return int(v)
	}
	return -1
}

func key(i int) ed25519.PrivateKey {
	return ed25519.NewKeyFromSeed(bytes.Repeat([]byte{byte(i + 1)}, ed25519.SeedSize))
}

func validators() types.ValidatorSet {
	vs := types.ValidatorSet{Keys: make([]types.PublicKey, 4)}
	for i := range vs.Keys {
		copy(vs.Keys[i][:], key(i).Public().(ed25519.PublicKey))
	}
	return vs
}

func genesis(tb tbi) types.Hash {
	tb.Helper()
	g, err := types.GenesisHash(chainID, validators())
	if err != nil {
		tb.Fatal(err)
	}
	return g
}

// ---- recorders ---------------------------------------------------------------

type logLine struct {
	level slog.Level
	msg   string
	attrs map[string]any
}

type logRec struct{ lines []logLine }

func (l *logRec) Enabled(context.Context, slog.Level) bool { return true }
func (l *logRec) Handle(_ context.Context, r slog.Record) error {
	ln := logLine{level: r.Level, msg: r.Message, attrs: map[string]any{}}
	r.Attrs(func(a slog.Attr) bool { ln.attrs[a.Key] = a.Value.Any(); return true })
	l.lines = append(l.lines, ln)
	return nil
}
func (l *logRec) WithAttrs([]slog.Attr) slog.Handler { return l }
func (l *logRec) WithGroup(string) slog.Handler      { return l }

// event returns the log lines with the attribute event = name.
func (l *logRec) event(name string) []logLine {
	var out []logLine
	for _, ln := range l.lines {
		if ln.attrs["event"] == name {
			out = append(out, ln)
		}
	}
	return out
}

func (l *logRec) errors() []logLine {
	var out []logLine
	for _, ln := range l.lines {
		if ln.level >= slog.LevelError {
			out = append(out, ln)
		}
	}
	return out
}

type netRec struct{ frames [][]byte } // each frame that left the node

func (f *netRec) Send(_ types.ValidatorIndex, fr []byte) { f.frames = append(f.frames, fr) }
func (f *netRec) Broadcast(fr []byte)                    { f.frames = append(f.frames, fr) }
func (f *netRec) Reply(_ node.ConnID, fr []byte)         { f.frames = append(f.frames, fr) }

type timerRec struct{ evs []node.TimerEvent }

func (f *timerRec) After(_ time.Duration, ev node.TimerEvent) { f.evs = append(f.evs, ev) }

type fixedClock struct{}

func (fixedClock) Now() time.Time { return time.Unix(0, 0) }

// sigLog records each Sign call, across restarts (shared by the rigs of one test).
type sigLog struct {
	signs   [][]byte
	opCount []int // len(disk.Log()) at the time of the call, if the signer has a disk
}

type signer struct {
	k   ed25519.PrivateKey
	log *sigLog
	d   *sim.Disk // optional
}

func (s signer) Sign(sb []byte) types.Signature {
	s.log.signs = append(s.log.signs, bytes.Clone(sb))
	if s.d != nil {
		s.log.opCount = append(s.log.opCount, len(s.d.Log()))
	}
	return types.Sign(s.k, sb)
}

// noEquivocation fails if two different sign bytes were signed for one (H, R, step).
func noEquivocation(tb tbi, where string, sl *sigLog) {
	tb.Helper()
	type k struct {
		h    types.Height
		r    types.Round
		step uint8
	}
	seen := map[k][]byte{}
	for _, sb := range sl.signs {
		body, err := types.DecodeSignBytes(sb)
		if err != nil {
			tb.Fatalf("%s: signed bytes that do not decode: %v", where, err)
		}
		var kk k
		if body.Proposal != nil {
			kk = k{body.Proposal.Height, body.Proposal.Round, uint8(types.KindProposal)}
		} else {
			kk = k{body.Vote.Height, body.Vote.Round, uint8(body.Vote.Kind)}
		}
		if prev, ok := seen[kk]; ok && !bytes.Equal(prev, sb) {
			tb.Errorf("%s: EQUIVOCATION: two different sign bytes for (H %d, R %d, step %d)", where, kk.h, kk.r, kk.step)
		}
		seen[kk] = sb
	}
}

// ---- the test-double core ------------------------------------------------------

// script is the test-double core of T-15: it returns the scripted actions.
type script struct {
	next   []consensus.Action
	inputs []consensus.Input
}

func (s *script) Handle(in consensus.Input) []consensus.Action {
	s.inputs = append(s.inputs, in)
	a := s.next
	s.next = nil
	return a
}
func (s *script) KnownVotes() []types.SignedVote { return nil }

func stepOf(k types.Kind) consensus.Step { return consensus.Step(k) }

// sendVote is a scripted own vote of validator 1 with the snapshot after it.
func sendVote(kind types.Kind, h types.Height, r types.Round, val types.Value) consensus.SendVote {
	return consensus.SendVote{
		Vote: types.Vote{Kind: kind, Height: h, Round: r, Value: val, Validator: 1},
		Snap: consensus.Snapshot{H: h, R: r, Step: stepOf(kind), LockedRound: types.NoRound, ValidRound: types.NoRound},
	}
}

func tagVal(tag byte) types.Value { return types.ValueOf(types.Hash{tag}) }

// ---- the rig -------------------------------------------------------------------

// spyWAL records each Persist and calls hooks.
type spyWAL struct {
	*wal.FileWAL
	persisted     []wal.Intent
	afterPersist  func(n int, err error)
	beforeSegment func()
}

func (s *spyWAL) Persist(i wal.Intent) error {
	err := s.FileWAL.Persist(i)
	s.persisted = append(s.persisted, i)
	if s.afterPersist != nil {
		s.afterPersist(len(s.persisted), err)
	}
	return err
}

func (s *spyWAL) Segments() ([]types.Height, error) {
	if s.beforeSegment != nil {
		s.beforeSegment()
	}
	return s.FileWAL.Segments()
}

type opts struct {
	self   int
	double bool // a test-double core
	sig    *sigLog
	app    node.App
	extra  slog.Handler // a second log handler (for example the JSON handler of the runtime); nil: none
}

// tee gives each record to two handlers.
type tee struct{ a, b slog.Handler }

func (t tee) Enabled(ctx context.Context, l slog.Level) bool {
	return t.a.Enabled(ctx, l) || t.b.Enabled(ctx, l)
}
func (t tee) Handle(ctx context.Context, r slog.Record) error {
	if err := t.a.Handle(ctx, r.Clone()); err != nil {
		return err
	}
	return t.b.Handle(ctx, r)
}
func (t tee) WithAttrs(as []slog.Attr) slog.Handler { return tee{t.a.WithAttrs(as), t.b.WithAttrs(as)} }
func (t tee) WithGroup(g string) slog.Handler       { return tee{t.a.WithGroup(g), t.b.WithGroup(g)} }

type rig struct {
	t        tbi
	self     int
	d        wal.Disk
	sd       *sim.Disk // the same disk, if it is a sim disk
	n        *node.Node
	net      *netRec
	tm       *timerRec
	log      *logRec
	sig      *sigLog
	w        *spyWAL
	bs       *wal.FileBlocks
	script   *script
	restored *consensus.Snapshot // the snapshot that restart step 5 gave to the core factory
	core     node.Core
}

// newRig makes new node, WAL, block store and guard objects on disk d (a
// restart makes a new rig on the same disk).
func newRig(t tbi, d wal.Disk, o opts) *rig {
	t.Helper()
	r := &rig{t: t, self: o.self, d: d, net: &netRec{}, tm: &timerRec{}, log: &logRec{}, sig: o.sig}
	if r.sig == nil {
		r.sig = &sigLog{}
	}
	r.sd, _ = d.(*sim.Disk)
	r.w = &spyWAL{FileWAL: wal.NewFileWAL(d)}
	r.bs = wal.NewFileBlocks(d, genesis(t))
	var a node.App = app.Stub{}
	if o.app != nil {
		a = o.app
	}
	vs := validators()
	var lh slog.Handler = r.log
	if o.extra != nil {
		lh = tee{r.log, o.extra}
	}
	r.n = node.New(
		node.Config{ChainID: chainID, Self: types.ValidatorIndex(o.self), BufferRounds: 4, Validators: vs,
			Consensus: consensus.Config{ProposeBase: time.Second, PrevoteBase: time.Second, PrecommitBase: time.Second}},
		node.Deps{Net: r.net, Timers: r.tm, Clock: fixedClock{}, WAL: r.w, Store: r.bs, App: a,
			Signer: signer{k: key(o.self), log: r.sig, d: r.sd}, Log: slog.New(lh)})
	if o.double {
		r.script = &script{}
		node.SetCore(r.n, r.script)
	}
	node.WrapCore(r.n, func(restored *consensus.Snapshot, inner func(*consensus.Snapshot) (node.Core, []consensus.Action)) (node.Core, []consensus.Action) {
		if restored != nil {
			c := *restored
			r.restored = &c
		}
		if r.script != nil {
			return r.script, nil
		}
		c, acts := inner(restored)
		r.core = c
		return c, acts
	})
	return r
}

func (r *rig) start() {
	r.t.Helper()
	if err := r.n.Start(); err != nil {
		r.t.Fatalf("Start: %v", err)
	}
}

// fire gives the double core its next actions and triggers one Handle.
func (r *rig) fire(acts ...consensus.Action) error {
	r.script.next = acts
	return r.n.OnTimer(node.ConsensusTimeout{In: consensus.TimeoutIn{H: 1, R: 0, Step: consensus.StepPropose}})
}

func (r *rig) send(frame []byte) error { return r.n.OnMessage(node.Unknown, 1, frame) }

func (r *rig) mustSend(frame []byte) {
	r.t.Helper()
	if err := r.send(frame); err != nil {
		r.t.Fatalf("OnMessage: %v", err)
	}
}

func (r *rig) timeout(h types.Height, round types.Round, step consensus.Step) {
	r.t.Helper()
	if err := r.n.OnTimer(node.ConsensusTimeout{In: consensus.TimeoutIn{H: h, R: round, Step: step}}); err != nil {
		r.t.Fatalf("OnTimer: %v", err)
	}
}

func (r *rig) tick() [][]byte {
	r.t.Helper()
	before := len(r.net.frames)
	if err := r.n.OnTimer(node.RetransmitTick{}); err != nil {
		r.t.Fatal(err)
	}
	return slices.Clone(r.net.frames[before:])
}

// ---- disks -----------------------------------------------------------------------

func syncDirs(d wal.Disk) {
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

// initDisk makes wal/ and blocks/ on a sim disk and makes them durable.
func initDisk(d *sim.Disk) {
	for _, dir := range []string{"wal", "blocks"} {
		if err := d.Mkdir(dir); err != nil {
			panic(err)
		}
	}
	syncDirs(d)
}

func newDisk() *sim.Disk {
	d := sim.NewDisk(11)
	initDisk(d)
	return d
}

func readAll(tb tbi, d wal.Disk, dir, name string) []byte {
	tb.Helper()
	b, err := d.ReadFile(dir, name)
	if err != nil {
		tb.Fatalf("ReadFile %s/%s: %v", dir, name, err)
	}
	return b
}

// tornsOf lists the pinned torn forms for the unsynced files of a disk: zero,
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

// ---- chains and frames --------------------------------------------------------------

type chainFx struct {
	blocks  []types.Block
	commits []types.Commit
}

// commitOf signs the precommits of validators 0, 1 and 2 for block b of round 0.
func commitOf(tb tbi, b types.Block) types.Commit {
	tb.Helper()
	c := types.Commit{Height: b.Header.Height, Round: 0, BlockHash: b.Hash()}
	for i := 0; i < 3; i++ {
		sv, err := types.SignVote(key(i), chainID, types.Vote{Kind: types.KindPrecommit, Height: b.Header.Height, Round: 0,
			Value: types.ValueOf(b.Hash()), Validator: types.ValidatorIndex(i)})
		if err != nil {
			tb.Fatal(err)
		}
		c.Sigs = append(c.Sigs, types.CommitSig{Validator: types.ValidatorIndex(i), Sig: sv.Sig})
	}
	return c
}

// blockOn makes a valid block of height h on prev (with the stub application).
func blockOn(tb tbi, h types.Height, prev types.Hash, last types.Commit, txs ...string) types.Block {
	tb.Helper()
	var tx [][]byte
	for _, s := range txs {
		tx = append(tx, []byte(s))
	}
	b := types.Block{Header: types.Header{ChainID: chainID, Height: h, PrevHash: prev, TxsHash: types.TxsHash(tx),
		StateHash: app.Stub{}.StateHash()}, Txs: tx}
	if h > 1 {
		b.LastCommit = last
		var err error
		if b.Header.LastCommitHash, err = last.Hash(); err != nil {
			tb.Fatal(err)
		}
	}
	return b
}

// buildChain makes blocks 1..n with their commits.
func buildChain(tb tbi, n int) chainFx {
	tb.Helper()
	var fx chainFx
	prev, last := genesis(tb), types.Commit{}
	for h := types.Height(1); h <= types.Height(n); h++ {
		b := blockOn(tb, h, prev, last)
		c := commitOf(tb, b)
		fx.blocks, fx.commits = append(fx.blocks, b), append(fx.commits, c)
		prev, last = b.Hash(), c
	}
	return fx
}

// putChain writes blocks 1..n to the block files of d through the file store.
func putChain(tb tbi, d wal.Disk, fx chainFx, n int) {
	tb.Helper()
	bs := wal.NewFileBlocks(d, genesis(tb))
	for i := 0; i < n; i++ {
		if err := bs.Append(fx.blocks[i], fx.commits[i]); err != nil {
			tb.Fatal(err)
		}
	}
}

func frameOf(tb tbi, typ types.FrameType, m interface{ Encode() ([]byte, error) }) []byte {
	tb.Helper()
	body, err := m.Encode()
	if err != nil {
		tb.Fatal(err)
	}
	f, err := types.EncodeFrame(typ, body)
	if err != nil {
		tb.Fatal(err)
	}
	return f
}

// propFrame is a proposal frame of validator from for block b (round, valid round).
func propFrame(tb tbi, from int, round, validRound types.Round, b types.Block) []byte {
	tb.Helper()
	sp, err := types.SignProposal(key(from), chainID, types.Proposal{Height: b.Header.Height, Round: round, ValidRound: validRound,
		Value: b.Hash(), Validator: types.ValidatorIndex(from)})
	if err != nil {
		tb.Fatal(err)
	}
	return frameOf(tb, types.FrameProposal, types.ProposalMsg{ChainID: chainID, Proposal: sp, Block: b})
}

func voteFrame(tb tbi, from int, kind types.Kind, h types.Height, round types.Round, val types.Value) []byte {
	tb.Helper()
	sv, err := types.SignVote(key(from), chainID, types.Vote{Kind: kind, Height: h, Round: round, Value: val, Validator: types.ValidatorIndex(from)})
	if err != nil {
		tb.Fatal(err)
	}
	return frameOf(tb, types.FrameVote, types.VoteMsg{ChainID: chainID, Vote: sv})
}

// others lists two validators that are not self.
func others(self int) []int {
	var o []int
	for i := 0; i < 4 && len(o) < 3; i++ {
		if i != self {
			o = append(o, i)
		}
	}
	return o
}

// ownProposals decodes the proposal frames of the node (as sent).
func proposalsIn(tb tbi, frames [][]byte) []types.ProposalMsg {
	tb.Helper()
	var out []types.ProposalMsg
	for _, f := range frames {
		typ, body, err := types.DecodeFrame(f)
		if err != nil || typ != types.FrameProposal {
			continue
		}
		m, err := types.DecodeProposal(body)
		if err != nil {
			tb.Fatal(err)
		}
		out = append(out, m)
	}
	return out
}

func votesIn(tb tbi, frames [][]byte) []types.VoteMsg {
	tb.Helper()
	var out []types.VoteMsg
	for _, f := range frames {
		typ, body, err := types.DecodeFrame(f)
		if err != nil || typ != types.FrameVote {
			continue
		}
		m, err := types.DecodeVote(body)
		if err != nil {
			tb.Fatal(err)
		}
		out = append(out, m)
	}
	return out
}

// quorumFor delivers the prevotes and the precommits of two other validators
// for value v at (h, round); with the own votes they are 2f+1.
func (r *rig) quorumFor(self int, h types.Height, round types.Round, v types.Value) {
	r.t.Helper()
	for _, from := range others(self)[:2] {
		r.mustSend(voteFrame(r.t, from, types.KindPrevote, h, round, v))
	}
	for _, from := range others(self)[:2] {
		r.mustSend(voteFrame(r.t, from, types.KindPrecommit, h, round, v))
	}
}

// decideWith delivers the proposal of block b (round 0, from its proposer if
// that is not self) and the votes of two other validators, so that the node
// decides b. self is the index of the node.
func (r *rig) decideWith(self int, b types.Block) {
	r.t.Helper()
	h := b.Header.Height
	if p := int(consensus.Proposer(validators(), h, 0)); p != self {
		r.mustSend(propFrame(r.t, p, 0, types.NoRound, b))
	}
	r.quorumFor(self, h, 0, types.ValueOf(b.Hash()))
}

// ownBlock returns the block of the last own proposal frame of height h.
func (r *rig) ownBlock(h types.Height) (types.Block, bool) {
	for _, m := range slices.Backward(proposalsIn(r.t, r.net.frames)) {
		if m.Proposal.Proposal.Height == h && m.Proposal.Proposal.Validator == types.ValidatorIndex(r.self) {
			return m.Block, true
		}
	}
	return types.Block{}, false
}
