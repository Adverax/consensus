package node

import (
	"errors"
	"fmt"
	"slices"

	"github.com/adverax/consensus/internal/consensus"
	"github.com/adverax/consensus/internal/mempool"
	"github.com/adverax/consensus/internal/types"
	"github.com/adverax/consensus/internal/wal"
)

// refuseStart is a refusal of the start (C2 restart): one Error log line with
// the reason, and the node is stopped (ErrStopped). It sends no frame and makes
// no signature.
func (n *Node) refuseStart(reason string, err error) error {
	n.err = fmt.Errorf("%w: %s: %v", ErrStopped, reason, err)
	n.d.Log.Error("start refused", "event", "start_refused", "node", n.cfg.Self, "reason", reason, "err", err)
	return n.err
}

// Start is the restart of C2, steps 1-6. Nothing reads an entry of the WAL or
// of the block store before step 1 has finished. A refusal logs one Error line
// and returns ErrStopped; the node never changes or repairs a file.
func (n *Node) Start() error {
	if n.err != nil {
		return n.err
	}
	// Step 1: delete the temps, then make the observed state durable.
	for _, s := range []struct {
		what string
		f    func() error
	}{
		{"wal clean temps", n.d.WAL.CleanTemps},
		{"blocks clean temps", n.d.Store.CleanTemps},
		{"blocks sync", n.d.Store.SyncDir},
		{"wal sync", n.d.WAL.SyncDir},
	} {
		if err := s.f(); err != nil {
			return n.refuseStart("restart step 1: "+s.what, err)
		}
	}
	// Step 2: B, and the replay of the blocks 1..B into the App. An Apply error
	// or a missing block stops the node before it sends a frame; the replay does
	// not compare the StateHash (kv-app A-03).
	b, err := n.d.Store.Height()
	if err != nil {
		return n.refuseStart("restart step 2: block store height", err)
	}
	n.height = b
	for i := types.Height(1); i <= b; i++ {
		blk, _, err := n.d.Store.Load(i)
		if err != nil {
			return n.refuseStart("restart step 2: replay", fmt.Errorf("block %d: %w", i, err))
		}
		if err := n.d.App.Apply(blk); err != nil {
			return n.refuseStart("restart step 2: replay", fmt.Errorf("block %d: %w", i, err))
		}
		if i+mempool.WindowBlocks > b { // the committed window (mempool A-04)
			n.pool.Commit(blk.Txs)
		}
	}
	// Step 3: a segment above B+1 refuses the start; the segments below B+1 go.
	segs, err := n.d.WAL.Segments()
	if err != nil {
		return n.refuseStart("restart step 3: wal segments", err)
	}
	for _, s := range segs {
		if s > b+1 {
			return n.refuseStart("restart step 3", fmt.Errorf("segment %d is above B+1 = %d", s, b+1))
		}
	}
	if err := n.d.WAL.DropBelow(b + 1); err != nil {
		n.d.Log.Warn("drop below failed", "event", "wal_drop_below_failed", "node", n.cfg.Self, "height", b+1, "err", err)
	}
	// Step 4: segment B+1. Damage refuses the start (no truncation).
	var restored *consensus.Snapshot
	var intents []wal.Intent
	if slices.Contains(segs, b+1) {
		in, snap, err := n.d.WAL.Load(b + 1)
		if err != nil {
			return n.refuseStart("restart step 4: load segment", err)
		}
		if snap.H != b+1 {
			return n.refuseStart("restart step 4", fmt.Errorf("segment snapshot height %d, want %d", snap.H, b+1))
		}
		if rule := consensus.CheckSnapshot(&snap); rule != "" { // A-03
			return n.refuseStart("restart step 4: snapshot", fmt.Errorf("%s", rule))
		}
		if err := n.checkIntents(in, snap, b+1); err != nil { // A-07
			return n.refuseStart("restart step 4: intent", err)
		}
		n.guard.load(in)
		restored = &snap
		for i := range in {
			in[i].Snap = snap // C2 step 6: the height check uses the segment Snap
		}
		intents = in
	}
	// Step 5.
	if restored != nil {
		var acts []consensus.Action
		n.core, acts = n.newCore(restored)
		for _, a := range acts {
			n.process(a)
		}
	} else {
		n.q = append(n.q, consensus.StartHeight{H: b + 1})
	}
	// Step 6: sign each loaded intent again, with no Persist.
	for _, i := range intents {
		if err := n.resign(i); err != nil {
			return n.refuseStart("restart step 6", err)
		}
	}
	if err := n.drain(); err != nil {
		return err
	}
	n.scheduleTick()
	n.d.Log.Info("restart done", "event", "restart_done", "node", n.cfg.Self, "height", b, "intents", len(intents))
	return nil
}

