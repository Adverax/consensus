package node

import (
	"github.com/adverax/consensus/internal/consensus"
	"github.com/adverax/consensus/internal/types"
	"github.com/adverax/consensus/internal/wal"
)

// Test access for the external test package (wal-signguard tests use the sim
// disk, so they cannot be in package node: C11 import rule).

// Core is the core seam of the node.
type Core = core

// SetCore replaces the core that New made (a test double). Restart step 5 makes
// the core again with the core factory if a segment exists; WrapCore changes it.
func SetCore(n *Node, c Core) { n.core = c }

// PersistAndSign runs C2 action steps 0-3 for one intent. The node makes sign
// bytes with the C3 encoder, which the guard decoder accepts, so an action of the
// core cannot give sign bytes that do not decode; this hook gives the guard such
// an intent (the defensive refusal of step 0).
func PersistAndSign(n *Node, i wal.Intent) (types.Signature, bool) { return n.persistAndSign(i) }

// WrapCore replaces the core factory of restart step 5. wrap gets the restored
// snapshot (nil if there is none) and the default factory.
func WrapCore(n *Node, wrap func(restored *consensus.Snapshot, inner func(*consensus.Snapshot) (Core, []consensus.Action)) (Core, []consensus.Action)) {
	inner := n.newCore
	n.newCore = func(restored *consensus.Snapshot) (core, []consensus.Action) {
		return wrap(restored, inner)
	}
}
