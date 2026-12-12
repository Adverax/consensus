package node

// Tests of the Evidence detector at the node (task evidence): AC-01 .. AC-05,
// AC-10 (non-vacuity part), AC-11 and AC-16. The oracles come from C2 steps 4 and
// 5, C7, A-03 and the test inputs, not from the code under test. Validator 2 is
// the equivocating validator unless a test says otherwise; node 0 has the real
// core, wrapped by a recording core (rrig).

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/adverax/consensus/internal/consensus"
	"github.com/adverax/consensus/internal/evidence"
	"github.com/adverax/consensus/internal/types"
)

// sentMsg is a frame and the message in it, as the test made them.
type sentMsg struct {
	frame []byte
	msg   evidence.Message
}

func evVote(t testing.TB, from int, kind types.Kind, h types.Height, r types.Round, v types.Value) sentMsg {
	t.Helper()
	sv, err := types.SignVote(key(from), chainID, types.Vote{Kind: kind, Height: h, Round: r, Value: v, Validator: types.ValidatorIndex(from)})
	if err != nil {
		t.Fatal(err)
	}
	sb, err := sv.Vote.SignBytes(chainID)
	if err != nil {
		t.Fatal(err)
	}
	return sentMsg{frame(t.(*testing.T), types.FrameVote, types.VoteMsg{ChainID: chainID, Vote: sv}), evidence.Message{SignBytes: sb, Sig: sv.Sig}}
}

func tagValue(tag string) types.Value { return types.ValueOf(types.HashBytes([]byte(tag))) }

// evProp makes a proposal of validator from for the block blk(h, tag).
func evProp(t testing.TB, from int, h types.Height, r, validRound types.Round, tag byte) sentMsg {
	t.Helper()
	b := blk(h, tag)
	sp, err := types.SignProposal(key(from), chainID, types.Proposal{Height: h, Round: r, ValidRound: validRound, Value: b.Hash(), Validator: types.ValidatorIndex(from)})
	if err != nil {
		t.Fatal(err)
	}
	sb, err := sp.Proposal.SignBytes(chainID)
	if err != nil {
		t.Fatal(err)
	}
	return sentMsg{frame(t.(*testing.T), types.FrameProposal, types.ProposalMsg{ChainID: chainID, Proposal: sp, Block: b}), evidence.Message{SignBytes: sb, Sig: sp.Sig}}
}

// detections returns the Evidence of the equivocation_detected log lines, in order.
func detections(t testing.TB, c *capLog) []evidence.Evidence {
	t.Helper()
	var out []evidence.Evidence
	for _, r := range c.recs {
		var event string
		var node any
		var ev any
		r.Attrs(func(a slog.Attr) bool {
			switch a.Key {
			case "event":
				event = a.Value.String()
			case "node":
				node = a.Value.Any()
			case "evidence":
				ev = a.Value.Any()
			}
			return true
		})
		if event != "equivocation_detected" {
			continue
		}
		e, ok := ev.(evidence.Evidence)
		if !ok {
			t.Fatalf("the evidence attribute is %T, want evidence.Evidence", ev)
		}
		if node != types.ValidatorIndex(0) {
			t.Fatalf("the node attribute is %v, want 0", node)
		}
		out = append(out, e)
	}
	return out
}

// sentTo returns the messages of the inputs that the recording core got, for the
// validator v, in arrival order, as sign bytes.
func coreMessages(t testing.TB, r *rrig, v types.ValidatorIndex) [][]byte {
	t.Helper()
	var out [][]byte
	for _, c := range r.rec.calls {
		switch in := c.In.(type) {
		case consensus.VoteIn:
			if in.Vote.Vote.Validator == v {
				sb, _ := in.Vote.Vote.SignBytes(chainID)
				out = append(out, sb)
			}
		case consensus.ProposalIn:
			if in.Proposal.Proposal.Validator == v {
				sb, _ := in.Proposal.Proposal.SignBytes(chainID)
				out = append(out, sb)
			}
		}
	}
	return out
}

func (r *rrig) deliver(t *testing.T, ms ...sentMsg) {
	t.Helper()
	for _, m := range ms {
		r.send(t, m.frame)
	}
}

func startedRig(t *testing.T) *rrig {
	t.Helper()
	r := newRealRig(t, 0, 4)
	if err := r.n.Start(); err != nil {
		t.Fatal(err)
	}
	return r
}

