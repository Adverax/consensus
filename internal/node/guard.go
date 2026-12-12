package node

import (
	"bytes"

	"github.com/adverax/consensus/internal/types"
	"github.com/adverax/consensus/internal/wal"
)

// The sign guard (contract C5 "Sign guard"). It keeps the sign bytes of the
// intents of the current height by (H, R, step) and the highest recorded
// (H, R, step). It does no I/O.

// gkey is (H, R, step); step is the C3 kind: 1 proposal, 2 prevote, 3
// precommit, which is the step order of C5.
type gkey struct {
	h    types.Height
	r    types.Round
	step uint8
}

func (a gkey) less(b gkey) bool {
	switch {
	case a.h != b.h:
		return a.h < b.h
	case a.r != b.r:
		return a.r < b.r
	}
	return a.step < b.step
}

// keyOf decodes the sign bytes (C3) of an intent.
func keyOf(signBytes []byte) (gkey, error) {
	body, err := types.DecodeSignBytes(signBytes)
	if err != nil {
		return gkey{}, err
	}
	if body.Proposal != nil {
		return gkey{body.Proposal.Height, body.Proposal.Round, uint8(types.KindProposal)}, nil
	}
	return gkey{body.Vote.Height, body.Vote.Round, uint8(body.Vote.Kind)}, nil
}

type verdict int

const (
	verdictNew      verdict = iota // pass: record and persist
	verdictKnown                   // rule 1: identical to a recorded intent; no second Persist
	verdictLower                   // rule 2: lower than the highest recorded (H, R, step)
	verdictConflict                // rule 3: same (H, R, step), different sign bytes
)

func (v verdict) String() string {
	switch v {
	case verdictNew:
		return "new"
	case verdictKnown:
		return "known"
	case verdictLower:
		return "lower than the highest recorded intent"
	}
	return "conflicts with the recorded intent of the same (H, R, step)"
}

type guard struct {
	recorded map[gkey][]byte
	highest  gkey
	any      bool
}

// check applies the C5 rules in order. A passed intent is recorded at once.
func (g *guard) check(k gkey, signBytes []byte) verdict {
	prev, seen := g.recorded[k]
	switch {
	case seen && bytes.Equal(prev, signBytes): // rule 1
		return verdictKnown
	case g.any && k.less(g.highest): // rule 2
		return verdictLower
	case seen: // rule 3
		return verdictConflict
	}
	g.record(k, signBytes)
	return verdictNew
}

func (g *guard) record(k gkey, signBytes []byte) {
	if g.recorded == nil {
		g.recorded = map[gkey][]byte{}
	}
	g.recorded[k] = bytes.Clone(signBytes)
	if !g.any || g.highest.less(k) {
		g.highest, g.any = k, true
	}
}

// load makes the intents of a segment the recorded state (restart step 4). The
// caller has checked them (A-07).
func (g *guard) load(intents []wal.Intent) {
	for _, i := range intents {
		k, _ := keyOf(i.SignBytes)
		g.record(k, i.SignBytes)
	}
}

// reset forgets the recorded intents: the height ended.
func (g *guard) reset() { *g = guard{} }
