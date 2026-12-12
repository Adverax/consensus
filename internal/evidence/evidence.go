// Package evidence detects equivocation and checks Evidence (contract C7).
//
// An equivocation is two messages of one validator for the same chain, height,
// round and kind (proposal, prevote or precommit) with valid signatures and
// different canonical C3 sign bytes. The Detector sees only messages that
// passed ingress steps 1 and 2 of C2 and keeps the sign bytes and the signature
// of the first one for each key. The package has no goroutine, no clock and no
// I/O (ADR-0002): the node owns the Detector and calls it on its own goroutine.
package evidence

import (
	"bytes"
	"slices"

	"github.com/adverax/consensus/internal/types"
)

// Message is one signed message as the Evidence keeps it: the full C3 sign
// bytes and the signature. The detector never keeps a proposal block.
type Message struct {
	SignBytes []byte
	Sig       types.Signature
}

// Evidence is the proof of one equivocation (C7). A is the message that the
// detector kept first, B the later conflicting one.
type Evidence struct {
	ChainID   string
	Validator types.ValidatorIndex
	Kind      types.Kind
	Height    types.Height
	Round     types.Round
	A, B      Message
}

// Clone returns a deep copy.
func (e Evidence) Clone() Evidence {
	e.A.SignBytes = slices.Clone(e.A.SignBytes)
	e.B.SignBytes = slices.Clone(e.B.SignBytes)
	return e
}

// Equal reports whether two Evidence values have the same content.
func (e Evidence) Equal(o Evidence) bool {
	return e.ChainID == o.ChainID && e.Validator == o.Validator && e.Kind == o.Kind &&
		e.Height == o.Height && e.Round == o.Round && e.A.equal(o.A) && e.B.equal(o.B)
}

func (m Message) equal(o Message) bool {
	return m.Sig == o.Sig && bytes.Equal(m.SignBytes, o.SignBytes)
}

// Conflict reports whether two messages of one (chain, validator, height,
// round, kind) are an equivocation: their canonical sign bytes differ (C7). The
// signature is not part of the comparison. The detector and the verifier use
// this one rule, so the detector never makes an Evidence that the verifier
// refuses for this reason.
func Conflict(a, b []byte) bool { return !bytes.Equal(a, b) }

// Observed is a message that passed C2 ingress steps 1 and 2.
type Observed struct {
	Validator types.ValidatorIndex
	Kind      types.Kind
	Height    types.Height
	Round     types.Round
	SignBytes []byte // the detector keeps this slice: the caller must not change it
	Sig       types.Signature
}

type key struct {
	validator types.ValidatorIndex
	height    types.Height
	round     types.Round
	kind      types.Kind
}

// Detector finds equivocations (C2 ingress steps 4 and 5, C7).
//
// State: for the current height h, one kept message per key and no round bound
// (the T-09 residual of the core). For h+1, one kept message per key and not
// more than m lowest rounds per validator, with the eviction rule of the h+1
// buffer of the node (A-03). When the height changes, the state below the new
// height is removed and the kept h+1 messages become the kept messages of the
// new height. The set of keys that have Evidence (marks) is never reduced:
// one Evidence per key for the life of the process (C7, R-02).
type Detector struct {
	chainID string
	m       int
	cur     types.Height // current height h; 0 before the first call
	kept    map[key]Message
	next    map[key]Message
	marks   map[key]struct{}
	list    []Evidence
}

// NewDetector makes a detector for one chain. m is M of C2 step 5.
func NewDetector(chainID string, m int) *Detector {
	return &Detector{chainID: chainID, m: m, kept: map[key]Message{}, next: map[key]Message{}, marks: map[key]struct{}{}}
}

// Advance sets the current height. A move to the next height keeps the h+1
// messages as the messages of the new height; any other move removes them. A
// call with a height that is not above the current one does nothing.
func (d *Detector) Advance(cur types.Height) {
	if cur <= d.cur {
		return
	}
	if cur == d.cur+1 {
		d.kept = d.next
	} else {
		d.kept = map[key]Message{}
	}
	d.next = map[key]Message{}
	d.cur = cur
}

// Observe gives one message to the detector. cur is the current height h of the
// node. A message of a height other than h and h+1 is ignored. It returns the
// new Evidence, if the message makes one.
func (d *Detector) Observe(cur types.Height, o Observed) (Evidence, bool) {
	d.Advance(cur)
	if cur != d.cur || (o.Height != cur && o.Height != cur+1) {
		return Evidence{}, false
	}
	k := key{o.Validator, o.Height, o.Round, o.Kind}
	if _, has := d.marks[k]; has {
		return Evidence{}, false
	}
	msg := Message{SignBytes: o.SignBytes, Sig: o.Sig}
	store := d.kept
	if o.Height == cur+1 {
		store = d.next
	}
	prev, ok := store[k]
	if !ok {
		if o.Height == cur+1 {
			d.keepBounded(k, msg)
		} else {
			store[k] = msg
		}
		return Evidence{}, false
	}
	if !Conflict(prev.SignBytes, msg.SignBytes) {
		return Evidence{}, false
	}
	ev := Evidence{ChainID: d.chainID, Validator: o.Validator, Kind: o.Kind, Height: o.Height, Round: o.Round, A: prev, B: msg}
	d.marks[k] = struct{}{}
	d.list = append(d.list, ev)
	return ev, true
}

// keepBounded keeps a message of height h+1 under the bound of the node buffer:
// not more than m lowest rounds per validator, and the highest round goes first.
func (d *Detector) keepBounded(k key, msg Message) {
	rounds := map[types.Round]bool{}
	for o := range d.next {
		if o.validator == k.validator {
			rounds[o.round] = true
		}
	}
	if !rounds[k.round] && len(rounds) >= d.m {
		var highest types.Round = -1
		for r := range rounds {
			highest = max(highest, r)
		}
		if k.round > highest {
			return // not among the m lowest rounds
		}
		for o := range d.next {
			if o.validator == k.validator && o.round == highest {
				delete(d.next, o)
			}
		}
	}
	d.next[k] = msg
}

// Len is the number of Evidence values made.
func (d *Detector) Len() int { return len(d.list) }

// List returns a deep copy of the Evidence in detection order.
func (d *Detector) List() []Evidence {
	out := make([]Evidence, len(d.list))
	for i, e := range d.list {
		out[i] = e.Clone()
	}
	return out
}

// Records is the number of kept messages of height h (a test hook).
func (d *Detector) Records(h types.Height) int { return d.RecordsOf(h, -1) }

// RecordsOf is the number of kept messages of height h of validator v, or of all
// validators if v is negative (a test hook).
func (d *Detector) RecordsOf(h types.Height, v int) int {
	n := 0
	for _, m := range []map[key]Message{d.kept, d.next} {
		for k := range m {
			if k.height == h && (v < 0 || int(k.validator) == v) {
				n++
			}
		}
	}
	return n
}
