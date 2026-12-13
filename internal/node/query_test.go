package node

// Test of task client-api for the node: AC-08 (Query). The transactions are
// written with kvSet (A-01 layout); the expected state hash comes from kvRef.

import (
	"errors"
	"testing"

	"github.com/adverax/consensus/internal/app"
	"github.com/adverax/consensus/internal/types"
	"github.com/adverax/consensus/internal/wal"
)

// aliasApp is a key-value application whose Get gives the same slice for the
// same value on each call (a stored slice, not a copy), so a node that does not
// copy the result of Get lets the caller change the application state.
type aliasApp struct {
	*app.KV
	cache map[string][]byte
}

func (a *aliasApp) Get(key []byte) ([]byte, bool) {
	if c, have := a.cache[string(key)]; have {
		return c, true
	}
	v, ok := a.KV.Get(key)
	if !ok {
		return nil, false
	}
	a.cache[string(key)] = v
	return v, true
}

// Apply drops the cache, so a stored slice never outlives its state.
func (a *aliasApp) Apply(b types.Block) error {
	clear(a.cache)
	return a.KV.Apply(b)
}

// toggleWAL fails each Persist after fail is set.
type toggleWAL struct {
	*wal.Mem
	fail bool
}

func (w *toggleWAL) Persist(in wal.Intent) error {
	if w.fail {
		return errors.New("disk full")
	}
	return w.Mem.Persist(in)
}

// AC-08 (R-12, A-06): Query gives a copy of the value and the committed height,
// changes no state and sends no frame; after a fail-stop it gives ErrStopped.
func TestCA_AC08_Query(t *testing.T) {
	w := &toggleWAL{Mem: wal.NewMem()}
	ap := &aliasApp{KV: app.NewKV(), cache: map[string][]byte{}}
	r := newMP(t, mpOpts{self: 1, app: ap, wal: w})
	r.start(t)

	// Block 1 (proposer 0) has [set a=1]. Validator 1 is the proposer of height 2:
	// its pool holds [set a=2, set b=x], so its own proposal is block 2.
	t1, m1 := kvTxs(nil, "a", "1")
	t2, m2 := kvTxs(m1, "a", "2", "b", "x")
	for _, tx := range t2 {
		if _, err := r.n.SubmitTx(tx); err != nil {
			t.Fatal(err)
		}
	}
	r.commit(t, r.blockNext(t, t1, m1), 0, 0)
	b2 := r.blockNext(t, t2, m2)
	if ps := r.net.proposals(t); len(ps) == 0 || ps[len(ps)-1].Block.Hash() != b2.Hash() {
		t.Fatal("the proposal of height 2 is not the expected block")
	}
	r.commit(t, b2, 1, 0)
	if r.n.Height() != 2 {
		t.Fatalf("height %d, want 2", r.n.Height())
	}

	frames, state, height := r.net.total(), ap.StateHash(), r.n.Height()
	if state != kvRef(m2) {
		t.Fatalf("state hash %x, want the reference %x", state, kvRef(m2))
	}
	type res struct {
		v  string
		ok bool
	}
	for _, c := range []struct {
		key  string
		want res
	}{{"a", res{"2", true}}, {"b", res{"x", true}}, {"c", res{"", false}}} {
		v, ok, h, err := r.n.Query([]byte(c.key))
		if err != nil || h != 2 || ok != c.want.ok || string(v) != c.want.v {
			t.Fatalf("Query(%q) = %q, %v, %d, %v; want %q, %v, 2, nil", c.key, v, ok, h, err, c.want.v, c.want.ok)
		}
		if !ok && len(v) != 0 {
			t.Fatalf("Query(%q) gave a value for an absent key", c.key)
		}
	}
	// The caller changes the returned slice: a later Query does not see it.
	v, _, _, _ := r.n.Query([]byte("a"))
	v[0] = 'Z'
	if v2, ok, _, err := r.n.Query([]byte("a")); err != nil || !ok || string(v2) != "2" {
		t.Fatalf("Query after a change of the result = %q, %v, %v; want 2", v2, ok, err)
	}
	if got, _ := ap.KV.Get([]byte("a")); string(got) != "2" {
		t.Fatalf("the application state changed to %q", got)
	}
	if r.net.total() != frames || ap.StateHash() != state || r.n.Height() != height {
		t.Fatalf("Query changed frames (%d, was %d), state hash or height", r.net.total(), frames)
	}

	// A fail-stop: the next Persist fails (a proposal of height 3 from validator 2).
	w.fail = true
	b3 := r.blockNext(t, nil, m2)
	sp, err := types.SignProposal(key(2), chainID, types.Proposal{Height: 3, Round: 0, ValidRound: types.NoRound, Value: b3.Hash(), Validator: 2})
	if err != nil {
		t.Fatal(err)
	}
	if err := r.n.OnMessage(Unknown, 1, frame(t, types.FrameProposal, types.ProposalMsg{ChainID: chainID, Proposal: sp, Block: b3})); !errors.Is(err, ErrStopped) {
		t.Fatalf("OnMessage = %v, want ErrStopped (the test WAL error)", err)
	}
	before := r.net.total()
	if v, ok, h, err := r.n.Query([]byte("a")); !errors.Is(err, ErrStopped) || ok || v != nil || h != 0 {
		t.Fatalf("Query after the fail-stop = %q, %v, %d, %v; want ErrStopped", v, ok, h, err)
	}
	if r.net.total() != before {
		t.Fatal("Query after the fail-stop sent a frame")
	}
}

// failHeightStore is a block store whose Height fails after fail is set.
type failHeightStore struct {
	*wal.MemBlocks
	fail bool
}

func (s *failHeightStore) Height() (types.Height, error) {
	if s.fail {
		return 0, errors.New("height: i/o error")
	}
	return s.MemBlocks.Height()
}

// AC-08 (C2 fail-stop): a block store error in the height read stops the node.
func TestCA_AC08_QueryHeightErrorStopsTheNode(t *testing.T) {
	r := newMP(t, mpOpts{self: 1})
	st := &failHeightStore{MemBlocks: r.n.d.Store.(*wal.MemBlocks)}
	r.start(t)
	r.n.d.Store = st
	st.fail = true
	if _, ok, _, err := r.n.Query([]byte("a")); !errors.Is(err, ErrStopped) || ok {
		t.Fatalf("Query = %v, %v; want ErrStopped", ok, err)
	}
	if !errors.Is(r.n.Err(), ErrStopped) {
		t.Fatalf("Err = %v, want ErrStopped (the node stopped)", r.n.Err())
	}
}
