package node

// AC-05 of task chain-commit (R-05, R-02, T-11): an honest node with the real
// core prevotes nil for a correctly signed proposal whose block fails Valid
// because of its LastCommit, and prevotes the block for a valid one.

import (
	"testing"

	"github.com/adverax/consensus/internal/consensus"
	"github.com/adverax/consensus/internal/types"
)

// ownPrevotes returns the SendVote actions (prevotes) that the real core returned.
func ownPrevotes(r *rrig) (prevotes []types.Vote, allVotes []types.Vote) {
	for _, c := range r.rec.calls {
		for _, a := range c.Out {
			if s, ok := a.(consensus.SendVote); ok {
				allVotes = append(allVotes, s.Vote)
				if s.Vote.Kind == types.KindPrevote {
					prevotes = append(prevotes, s.Vote)
				}
			}
		}
	}
	return prevotes, allVotes
}

func TestCC_AC05_NodePrevotesNilForAForgedLastCommit(t *testing.T) {
	const h = types.Height(3)
	tc := buildChain(t, int(h)) // blocks 1..3; the block of height 3 has the valid LastCommit of height 2
	prevHash := tc.hash(h - 1)
	valid := tc.blocks[h-1]
	if valid.LastCommit.Height != h-1 || len(valid.LastCommit.Sigs) != 3 {
		t.Fatalf("fixture: last commit height %d, %d entries", valid.LastCommit.Height, len(valid.LastCommit.Sigs))
	}
	with := func(c types.Commit) types.Block { // the block with c as LastCommit and LastCommitHash bound to it
		b := valid
		b.LastCommit = c
		var err error
		if b.Header.LastCommitHash, err = c.Hash(); err != nil {
			t.Fatal(err)
		}
		return b
	}
	mixed := func() types.Commit { // validator 2 signed its precommit for round 1 (DRV-01)
		c := valid.LastCommit
		c.Sigs = append([]types.CommitSig(nil), c.Sigs...)
		sv, err := types.SignVote(key(2), chainID, types.Vote{Kind: types.KindPrecommit, Height: h - 1, Round: 1,
			Value: types.ValueOf(prevHash), Validator: 2})
		if err != nil {
			t.Fatal(err)
		}
		c.Sigs[1].Sig = sv.Sig
		return c
	}()
	twoF := valid.LastCommit
	twoF.Sigs = twoF.Sigs[:2]
	outside := valid.LastCommit
	outside.Sigs = append(append([]types.CommitSig(nil), outside.Sigs...), types.CommitSig{Validator: 4, Sig: valid.LastCommit.Sigs[0].Sig})

	cases := []struct {
		name  string
		block types.Block
		want  bool // the block is valid and the node prevotes for it
	}{
		{"a 2f valid entries", with(twoF), false},
		{"b mixed rounds", with(mixed), false},
		{"c 2f+1 entries and an index outside the set", with(outside), false},
		{"d control: valid last commit", valid, true},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			vs := validators(4)
			proposer := int(consensus.Proposer(vs, h, 0))
			r := newRealRig(t, (proposer+1)%4, 2)
			for i := range int(h) - 1 {
				if err := r.store.Append(tc.blocks[i], tc.commits[i]); err != nil {
					t.Fatal(err)
				}
			}
			if err := r.n.Start(); err != nil {
				t.Fatal(err)
			}
			if got := (ports{r.n}).Valid(tt.block); got != tt.want {
				t.Fatalf("Valid = %v, want %v", got, tt.want)
			}
			if tt.block.Header.PrevHash != prevHash || tt.block.Header.Height != h {
				t.Fatal("fixture: the block is not a block of the next height")
			}
			r.send(t, prop(t, proposer, 0, tt.block))
			prevotes, all := ownPrevotes(r)
			if len(prevotes) != 1 || prevotes[0].Height != h || prevotes[0].Round != 0 {
				t.Fatalf("own prevotes %+v, want one for (%d, 0)", prevotes, h)
			}
			if tt.want {
				if want := types.ValueOf(tt.block.Hash()); prevotes[0].Value != want {
					t.Fatalf("prevote %+v, want the block hash", prevotes[0].Value)
				}
				return
			}
			if prevotes[0].Value.Present {
				t.Fatalf("prevote %+v, want nil", prevotes[0].Value)
			}
			for _, v := range all {
				if v.Value.Present && v.Value.Hash == tt.block.Hash() {
					t.Errorf("the node sent a vote for the invalid block: %+v", v)
				}
			}
			for _, f := range r.net.frames { // the same on the wire
				typ, body, err := types.DecodeFrame(f)
				if err != nil || typ != types.FrameVote {
					continue
				}
				m, err := types.DecodeVote(body)
				if err != nil {
					t.Fatal(err)
				}
				if m.Vote.Vote.Value.Present && m.Vote.Vote.Value.Hash == tt.block.Hash() {
					t.Errorf("the node broadcast a vote for the invalid block")
				}
			}
		})
	}
}
