package byzantine

import (
	"slices"

	"github.com/adverax/consensus/internal/app"
	"github.com/adverax/consensus/internal/types"
)

// forgeAnswer replaces a BlockResponse that carries a block (A-03 sync server,
// kinds 0 and 1). Any other frame, and a response that it cannot change, give
// ok false and go on unchanged.
func (a *Actor) forgeAnswer(frame []byte) ([]byte, bool) {
	typ, body, err := types.DecodeFrame(frame)
	if err != nil || typ != types.FrameBlockResponse {
		return nil, false
	}
	m, err := types.DecodeBlockResponse(body)
	if err != nil || !m.Found {
		return nil, false
	}
	switch a.cfg.SyncKind {
	case SyncMixedRound:
		// Two honest precommit signatures of round r from the stored commit, and a
		// precommit of the actor for another round r' (DRV-01). The entries stay in
		// ascending order of the validator index.
		var sigs []types.CommitSig
		for _, s := range m.Commit.Sigs {
			if s.Validator != a.cfg.Self && len(sigs) < a.cfg.Validators.Quorum()-1 {
				sigs = append(sigs, s)
			}
		}
		if len(sigs) < a.cfg.Validators.Quorum()-1 {
			return nil, false
		}
		other := m.Commit.Round + 1
		if m.Commit.Round >= types.MaxRound {
			other = m.Commit.Round - 1
		}
		sv, err := types.SignVote(a.cfg.Key, a.cfg.ChainID, types.Vote{Kind: types.KindPrecommit,
			Height: m.Commit.Height, Round: other, Value: types.ValueOf(m.Commit.BlockHash), Validator: a.cfg.Self})
		if err != nil {
			return nil, false
		}
		sigs = append(sigs, types.CommitSig{Validator: a.cfg.Self, Sig: sv.Sig})
		slices.SortFunc(sigs, func(x, y types.CommitSig) int { return int(x.Validator) - int(y.Validator) })
		m.Commit.Sigs = sigs
	case SyncBodyMismatch:
		// The header, so the block hash, stays; the transaction list changes.
		d := a.derive("synctx", uint64(m.Height))
		tx, err := app.Tx{Key: []byte("sync-" + string(rune('a'+d[0]%26))), Value: d[1:9]}.Encode()
		if err != nil {
			return nil, false
		}
		m.Block.Txs = append(slices.Clone(m.Block.Txs), tx)
	default:
		return nil, false
	}
	nb, err := m.Encode()
	if err != nil {
		return nil, false
	}
	nf, err := types.EncodeFrame(types.FrameBlockResponse, nb)
	return nf, err == nil
}