// wantEvidence checks one Evidence against the expected fields and messages.
func wantEvidence(t *testing.T, got evidence.Evidence, kind types.Kind, h types.Height, round types.Round, a, b sentMsg) {
	t.Helper()
	want := evidence.Evidence{ChainID: chainID, Validator: 2, Kind: kind, Height: h, Round: round, A: a.msg, B: b.msg}
	if !got.Equal(want) {
		t.Fatalf("Evidence %+v, want %+v", got, want)
	}
}

// AC-01 (R-01, R-04; C2 step 4; C7; T-05): one Evidence and one log line for
// each kind, in arrival order, for the cases of the goal.
func TestEV_AC01_EquivocationAtTheCurrentHeightMakesOneEvidence(t *testing.T) {
	const h = types.Height(1)
	cases := []struct {
		name string
		kind types.Kind
		r    types.Round
		a, b sentMsg
	}{
		{"a prevote", types.KindPrevote, 0, evVote(t, 2, types.KindPrevote, h, 0, tagValue("x")), evVote(t, 2, types.KindPrevote, h, 0, tagValue("y"))},
		{"b precommit nil", types.KindPrecommit, 1, evVote(t, 2, types.KindPrecommit, h, 1, tagValue("x")), evVote(t, 2, types.KindPrecommit, h, 1, types.Value{})},
		{"c proposal value", types.KindProposal, 0, evProp(t, 2, h, 0, types.NoRound, 1), evProp(t, 2, h, 0, types.NoRound, 2)},
		{"d proposal valid round", types.KindProposal, 1, evProp(t, 2, h, 1, types.NoRound, 1), evProp(t, 2, h, 1, 0, 1)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := startedRig(t)
			r.deliver(t, c.a)
			if n := r.n.EvidenceCount(); n != 0 || len(detections(t, r.log)) != 0 {
				t.Fatalf("Evidence after one message: %d", n)
			}
			r.deliver(t, c.b)
			list := r.n.Evidence()
			if len(list) != 1 {
				t.Fatalf("%d Evidence, want 1", len(list))
			}
			wantEvidence(t, list[0], c.kind, h, c.r, c.a, c.b)
			lines := detections(t, r.log)
			if len(lines) != 1 {
				t.Fatalf("%d log lines, want 1", len(lines))
			}
			wantEvidence(t, lines[0], c.kind, h, c.r, c.a, c.b)
			if got, want := coreMessages(t, r, 2), [][]byte{c.a.msg.SignBytes, c.b.msg.SignBytes}; !reflect.DeepEqual(got, want) {
				t.Fatalf("the core got %x, want both messages in order %x", got, want)
			}
		})
	}
}

