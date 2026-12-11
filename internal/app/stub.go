// Package app holds the replicated application: the key-value application KV
// (task kv-app) and, for tests only, a stub with a fixed state hash.
package app

import "github.com/adverax/consensus/internal/types"

// Stub applies nothing and always has the same state hash. Tests use it; the
// product wiring uses KV (task kv-app R-09).
type Stub struct{}

// Apply accepts every block.
func (Stub) Apply(types.Block) error { return nil }

// StateHash is a fixed value.
func (Stub) StateHash() types.Hash { return types.HashBytes([]byte("consensus.app.stub")) }

// Execute accepts every block and gives the fixed hash.
func (s Stub) Execute(types.Block) (types.Hash, error) { return s.StateHash(), nil }

// Get has no keys.
func (Stub) Get([]byte) ([]byte, bool) { return nil, false }
