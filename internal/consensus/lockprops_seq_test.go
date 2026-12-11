package consensus

import (
	"fmt"
	mrand "math/rand"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"testing/quick"

	"github.com/adverax/consensus/internal/types"
)

// AC-01 and AC-02 of lock-properties: one honest core under a random input
// sequence. testing/quick (random choices) and FuzzCoreSequence (choices read
// from the fuzz bytes) use the same generator and the same driver, so that
// both check the same properties.

// chooser makes the choices of the generator.
type chooser interface {
	intn(n int) int // 0 <= result < n, n <= 256
	more() bool     // false when a byte source is empty
}

type randChooser struct{ r *rand.Rand }

func (c randChooser) intn(n int) int { return c.r.IntN(n) }
func (randChooser) more() bool       { return true }

// byteChooser takes each choice from one byte (the byte modulo n). It gives 0 when the bytes end.
type byteChooser struct{ data []byte }

func (c *byteChooser) intn(n int) int {
	if len(c.data) == 0 {
		return 0
	}
	b := int(c.data[0])
	c.data = c.data[1:]
	return b % n
}

func (c *byteChooser) more() bool { return len(c.data) > 0 }

// lpTags are the blocks of the generators: three valid blocks and one invalid block.
var lpTags = [4]byte{1, 2, 3, lpBadTag}

// lpGen makes the inputs for one core. It is biased so that quorums occur: the
// votes and the proposal of a round mostly use one block (the focus of the
// round), a precommit often copies a prevote quorum, and a proposal with a
// valid round often names a round that has a prevote quorum.
type lpGen struct {
	ch      chooser
	vs      types.ValidatorSet
	o       *lpOracle
	m       *Machine
	focus   map[[2]int32]byte // (height, round) -> tag
	blocks  lpBlocks
	pending []Input // own sends that are not fed back yet
}

func (g *lpGen) tag(h types.Height, r types.Round) byte {
	k := [2]int32{int32(h), int32(r)}
	if t, ok := g.focus[k]; ok {
		return t
	}
	t := lpTags[g.ch.intn(3)]
	g.focus[k] = t
	return t
}

func (g *lpGen) round(cur types.Round) types.Round {
	switch y := g.ch.intn(100); {
	case y < 55:
		return cur
	case y < 75:
		return types.Round(g.ch.intn(6))
	case y < 88:
		return cur + 1
	}
	return max(cur-1, 0)
}

// lpBlock is a block with its value. The generator keeps them, because a hash is slow under -race.
type lpBlock struct {
	types.Block
	val types.Value
}

type lpBlocks map[[2]int32]lpBlock

func (c lpBlocks) get(h types.Height, tag byte) lpBlock {
	k := [2]int32{int32(h), int32(tag)}
	b, ok := c[k]
	if !ok {
		b.Block = blockAt(h, tag)
		b.val = types.ValueOf(b.Block.Hash())
		c[k] = b
	}
	return b
}

func (g *lpGen) blk(h types.Height, tag byte) lpBlock { return g.blocks.get(h, tag) }

// blockFor returns the block of height h with the value val, or a random block.
func (g *lpGen) blockFor(h types.Height, val types.Value) lpBlock {
	for _, t := range append(lpTags[:], 0x10, 0x11, 0x12, 0x13) {
		if b := g.blk(h, t); b.val == val {
			return b
		}
	}
	return g.blk(h, lpTags[g.ch.intn(4)])
}

func lpPropIn(h types.Height, r types.Round, from types.ValidatorIndex, vr types.Round, b lpBlock) ProposalIn {
	p := types.Proposal{Height: h, Round: r, ValidRound: vr, Value: b.val.Hash, Validator: from}
	return ProposalIn{Proposal: types.SignedProposal{Proposal: p}, Block: b.Block}
}

func lpVoteIn(kind types.Kind, h types.Height, r types.Round, from int, val types.Value) VoteIn {
	return VoteIn{Vote: types.SignedVote{Vote: types.Vote{Kind: kind, Height: h, Round: r, Value: val, Validator: types.ValidatorIndex(from)}}}
}

