package sim

import "github.com/adverax/consensus/internal/types"

// blockHash is the hash of block h in the store of node i. It is a helper of the
// in-package tests (the sim itself uses hashOf, which returns the read error). A
// read error is a test bug here, so it panics.
func (s *sim) blockHash(i int, h types.Height) types.Hash {
	bh, err := s.hashOf(i, h)
	if err != nil {
		panic(err)
	}
	return bh
}