// AC-02 (R-01; C2 steps 1-3, 6; T-01, T-33, S-F4): messages that are not an
// equivocation of one key, or that do not pass ingress, make no Evidence.
func TestEV_AC02_NoEvidenceCases(t *testing.T) {
	const h = types.Height(1)
	x := tagValue("x")
	first := evVote(t, 2, types.KindPrevote, h, 0, x)
	bad := func(m sentMsg) sentMsg { // flips a bit in the signature, which is the last 64 bytes of the vote body
		f := bytes.Clone(m.frame)
		f[len(f)-1] ^= 1
		return sentMsg{frame: f}
	}
	wrongKey := func() sentMsg { // validator index 2, signed with the key of validator 3
		sv, err := types.SignVote(key(3), chainID, types.Vote{Kind: types.KindPrevote, Height: h, Round: 0, Value: tagValue("y"), Validator: 2})
		if err != nil {
			t.Fatal(err)
		}
		return sentMsg{frame: frame(t, types.FrameVote, types.VoteMsg{ChainID: chainID, Vote: sv})}
	}
	otherChain := func() sentMsg {
		sv, err := types.SignVote(key(2), "other-chain", types.Vote{Kind: types.KindPrevote, Height: h, Round: 0, Value: tagValue("y"), Validator: 2})
		if err != nil {
			t.Fatal(err)
		}
		return sentMsg{frame: frame(t, types.FrameVote, types.VoteMsg{ChainID: "other-chain", Vote: sv})}
	}
	// A proposal whose frame carries another block than the signed hash (T-33), and
	// one whose block has another height (height check of step 2).
	mismatch := func() sentMsg {
		p := evProp(t, 2, h, 0, types.NoRound, 1) // signed for blk(h, 1)
		sp, err := types.SignProposal(key(2), chainID, types.Proposal{Height: h, Round: 0, ValidRound: types.NoRound, Value: blk(h, 2).Hash(), Validator: 2})
		if err != nil {
			t.Fatal(err)
		}
		_ = p
		return sentMsg{frame: frame(t, types.FrameProposal, types.ProposalMsg{ChainID: chainID, Proposal: sp, Block: blk(h, 3)})}
	}
	otherHeight := func() sentMsg {
		b := blk(h+1, 4)
		sp, err := types.SignProposal(key(2), chainID, types.Proposal{Height: h, Round: 0, ValidRound: types.NoRound, Value: b.Hash(), Validator: 2})
		if err != nil {
			t.Fatal(err)
		}
		return sentMsg{frame: frame(t, types.FrameProposal, types.ProposalMsg{ChainID: chainID, Proposal: sp, Block: b})}
	}

	type tc struct {
		name   string
		setup  []sentMsg // after the first prevote
		deliv  []sentMsg
		commit bool // the node commits h between the setup and deliv
		core   bool // the bad message must not reach the core
	}
	cases := []tc{
		{name: "a same frame again", deliv: []sentMsg{first}},
		{name: "b other kind", deliv: []sentMsg{evVote(t, 2, types.KindPrecommit, h, 0, tagValue("y"))}},
		{name: "c other round", deliv: []sentMsg{evVote(t, 2, types.KindPrevote, h, 1, tagValue("y"))}},
		{name: "d other height", deliv: []sentMsg{evVote(t, 2, types.KindPrevote, h+1, 0, tagValue("y"))}},
		{name: "e other validator", deliv: []sentMsg{evVote(t, 3, types.KindPrevote, h, 0, tagValue("y"))}},
		{name: "f bad signature", deliv: []sentMsg{bad(evVote(t, 2, types.KindPrevote, h, 0, tagValue("y")))}, core: true},
		{name: "g key of another validator", deliv: []sentMsg{wrongKey()}, core: true},
		{name: "h block does not match the hash", setup: []sentMsg{evProp(t, 2, h, 0, types.NoRound, 1)}, deliv: []sentMsg{mismatch()}, core: true},
		{name: "h2 block of another height", setup: []sentMsg{evProp(t, 2, h, 0, types.NoRound, 1)}, deliv: []sentMsg{otherHeight()}, core: true},
		{name: "i other chain ID", deliv: []sentMsg{otherChain()}, core: true},
		{name: "j height below h after the commit", commit: true, deliv: []sentMsg{evVote(t, 2, types.KindPrevote, h, 0, tagValue("y")), evVote(t, 2, types.KindPrevote, h, 0, tagValue("z"))}},
		{name: "k height h+2", deliv: []sentMsg{evVote(t, 2, types.KindPrevote, h+2, 0, tagValue("y")), evVote(t, 2, types.KindPrevote, h+2, 0, tagValue("z"))}},
	}
	tchain := buildChain(t, 2)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := startedRig(t)
			r.deliver(t, first)
			r.deliver(t, c.setup...)
			if c.commit {
				// Validators 1 and 3 give the votes of the commit, so the kept message of
				// validator 2 is not replaced by the commit frames.
				v := types.ValueOf(tchain.hash(1))
				for _, k := range []types.Kind{types.KindPrevote, types.KindPrecommit} {
					for _, from := range []int{1, 3} {
						r.deliver(t, evVote(t, from, k, 1, 0, v))
					}
				}
				if r.n.Height() != h {
					t.Fatalf("height %d, want %d", r.n.Height(), h)
				}
			}
			before, nEv := len(r.rec.calls), r.n.EvidenceCount()
			r.deliver(t, c.deliv...)
			if got := r.n.EvidenceCount() - nEv; got != 0 {
				t.Fatalf("%d new Evidence, want 0", got)
			}
			if got := len(detections(t, r.log)); got != nEv {
				t.Fatalf("%d log lines, want %d", got, nEv)
			}
			if c.core && len(r.rec.calls) != before {
				t.Fatalf("the core got %d inputs from a bad message", len(r.rec.calls)-before)
			}
		})
	}
}