// resign is restart step 6 for one loaded intent: step 0 and the guard (rule
// 1), the same signature, the message to Q, and a proposal to the
// retransmission set. It sends nothing. The guard must pass the intent by rule
// 1 (step 4 loaded it); any other result is an error.
func (n *Node) resign(i wal.Intent) error {
	fresh, ok := n.guardIntent(i)
	if !ok {
		return errors.New("the guard refused a loaded intent")
	}
	if fresh {
		return errors.New("a loaded intent is not in the guard")
	}
	sig := n.d.Signer.Sign(i.SignBytes)
	body, _ := types.DecodeSignBytes(i.SignBytes) // checked by A-07
	if body.Proposal != nil {
		sp := types.SignedProposal{Proposal: *body.Proposal, Sig: sig}
		n.q = append(n.q, consensus.ProposalIn{Proposal: sp, Block: *i.ProposalBlock})
		if frame := n.encode(types.FrameProposal, types.ProposalMsg{ChainID: n.cfg.ChainID, Proposal: sp, Block: *i.ProposalBlock}); frame != nil {
			n.keepOwn(ownProposal{round: body.Proposal.Round, frame: frame})
		}
		return nil
	}
	n.q = append(n.q, consensus.VoteIn{Vote: types.SignedVote{Vote: *body.Vote, Sig: sig}})
	return nil
}

// checkIntents is the intent check of A-07 for the intents of segment h and its
// Snap. The disk is untrusted input (TB-3): a failure refuses the start.
func (n *Node) checkIntents(intents []wal.Intent, snap consensus.Snapshot, h types.Height) error {
	var last gkey
	for idx, i := range intents {
		body, err := types.DecodeSignBytes(i.SignBytes)
		if err != nil {
			return fmt.Errorf("intent %d: sign bytes do not decode: %w", idx, err)
		}
		k, _ := keyOf(i.SignBytes)
		var validator types.ValidatorIndex
		if body.Proposal != nil {
			validator = body.Proposal.Validator
		} else {
			validator = body.Vote.Validator
		}
		switch {
		case (body.Proposal != nil) != (i.ProposalBlock != nil):
			return fmt.Errorf("intent %d: the block flag does not fit the kind", idx)
		case k.h != h || i.H != h:
			return fmt.Errorf("intent %d: height %d, want %d", idx, k.h, h)
		case body.ChainID != n.cfg.ChainID:
			return fmt.Errorf("intent %d: chain ID %q is not the genesis chain ID", idx, body.ChainID)
		case validator != n.cfg.Self:
			return fmt.Errorf("intent %d: validator %d is not self", idx, validator)
		case body.Proposal != nil && i.ProposalBlock.Hash() != body.Proposal.Value:
			return fmt.Errorf("intent %d: hash of the proposal block is not the proposal value", idx)
		case body.Proposal != nil && i.ProposalBlock.Header.Height != h:
			return fmt.Errorf("intent %d: proposal block height %d, want %d", idx, i.ProposalBlock.Header.Height, h)
		case idx > 0 && !(last.r < k.r || (last.r == k.r && last.step < k.step)):
			return fmt.Errorf("intent %d: (R, step) does not increase", idx)
		}
		last = k
	}
	if snap.R < last.r || (snap.R == last.r && uint8(snap.Step) < last.step) {
		return fmt.Errorf("snapshot (R %d, step %d) is below the last intent (R %d, step %d)", snap.R, snap.Step, last.r, last.step)
	}
	return nil
}
