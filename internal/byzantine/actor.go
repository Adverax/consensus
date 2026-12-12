// Package byzantine holds the Byzantine actors of the sim and of the later
// cmd/byznode (byzantine-nodes R-02, A-03). An actor sits between a node that
// runs the product code and its node.Network port: it gets the frames that the
// node sends and gives frames to the real Network. It can drop, change, re-sign,
// split and add frames, with the key of its own validator.
//
// The package is deterministic (ADR-0002): no goroutine, no wall-clock time, no
// I/O, no global random source. Each choice that depends on a message (the
// groups of a split, the changed bit, the second block) is derived from the
// run seed and the identity of the message, so that each copy of one signed
// message (a retransmission) gets the same treatment.
//
// Common rule (A-03): only proposal and vote frames that the validator itself
// signed are changed. A relayed vote of another validator and the frames of
// other types pass unchanged, except under Silent, which drops each frame.
package byzantine

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/binary"
	"math/rand/v2"
	"slices"

	"github.com/adverax/consensus/internal/node"
	"github.com/adverax/consensus/internal/types"
)

// Behavior is a set of attack modes. They can be combined.
type Behavior uint32

// The attack modes of A-03.
const (
	// EquivocatingProposer: each own proposal gets a second valid block with
	// another hash; the honest validators get one or the other (see Split).
	EquivocatingProposer Behavior = 1 << iota
	// DoubleVote: each own prevote and precommit becomes a pair of votes of the
	// same (H, R, kind) for two different block hashes (see VoteDelivery).
	DoubleVote
	// Silent: each frame is dropped, also each Reply.
	Silent
	// BadSignature: each own proposal and vote frame has one bit of its
	// signature changed; at each send of an own vote frame, two more vote frames
	// with an invalid signature go to the same peers: one that claims the index
	// of an honest validator, and one with an index outside the set.
	BadSignature
	// SyncServer: each BlockResponse with a block is replaced (see SyncKind).
	SyncServer
	// InvalidProposal: each own proposal is replaced by a re-signed proposal of
	// a block that fails the application check (see InvalidKind).
	InvalidProposal
)

// Split says how EquivocatingProposer shares the two blocks among the peers.
type Split uint8

const (
	// SplitGroups (S-F1): the peers are split by seed into two non-empty groups,
	// one block for each group; one peer (X) gets both blocks.
	SplitGroups Split = iota
	// SplitToX (AC-04 (b)): the original block goes to X and the second block
	// to each other peer.
	SplitToX
)

// VoteDelivery says where the two votes of a DoubleVote pair go.
type VoteDelivery uint8

const (
	// VotesToAll (S-F2): both votes go to each peer.
	VotesToAll VoteDelivery = iota
	// VotesSplitToX (AC-04 (b)): the first vote goes to X and the second vote to
	// each other peer.
	VotesSplitToX
)

// SyncKind is the forged answer of a SyncServer (A-03, A-01 "answer kind").
type SyncKind uint8

const (
	// SyncMixedRound (kind 0, DRV-01): the block with a certificate of 2f+1
	// entries whose last entry is a precommit of the actor for another round.
	SyncMixedRound SyncKind = iota
	// SyncBodyMismatch (kind 1, R2-02): the stored certificate with a block whose
	// transaction list does not match its header TxsHash.
	SyncBodyMismatch
	// SyncNoAnswer (kind 2): each Reply is dropped.
	SyncNoAnswer
)

// InvalidKind is the change of an InvalidProposal.
type InvalidKind uint8

const (
	// InvalidBySeed: one of the two kinds below, chosen for each (H, R) by seed.
	InvalidBySeed InvalidKind = iota
	// InvalidStateHash: the block has a wrong StateHash.
	InvalidStateHash
	// InvalidTx: the block has one more transaction that is not in the kv-app
	// A-01 form (TxsHash made to match, StateHash of the original block).
	InvalidTx
)

// FarFutureOffset is the height distance of the far-future votes (T-09).
const FarFutureOffset types.Height = 1_000_000_000

