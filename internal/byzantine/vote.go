package byzantine

import (
	"crypto/sha256"
	"encoding/binary"
	"slices"

	"github.com/adverax/consensus/internal/types"
)

// flipped returns a copy of a proposal or vote frame with one bit of the
// signature changed (the signature is the last 64 bytes of both bodies). The bit
// depends on the seed and the bytes of the frame, so that each copy of one
// message gets the same change.
func (a *Actor) flipped(frame []byte) []byte {
	if len(frame) < 5+len(types.Signature{}) {
		return frame
	}
	h := sha256.New()
	h.Write(binary.BigEndian.AppendUint64([]byte("byz|flip"), a.seed))
	h.Write(frame)
	d := h.Sum(nil)
	bit := int(binary.BigEndian.Uint16(d[:2])) % (8 * len(types.Signature{}))
	f := slices.Clone(frame)
	f[len(f)-len(types.Signature{})+bit/8] ^= 1 << (bit % 8)
	return f
}

// voteFrame signs v with key of the validator that v names (the actor key; it
// is invalid for each other index) and encodes the frame.
func (a *Actor) voteFrame(v types.Vote) ([]byte, bool) {
	sb, err := v.SignBytes(a.cfg.ChainID)
	if err != nil {
		return nil, false
	}
	body, err := (types.VoteMsg{ChainID: a.cfg.ChainID, Vote: types.SignedVote{Vote: v, Sig: types.Sign(a.cfg.Key, sb)}}).Encode()
	if err != nil {
		return nil, false
	}
	f, err := types.EncodeFrame(types.FrameVote, body)
	return f, err == nil
}

// routeVote handles an own vote frame of the node (A-03: double vote, and the
// bit change and the added frames of BadSignature).
func (a *Actor) routeVote(frame []byte, m types.VoteMsg, to []types.ValidatorIndex) []out {
	v := m.Vote.Vote
	first, second := frame, frame
	if a.has(DoubleVote) {
		var ok bool
		if first, second, ok = a.votePair(frame, v); !ok {
			first, second = frame, frame
		}
	}
	var extras [][]byte
	if a.has(BadSignature) {
		extras = a.badVotes(v)
	}
	var outs []out
	add := func(p types.ValidatorIndex, f []byte) {
		o := out{to: p, frame: f, changed: !slices.Equal(f, frame)}
		if a.has(BadSignature) {
			o.frame, o.changed = a.flipped(f), true
		}
		outs = append(outs, o)
	}
	for _, p := range to {
		switch {
		case !a.has(DoubleVote):
			add(p, frame)
		case a.cfg.VoteDelivery == VotesSplitToX && p == a.X():
			add(p, first)
		case a.cfg.VoteDelivery == VotesSplitToX:
			add(p, second)
		default:
			add(p, first)
			add(p, second)
		}
		for _, e := range extras {
			outs = append(outs, out{to: p, frame: e, added: true})
		}
	}
	return outs
}

// votePair is the pair of votes of one own vote (A-03): the two values are two
// different block hashes. For a vote for block v the pair is id(v) and id(w);
// for a nil vote it is id(w) and id(w'). In a round where the equivocating
// proposer made a second block, w is the hash of that block.
func (a *Actor) votePair(frame []byte, v types.Vote) (first, second []byte, ok bool) {
	w := types.Hash(a.derive("w", uint64(v.Height), uint64(v.Round)))
	if h, has := a.second[roundKey{v.Height, v.Round}]; has {
		w = h
	}
	w2 := types.Hash(a.derive("w2", uint64(v.Height), uint64(v.Round)))
	fv, sv := v, v
	if v.Value.Present {
		if v.Value.Hash == w {
			w = w2
		}
		first = frame
		sv.Value = types.ValueOf(w)
	} else {
		fv.Value, sv.Value = types.ValueOf(w), types.ValueOf(w2)
		if first, ok = a.voteFrame(fv); !ok {
			return nil, nil, false
		}
	}
	second, ok = a.voteFrame(sv)
	return first, second, ok
}

// badVotes gives the two added frames of BadSignature for one own vote: a vote
// that claims the index of an honest validator, and a vote with an index outside
// the set. Both have the content of the own vote and the signature of the actor
// key, which is invalid for these indexes.
func (a *Actor) badVotes(v types.Vote) [][]byte {
	var fs [][]byte
	id := []uint64{uint64(v.Height), uint64(v.Round), uint64(v.Kind)}
	if len(a.peers) > 0 {
		c := v
		c.Validator = a.peers[a.pick(len(a.peers), "claim", id...)]
		if f, ok := a.voteFrame(c); ok {
			fs = append(fs, f)
		}
	}
	if n := a.cfg.Validators.N(); n < 256 {
		o := v
		o.Validator = types.ValidatorIndex(n + a.pick(256-n, "outside", id...))
		if f, ok := a.voteFrame(o); ok {
			fs = append(fs, f)
		}
	}
	return fs
}

// SendFarFuture sends to each peer one prevote of height h+FarFutureOffset,
// round 0, signed by the actor (T-09). h is the height that the node is in. The
// sim decides when to call it.
func (a *Actor) SendFarFuture(h types.Height) {
	v := types.Vote{Kind: types.KindPrevote, Height: h + FarFutureOffset, Round: 0,
		Value: types.ValueOf(types.Hash(a.derive("far", uint64(h)))), Validator: a.cfg.Self}
	f, ok := a.voteFrame(v)
	if !ok {
		return
	}
	for _, p := range a.peers {
		a.emit(out{to: p, frame: f, added: true})
	}
}

// SendConflictingPrevotes sends to peer `to` two prevotes of (h, r) for two
// different block hashes, signed by the actor (AC-04 (c), R2-06).
func (a *Actor) SendConflictingPrevotes(to types.ValidatorIndex, h types.Height, r types.Round) {
	for i, tag := range []string{"pair1", "pair2"} {
		v := types.Vote{Kind: types.KindPrevote, Height: h, Round: r,
			Value: types.ValueOf(types.Hash(a.derive(tag, uint64(h), uint64(r), uint64(i)))), Validator: a.cfg.Self}
		if f, ok := a.voteFrame(v); ok {
			a.emit(out{to: to, frame: f, added: true})
		}
	}
}