// AC-03 (R-02; C7; T-30): ten conflicting prevotes of one key make one Evidence;
// each new key makes one more.
func TestEV_AC03_OneEvidencePerKey(t *testing.T) {
	const h = types.Height(1)
	r := startedRig(t)
	var ms []sentMsg
	for i := range 10 {
		ms = append(ms, evVote(t, 2, types.KindPrevote, h, 0, tagValue(string(rune('a'+i)))))
	}
	r.deliver(t, ms...)
	list := r.n.Evidence()
	if len(list) != 1 || len(detections(t, r.log)) != 1 {
		t.Fatalf("(a) %d Evidence, %d lines, want 1 and 1", len(list), len(detections(t, r.log)))
	}
	wantEvidence(t, list[0], types.KindPrevote, h, 0, ms[0], ms[1])
	pc1, pc2 := evVote(t, 2, types.KindPrecommit, h, 0, tagValue("x")), evVote(t, 2, types.KindPrecommit, h, 0, tagValue("y"))
	pv1, pv2 := evVote(t, 2, types.KindPrevote, h, 1, tagValue("x")), evVote(t, 2, types.KindPrevote, h, 1, tagValue("y"))
	r.deliver(t, pc1, pc2, pv1, pv2)
	list = r.n.Evidence()
	if len(list) != 3 || len(detections(t, r.log)) != 3 {
		t.Fatalf("(b) %d Evidence, %d lines, want 3 and 3", len(list), len(detections(t, r.log)))
	}
	wantEvidence(t, list[1], types.KindPrecommit, h, 0, pc1, pc2)
	wantEvidence(t, list[2], types.KindPrevote, h, 1, pv1, pv2)
	for i, l := range detections(t, r.log) {
		if !l.Equal(list[i]) {
			t.Errorf("log line %d differs from the list", i)
		}
	}
}

// The read operation gives a copy (R-03).
func TestEV_NodeEvidenceIsACopy(t *testing.T) {
	r := startedRig(t)
	r.deliver(t, evVote(t, 2, types.KindPrevote, 1, 0, tagValue("x")), evVote(t, 2, types.KindPrevote, 1, 0, tagValue("y")))
	l := r.n.Evidence()
	want := l[0].Clone()
	l[0].A.SignBytes[3] ^= 1
	l[0].Round = 9
	if got := r.n.Evidence(); !got[0].Equal(want) {
		t.Fatal("a change of the copy reached the node")
	}
}

// ---- AC-04 -------------------------------------------------------------------

// decideOne makes node 0 decide height 1 (the frames of firstHeightFrames).
func decideOne(t *testing.T, r *rrig, tc *testChain) {
	t.Helper()
	for _, f := range firstHeightFrames(t, tc) {
		r.send(t, f)
	}
	if r.n.Height() != 1 {
		t.Fatalf("height %d, want 1", r.n.Height())
	}
}

