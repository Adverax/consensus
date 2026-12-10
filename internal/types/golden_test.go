package types

import (
	"bufio"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"strings"
	"testing"
)

// The golden vectors freeze C3, C4 and C10 (C-01). A change of any byte layout
// makes TestGoldenVectors fail. Regenerate only with a new contract revision:
//
//	go test ./internal/types -run TestGoldenVectors -update
var update = flag.Bool("update", false, "rewrite testdata/vectors.txt")

const goldenPath = "testdata/vectors.txt"

type vector struct {
	name string
	data []byte
}

func goldenVectors(t testing.TB) []vector {
	vs := testSet(4)
	blockHash := Hash{0xAA, 0xBB}
	proposal := Proposal{Height: 5, Round: 2, ValidRound: 1, Value: blockHash, Validator: 1}
	prevote := Vote{Kind: KindPrevote, Height: 5, Round: 2, Value: ValueOf(blockHash), Validator: 2}
	prevoteNil := Vote{Kind: KindPrevote, Height: 5, Round: 2, Validator: 2}
	precommit := Vote{Kind: KindPrecommit, Height: 5, Round: 2, Value: ValueOf(blockHash), Validator: 3}

	var out []vector
	add := func(name string, b []byte, err error) {
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		out = append(out, vector{name, b})
	}
	for i := 0; i < 4; i++ {
		out = append(out, vector{fmt.Sprintf("pubkey_%d", i), vs.Keys[i][:]})
	}
	sbP, err := proposal.SignBytes(testChain)
	add("signbytes_proposal", sbP, err)
	sigP := Sign(testKey(1), sbP)
	out = append(out, vector{"signature_proposal", sigP[:]})
	sbV, err := prevote.SignBytes(testChain)
	add("signbytes_prevote", sbV, err)
	sbN, err := prevoteNil.SignBytes(testChain)
	add("signbytes_prevote_nil", sbN, err)
	sbC, err := precommit.SignBytes(testChain)
	add("signbytes_precommit", sbC, err)
	sigC := Sign(testKey(3), sbC)
	out = append(out, vector{"signature_precommit", sigC[:]})

	genesis, err := GenesisHash(testChain, vs)
	add("genesis_hash", append([]byte(nil), genesis[:]...), err)

	txs := [][]byte{[]byte("a"), []byte("bc")}
	block1 := Block{Header: Header{ChainID: testChain, Height: 1, PrevHash: genesis, TxsHash: TxsHash(txs), StateHash: Hash{0x51}}, Txs: txs}
	enc, err := block1.Encode()
	add("block1", enc, err)
	h1 := block1.Hash()
	out = append(out, vector{"block1_hash", h1[:]})
	th := TxsHash(txs)
	out = append(out, vector{"txs_hash", th[:]})

	// The commit for block 1: precommits of round 0 from validators 0, 2, 3.
	commit := Commit{Height: 1, Round: 0, BlockHash: h1,
		Sigs: []CommitSig{{Validator: 0}, {Validator: 2}, {Validator: 3}}}
	for i := range commit.Sigs {
		v := commit.Sigs[i].Validator
		sb, err := Vote{Kind: KindPrecommit, Height: 1, Round: 0, Value: ValueOf(h1), Validator: v}.SignBytes(testChain)
		if err != nil {
			t.Fatal(err)
		}
		commit.Sigs[i].Sig = Sign(testKey(int(v)), sb)
	}
	enc, err = commit.Encode()
	add("commit", enc, err)
	lch, err := commit.Hash()
	if err != nil {
		t.Fatal(err)
	}
	out = append(out, vector{"commit_hash", lch[:]})
	block2 := Block{Header: Header{ChainID: testChain, Height: 2, PrevHash: h1, TxsHash: TxsHash(nil), LastCommitHash: lch, StateHash: Hash{0x52}}, LastCommit: commit}
	enc, err = block2.Encode()
	add("block2", enc, err)
	h2 := block2.Hash()
	out = append(out, vector{"block2_hash", h2[:]})

	body, err := VoteMsg{ChainID: testChain, Vote: SignedVote{Vote: precommit, Sig: sigC}}.Encode()
	add("body_vote", body, err)
	frame, err := EncodeFrame(FrameVote, body)
	add("frame_vote", frame, err)
	body, err = Hello{ChainID: testChain, GenesisHash: genesis}.Encode()
	add("body_hello", body, err)
	frame, err = EncodeFrame(FrameHello, body)
	add("frame_hello", frame, err)
	body, err = ProposalMsg{ChainID: testChain, Proposal: SignedProposal{Proposal: proposal, Sig: sigP}, Block: block1}.Encode()
	add("body_proposal", body, err)
	frame, err = EncodeFrame(FrameProposal, body)
	add("frame_proposal", frame, err)

	// Contracts r14 body layouts (task message-validation). Appended only.
	body, err = TxMsg{Tx: []byte("abc")}.Encode()
	add("body_tx", body, err)
	body, err = BlockRequestMsg{Height: 7}.Encode()
	add("body_block_request", body, err)
	body, err = BlockResponseMsg{Height: 9}.Encode()
	add("body_block_response_notfound", body, err)
	body, err = BlockResponseMsg{Height: 1, Found: true, Block: block1, Commit: commit}.Encode()
	add("body_block_response_found", body, err)
	return out
}

