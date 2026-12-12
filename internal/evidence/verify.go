package evidence

import "github.com/adverax/consensus/internal/types"

// Result names the equivocation that a valid Evidence proves.
type Result struct {
	Validator types.ValidatorIndex
	Kind      types.Kind
	Height    types.Height
	Round     types.Round
}

// signed is the decoded identity of a message: the C3 fields that make the key.
type signed struct {
	chainID   string
	kind      types.Kind
	height    types.Height
	round     types.Round
	validator types.ValidatorIndex
}

func decodeKey(sb []byte) (signed, error) {
	body, err := types.DecodeSignBytes(sb)
	if err != nil {
		return signed{}, err
	}
	if p := body.Proposal; p != nil {
		return signed{body.ChainID, types.KindProposal, p.Height, p.Round, p.Validator}, nil
	}
	v := body.Vote
	return signed{body.ChainID, v.Kind, v.Height, v.Round, v.Validator}, nil
}

// Verify checks one Evidence without a node (C7, A-02). It runs the checks in
// the order sign-bytes, same-key, fields, chain, validator, equal, signature-a,
// signature-b and returns the first failure as a *CheckError (the checks size
// and json belong to Decode). chainID and vs are from the genesis.
func Verify(ev Evidence, chainID string, vs types.ValidatorSet) (Result, *CheckError) {
	a, err := decodeKey(ev.A.SignBytes)
	if err != nil {
		return Result{}, fail(CheckSignBytes, "a: %v", err)
	}
	b, err := decodeKey(ev.B.SignBytes)
	if err != nil {
		return Result{}, fail(CheckSignBytes, "b: %v", err)
	}
	if a != b {
		return Result{}, fail(CheckSameKey, "a and b differ in chain ID, kind, height, round or validator")
	}
	if a.chainID != ev.ChainID || a.validator != ev.Validator || a.kind != ev.Kind || a.height != ev.Height || a.round != ev.Round {
		return Result{}, fail(CheckFields, "the JSON fields differ from the signed fields")
	}
	if a.chainID != chainID {
		return Result{}, fail(CheckChain, "the chain ID is not the genesis chain ID")
	}
	pub, ok := vs.Key(a.validator)
	if !ok {
		return Result{}, fail(CheckValidator, "validator %d is not in the genesis", a.validator)
	}
	if !Conflict(ev.A.SignBytes, ev.B.SignBytes) {
		return Result{}, fail(CheckEqual, "the sign bytes of a and b are equal")
	}
	if !types.VerifySig(pub, ev.A.SignBytes, ev.A.Sig) {
		return Result{}, fail(CheckSignatureA, "")
	}
	if !types.VerifySig(pub, ev.B.SignBytes, ev.B.Sig) {
		return Result{}, fail(CheckSignatureB, "")
	}
	return Result{Validator: a.validator, Kind: a.kind, Height: a.height, Round: a.round}, nil
}