// AC-04 (R-01, R-02, R-05; C2 step 5; ADR-0007 r4; A-03): equivocation through
// the h+1 buffer.
func TestEV_AC04_EquivocationAtHeightPlusOne(t *testing.T) {
	tc := buildChain(t, 2)
	px := func(round types.Round, tag string) sentMsg {
		return evVote(t, 2, types.KindPrevote, 2, round, tagValue(tag))
	}

	t.Run("a two messages at h+1, then the commit", func(t *testing.T) {
		r, control := startedRig(t), startedRig(t)
		x, y := px(0, "x"), px(0, "y")
		r.deliver(t, x, y)
		if r.n.Height() != 0 || r.n.EvidenceCount() != 1 || len(detections(t, r.log)) != 1 {
			t.Fatalf("height %d, %d Evidence, want 0 and 1 at the second message", r.n.Height(), r.n.EvidenceCount())
		}
		wantEvidence(t, r.n.Evidence()[0], types.KindPrevote, 2, 0, x, y)
		if len(r.n.future) != 1 {
			t.Fatalf("buffer holds %d, want the first message only", len(r.n.future))
		}
		for _, in := range r.n.future {
			if sb, _ := in.(consensus.VoteIn).Vote.Vote.SignBytes(chainID); !bytes.Equal(sb, x.msg.SignBytes) {
				t.Fatal("the buffer holds another message than the first")
			}
		}
		control.deliver(t, x)
		decideOne(t, r, tc)
		decideOne(t, control, tc)
		if !reflect.DeepEqual(r.rec.calls, control.rec.calls) {
			t.Fatal("the core inputs after the commit differ from the node without the conflicting message")
		}
	})

	t.Run("b second message after the commit", func(t *testing.T) {
		r := startedRig(t)
		x, y := px(0, "x"), px(0, "y")
		r.deliver(t, x)
		decideOne(t, r, tc)
		if r.n.EvidenceCount() != 0 {
			t.Fatal("Evidence after one message")
		}
		r.deliver(t, y)
		if r.n.EvidenceCount() != 1 {
			t.Fatalf("%d Evidence at the second message, want 1", r.n.EvidenceCount())
		}
		wantEvidence(t, r.n.Evidence()[0], types.KindPrevote, 2, 0, x, y)
		at := slices.IndexFunc(r.rec.calls, func(c call) bool { return c.In == consensus.StartHeight{H: 2} })
		if at < 0 || len(r.rec.calls) < at+2 {
			t.Fatal("no StartHeight{2} with a replayed input")
		}
		var seq [][]byte
		for _, c := range r.rec.calls[at+1:] {
			if v, ok := c.In.(consensus.VoteIn); ok && v.Vote.Vote.Validator == 2 {
				sb, _ := v.Vote.Vote.SignBytes(chainID)
				seq = append(seq, sb)
			}
		}
		if !reflect.DeepEqual(seq, [][]byte{x.msg.SignBytes, y.msg.SignBytes}) {
			t.Fatalf("validator 2 inputs after StartHeight{2}: %x, want x then y", seq)
		}
		if v, ok := r.rec.calls[at+1].In.(consensus.VoteIn); !ok || v.Vote.Sig != x.msg.Sig {
			t.Fatalf("the input after StartHeight{2} is %+v, want the replayed x", r.rec.calls[at+1].In)
		}
	})

	t.Run("c bound of the h+1 state", func(t *testing.T) {
		r, control := startedRig(t), startedRig(t)
		var seq []sentMsg
		for round := range types.Round(100) {
			seq = append(seq, px(round, "x"))
		}
		y1, y50 := px(1, "y"), px(50, "y")
		r.deliver(t, seq...)
		control.deliver(t, seq...)
		r.deliver(t, y1)
		if r.n.EvidenceCount() != 1 {
			t.Fatalf("%d Evidence after (1, y), want 1", r.n.EvidenceCount())
		}
		wantEvidence(t, r.n.Evidence()[0], types.KindPrevote, 2, 1, seq[1], y1)
		r.deliver(t, y50)
		if r.n.EvidenceCount() != 1 {
			t.Fatalf("a message of round 50 made Evidence")
		}
		if n := r.n.det.RecordsOf(2, 2); n > 3*4 || n == 0 {
			t.Fatalf("the detector keeps %d records of validator 2 at h+1, want 1..%d", n, 3*4)
		}
		control.deliver(t, y1, y50) // same input sequence, no Evidence check here
		decideOne(t, r, tc)
		decideOne(t, control, tc)
		if !reflect.DeepEqual(r.rec.calls, control.rec.calls) {
			t.Fatal("core inputs differ")
		}
		// The control also got y1 and y50; to compare with a node without them:
		bare := startedRig(t)
		bare.deliver(t, seq...)
		decideOne(t, bare, tc)
		if !reflect.DeepEqual(r.rec.calls, bare.rec.calls) {
			t.Fatal("the core inputs after the commit differ from the node without the conflicting messages")
		}
	})

	t.Run("d no new Evidence after the commit", func(t *testing.T) {
		r := startedRig(t)
		x, y, z := px(0, "x"), px(0, "y"), px(0, "z")
		r.deliver(t, x, y)
		decideOne(t, r, tc)
		lines := len(detections(t, r.log))
		r.deliver(t, z)
		if r.n.EvidenceCount() != 1 || len(detections(t, r.log)) != lines || lines != 1 {
			t.Fatalf("%d Evidence, %d lines after the commit, want 1 and 1", r.n.EvidenceCount(), len(detections(t, r.log)))
		}
	})

	t.Run("e the bound never removes the mark", func(t *testing.T) {
		r := startedRig(t)
		var xs []sentMsg
		for round := types.Round(1); round <= 4; round++ {
			xs = append(xs, px(round, "x"))
		}
		r.deliver(t, xs...)
		y4 := px(4, "y")
		r.deliver(t, y4)
		if r.n.EvidenceCount() != 1 {
			t.Fatalf("%d Evidence for (4, y), want 1", r.n.EvidenceCount())
		}
		r.deliver(t, px(0, "x")) // the bound removes the record of round 4
		if n := r.n.det.RecordsOf(2, 2); n != 4 {
			t.Fatalf("%d records, want 4 (rounds 0, 1, 2, 3)", n)
		}
		decideOne(t, r, tc)
		lines := len(detections(t, r.log))
		r.deliver(t, px(4, "z"), px(4, "w"))
		list := r.n.Evidence()
		if len(list) != 1 || list[0].Round != 4 || len(detections(t, r.log)) != lines {
			t.Fatalf("%d Evidence, %d lines at the end, want one Evidence for round 4 and no new line", len(list), len(detections(t, r.log)))
		}
	})
}

