package byzantine

import (
	"encoding/hex"
	"slices"

	"github.com/adverax/consensus/internal/app"
	"github.com/adverax/consensus/internal/types"
)

// routeProposal handles an own proposal frame of the node (A-03: equivocating
// proposer, invalid proposal, and the bit change of BadSignature).
func (a *Actor) routeProposal(frame []byte, m types.ProposalMsg, to []types.ValidatorIndex) []out {
	var outs []out
	switch {
	case a.has(InvalidProposal):
		alt := a.invalidBlock(m)
		if !alt.ok {
			return a.finishBad(a.same(frame, to))
		}
		for _, p := range to {
			outs = append(outs, out{to: p, frame: alt.frame, changed: true})
		}
	case a.has(EquivocatingProposer) && len(a.peers) >= 2:
		alt := a.secondBlock(m)
		if !alt.ok {
			return a.finishBad(a.same(frame, to))
		}
		for _, p := range to {
			for _, f := range a.proposalsFor(p, frame, alt.frame) {
				outs = append(outs, out{to: p, frame: f, changed: !slices.Equal(f, frame)})
			}
		}
	default:
		outs = a.same(frame, to)
	}
	return a.finishBad(outs)
}

// finishBad applies BadSignature to the own proposal frames in outs.
func (a *Actor) finishBad(outs []out) []out {
	if !a.has(BadSignature) {
		return outs
	}
	for i := range outs {
		outs[i].frame = a.flipped(outs[i].frame)
		outs[i].changed = true
	}
	return outs
}

// proposalsFor gives the proposal frames that peer p gets, v the frame of the
// node and w the frame of the second block.
func (a *Actor) proposalsFor(p types.ValidatorIndex, v, w []byte) [][]byte {
	if a.cfg.Split == SplitToX {
		if p == a.X() {
			return [][]byte{v}
		}
		return [][]byte{w}
	}
	k := 1 + (len(a.perm)-1)/2 // the size of group A, the first k peers of perm
	blockA, blockB := v, w
	if !a.aIsV {
		blockA, blockB = w, v
	}
	if i := slices.Index(a.perm, p); i >= 0 && i < k {
		if p == a.X() {
			return [][]byte{blockA, blockB} // X gets both blocks
		}
		return [][]byte{blockA}
	}
	return [][]byte{blockB}
}

// secondBlock is the second valid block of the equivocating proposer: the
// original block plus one valid kv-app transaction, TxsHash and StateHash made
// to match, re-signed (A-03).
func (a *Actor) secondBlock(m types.ProposalMsg) altBlock {
	p := m.Proposal.Proposal
	return a.makeAlt("second", m, func(b *types.Block) bool {
		if a.cfg.StateHash == nil || len(b.Txs) >= app.MaxTxsPerBlock {
			return false
		}
		d := a.derive("tx", uint64(p.Height), uint64(p.Round))
		tx, err := app.Tx{Key: []byte("byz-" + hex.EncodeToString(d[:6])), Value: d[6:14]}.Encode()
		if err != nil {
			return false
		}
		b.Txs = append(b.Txs, tx)
		b.Header.TxsHash = types.TxsHash(b.Txs)
		sh, err := a.cfg.StateHash(*b)
		if err != nil {
			return false
		}
		b.Header.StateHash = sh
		return true
	})
}

// invalidBlock is the block of an invalid proposal (A-03, T-11).
func (a *Actor) invalidBlock(m types.ProposalMsg) altBlock {
	p := m.Proposal.Proposal
	kind := a.cfg.InvalidKind
	if kind == InvalidBySeed {
		kind = InvalidStateHash + InvalidKind(a.pick(2, "inv", uint64(p.Height), uint64(p.Round)))
	}
	if kind == InvalidTx {
		return a.makeAlt("tx", m, func(b *types.Block) bool {
			b.Txs = append(b.Txs, []byte{0xFF, 'b', 'y', 'z'}) // not in the A-01 form
			b.Header.TxsHash = types.TxsHash(b.Txs)
			return true
		})
	}
	return a.makeAlt("state-hash", m, func(b *types.Block) bool {
		b.Header.StateHash = types.Hash(a.derive("badstate", uint64(p.Height), uint64(p.Round)))
		if b.Header.StateHash == m.Block.Header.StateHash {
			b.Header.StateHash[0] ^= 1
		}
		return true
	})
}

// makeAlt makes (once for each original block) the changed block of kind and
// its re-signed proposal frame. A copy of the same proposal gets the same result.
func (a *Actor) makeAlt(kind string, m types.ProposalMsg, mutate func(*types.Block) bool) altBlock {
	p := m.Proposal.Proposal
	orig := m.Block.Hash()
	k := altKey{p.Height, p.Round, orig, kind}
	if v, ok := a.alt[k]; ok {
		return v
	}
	res := altBlock{}
	nb := m.Block
	nb.Txs = slices.Clone(m.Block.Txs)
	if mutate(&nb) {
		sp := p
		sp.Value = nb.Hash()
		signed, err := types.SignProposal(a.cfg.Key, a.cfg.ChainID, sp)
		if err == nil {
			var body []byte
			if body, err = (types.ProposalMsg{ChainID: a.cfg.ChainID, Proposal: signed, Block: nb}).Encode(); err == nil {
				var f []byte
				if f, err = types.EncodeFrame(types.FrameProposal, body); err == nil {
					res = altBlock{frame: f, hash: sp.Value, ok: true}
				}
			}
		}
	}
	a.alt[k] = res
	if res.ok {
		a.log = append(a.log, Alteration{Height: p.Height, Round: p.Round, Original: orig, Hash: res.hash, Kind: kind})
		if kind == "second" {
			a.second[roundKey{p.Height, p.Round}] = res.hash
		}
	}
	return res
}
