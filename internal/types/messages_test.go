package types

import (
	"bytes"
	"math/rand/v2"
	"reflect"
	"runtime"
	"testing"
)

// AC-01: round trip and canonical form of the Tx, BlockRequest and BlockResponse
// bodies (contracts r14, "Body layouts").
func TestMessageBodiesRoundTripAndCanonical(t *testing.T) {
	check(t, func(r *rand.Rand) bool {
		tx := TxMsg{Tx: genBytes(r, 1+r.IntN(40))}
		br := BlockRequestMsg{Height: Height(r.Uint64())}
		h := genHeight(r)
		blk := genBlock(r)
		blk.Header.Height = h
		blk.LastCommit = Commit{}
		if h > 1 {
			blk.LastCommit = genCommit(r, h-1)
		}
		found := BlockResponseMsg{Height: h, Found: true, Block: blk, Commit: genCommit(r, h)}
		notFound := BlockResponseMsg{Height: Height(r.Uint64())}

		type pair struct {
			msg    any
			encode func() ([]byte, error)
			decode func([]byte) (any, error)
		}
		pairs := []pair{
			{tx, tx.Encode, func(b []byte) (any, error) { return DecodeTx(b) }},
			{br, br.Encode, func(b []byte) (any, error) { return DecodeBlockRequest(b) }},
			{found, found.Encode, func(b []byte) (any, error) { return DecodeBlockResponse(b) }},
			{notFound, notFound.Encode, func(b []byte) (any, error) { return DecodeBlockResponse(b) }},
		}
		reencode := func(m any) ([]byte, error) {
			switch m := m.(type) {
			case TxMsg:
				return m.Encode()
			case BlockRequestMsg:
				return m.Encode()
			default:
				return m.(BlockResponseMsg).Encode()
			}
		}
		for i, p := range pairs {
			body, err := p.encode()
			if err != nil {
				t.Logf("pair %d encode: %v", i, err)
				return false
			}
			dec, err := p.decode(body)
			if err != nil || !reflect.DeepEqual(dec, p.msg) {
				t.Logf("pair %d round trip: %v", i, err)
				return false
			}
			// Each byte string that decodes encodes again to itself.
			for k := 0; k < 8; k++ {
				mut := mutate(r, body)
				d, err := p.decode(mut)
				if err != nil {
					continue
				}
				if again, err := reencode(d); err != nil || !bytes.Equal(again, mut) {
					t.Logf("pair %d non-canonical body: %x", i, mut)
					return false
				}
			}
		}
		return true
	})
}

func responseBody(h Height, found byte, parts ...[]byte) []byte {
	b := append(appendU64(nil, uint64(h)), found)
	for _, p := range parts {
		b = append(b, p...)
	}
	return b
}

// AC-02: the decoders reject each other form with an error, without a panic.
func TestMessageBodiesReject(t *testing.T) {
	blk := func(h Height) []byte {
		b := Block{Header: Header{ChainID: testChain, Height: h}}
		if h > 1 {
			b.LastCommit = Commit{Height: h - 1, BlockHash: Hash{1}}
		}
		return mustBytes(t, mustSignBytes(b.Encode()), nil)
	}
	com := func(h Height) []byte {
		return mustBytes(t, mustSignBytes(Commit{Height: h, BlockHash: Hash{2}}.Encode()), nil)
	}
	ok := responseBody(2, 1, blk(2), com(2))
	if _, err := DecodeBlockResponse(ok); err != nil {
		t.Fatalf("control response: %v", err)
	}
	if _, err := DecodeTx(append(be32(2), 1, 2)); err != nil {
		t.Fatalf("control tx: %v", err)
	}

	type tc struct {
		name   string
		decode func() error
	}
	tx := func(b []byte) func() error { return func() error { _, err := DecodeTx(b); return err } }
	req := func(b []byte) func() error { return func() error { _, err := DecodeBlockRequest(b); return err } }
	resp := func(b []byte) func() error { return func() error { _, err := DecodeBlockResponse(b); return err } }
	cases := []tc{
		{"tx empty body", tx(nil)},
		{"tx 3 bytes", tx([]byte{0, 0, 1})},
		{"tx len 0", tx(be32(0))},
		{"tx len 0 with a byte", tx(append(be32(0), 7))},
		{"tx len above body", tx(append(be32(3), 1, 2))},
		{"tx len below body", tx(append(be32(1), 1, 2))},
		{"tx len 2^32-1, 5 bytes", tx(append(be32(0xFFFFFFFF), 1))},
		{"request 0 bytes", req(nil)},
		{"request 7 bytes", req(make([]byte, 7))},
		{"request 9 bytes", req(make([]byte, 9))},
		{"request 16 bytes", req(make([]byte, 16))},
		{"response empty", resp(nil)},
		{"response no found byte", resp(make([]byte, 8))},
		{"response found 2", resp(responseBody(2, 2))},
		{"response found 255", resp(responseBody(2, 255, blk(2), com(2)))},
		{"response found 0 with a trailing byte", resp(responseBody(2, 0, []byte{0}))},
		{"response found 0 with a block", resp(responseBody(2, 0, blk(2), com(2)))},
		{"response found 1 without block", resp(responseBody(2, 1))},
		{"response found 1 block height differs", resp(responseBody(2, 1, blk(3), com(2)))},
		{"response found 1 commit height differs", resp(responseBody(2, 1, blk(2), com(3)))},
		{"response found 1 height 0 in response", resp(responseBody(0, 1, blk(2), com(2)))},
		{"response found 1 truncated block", resp(responseBody(2, 1, blk(2)[:20]))},
		{"response found 1 no commit", resp(responseBody(2, 1, blk(2)))},
		{"response found 1 truncated commit", resp(responseBody(2, 1, blk(2), com(2)[:len(com(2))-1]))},
		{"response found 1 byte after commit", resp(responseBody(2, 1, blk(2), com(2), []byte{0}))},
	}
	for _, c := range cases {
		func() {
			defer func() {
				if p := recover(); p != nil {
					t.Errorf("%s: panic %v", c.name, p)
				}
			}()
			if err := c.decode(); err == nil {
				t.Errorf("%s: decoded without error", c.name)
			}
		}()
	}
}

// T-08: the Tx length prefix does not drive an allocation. A 5-byte body with
// len = 2^32-1 allocates less than 1 KiB per call.
func TestDecodeTxNoAllocationFromLengthPrefix(t *testing.T) {
	body := append(be32(0xFFFFFFFF), 1)
	const calls = 1000
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for i := 0; i < calls; i++ {
		if _, err := DecodeTx(body); err == nil {
			t.Fatal("decoded")
		}
	}
	runtime.ReadMemStats(&after)
	if per := (after.TotalAlloc - before.TotalAlloc) / calls; per >= 1024 {
		t.Errorf("%d bytes allocated per call, want < 1024", per)
	}
}
