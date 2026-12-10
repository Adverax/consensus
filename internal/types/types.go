// Package types holds the domain types of the consensus node and the
// canonical binary codecs of contracts C3 (sign bytes), C4 (wire frames) and
// C10 (block, commit, genesis hash). It imports only the standard library.
package types

import "crypto/sha256"

// Height is a block height. Valid heights start at 1.
type Height uint64

// Round is a consensus round. On the wire a round is a u32 in 0..MaxRound.
// The type is signed so that NoRound (-1) can mean "no round" in snapshots
// and in ValidRound.
type Round int32

// ValidatorIndex is the position of a validator in the validator set.
type ValidatorIndex uint16

// Hash is a SHA-256 digest.
type Hash [32]byte

// PublicKey is an ed25519 public key.
type PublicKey [32]byte

// Signature is an ed25519 signature.
type Signature [64]byte

const (
	// MaxRound is the largest round that the wire formats carry.
	MaxRound Round = 1<<31 - 1
	// NoRound means "no round" (ValidRound of a fresh proposal, an unset lock).
	NoRound Round = -1
	// MaxChainIDLen is the largest chain ID length in C3, C4 and C9.
	MaxChainIDLen = 64
)

// Kind is the kind of a signed message (C3).
type Kind uint8

// Kinds of signed messages.
const (
	KindProposal  Kind = 1
	KindPrevote   Kind = 2
	KindPrecommit Kind = 3
)

// Value is the block hash that a message names. A vote for nil has
// Present = false and a zero Hash.
type Value struct {
	Present bool
	Hash    Hash
}

// ValueOf returns the Value that names the block hash h.
func ValueOf(h Hash) Value { return Value{Present: true, Hash: h} }

// ValidatorSet lists the public keys of the validators in index order.
type ValidatorSet struct {
	Keys []PublicKey
}

// N is the number of validators.
func (vs ValidatorSet) N() int { return len(vs.Keys) }

// F is the number of faulty validators that the set tolerates (n = 3f+1).
func (vs ValidatorSet) F() int { return (len(vs.Keys) - 1) / 3 }

// Quorum is 2f+1.
func (vs ValidatorSet) Quorum() int { return 2*vs.F() + 1 }

// Key returns the key of validator i.
func (vs ValidatorSet) Key(i ValidatorIndex) (PublicKey, bool) {
	if int(i) >= len(vs.Keys) {
		return PublicKey{}, false
	}
	return vs.Keys[i], true
}

// Proposal is the signed content of a proposal message (C3, kind 1).
type Proposal struct {
	Height     Height
	Round      Round
	ValidRound Round // NoRound, or < Round
	Value      Hash  // a proposal always names a block
	Validator  ValidatorIndex
}

// Vote is the signed content of a prevote or a precommit (C3, kinds 2, 3).
type Vote struct {
	Kind      Kind
	Height    Height
	Round     Round
	Value     Value
	Validator ValidatorIndex
}

// SignedProposal is a Proposal with its signature. The block travels beside it.
type SignedProposal struct {
	Proposal Proposal
	Sig      Signature
}

// SignedVote is a Vote with its signature.
type SignedVote struct {
	Vote Vote
	Sig  Signature
}

// Header is the block header (C10).
type Header struct {
	ChainID        string
	Height         Height
	PrevHash       Hash
	TxsHash        Hash
	LastCommitHash Hash
	StateHash      Hash
}

// Block is a header, the transaction list and the commit of the previous block.
type Block struct {
	Header     Header
	Txs        [][]byte
	LastCommit Commit
}

// CommitSig is one precommit signature inside a Commit.
type CommitSig struct {
	Validator ValidatorIndex
	Sig       Signature
}

// Commit is a set of precommits of one round for one block hash (C10).
// At height 1 the LastCommit is the zero Commit (the empty encoding).
type Commit struct {
	Height    Height
	Round     Round
	BlockHash Hash
	Sigs      []CommitSig // strictly ascending Validator
}

// IsEmpty reports whether c is the empty commit that block 1 carries.
func (c Commit) IsEmpty() bool {
	return c.Height == 0 && c.Round == 0 && c.BlockHash == Hash{} && len(c.Sigs) == 0
}

// HashBytes returns the SHA-256 digest of b.
func HashBytes(b []byte) Hash { return sha256.Sum256(b) }
