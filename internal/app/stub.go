// Package app holds the replicated application. The walking skeleton has a stub
// with a fixed state hash; the kv-app task replaces it.
package app

import "github.com/adverax/consensus/internal/types"

// Stub applies nothing and always has the same state hash (task constraint C-03).
type Stub struct{}

// Apply accepts every block.
func (Stub) Apply(types.Block) error { return nil }

// StateHash is a fixed value.
func (Stub) StateHash() types.Hash { return types.HashBytes([]byte("consensus.app.stub")) }