func TestGoldenVectors(t *testing.T) {
	vecs := goldenVectors(t)
	if *update {
		var sb strings.Builder
		for _, v := range vecs {
			fmt.Fprintf(&sb, "%s %s\n", v.name, hex.EncodeToString(v.data))
		}
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(goldenPath, []byte(sb.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	f, err := os.Open(goldenPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	want := map[string]string{}
	var order []string
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		name, h, ok := strings.Cut(sc.Text(), " ")
		if !ok {
			t.Fatalf("bad line %q", sc.Text())
		}
		want[name] = h
		order = append(order, name)
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if len(order) != len(vecs) {
		t.Fatalf("golden file has %d vectors, code makes %d", len(order), len(vecs))
	}
	for i, v := range vecs {
		if order[i] != v.name {
			t.Fatalf("vector %d: file %q, code %q", i, order[i], v.name)
		}
		if got := hex.EncodeToString(v.data); got != want[v.name] {
			t.Errorf("%s changed:\n got  %s\n want %s", v.name, got, want[v.name])
		}
	}
}

// The r14 body vectors are derived by hand from the layout, not from the
// encoders: `u32 len | bytes`; `u64 height`; `u64 height | 0`;
// `u64 height | 1 | block | commit`.
func TestGoldenBodyLayoutsByHand(t *testing.T) {
	got := map[string]string{}
	for _, v := range goldenVectors(t) {
		got[v.name] = hex.EncodeToString(v.data)
	}
	want := map[string]string{
		"body_tx":                      "00000003" + "616263",
		"body_block_request":           "0000000000000007",
		"body_block_response_notfound": "0000000000000009" + "00",
		"body_block_response_found":    "0000000000000001" + "01" + got["block1"] + got["commit"],
	}
	for name, w := range want {
		if got[name] != w {
			t.Errorf("%s:\n got  %s\n want %s", name, got[name], w)
		}
	}
}

// Every golden message decodes and re-encodes to the same bytes.
func TestGoldenVectorsDecode(t *testing.T) {
	for _, v := range goldenVectors(t) {
		switch v.name {
		case "signbytes_proposal", "signbytes_prevote", "signbytes_prevote_nil", "signbytes_precommit":
			if _, err := DecodeSignBytes(v.data); err != nil {
				t.Errorf("%s: %v", v.name, err)
			}
		case "block1", "block2":
			b, err := DecodeBlock(v.data)
			if err != nil {
				t.Errorf("%s: %v", v.name, err)
				continue
			}
			if again, err := b.Encode(); err != nil || string(again) != string(v.data) {
				t.Errorf("%s: re-encode differs (%v)", v.name, err)
			}
		case "commit":
			if _, err := DecodeCommit(v.data); err != nil {
				t.Errorf("%s: %v", v.name, err)
			}
		case "body_tx":
			if _, err := DecodeTx(v.data); err != nil {
				t.Errorf("%s: %v", v.name, err)
			}
		case "body_block_request":
			if _, err := DecodeBlockRequest(v.data); err != nil {
				t.Errorf("%s: %v", v.name, err)
			}
		case "body_block_response_notfound", "body_block_response_found":
			m, err := DecodeBlockResponse(v.data)
			if err != nil {
				t.Errorf("%s: %v", v.name, err)
				continue
			}
			if again, err := m.Encode(); err != nil || string(again) != string(v.data) {
				t.Errorf("%s: re-encode differs (%v)", v.name, err)
			}
		case "frame_vote", "frame_hello", "frame_proposal":
			typ, body, err := DecodeFrame(v.data)
			if err != nil {
				t.Errorf("%s: %v", v.name, err)
				continue
			}
			switch typ {
			case FrameVote:
				_, err = DecodeVote(body)
			case FrameHello:
				_, err = DecodeHello(body)
			case FrameProposal:
				_, err = DecodeProposal(body)
			}
			if err != nil {
				t.Errorf("%s: %v", v.name, err)
			}
		}
	}
}
