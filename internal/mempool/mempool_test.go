package mempool

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"slices"
	"testing"

	"github.com/adverax/consensus/internal/types"
)

func tx(i int) []byte { return []byte(fmt.Sprintf("tx-%05d", i)) }

func same(a, b [][]byte) bool { return slices.EqualFunc(a, b, bytes.Equal) }

func TestHashIsSHA256(t *testing.T) {
	if got := Hash([]byte("abc")); got != types.Hash(sha256.Sum256([]byte("abc"))) {
		t.Fatalf("Hash = %x", got)
	}
}

func TestAddOrderDedupeAndCopy(t *testing.T) {
	p := New()
	in := tx(1)
	if _, res := p.Add(in); res != Added {
		t.Fatalf("first Add = %v", res)
	}
	in[0] ^= 0xFF
	if _, res := p.Add(tx(2)); res != Added {
		t.Fatalf("second Add = %v", res)
	}
	if _, res := p.Add(tx(1)); res != Pending {
		t.Fatalf("a copy = %v, want Pending (the pool has its own copy of the bytes)", res)
	}
	if got := p.First(10); !same(got, [][]byte{tx(1), tx(2)}) || p.Len() != 2 || p.Bytes() != 2*len(tx(1)) {
		t.Fatalf("pool %q, len %d, bytes %d", got, p.Len(), p.Bytes())
	}
	if got := p.First(1); !same(got, [][]byte{tx(1)}) {
		t.Fatalf("First(1) = %q", got)
	}
	if got := New().First(5); len(got) != 0 {
		t.Fatalf("First of an empty pool = %q", got)
	}
}

func TestCountLimitHasNoEviction(t *testing.T) {
	p := New()
	for i := range MaxCount {
		if _, res := p.Add(tx(i)); res != Added {
			t.Fatalf("Add #%d = %v", i, res)
		}
	}
	if _, res := p.Add(tx(MaxCount)); res != Full {
		t.Fatalf("Add past the count limit = %v", res)
	}
	if _, res := p.Add(tx(7)); res != Pending {
		t.Fatalf("a pending copy in a full pool = %v, want Pending", res)
	}
	got := p.First(MaxCount + 1)
	if len(got) != MaxCount || !bytes.Equal(got[0], tx(0)) || !bytes.Equal(got[MaxCount-1], tx(MaxCount-1)) {
		t.Fatalf("pool changed: %d transactions", len(got))
	}
}

func TestByteLimit(t *testing.T) {
	p := New()
	big := func(i int) []byte { return append(bytes.Repeat([]byte{'x'}, 1095-8), fmt.Appendf(nil, "%08d", i)...) }
	n := 0
	for ; (n+1)*1095 <= MaxBytes; n++ {
		if _, res := p.Add(big(n)); res != Added {
			t.Fatalf("Add #%d = %v", n, res)
		}
	}
	if _, res := p.Add(big(n)); res != Full {
		t.Fatalf("Add past the byte limit = %v", res)
	}
	if _, res := p.Add([]byte("s")); res != Added { // 1 byte still fits: the limit is on the sum
		t.Fatalf("a small transaction under the limit = %v", res)
	}
	if p.Bytes() > MaxBytes {
		t.Fatalf("%d bytes", p.Bytes())
	}
}

// The pool fills to exactly MaxBytes (accepted), and one more byte is refused.
func TestByteLimitExactBoundary(t *testing.T) {
	p := New()
	const size = 1095
	n := 0
	for ; (n+1)*size <= MaxBytes; n++ {
		if _, res := p.Add(append(bytes.Repeat([]byte{'x'}, size-8), fmt.Appendf(nil, "%08d", n)...)); res != Added {
			t.Fatalf("Add #%d = %v", n, res)
		}
	}
	rest := MaxBytes - p.Bytes()
	if rest <= 1 || n+1 >= MaxCount {
		t.Fatalf("fixture: rest %d, count %d", rest, n)
	}
	if _, res := p.Add(bytes.Repeat([]byte{'y'}, rest)); res != Added || p.Bytes() != MaxBytes {
		t.Fatalf("exact fill: result %v, %d bytes, want Added and %d", res, p.Bytes(), MaxBytes)
	}
	if _, res := p.Add([]byte("z")); res != Full {
		t.Fatalf("1 byte over MaxBytes = %v, want Full", res)
	}
	if p.Bytes() != MaxBytes {
		t.Fatalf("%d bytes after the refusal", p.Bytes())
	}
}

func TestRemoveKeepsTheOrder(t *testing.T) {
	p := New()
	for i := range 6 {
		p.Add(tx(i))
	}
	p.Remove([][]byte{tx(4), tx(1), tx(99)})
	if got := p.First(10); !same(got, [][]byte{tx(0), tx(2), tx(3), tx(5)}) || p.Bytes() != 4*len(tx(0)) {
		t.Fatalf("pool %q, bytes %d", got, p.Bytes())
	}
	if _, res := p.Add(tx(1)); res != Added { // Remove does not fill the window
		t.Fatalf("Add after Remove = %v", res)
	}
}

// A-03: the window keeps the last WindowBlocks blocks, not more, not less.
func TestWindowBoundary(t *testing.T) {
	p := New()
	for i := 1; i <= WindowBlocks+1; i++ { // block i has the transaction tx(i)
		p.Commit([][]byte{tx(i)})
	}
	if _, res := p.Add(tx(1)); res != Added {
		t.Fatalf("a transaction of block 1 after %d blocks = %v, want Added (out of the window)", WindowBlocks+1, res)
	}
	if _, res := p.Add(tx(2)); res != Committed {
		t.Fatalf("a transaction of block 2 after %d blocks = %v, want Committed (the oldest block of the window)", WindowBlocks+1, res)
	}
	if _, res := p.Add(tx(WindowBlocks + 1)); res != Committed {
		t.Fatalf("a transaction of the last block = %v, want Committed", res)
	}
}

func TestCommitRemovesFromThePoolAndDedupesBeforeTheLimit(t *testing.T) {
	p := New()
	for i := range MaxCount {
		p.Add(tx(i))
	}
	p.Commit([][]byte{tx(3), tx(1), tx(MaxCount + 5)})
	if p.Len() != MaxCount-2 {
		t.Fatalf("pool has %d, want %d", p.Len(), MaxCount-2)
	}
	if _, res := p.Add(tx(MaxCount + 5)); res != Committed {
		t.Fatalf("a committed transaction that was never pending = %v", res)
	}
	if _, res := p.Add(tx(3)); res != Committed {
		t.Fatalf("a committed pending transaction = %v", res)
	}
}

// A block can have a transaction two times (a Byzantine proposer) or the window
// can have it in two blocks: it leaves the window with the last of them.
func TestWindowCountsRepeats(t *testing.T) {
	p := New()
	p.Commit([][]byte{tx(1), tx(1)})
	p.Commit([][]byte{tx(1)})
	for i := 0; i < WindowBlocks-1; i++ {
		p.Commit(nil)
	}
	// The first block is out now; the second one (with tx(1)) is the oldest of the window.
	if _, res := p.Add(tx(1)); res != Committed {
		t.Fatalf("tx(1) = %v, want Committed", res)
	}
	p.Commit(nil)
	if _, res := p.Add(tx(1)); res != Added {
		t.Fatalf("tx(1) after both blocks left = %v, want Added", res)
	}
}