func (g *lpGen) next() Input {
	h, cur := g.o.h, g.m.round
	switch x := g.ch.intn(100); {
	case x < 3 || (g.o.decided && x < 40): // StartHeight, mostly the next height
		if g.ch.intn(10) == 0 {
			return StartHeight{H: h + types.Height(g.ch.intn(3))}
		}
		return StartHeight{H: h + 1}
	case x < 9:
		return g.noise(h, cur)
	case x < 19 && len(g.pending) > 0:
		in := g.pending[0]
		g.pending = g.pending[1:]
		return in
	case x < 31:
		r, step := cur, g.m.step
		if g.ch.intn(5) == 0 {
			r = g.round(cur)
		}
		if g.ch.intn(3) == 0 {
			step = Step(1 + g.ch.intn(3))
		}
		return TimeoutIn{H: h, R: r, Step: step}
	case x < 52:
		r := g.round(cur)
		from := Proposer(g.vs, h, r)
		if g.ch.intn(10) == 0 {
			from = types.ValidatorIndex(g.ch.intn(4))
		}
		vr, b := types.NoRound, g.blk(h, g.tag(h, r))
		if r > 0 && g.ch.intn(100) < 55 {
			vr = types.Round(g.ch.intn(int(r)))
			b = g.blk(h, lpTags[g.ch.intn(4)])
			var quorum []types.Round
			for q := types.Round(0); q < r; q++ {
				if v, ok := g.o.quorumValue(q, types.KindPrevote); ok && v.Present {
					quorum = append(quorum, q)
				}
			}
			if len(quorum) > 0 && g.ch.intn(10) < 7 {
				vr = quorum[g.ch.intn(len(quorum))]
				v, _ := g.o.quorumValue(vr, types.KindPrevote)
				b = g.blockFor(h, v)
			}
		}
		return lpPropIn(h, r, from, vr, b)
	}
	r := g.round(cur)
	kind := types.KindPrevote
	if g.ch.intn(100) >= 55 {
		kind = types.KindPrecommit
	}
	val := g.blk(h, g.tag(h, r)).val
	switch y := g.ch.intn(100); {
	case y < 10:
		val = types.Value{}
	case y < 35:
		val = g.blk(h, lpTags[g.ch.intn(4)]).val
	}
	if kind == types.KindPrecommit && g.ch.intn(100) < 60 {
		if q, ok := g.o.quorumValue(r, types.KindPrevote); ok {
			val = q
		}
	}
	return lpVoteIn(kind, h, r, g.ch.intn(4), val)
}

// noise makes an input that the core does not accept (the oracle ignores it).
func (g *lpGen) noise(h types.Height, r types.Round) Input {
	b := g.blk(h, 1)
	switch g.ch.intn(7) {
	case 0:
		return lpVoteIn(types.KindPrevote, h+1, r, 0, b.val) // another height
	case 1:
		return lpVoteIn(types.KindPrecommit, h, -1, 0, b.val) // round -1
	case 2:
		return lpVoteIn(types.KindPrevote, h, r, 4, b.val) // validator outside the set
	case 3:
		return lpVoteIn(types.Kind(4*g.ch.intn(2)), h, r, 0, b.val) // kind 0 or 4
	case 4:
		return lpPropIn(h, r, (Proposer(g.vs, h, r)+1)%4, types.NoRound, b) // not the proposer
	case 5:
		return lpPropIn(h, r, Proposer(g.vs, h, r), r, b) // valid round = round
	}
	return TimeoutIn{H: h + 1, R: r, Step: StepPropose} // another height
}

// feed keeps the own sends of a call, to give them back later (as the node does).
func (g *lpGen) feed(acts []Action) {
	for _, a := range acts {
		switch a := a.(type) {
		case SendVote:
			g.pending = append(g.pending, VoteIn{Vote: types.SignedVote{Vote: a.Vote}})
		case SendProposal:
			g.pending = append(g.pending, ProposalIn{Proposal: types.SignedProposal{Proposal: a.Proposal}, Block: a.Block})
		}
	}
}

// runLPSequence drives one core (validator chosen by ch) with the inputs of ch.
// After each call it checks LP-1..LP-7. A second core with the same sequence must give
// the same actions (C1 inv. 1), and a third core, which gets each input two times, must give
// the actions of the first copy and no action for the second (C1 inv. 4, T-04).
// The two extra cores run only if twins is true (they double the time under -race).
func runLPSequence(ch chooser, maxInputs int, twins bool, counts *lpCounts) error {
	vs := validators(4)
	self := ch.intn(4)
	mk := func() *Machine {
		m, _ := New(cfg3, vs, types.ValidatorIndex(self), lpPorts{self}, nil)
		return m
	}
	a := mk()
	var b, d *Machine
	if twins {
		b, d = mk(), mk()
	}
	o := newLPOracle(vs, types.ValidatorIndex(self), counts)
	g := &lpGen{ch: ch, vs: vs, o: o, m: a, focus: map[[2]int32]byte{}, blocks: lpBlocks{}}
	var in Input = StartHeight{H: 1}
	for i := 0; i < maxInputs; i++ {
		if i > 0 {
			if !ch.more() {
				break
			}
			in = g.next()
		}
		x, err := o.handle(a, in)
		if err != nil {
			return fmt.Errorf("validator %d, input %d %+v: %w", self, i, in, err)
		}
		if twins {
			y := b.Handle(in)
			d1, d2 := d.Handle(in), d.Handle(in)
			if !reflect.DeepEqual(x, y) || !sameState(a, b) {
				return fmt.Errorf("validator %d, input %d %+v: two cores with the same sequence differ: %+v vs %+v", self, i, in, x, y)
			}
			if !reflect.DeepEqual(d1, x) || len(d2) != 0 || !sameState(a, d) {
				return fmt.Errorf("validator %d, input %d %+v: a duplicate input changed the result: %+v, then %+v", self, i, in, d1, d2)
			}
		}
		g.feed(x)
	}
	return nil
}

