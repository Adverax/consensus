package wal

import (
	"fmt"
	"io/fs"

	"github.com/adverax/consensus/internal/types"
)

// FileBlocks is the block store of contract C5 on the disk port: one file
// blocks/<H>.blk per block. The constructor reads nothing. The first call that
// needs the height checks the files 1..B once and keeps B and the hash of block
// B in memory; only Append changes them. The caller serializes all calls (C11).
type FileBlocks struct {
	d       Disk
	genesis types.Hash

	checked bool
	err     error // sticky result of the check
	height  types.Height
	last    types.Hash
}

// NewFileBlocks returns a block store on d. genesis is the hash of block 0. The
// directory blocks/ must exist (C11).
func NewFileBlocks(d Disk, genesis types.Hash) *FileBlocks {
	return &FileBlocks{d: d, genesis: genesis, last: genesis}
}

// check runs the C5 `Height()` rule one time: files 1..B are present and
// valid, and no file is above B. A name that is not canonical (A-08), an
// invalid file or a file above a gap gives an error.
func (s *FileBlocks) check() error {
	if s.checked {
		return s.err
	}
	s.checked = true
	s.err = s.scan()
	return s.err
}

func (s *FileBlocks) scan() error {
	hs, err := listHeights(s.d, blocksDir, blockExt)
	if err != nil {
		return err
	}
	var b types.Height
	last := s.genesis
	for b < types.Height(len(hs)) && hs[b] == b+1 {
		blk, _, err := s.read(b + 1)
		if err != nil {
			return err
		}
		b++
		last = blk.Hash()
	}
	if b != types.Height(len(hs)) {
		return fmt.Errorf("blocks: file %s above a gap after height %d", fileName(hs[b], blockExt), b)
	}
	s.height, s.last = b, last
	return nil
}

// read reads and validates the file of height h.
func (s *FileBlocks) read(h types.Height) (types.Block, types.Commit, error) {
	name := fileName(h, blockExt)
	data, err := s.d.ReadFile(blocksDir, name)
	if err != nil {
		return types.Block{}, types.Commit{}, err
	}
	hh, b, c, err := decodeBlockFile(data)
	if err == nil && hh != h {
		err = corrupt("header height %d", hh)
	}
	if err != nil {
		return types.Block{}, types.Commit{}, fmt.Errorf("%s: %w", name, err)
	}
	return b, c, nil
}

// Height is B, the last stored height (0 when empty).
func (s *FileBlocks) Height() (types.Height, error) {
	if err := s.check(); err != nil {
		return 0, err
	}
	return s.height, nil
}

// LastHash is the hash of block Height(), or the genesis hash at 0.
func (s *FileBlocks) LastHash() (types.Hash, error) {
	if err := s.check(); err != nil {
		return types.Hash{}, err
	}
	return s.last, nil
}

// Load returns the stored block and commit of height h. A height outside
// 1..Height() gives an error that wraps fs.ErrNotExist.
func (s *FileBlocks) Load(h types.Height) (types.Block, types.Commit, error) {
	if err := s.check(); err != nil {
		return types.Block{}, types.Commit{}, err
	}
	if h < 1 || h > s.height {
		return types.Block{}, types.Commit{}, fmt.Errorf("blocks: no block %d: %w", h, fs.ErrNotExist)
	}
	return s.read(h)
}

// Append writes block Height()+1 with its commit (C5 WriteAtomic). The block is
// durable when Append returns nil. An error leaves Height() and LastHash()
// unchanged; the caller stops the node.
func (s *FileBlocks) Append(b types.Block, c types.Commit) error {
	if err := s.check(); err != nil {
		return err
	}
	if b.Header.Height != s.height+1 {
		return fmt.Errorf("blocks: append of height %d after %d", b.Header.Height, s.height)
	}
	content, err := encodeBlockFile(b.Header.Height, b, c)
	if err != nil {
		return err
	}
	if err := writeAtomic(s.d, blocksDir, fileName(b.Header.Height, blockExt), content); err != nil {
		return err
	}
	s.height, s.last = b.Header.Height, b.Hash()
	return nil
}

// CleanTemps removes each *.tmp file of blocks/.
func (s *FileBlocks) CleanTemps() error { return cleanTemps(s.d, blocksDir) }

// SyncDir syncs the blocks/ directory (restart step 1).
func (s *FileBlocks) SyncDir() error { return syncDir(s.d, blocksDir) }