// ---- AC-05 -------------------------------------------------------------------

// fixedSequence is an input sequence with equivocations at h and h+1 and normal
// messages. The frames after "commit" are for height 2.
func fixedSequence(t *testing.T, tc *testChain) (before, commit, after [][]byte) {
	v := types.ValueOf(tc.hash(1))
	add := func(dst *[][]byte, ms ...sentMsg) {
		for _, m := range ms {
			*dst = append(*dst, m.frame)
		}
	}
	add(&before,
		evVote(t, 2, types.KindPrevote, 1, 0, tagValue("x")), evVote(t, 2, types.KindPrevote, 1, 0, tagValue("y")),
		evVote(t, 3, types.KindPrecommit, 1, 1, v), evVote(t, 3, types.KindPrecommit, 1, 1, types.Value{}),
		evProp(t, 2, 1, 0, types.NoRound, 1), evProp(t, 2, 1, 0, types.NoRound, 2),
		evVote(t, 2, types.KindPrevote, 2, 0, tagValue("x")), evVote(t, 2, types.KindPrevote, 2, 0, tagValue("y")),
		evVote(t, 3, types.KindPrecommit, 2, 2, tagValue("x")), evVote(t, 3, types.KindPrecommit, 2, 2, tagValue("z")),
		evVote(t, 1, types.KindPrevote, 2, 0, tagValue("x")), evVote(t, 2, types.KindPrevote, 5, 0, tagValue("x")),
	)
	commit = firstHeightFrames(t, tc)
	add(&after,
		evVote(t, 2, types.KindPrevote, 2, 0, tagValue("w")), evVote(t, 3, types.KindPrecommit, 2, 3, tagValue("x")),
		evVote(t, 3, types.KindPrecommit, 2, 3, tagValue("y")), evVote(t, 1, types.KindPrevote, 3, 0, tagValue("x")),
	)
	return
}

type runTrace struct {
	calls  []call
	frames [][]byte
	evs    []TimerEvent
	delays []int64
	future map[futureKey]consensus.Input
	height types.Height
}

func traceOf(r *rrig) runTrace {
	var d []int64
	for _, x := range r.tm.delays {
		d = append(d, int64(x))
	}
	return runTrace{r.rec.calls, r.net.frames, r.tm.evs, d, maps2(r.n.future), r.n.Height()}
}

func maps2(m map[futureKey]consensus.Input) map[futureKey]consensus.Input {
	out := map[futureKey]consensus.Input{}
	for k, v := range m {
		out[k] = v
	}
	return out
}