// AC-01: local lock properties (LP-1..LP-7) under random input sequences.
func TestLP_AC01_LocalLockProperties(t *testing.T) {
	seed := *lpSeed
	t.Logf("AC-01: testing/quick, 1000 sequences, master seed %d; repeat: go test ./internal/consensus -run 'TestLP_AC01_LocalLockProperties$' -lp.seed=%d", seed, seed)
	var counts lpCounts
	prop := func(s uint64) bool {
		if err := runLPSequence(randChooser{rand.New(rand.NewPCG(s, 17))}, 150, false, &counts); err != nil {
			t.Logf("sequence seed %d: %v", s, err)
			return false
		}
		return true
	}
	if err := quick.Check(prop, &quick.Config{MaxCount: 1000, Rand: mrand.New(mrand.NewSource(seed))}); err != nil {
		t.Fatal(err)
	}
	t.Logf("AC-01 counts: %v", counts)
	if counts.lockSet == 0 || counts.lockMoved == 0 || counts.nilLock == 0 || counts.line29 == 0 {
		t.Errorf("non-vacuity: a count is 0: %v", counts)
	}
}

// FuzzCoreSequence (AC-02): the fuzz bytes give the choices of the generator.
// It checks no panic, LP-1..LP-7, equal actions of two cores, and no extra action for a duplicate input.
func FuzzCoreSequence(f *testing.F) {
	f.Fuzz(func(t *testing.T, data []byte) {
		var counts lpCounts
		if err := runLPSequence(&byteChooser{data}, 300, true, &counts); err != nil {
			t.Fatal(err)
		}
	})
}

// readCorpus returns the bytes of each seed corpus file of FuzzCoreSequence, by file name.
func readCorpus(t *testing.T) map[string][]byte {
	t.Helper()
	dir := filepath.Join("testdata", "fuzz", "FuzzCoreSequence")
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][]byte{}
	for _, f := range files {
		raw, err := os.ReadFile(filepath.Join(dir, f.Name()))
		if err != nil {
			t.Fatal(err)
		}
		_, body, _ := strings.Cut(string(raw), "\n")
		body = strings.TrimSpace(body)
		lit, ok := strings.CutPrefix(body, "[]byte(")
		lit, ok2 := strings.CutSuffix(lit, ")")
		s, err := strconv.Unquote(lit)
		if !ok || !ok2 || err != nil {
			t.Fatalf("corpus file %s: not a []byte entry", f.Name())
		}
		out[f.Name()] = []byte(s)
	}
	return out
}

// AC-02 (a): the seed corpus has entries that set a lock, move a lock, give a
// line-29 prevote over a lock, give a nil prevote because of the lock, and
// reach a second height. The corpus entries also run as seeds of FuzzCoreSequence.
func TestLP_AC02_CorpusFiresLockRules(t *testing.T) {
	corpus := readCorpus(t)
	if len(corpus) < 5 {
		t.Fatalf("%d corpus entries, want at least 5", len(corpus))
	}
	want := map[string]func(c lpCounts) int{
		"lockset":   func(c lpCounts) int { return c.lockSet },
		"lockmoved": func(c lpCounts) int { return c.lockMoved },
		"line29":    func(c lpCounts) int { return c.line29 },
		"nillock":   func(c lpCounts) int { return c.nilLock },
		"newheight": func(c lpCounts) int { return c.newHeights },
	}
	for prefix, count := range want {
		found := false
		for name, data := range corpus {
			if !strings.HasPrefix(name, prefix) {
				continue
			}
			found = true
			var counts lpCounts
			if err := runLPSequence(&byteChooser{data}, 300, true, &counts); err != nil {
				t.Errorf("%s: %v", name, err)
			}
			if count(counts) == 0 {
				t.Errorf("%s: the entry does not reach its rule: %v", name, counts)
			}
		}
		if !found {
			t.Errorf("no corpus entry %s*", prefix)
		}
	}
}
