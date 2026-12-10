package types

import (
	"fmt"
)

const (
	blockDomain   = "consensus.blk.v1" // 16 bytes
	genesisDomain = "consensus.gen.v1" // 16 bytes
)

// appendHeader appends the C10 header encoding. The chain ID is any u16-length
// string: the range 1..64 is a matter for Valid (chain ID = genesis chain ID).
func appendHeader(dst []byte, h Header) ([]byte, error) {
	if len(h.ChainID) > 0xFFFF {
		return nil, rangeErr("header chain id length")
	}
	dst = append(dst, blockDomain...)
	dst = appendU16(dst, uint16(len(h.ChainID)))
	dst = append(dst, h.ChainID...)
	dst = appendU64(dst, uint64(h.Height))
	dst = append(dst, h.PrevHash[:]...)
	dst = append(dst, h.TxsHash[:]...)
	dst = append(dst, h.LastCommitHash[:]...)
	return append(dst, h.StateHash[:]...), nil
}

// Hash is the block hash: SHA-256 of the header encoding. It panics if the
// chain ID is longer than 65535 bytes: a decoded header never is.
func (b Block) Hash() Hash {
	enc, err := appendHeader(nil, b.Header)
	if err != nil {
		panic(fmt.Sprintf("types: block hash of an unencodable header: %v", err))
	}
	return HashBytes(enc)
}

func appendTxs(dst []byte, txs [][]byte) []byte {
	dst = appendU32(dst, uint32(len(txs)))
	for _, tx := range txs {
		dst = appendU32(dst, uint32(len(tx)))
		dst = append(dst, tx...)
	}
	return dst
}

// TxsHash is the C10 TxsHash: SHA-256 of the transaction list encoding.
func TxsHash(txs [][]byte) Hash { return HashBytes(appendTxs(nil, txs)) }

func appendCommit(dst []byte, c Commit) ([]byte, error) {
	if c.Round < 0 || c.Round > MaxRound {
		return nil, rangeErr("commit round")
	}
	if len(c.Sigs) > 0xFFFF {
		return nil, rangeErr("commit entry count")
	}
	dst = appendU64(dst, uint64(c.Height))
	dst = appendU32(dst, uint32(c.Round))
	dst = append(dst, c.BlockHash[:]...)
	dst = appendU16(dst, uint16(len(c.Sigs)))
	for i, s := range c.Sigs {
		if i > 0 && s.Validator <= c.Sigs[i-1].Validator {
			return nil, rangeErr("commit entries not strictly ascending")
		}
		dst = appendU16(dst, uint16(s.Validator))
		dst = append(dst, s.Sig[:]...)
	}
	return dst, nil
}

// Encode returns the C10 commit encoding.
func (c Commit) Encode() ([]byte, error) { return appendCommit(nil, c) }

// Hash is SHA-256 of the commit encoding (the LastCommitHash of the next
// block, except at height 1; see C10).
func (c Commit) Hash() (Hash, error) {
	enc, err := appendCommit(nil, c)
	if err != nil {
		return Hash{}, err
	}
	return HashBytes(enc), nil
}

// readCommit reads a commit. Structural checks only: round range and strictly
// ascending indexes. The caller decides which heights are permitted.
func readCommit(r *reader) Commit {
	var c Commit
	c.Height = Height(r.u64())
	c.Round = Round(int32(r.u32()))
	c.BlockHash = r.hash()
	n := int(r.u16())
	if r.err != nil {
		return Commit{}
	}
	if c.Round < 0 {
		r.fail(rangeErr("commit round"))
		return Commit{}
	}
	if len(r.b) < n*(2+len(Signature{})) { // check before allocation
		r.fail(ErrTruncated)
		return Commit{}
	}
	if n > 0 {
		c.Sigs = make([]CommitSig, n)
	}
	for i := range c.Sigs {
		c.Sigs[i].Validator = ValidatorIndex(r.u16())
		c.Sigs[i].Sig = r.sig()
		if i > 0 && c.Sigs[i].Validator <= c.Sigs[i-1].Validator {
			r.fail(rangeErr("commit entries not strictly ascending"))
			return Commit{}
		}
	}
	return c
}

