package api

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/adverax/consensus/internal/evidence"
	"github.com/adverax/consensus/internal/types"
)

type fakeSource struct {
	st  Status
	err error
	ev  []evidence.Evidence
}

func (f fakeSource) Status(context.Context) (Status, error) { return f.st, f.err }

// Evidence is the method that api.Source got for GET /evidence (C-04 (a)).
func (f fakeSource) Evidence(context.Context) ([]evidence.Evidence, error) { return f.ev, f.err }

// SubmitTx and Query are the methods that api.Source got for POST /tx and
// GET /kv/{key} (client-api C-02); these tests do not call them.
func (f fakeSource) SubmitTx(context.Context, []byte) (types.Hash, error) { return types.Hash{}, f.err }
func (f fakeSource) Query(context.Context, []byte) ([]byte, bool, types.Height, error) {
	return nil, false, 0, f.err
}

// AC-12: GET /status returns 200 with exactly the four fields of C6.
func TestStatusFields(t *testing.T) {
	last, state := types.HashBytes([]byte("block")), types.HashBytes([]byte("state"))
	srv := httptest.NewServer(Handler(fakeSource{st: NewStatus(2, 7, last, state)}))
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/status")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d, want 200", resp.StatusCode)
	}
	var m map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
		t.Fatal(err)
	}
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if want := []string{"height", "last_block_hash", "state_hash", "validator_index"}; !reflect.DeepEqual(keys, want) {
		t.Fatalf("fields %v, want %v", keys, want)
	}
	if m["validator_index"] != 2.0 || m["height"] != 7.0 ||
		m["last_block_hash"] != hex.EncodeToString(last[:]) || m["state_hash"] != hex.EncodeToString(state[:]) {
		t.Fatalf("values %v", m)
	}
}

func TestStatusErrors(t *testing.T) {
	srv := httptest.NewServer(Handler(fakeSource{err: errors.New("down")}))
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/status")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusServiceUnavailable || !strings.HasPrefix(resp.Header.Get("Content-Type"), "application/problem+json") {
		t.Errorf("source error: %d %q", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	for _, c := range []struct{ method, path string }{{"POST", "/status"}, {"GET", "/other"}} {
		req, _ := http.NewRequest(c.method, srv.URL+c.path, nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusMethodNotAllowed && resp.StatusCode != http.StatusNotFound {
			t.Errorf("%s %s: %d", c.method, c.path, resp.StatusCode)
		}
	}
}

// T-18: the default host is the loopback address.
func TestDefaultHost(t *testing.T) {
	if DefaultHost != "127.0.0.1" {
		t.Fatalf("DefaultHost = %q", DefaultHost)
	}
}
