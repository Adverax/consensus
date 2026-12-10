package types

import (
	"crypto/ed25519"
)

const signDomain = "consensus.sig.v1" // 16 bytes

// checkSign validates the fields of a C3 message. validRound is used for
// proposals only.
func checkSign(chainID string, kind Kind, h Height, r, validRound Round, val Value) error {
	if err := checkChainID(chainID); err != nil {
		return err
	}
	if kind < KindProposal || kind > KindPrecommit {
		return ErrKind
	}
	if h < 1 {
		return rangeErr("height")
	}
	if r < 0 || r > MaxRound {
		return rangeErr("round")
	}
	if !val.Present && val.Hash != (Hash{}) {
		return rangeErr("nil value with a hash")
	}
	if kind == KindProposal {
		if validRound < NoRound || validRound > MaxRound || validRound >= r {
			return rangeErr("valid round")
		}
		if !val.Present {
			return rangeErr("proposal without value")
		}
	}
	return nil
}

func appendSign(dst []byte, chainID string, kind Kind, h Height, r, validRound Round, val Value, idx ValidatorIndex) ([]byte, error) {
	if err := checkSign(chainID, kind, h, r, validRound, val); err != nil {
		return nil, err
	}
	dst = append(dst, signDomain...)
	dst = appendU16(dst, uint16(len(chainID)))
	dst = append(dst, chainID...)
	dst = append(dst, byte(kind))
	dst = appendU64(dst, uint64(h))
	dst = appendU32(dst, uint32(r))
	if kind == KindProposal {
		dst = appendU32(dst, uint32(validRound)) // i32, two's complement
	}
	if val.Present {
		dst = append(dst, 1)
		dst = append(dst, val.Hash[:]...)
	} else {
		dst = append(dst, 0)
	}
	return appendU16(dst, uint16(idx)), nil
}

// SignBody is a decoded C3 message: exactly one of Proposal and Vote is set.
type SignBody struct {
	ChainID  string
	Proposal *Proposal
	Vote     *Vote
}

// readSign reads one C3 message from r (the message is self-delimiting).
func readSign(r *reader) (SignBody, error) {
	r.domain(signDomain)
	chainID := r.chainID()
	kind := Kind(r.u8())
	h := Height(r.u64())
	round := Round(int32(r.u32()))
	validRound := NoRound
	if kind == KindProposal {
		validRound = Round(int32(r.u32()))
	}
	var val Value
	switch flag := r.u8(); flag {
	case 0:
	case 1:
		val = ValueOf(r.hash())
	default:
		r.fail(ErrFlag)
	}
	idx := ValidatorIndex(r.u16())
	if r.err != nil {
		return SignBody{}, r.err
	}
	// round was read as u32: a value above MaxRound is negative as an int32.
	if err := checkSign(chainID, kind, h, round, validRound, val); err != nil {
		return SignBody{}, err
	}
	body := SignBody{ChainID: chainID}
	if kind == KindProposal {
		body.Proposal = &Proposal{Height: h, Round: round, ValidRound: validRound, Value: val.Hash, Validator: idx}
	} else {
		body.Vote = &Vote{Kind: kind, Height: h, Round: round, Value: val, Validator: idx}
	}
	return body, nil
}

// DecodeSignBytes decodes C3 sign bytes strictly. It rejects trailing bytes,
// flags other than 0 or 1, unknown kinds and values out of range. It does not
// know the validator set, so it cannot check "validator index < n".
func DecodeSignBytes(b []byte) (SignBody, error) {
	r := &reader{b: b}
	body, err := readSign(r)
	if err != nil {
		return SignBody{}, err
	}
	if err := r.end(); err != nil {
		return SignBody{}, err
	}
	return body, nil
}

// SignBytes returns the C3 sign bytes of p.
func (p Proposal) SignBytes(chainID string) ([]byte, error) {
	return appendSign(nil, chainID, KindProposal, p.Height, p.Round, p.ValidRound, ValueOf(p.Value), p.Validator)
}

// SignBytes returns the C3 sign bytes of v. The kind must be a vote kind.
func (v Vote) SignBytes(chainID string) ([]byte, error) {
	if v.Kind != KindPrevote && v.Kind != KindPrecommit {
		return nil, ErrKind
	}
	return appendSign(nil, chainID, v.Kind, v.Height, v.Round, NoRound, v.Value, v.Validator)
}

// Sign signs the sign bytes with key (ed25519, deterministic).
func Sign(key ed25519.PrivateKey, signBytes []byte) Signature {
	var s Signature
	copy(s[:], ed25519.Sign(key, signBytes))
	return s
}

// VerifySig verifies sig over signBytes with pub.
func VerifySig(pub PublicKey, signBytes []byte, sig Signature) bool {
	return ed25519.Verify(pub[:], signBytes, sig[:])
}

// SignProposal builds a SignedProposal.
func SignProposal(key ed25519.PrivateKey, chainID string, p Proposal) (SignedProposal, error) {
	sb, err := p.SignBytes(chainID)
	if err != nil {
		return SignedProposal{}, err
	}
	return SignedProposal{Proposal: p, Sig: Sign(key, sb)}, nil
}

// SignVote builds a SignedVote.
func SignVote(key ed25519.PrivateKey, chainID string, v Vote) (SignedVote, error) {
	sb, err := v.SignBytes(chainID)
	if err != nil {
		return SignedVote{}, err
	}
	return SignedVote{Vote: v, Sig: Sign(key, sb)}, nil
}

// Verify reports whether the signature is valid for the validator named in
// the proposal. It is false for an index outside the set.
func (sp SignedProposal) Verify(chainID string, vs ValidatorSet) bool {
	pub, ok := vs.Key(sp.Proposal.Validator)
	if !ok {
		return false
	}
	sb, err := sp.Proposal.SignBytes(chainID)
	return err == nil && VerifySig(pub, sb, sp.Sig)
}

// Verify reports whether the signature is valid for the validator named in
// the vote. It is false for an index outside the set.
func (sv SignedVote) Verify(chainID string, vs ValidatorSet) bool {
	pub, ok := vs.Key(sv.Vote.Validator)
	if !ok {
		return false
	}
	sb, err := sv.Vote.SignBytes(chainID)
	return err == nil && VerifySig(pub, sb, sv.Sig)
}