// Config is the input of an actor.
type Config struct {
	ChainID    string
	Validators types.ValidatorSet
	Self       types.ValidatorIndex // the index of the Byzantine validator
	Key        ed25519.PrivateKey   // the key of Self
	// Rand is a seeded source. New takes one value from it; no other draw is
	// made, so that the choices depend on the seed and the message only.
	Rand *rand.Rand
	// StateHash is the read-only state hash of a block (the Execute of the node
	// application, C2 r16). EquivocatingProposer and InvalidProposal need it; an
	// error makes the actor pass the proposal unchanged.
	StateHash func(types.Block) (types.Hash, error)

	Behaviors    Behavior
	Split        Split
	VoteDelivery VoteDelivery
	SyncKind     SyncKind
	InvalidKind  InvalidKind
}

// FrameCounts counts frames by frame type. Index 0 is a frame with no valid type.
type FrameCounts [7]uint64

// Counts are the counts of A-05 that the sim reads. A count of "copies" has one
// unit for each recipient.
type Counts struct {
	Sent     FrameCounts // calls of the inner Network that the actor made (a Broadcast is one call)
	Dropped  FrameCounts // copies of the frames of the node that were not sent
	Changed  FrameCounts // copies sent whose bytes differ from the frame of the node
	Added    FrameCounts // extra frames sent
	Forged   uint64      // forged BlockResponse frames sent (SyncMixedRound, SyncBodyMismatch)
	Answered uint64      // Reply calls of the node that went to the inner Network (changed or not)
}

// Alteration is a block that the actor made in place of, or beside, an own block.
type Alteration struct {
	Height   types.Height
	Round    types.Round
	Original types.Hash // the hash of the block of the node
	Hash     types.Hash // the hash of the block that the actor made
	Kind     string     // "second", "state-hash" or "tx"
}

type altKey struct {
	h    types.Height
	r    types.Round
	orig types.Hash
	kind string
}

type altBlock struct {
	frame []byte
	hash  types.Hash
	ok    bool
}

type roundKey struct {
	h types.Height
	r types.Round
}

// Actor is a node.Network that wraps the real Network of a Byzantine validator.
type Actor struct {
	cfg   Config
	inner node.Network
	seed  uint64

	peers []types.ValidatorIndex // each index but Self, ascending
	perm  []types.ValidatorIndex // peers in the order of the seed; perm[0] is X
	aIsV  bool                   // SplitGroups: group A gets the original block

	alt    map[altKey]altBlock
	second map[roundKey]types.Hash // the hash of the second block of (H, R)
	log    []Alteration
	counts Counts
}

var _ node.Network = (*Actor)(nil)

// New makes the actor of cfg on the real Network inner.
func New(cfg Config, inner node.Network) *Actor {
	a := &Actor{cfg: cfg, inner: inner, seed: cfg.Rand.Uint64(),
		alt: map[altKey]altBlock{}, second: map[roundKey]types.Hash{}}
	for i := 0; i < cfg.Validators.N(); i++ {
		if types.ValidatorIndex(i) != cfg.Self {
			a.peers = append(a.peers, types.ValidatorIndex(i))
		}
	}
	a.perm = slices.Clone(a.peers)
	slices.SortStableFunc(a.perm, func(x, y types.ValidatorIndex) int {
		hx, hy := a.derive("perm", uint64(x)), a.derive("perm", uint64(y))
		return slices.Compare(hx[:], hy[:])
	})
	a.aIsV = a.pick(2, "flip") == 0
	return a
}

// X is the peer that gets both blocks (SplitGroups), or the original block and
// the first vote (SplitToX, VotesSplitToX). It is chosen by seed.
func (a *Actor) X() types.ValidatorIndex {
	if len(a.perm) == 0 {
		return a.cfg.Self
	}
	return a.perm[0]
}

// Counts returns a copy of the counts.
func (a *Actor) Counts() Counts { return a.counts }

// Alterations returns a copy of the list of blocks that the actor made, in the
// order of making.
func (a *Actor) Alterations() []Alteration { return slices.Clone(a.log) }

// derive is a hash of the seed, a tag and numbers: the source of each choice.
func (a *Actor) derive(tag string, parts ...uint64) [32]byte {
	b := append([]byte("byz|"), tag...)
	b = binary.BigEndian.AppendUint64(b, a.seed)
	for _, p := range parts {
		b = binary.BigEndian.AppendUint64(b, p)
	}
	return sha256.Sum256(b)
}