// AC-05 (a) (R-05; C-05; NFR-03): the same input sequence on a node with the
// detector and on a node whose detector gets no messages gives the same core
// inputs, actions, frames, timers and buffer.
func TestEV_AC05a_DetectionChangesNothingElse(t *testing.T) {
	tc := buildChain(t, 3)
	before, commit, after := fixedSequence(t, tc)
	run := func(noDetect bool) (runTrace, runTrace, *rrig) {
		r := newRealRig(t, 0, 4)
		r.n.noDetect = noDetect
		if err := r.n.Start(); err != nil {
			t.Fatal(err)
		}
		for _, f := range before {
			r.send(t, f)
		}
		mid := traceOf(r)
		for _, f := range append(slices.Clone(commit), after...) {
			r.send(t, f)
		}
		return mid, traceOf(r), r
	}
	midA, endA, a := run(false)
	midB, endB, b := run(true)
	if !reflect.DeepEqual(midA, midB) {
		t.Error("state in the middle of the sequence differs")
	}
	if !reflect.DeepEqual(endA, endB) {
		t.Error("state at the end of the sequence differs")
	}
	if endA.height != 1 {
		t.Fatalf("height %d, want 1", endA.height)
	}
	if a.n.EvidenceCount() < 5 || b.n.EvidenceCount() != 0 {
		t.Fatalf("non-vacuity: %d Evidence with the detector, %d without; want 5 or more and 0", a.n.EvidenceCount(), b.n.EvidenceCount())
	}
}

// AC-05 (c) (R-05): after a commit the detector keeps no record of the old
// height; the Evidence list is unchanged.
func TestEV_AC05c_CommitRemovesTheRecordsOfTheOldHeight(t *testing.T) {
	tc := buildChain(t, 2)
	r := startedRig(t)
	r.deliver(t, evVote(t, 2, types.KindPrevote, 1, 0, tagValue("x")), evVote(t, 2, types.KindPrevote, 1, 0, tagValue("y")),
		evVote(t, 3, types.KindPrevote, 2, 0, tagValue("x")))
	if r.n.det.Records(1) == 0 || r.n.det.Records(2) != 1 {
		t.Fatalf("records %d %d before the commit", r.n.det.Records(1), r.n.det.Records(2))
	}
	listBefore := r.n.Evidence()
	decideOne(t, r, tc)
	if r.n.det.Records(1) != 0 {
		t.Fatalf("%d records of height 1 after the commit", r.n.det.Records(1))
	}
	if r.n.det.Records(2) != 1 {
		t.Fatalf("%d records of height 2 after the commit, want the moved record", r.n.det.Records(2))
	}
	if got := r.n.Evidence(); len(got) != len(listBefore) || !got[0].Equal(listBefore[0]) {
		t.Fatal("the Evidence list changed at the commit")
	}
}

// ---- AC-10 non-vacuity, AC-11 --------------------------------------------------

// AC-11 (R-04; T-17): the line through the JSON handler has the structured
// evidence object with the hex values; no key material is in it.
func TestEV_AC11_LogLineThroughTheJSONHandler(t *testing.T) {
	r := startedRig(t)
	var buf bytes.Buffer
	r.n.d.Log = slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	a, b := evVote(t, 2, types.KindPrevote, 1, 0, tagValue("x")), evVote(t, 2, types.KindPrevote, 1, 0, tagValue("y"))
	r.deliver(t, a, b)
	var lines []map[string]any
	for _, l := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("bad line %q: %v", l, err)
		}
		if m["event"] == "equivocation_detected" {
			lines = append(lines, m)
		}
	}
	if len(lines) != 1 {
		t.Fatalf("%d lines, want 1: %s", len(lines), buf.String())
	}
	m := lines[0]
	if m["node"] != 0.0 {
		t.Errorf("node attribute %v", m["node"])
	}
	obj, ok := m["evidence"].(map[string]any)
	if !ok {
		t.Fatalf("evidence attribute is %T, want a JSON object", m["evidence"])
	}
	want := map[string]any{
		"chain_id": chainID, "validator_index": 2.0, "kind": "prevote", "height": 1.0, "round": 0.0,
		"a": map[string]any{"sign_bytes_hex": hex.EncodeToString(a.msg.SignBytes), "signature_hex": hex.EncodeToString(a.msg.Sig[:])},
		"b": map[string]any{"sign_bytes_hex": hex.EncodeToString(b.msg.SignBytes), "signature_hex": hex.EncodeToString(b.msg.Sig[:])},
	}
	if !reflect.DeepEqual(obj, want) {
		t.Fatalf("evidence object %v, want %v", obj, want)
	}
	// No key material: the log has no seed or private key of any test key, in hex or base64.
	for i := range 4 {
		for _, s := range secrets(key(i)) {
			if strings.Contains(buf.String(), s) {
				t.Errorf("the log contains key material of validator %d", i)
			}
		}
	}
}