// DecodeCommit decodes a commit strictly. Height 0 is rejected: it is only the
// LastCommit of block 1, which DecodeBlock handles.
func DecodeCommit(b []byte) (Commit, error) {
	r := &reader{b: b}
	c := readCommit(r)
	if err := r.end(); err != nil {
		return Commit{}, err
	}
	if c.Height == 0 {
		return Commit{}, rangeErr("commit height")
	}
	return c, nil
}

// checkLastCommit applies the structural height rules of C10: block heights
// start at 1; the LastCommit of block 1 is the empty encoding, and commit
// height 0 is accepted nowhere else.
func checkLastCommit(h Height, c Commit) error {
	switch {
	case h < 1:
		return rangeErr("block height")
	case h == 1 && !c.IsEmpty():
		return rangeErr("last commit of block 1 is not empty")
	case h > 1 && c.Height == 0:
		return rangeErr("last commit height")
	}
	return nil
}

// Encode returns the C10 block encoding: header, transaction list, LastCommit.
// It does not check that the hashes in the header match the body (Valid does).
func (b Block) Encode() ([]byte, error) { return b.appendTo(nil) }

func (b Block) appendTo(dst []byte) ([]byte, error) {
	dst, err := appendHeader(dst, b.Header)
	if err != nil {
		return nil, err
	}
	dst = appendTxs(dst, b.Txs)
	if err := checkLastCommit(b.Header.Height, b.LastCommit); err != nil {
		return nil, err
	}
	return appendCommit(dst, b.LastCommit)
}

func readBlock(r *reader) Block {
	var b Block
	r.domain(blockDomain)
	n := int(r.u16())
	b.Header.ChainID = string(r.take(n))
	b.Header.Height = Height(r.u64())
	b.Header.PrevHash = r.hash()
	b.Header.TxsHash = r.hash()
	b.Header.LastCommitHash = r.hash()
	b.Header.StateHash = r.hash()
	count := int(r.u32())
	if r.err != nil {
		return Block{}
	}
	if count > len(r.b)/4 { // each transaction needs at least its u32 length
		r.fail(ErrTruncated)
		return Block{}
	}
	if count > 0 {
		b.Txs = make([][]byte, count)
	}
	for i := range b.Txs {
		l := int(r.u32())
		s := r.take(l)
		if r.err != nil {
			return Block{}
		}
		b.Txs[i] = append([]byte{}, s...)
	}
	b.LastCommit = readCommit(r)
	if r.err != nil {
		return Block{}
	}
	if err := checkLastCommit(b.Header.Height, b.LastCommit); err != nil {
		r.fail(err)
		return Block{}
	}
	return b
}

// DecodeBlock decodes a block strictly (structure only: hashes, signatures and
// chain rules belong to Valid and VerifyCommit).
func DecodeBlock(b []byte) (Block, error) {
	r := &reader{b: b}
	blk := readBlock(r)
	if err := r.end(); err != nil {
		return Block{}, err
	}
	return blk, nil
}

// GenesisHash is SHA-256 of `consensus.gen.v1 | chainID | u16 n | (u16 index,
// 32-byte key) for each validator in index order` (C10).
func GenesisHash(chainID string, vs ValidatorSet) (Hash, error) {
	if err := checkChainID(chainID); err != nil {
		return Hash{}, err
	}
	if len(vs.Keys) < 1 || len(vs.Keys) > 0xFFFF {
		return Hash{}, rangeErr("validator count")
	}
	enc := append([]byte(nil), genesisDomain...)
	enc = appendU16(enc, uint16(len(chainID)))
	enc = append(enc, chainID...)
	enc = appendU16(enc, uint16(len(vs.Keys)))
	for i, k := range vs.Keys {
		enc = appendU16(enc, uint16(i))
		enc = append(enc, k[:]...)
	}
	return HashBytes(enc), nil
}
