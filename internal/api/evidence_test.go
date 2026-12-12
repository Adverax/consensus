package api

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/adverax/consensus/internal/evidence"
	"github.com/adverax/consensus/internal/types"
)

const apiChain = "api-chain"

func apiKey(i int) ed25519.PrivateKey {
	return ed25519.NewKeyFromSeed(bytes.Repeat([]byte{byte(i + 1)}, ed25519.SeedSize))
}

func signedVote(t *testing.T, kind types.Kind, h types.Height, r types.Round, v string) evidence.Message {
	t.Helper()
	sv, err := types.SignVote(apiKey(2), apiChain, types.Vote{Kind: kind, Height: h, Round: r, Value: types.ValueOf(types.HashBytes([]byte(v))), Validator: 2})
	if err != nil {
		t.Fatal(err)
	}
	sb, err := sv.Vote.SignBytes(apiChain)
	if err != nil {
		t.Fatal(err)
	}
	return evidence.Message{SignBytes: sb, Sig: sv.Sig}
}

func signedProposal(t *testing.T, h types.Height, r, vr types.Round, v string) evidence.Message {
	t.Helper()
	sp, err := types.SignProposal(apiKey(2), apiChain, types.Proposal{Height: h, Round: r, ValidRound: vr, Value: types.HashBytes([]byte(v)), Validator: 2})
	if err != nil {
		t.Fatal(err)
	}
	sb, err := sp.Proposal.SignBytes(apiChain)
	if err != nil {
		t.Fatal(err)
	}
	return evidence.Message{SignBytes: sb, Sig: sp.Sig}
}

func getEvidence(t *testing.T, src Source) (*http.Response, string) {
	t.Helper()
	srv := httptest.NewServer(Handler(src))
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/evidence")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp, string(body)
}

// AC-06 (a) (R-03; C6): no Evidence gives 200, application/json and [].
func TestEV_AC06a_EmptyList(t *testing.T) {
	for name, list := range map[string][]evidence.Evidence{"nil": nil, "empty": {}} {
		resp, body := getEvidence(t, fakeSource{ev: list})
		if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "application/json" {
			t.Errorf("%s: %d %q", name, resp.StatusCode, resp.Header.Get("Content-Type"))
		}
		if strings.TrimRight(body, " \t\r\n") != "[]" {
			t.Errorf("%s: body %q, want []", name, body)
		}
	}
}

// AC-06 (b): two Evidence objects, in source order, each in the A-01 form; the
// decode of each object gives the source Evidence.
func TestEV_AC06b_TwoObjectsInSourceOrder(t *testing.T) {
	a1, b1 := signedVote(t, types.KindPrevote, 5, 1, "x"), signedVote(t, types.KindPrevote, 5, 1, "y")
	a2, b2 := signedProposal(t, 6, 2, types.NoRound, "x"), signedProposal(t, 6, 2, 0, "x")
	list := []evidence.Evidence{
		{ChainID: apiChain, Validator: 2, Kind: types.KindPrevote, Height: 5, Round: 1, A: a1, B: b1},
		{ChainID: apiChain, Validator: 2, Kind: types.KindProposal, Height: 6, Round: 2, A: a2, B: b2},
	}
	resp, body := getEvidence(t, fakeSource{ev: list})
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("%d %q", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	var raw []json.RawMessage
	if err := json.Unmarshal([]byte(body), &raw); err != nil || len(raw) != 2 {
		t.Fatalf("body %q: %v", body, err)
	}
	obj := func(m evidence.Message) map[string]any {
		return map[string]any{"sign_bytes_hex": hex.EncodeToString(m.SignBytes), "signature_hex": hex.EncodeToString(m.Sig[:])}
	}
	want := []map[string]any{
		{"chain_id": apiChain, "validator_index": 2.0, "kind": "prevote", "height": 5.0, "round": 1.0, "a": obj(a1), "b": obj(b1)},
		{"chain_id": apiChain, "validator_index": 2.0, "kind": "proposal", "height": 6.0, "round": 2.0, "a": obj(a2), "b": obj(b2)},
	}
	for i, r := range raw {
		var got map[string]any
		if err := json.Unmarshal(r, &got); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want[i]) {
			t.Errorf("object %d: %v, want %v", i, got, want[i])
		}
		dec, err := evidence.Decode(r)
		if err != nil || !dec.Equal(list[i]) {
			t.Errorf("object %d: decode %v %v", i, dec, err)
		}
	}
}

func TestEV_AC06_SourceErrorGivesProblem(t *testing.T) {
	resp, _ := getEvidence(t, fakeSource{err: errors.New("down")})
	if resp.StatusCode != http.StatusServiceUnavailable || !strings.HasPrefix(resp.Header.Get("Content-Type"), "application/problem+json") {
		t.Errorf("%d %q", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
}
