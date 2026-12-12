package node

// RISK-19 measurement (block-sync goal §Verification, no threshold): the bytes
// and the allocations of types.DecodeBlockResponse for the largest permitted
// BlockResponse and for a 2 MiB BlockResponse with the most empty transactions.
// Run: go test -run TestRISK19 -v ./internal/node/

import (
	"bytes"
	"strings"
	"testing"

	"github.com/adverax/consensus/internal/types"
)

func measureDecode(t *testing.T, name string, body []byte) {
	t.Helper()
	if _, err := types.DecodeBlockResponse(body); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	res := testing.Benchmark(func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, err := types.DecodeBlockResponse(body); err != nil {
				b.Fatal(err)
			}
		}
	})
	t.Logf("RISK-19 %s: frame payload %d bytes, decode %d B/op (%.2fx), %d allocs/op", name, len(body)+1,
		res.AllocedBytesPerOp(), float64(res.AllocedBytesPerOp())/float64(len(body)+1), res.AllocsPerOp())
}

func TestRISK19_DecodeBlockResponseMemory(t *testing.T) {
	// The tcp-transport AC-01 (a) frame: 1000 transactions of 1095 bytes, two commits of 1000 entries.
	chainID := strings.Repeat("c", types.MaxChainIDLen)
	txs := make([][]byte, 1000)
	for i := range txs {
		txs[i] = bytes.Repeat([]byte{byte(i)}, 1095)
	}
	sigs := make([]types.CommitSig, 1000)
	for i := range sigs {
		sigs[i] = types.CommitSig{Validator: types.ValidatorIndex(i), Sig: types.Signature{byte(i)}}
	}
	blk := types.Block{Header: types.Header{ChainID: chainID, Height: 2}, Txs: txs,
		LastCommit: types.Commit{Height: 1, BlockHash: types.Hash{7}, Sigs: sigs}}
	body, err := types.BlockResponseMsg{Height: 2, Found: true, Block: blk, Commit: types.Commit{Height: 2, BlockHash: types.Hash{8}, Sigs: sigs}}.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if len(body)+1 != 1231324 {
		t.Fatalf("payload %d bytes, want 1231324 (tcp-transport AC-01 (a))", len(body)+1)
	}
	measureDecode(t, "largest permitted (1231324 bytes)", body)

	// The most empty transactions that fit into MaxFrameSize.
	mk := func(n int) []byte {
		b := types.Block{Header: types.Header{ChainID: "c", Height: 2}, Txs: make([][]byte, n),
			LastCommit: types.Commit{Height: 1, BlockHash: types.Hash{7}}}
		for i := range b.Txs {
			b.Txs[i] = []byte{}
		}
		body, err := types.BlockResponseMsg{Height: 2, Found: true, Block: b, Commit: types.Commit{Height: 2, BlockHash: types.Hash{8}}}.Encode()
		if err != nil {
			t.Fatal(err)
		}
		return body
	}
	n := (types.MaxFrameSize - len(mk(0))) / 4
	for 1+len(mk(n)) > types.MaxFrameSize {
		n--
	}
	if 1+len(mk(n+1)) <= types.MaxFrameSize {
		t.Fatalf("%d empty transactions are not the most that fit", n)
	}
	t.Logf("RISK-19 empty transactions in the 2 MiB response: %d", n)
	measureDecode(t, "2 MiB with the most empty transactions", mk(n))
}