// pick is a value in 0..n-1 derived from the seed, a tag and numbers.
func (a *Actor) pick(n int, tag string, parts ...uint64) int {
	d := a.derive(tag, parts...)
	return int(binary.BigEndian.Uint64(d[:8]) % uint64(n))
}

func frameType(frame []byte) int {
	if len(frame) > 4 && frame[4] >= 1 && frame[4] <= 6 {
		return int(frame[4])
	}
	return 0
}

func (a *Actor) has(b Behavior) bool { return a.cfg.Behaviors&b != 0 }

// out is one frame for one peer.
type out struct {
	to      types.ValidatorIndex
	frame   []byte
	changed bool
	added   bool
}

// Send implements node.Network.
func (a *Actor) Send(to types.ValidatorIndex, frame []byte) {
	if a.has(Silent) {
		a.counts.Dropped[frameType(frame)]++
		return
	}
	if !slices.Contains(a.peers, to) {
		a.counts.Sent[frameType(frame)]++
		a.inner.Send(to, frame)
		return
	}
	outs := a.route(frame, []types.ValidatorIndex{to})
	if len(outs) == 0 {
		a.counts.Dropped[frameType(frame)]++
	}
	for _, o := range outs {
		a.emit(o)
	}
}

// Broadcast implements node.Network.
func (a *Actor) Broadcast(frame []byte) {
	outs := a.route(frame, a.peers)
	if a.unchangedForAll(outs) {
		a.counts.Sent[frameType(frame)]++
		a.inner.Broadcast(frame)
		return
	}
	for _, p := range a.peers {
		if !slices.ContainsFunc(outs, func(o out) bool { return o.to == p }) {
			a.counts.Dropped[frameType(frame)]++
		}
	}
	for _, o := range outs {
		a.emit(o)
	}
}

// unchangedForAll reports whether outs is the original frame once for each peer.
func (a *Actor) unchangedForAll(outs []out) bool {
	if len(outs) != len(a.peers) {
		return false
	}
	for i, o := range outs {
		if o.changed || o.added || o.to != a.peers[i] {
			return false
		}
	}
	return true
}

func (a *Actor) emit(o out) {
	t := frameType(o.frame)
	a.counts.Sent[t]++
	switch {
	case o.added:
		a.counts.Added[t]++
	case o.changed:
		a.counts.Changed[t]++
	}
	a.inner.Send(o.to, o.frame)
}

// Reply implements node.Network. A Reply is the answer to a BlockRequest.
func (a *Actor) Reply(conn node.ConnID, frame []byte) {
	t := frameType(frame)
	if a.has(Silent) || (a.has(SyncServer) && a.cfg.SyncKind == SyncNoAnswer) {
		a.counts.Dropped[t]++
		return
	}
	if a.has(SyncServer) {
		if nf, ok := a.forgeAnswer(frame); ok {
			a.counts.Sent[t]++
			a.counts.Changed[t]++
			a.counts.Forged++
			a.counts.Answered++
			a.inner.Reply(conn, nf)
			return
		}
	}
	a.counts.Sent[t]++
	a.counts.Answered++
	a.inner.Reply(conn, frame)
}

// route gives the frames for the peers in to, for one frame of the node. Each
// frame is for a peer once, unless the behavior sends two. An empty result for a
// peer means a drop.
func (a *Actor) route(frame []byte, to []types.ValidatorIndex) []out {
	if a.has(Silent) {
		return nil
	}
	typ, body, err := types.DecodeFrame(frame)
	if err != nil {
		return a.same(frame, to)
	}
	switch typ {
	case types.FrameProposal:
		m, err := types.DecodeProposal(body)
		if err != nil || m.ChainID != a.cfg.ChainID || m.Proposal.Proposal.Validator != a.cfg.Self {
			return a.same(frame, to)
		}
		return a.routeProposal(frame, m, to)
	case types.FrameVote:
		m, err := types.DecodeVote(body)
		if err != nil || m.ChainID != a.cfg.ChainID || m.Vote.Vote.Validator != a.cfg.Self {
			return a.same(frame, to)
		}
		return a.routeVote(frame, m, to)
	}
	return a.same(frame, to)
}

func (a *Actor) same(frame []byte, to []types.ValidatorIndex) []out {
	outs := make([]out, 0, len(to))
	for _, p := range to {
		outs = append(outs, out{to: p, frame: frame})
	}
	return outs
}
