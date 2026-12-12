package node

// Tests of task kv-app for the node: AC-07 (the proposer executes before it
// proposes), AC-08 (Valid executes), AC-09 (three nodes agree on the state
// hash), AC-11 (replay at start). The expected hashes come from kvRef, which
// writes the A-02 byte layout from a plain key-value map; the transactions are
// written with kvSet (A-01 layout). Neither uses the code under test.

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/app"
	"github.com/adverax/consensus/internal/chain"
	"github.com/adverax/consensus/internal/consensus"
	"github.com/adverax/consensus/internal/types"
	"github.com/adverax/consensus/internal/wal"
)

type kvModel map[string]string

func kvEnc(op byte, key, value []byte) []byte {
	b := []byte{op}
	b = binary.BigEndian.AppendUint16(b, uint16(len(key)))
	b = append(b, key...)
	b = binary.BigEndian.AppendUint32(b, uint32(len(value)))
	return append(b, value...)
}

func kvSet(k, v string) []byte { return kvEnc(1, []byte(k), []byte(v)) }

// kvRef is the A-02 state hash of the pairs.
func kvRef(m kvModel) types.Hash {
	var b bytes.Buffer
	b.WriteString("consensus.kvs.v1")
	binary.Write(&b, binary.BigEndian, uint32(len(m)))
	for _, k := range slices.Sorted(maps.Keys(m)) {
		binary.Write(&b, binary.BigEndian, uint16(len(k)))
		b.WriteString(k)
		binary.Write(&b, binary.BigEndian, uint32(len(m[k])))
		b.WriteString(m[k])
	}
	return types.Hash(sha256.Sum256(b.Bytes()))
}

// kvTxs returns the transactions that set the pairs (k1, v1, k2, v2, ...) and the model after them.
func kvTxs(m kvModel, pairs ...string) ([][]byte, kvModel) {
	next := kvModel{}
	maps.Copy(next, m)
	var txs [][]byte
	for i := 0; i < len(pairs); i += 2 {
		txs = append(txs, kvSet(pairs[i], pairs[i+1]))
		next[pairs[i]] = pairs[i+1]
	}
	return txs, next
}

// kvBlockOn is the block of height h with the transactions txs, on the block
// with hash prev whose commit is lc; its StateHash is the reference hash of state.
func kvBlockOn(t testing.TB, prev types.Hash, lc types.Commit, h types.Height, txs [][]byte, state kvModel) types.Block {
	t.Helper()
	b := types.Block{Header: types.Header{ChainID: chainID, Height: h, PrevHash: prev, TxsHash: types.TxsHash(txs), StateHash: kvRef(state)}, Txs: txs}
	if h > 1 {
		var err error
		b.LastCommit = lc
		if b.Header.LastCommitHash, err = lc.Hash(); err != nil {
			t.Fatal(err)
		}
	}
	return b
}

// kvCommit is the commit of b with the precommits of validators 1, 2 and 3.
func kvCommit(t testing.TB, b types.Block) types.Commit {
	t.Helper()
	c := types.Commit{Height: b.Header.Height, BlockHash: b.Hash()}
	for v := 1; v <= 3; v++ {
		sv, err := types.SignVote(key(v), chainID, types.Vote{Kind: types.KindPrecommit, Height: c.Height, Value: types.ValueOf(c.BlockHash), Validator: types.ValidatorIndex(v)})
		if err != nil {
			t.Fatal(err)
		}
		c.Sigs = append(c.Sigs, types.CommitSig{Validator: types.ValidatorIndex(v), Sig: sv.Sig})
	}
	return c
}

type kvSpec struct {
	txs   [][]byte
	state kvModel // the state after the block (for its StateHash)
}

func buildKVChain(t testing.TB, specs ...kvSpec) *testChain {
	t.Helper()
	prev, err := types.GenesisHash(chainID, validators(4))
	if err != nil {
		t.Fatal(err)
	}
	tc := &testChain{}
	var lc types.Commit
	for i, s := range specs {
		b := kvBlockOn(t, prev, lc, types.Height(i+1), s.txs, s.state)
		lc = kvCommit(t, b)
		tc.blocks, tc.commits = append(tc.blocks, b), append(tc.commits, lc)
		prev = b.Hash()
	}
	return tc
}

// kvChain3 is a chain of 3 blocks with transactions; block 2 overwrites a key of block 1.
func kvChain3(t testing.TB) (*testChain, kvModel) {
	t1, m1 := kvTxs(nil, "a", "1", "b", "2", "c", "3")
	t2, m2 := kvTxs(m1, "b", "20", "d", "4")
	t3, m3 := kvTxs(m2, "a", "9")
	return buildKVChain(t, kvSpec{t1, m1}, kvSpec{t2, m2}, kvSpec{t3, m3}), m3
}

// newKVRig is a node with the real core and the application a.
func newKVRig(t testing.TB, self int, a App, tc *testChain, blocks int) *rrig {
	t.Helper()
	vs := validators(4)
	gen, err := types.GenesisHash(chainID, vs)
	if err != nil {
		t.Fatal(err)
	}
	r := &rrig{net: &fakeNet{}, tm: &fakeTimers{}, store: chain.NewMemStore(gen), log: &capLog{}}
	r.n = New(Config{ChainID: chainID, Self: types.ValidatorIndex(self), BufferRounds: 2, Validators: vs,
		Consensus: consensus.Config{ProposeBase: time.Second, PrevoteBase: time.Second, PrecommitBase: time.Second}},
		Deps{Net: r.net, Timers: r.tm, Clock: fixedClock{}, WAL: wal.NewMem(), Store: &wal.MemBlocks{MemStore: r.store}, App: a,
			Signer: signer{key(self)}, Log: slog.New(slog.NewTextHandler(io.Discard, nil))})
	r.rec = &recCore{inner: r.n.core}
	r.n.core = r.rec
	for i := range blocks {
		if err := r.store.Append(tc.blocks[i], tc.commits[i]); err != nil {
			t.Fatal(err)
		}
	}
	return r
}

// sentProposals are the proposals that the node broadcast.
func sentProposals(t testing.TB, r *rrig) []types.ProposalMsg {
	t.Helper()
	var out []types.ProposalMsg
	for _, f := range r.net.frames {
		typ, body, err := types.DecodeFrame(f)
		if err != nil || typ != types.FrameProposal {
			continue
		}
		m, err := types.DecodeProposal(body)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, m)
	}
	return out
}

// sentPrevotes are the prevotes that the node broadcast.
func sentPrevotes(t testing.TB, r *rrig) []types.Vote {
	t.Helper()
	var out []types.Vote
	for _, f := range r.net.frames {
		typ, body, err := types.DecodeFrame(f)
		if err != nil || typ != types.FrameVote {
			continue
		}
		m, err := types.DecodeVote(body)
		if err != nil {
			t.Fatal(err)
		}
		if m.Vote.Vote.Kind == types.KindPrevote {
			out = append(out, m.Vote.Vote)
		}
	}
	return out
}

// kvView is what the application shows for the keys a..f.
func kvView(a App) string {
	s := fmt.Sprintf("%x", a.StateHash())
	for _, k := range []string{"a", "b", "c", "d", "e", "f"} {
		v, ok := a.Get([]byte(k))
		s += fmt.Sprintf("|%s=%q,%v", k, v, ok)
	}
	return s
}

// spyApp is a test application whose Execute hash differs from its StateHash.
type spyApp struct {
	state, exec types.Hash
	applies     int
}

func (s *spyApp) Apply(types.Block) error                 { s.applies++; return nil }
func (s *spyApp) StateHash() types.Hash                   { return s.state }
func (s *spyApp) Execute(types.Block) (types.Hash, error) { return s.exec, nil }
func (s *spyApp) Get([]byte) ([]byte, bool)               { return nil, false }

// AC-07 (a) (R-04, C10 "execute before propose"): the proposed StateHash is the Execute result.
func TestKV_AC07a_ProposalCarriesTheExecuteHash(t *testing.T) {
	spy := &spyApp{state: types.Hash{1}, exec: types.Hash{2}}
	r := newKVRig(t, 0, spy, nil, 0) // proposer(1, 0) = validator 0
	if got := consensus.Proposer(validators(4), 1, 0); got != 0 {
		t.Fatalf("fixture: proposer(1, 0) = %d", got)
	}
	if err := r.n.Start(); err != nil {
		t.Fatal(err)
	}
	ps := sentProposals(t, r)
	if len(ps) != 1 {
		t.Fatalf("%d proposals, want 1", len(ps))
	}
	if got := ps[0].Block.Header.StateHash; got != spy.exec {
		t.Fatalf("proposed StateHash %x, want the Execute hash %x (StateHash() is %x)", got, spy.exec, spy.state)
	}
	if spy.applies != 0 {
		t.Fatalf("%d Apply calls before a Decide", spy.applies)
	}
}

// AC-07 (b), AC-11 (b) (R-04, R-07): the node restarts on a store of 3 blocks.
func TestKV_AC07b_AC11b_ReplayThenPropose(t *testing.T) {
	tc, state := kvChain3(t)
	kv := app.NewKV()
	r := newKVRig(t, 3, kv, tc, 3)
	if got := consensus.Proposer(validators(4), 4, 0); got != 3 {
		t.Fatalf("fixture: proposer(4, 0) = %d", got)
	}
	if err := r.n.Start(); err != nil {
		t.Fatal(err)
	}
	if kv.StateHash() != tc.blocks[2].Header.StateHash || kv.StateHash() != kvRef(state) {
		t.Fatalf("StateHash() %x, want the StateHash of block 3 %x", kv.StateHash(), kvRef(state))
	}
	for k, v := range state {
		if got, ok := kv.Get([]byte(k)); !ok || string(got) != v {
			t.Errorf("Get(%s) = %q, %v; want %q", k, got, ok, v)
		}
	}
	ps := sentProposals(t, r)
	if len(ps) != 1 || ps[0].Block.Header.Height != 4 || !ps[0].Proposal.Verify(chainID, validators(4)) {
		t.Fatalf("proposals %+v, want one signed proposal of height 4", ps)
	}
	if got := ps[0].Block.Header.StateHash; got != kvRef(state) {
		t.Fatalf("proposed StateHash %x, want %x", got, kvRef(state))
	}
}

// AC-11 (a) (R-07): an empty store.
func TestKV_AC11a_EmptyStore(t *testing.T) {
	kv := app.NewKV()
	r := newKVRig(t, 1, kv, nil, 0)
	if err := r.n.Start(); err != nil {
		t.Fatal(err)
	}
	if kv.StateHash() != kvRef(nil) {
		t.Fatalf("StateHash() %x, want the empty-state hash %x", kv.StateHash(), kvRef(nil))
	}
}

// AC-11 (c) (R-07, A-03): a stored block that does not replay stops the start.
func TestKV_AC11c_ReplayFailureStopsTheStart(t *testing.T) {
	t1, m1 := kvTxs(nil, "a", "1")
	t2 := [][]byte{kvSet("b", "2"), append(kvSet("c", "3"), 0)} // one invalid transaction
	t3, m3 := kvTxs(m1, "d", "4")
	tc := buildKVChain(t, kvSpec{t1, m1}, kvSpec{t2, m1}, kvSpec{t3, m3})
	r := newKVRig(t, 3, app.NewKV(), tc, 3) // validator 3 would propose at height 4
	err := r.n.Start()
	if !errors.Is(err, ErrStopped) {
		t.Fatalf("Start = %v, want ErrStopped", err)
	}
	if len(r.net.frames) != 0 || len(r.tm.evs) != 0 {
		t.Fatalf("the node sent %d frames and set %d timers", len(r.net.frames), len(r.tm.evs))
	}
}

// AC-08 (R-05, T-11): Valid executes the block; the node under test (validator
// 0) is not the proposer of height 3 (validator 2).
func TestKV_AC08_ValidExecutesTheBlock(t *testing.T) {
	tc, _ := kvChain3(t)
	_, m2 := kvTxs(nil, "a", "1", "b", "20", "c", "3", "d", "4") // the state after blocks 1, 2
	txs, m3 := kvTxs(m2, "a", "x", "e", "y", "f", "z")
	on := func(txs [][]byte, state kvModel) types.Block {
		return kvBlockOn(t, tc.hash(2), tc.commits[1], 3, txs, state)
	}
	valid := on(txs, m3)
	wrongState := valid
	wrongState.Header.StateHash[0] ^= 1
	var many [][]byte
	manyState := kvModel{}
	maps.Copy(manyState, m2)
	for i := range 1001 {
		k := fmt.Sprintf("n%d", i)
		many, manyState[k] = append(many, kvSet(k, "v")), "v"
	}
	bad := func(tx []byte) types.Block { return on([][]byte{txs[0], tx, txs[2]}, m3) }
	// The state where the invalid transaction is skipped (a reference
	// computation): a node that ignores the error of the execution would
	// compare this hash, or the zero hash that the execution gives with its error.
	_, skipped := kvTxs(m2, "a", "x", "f", "z")
	badWith := func(tx []byte, h types.Hash) types.Block {
		b := bad(tx)
		b.Header.StateHash = h
		return b
	}
	manyWith := func(h types.Hash) types.Block {
		b := on(many, manyState)
		b.Header.StateHash = h
		return b
	}
	trailing := append(kvSet("e", "y"), 0)
	key65 := kvEnc(1, bytes.Repeat([]byte("k"), 65), nil)
	op2 := kvEnc(2, []byte("e"), nil)
	cases := []struct {
		name  string
		block types.Block
		want  bool
	}{
		{"a valid block", valid, true},
		{"b wrong StateHash", wrongState, false},
		{"c trailing byte", bad(trailing), false},
		{"c key of 65 bytes", bad(key65), false},
		{"c op 0x02", bad(op2), false},
		{"c' trailing byte, zero StateHash", badWith(trailing, types.Hash{}), false},
		{"c' key of 65 bytes, zero StateHash", badWith(key65, types.Hash{}), false},
		{"c' op 0x02, zero StateHash", badWith(op2, types.Hash{}), false},
		{"c'' trailing byte, StateHash of the state without it", badWith(trailing, kvRef(skipped)), false},
		{"c'' key of 65 bytes, StateHash of the state without it", badWith(key65, kvRef(skipped)), false},
		{"c'' op 0x02, StateHash of the state without it", badWith(op2, kvRef(skipped)), false},
		{"d 1001 transactions", on(many, manyState), false},
		{"d' 1001 transactions, zero StateHash", manyWith(types.Hash{}), false},
		{"d' 1001 transactions, reference StateHash after all", manyWith(kvRef(manyState)), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			const h = types.Height(3)
			if got := consensus.Proposer(validators(4), h, 0); got != 2 {
				t.Fatalf("fixture: proposer(3, 0) = %d", got)
			}
			kv := app.NewKV()
			r := newKVRig(t, 0, kv, tc, 2)
			if err := r.n.Start(); err != nil {
				t.Fatal(err)
			}
			before := kvView(kv)
			if kv.StateHash() != kvRef(m2) {
				t.Fatalf("fixture: the state before the proposal is not the state after block 2")
			}
			r.send(t, prop(t, 2, 0, c.block))
			pv := sentPrevotes(t, r)
			if len(pv) != 1 || pv[0].Height != h || pv[0].Round != 0 {
				t.Fatalf("prevotes %+v, want one for (3, 0)", pv)
			}
			if c.want {
				if pv[0].Value != types.ValueOf(c.block.Hash()) {
					t.Fatalf("prevote %+v, want the block hash", pv[0].Value)
				}
			} else if pv[0].Value.Present {
				t.Fatalf("prevote %+v, want nil", pv[0].Value)
			}
			if after := kvView(kv); after != before || r.n.Height() != 2 {
				t.Fatalf("state changed before a commit: %s -> %s", before, after)
			}
		})
	}
}

// recApp records the state hash after each Apply.
type recApp struct {
	*app.KV
	applied []appliedState
}

type appliedState struct {
	height types.Height
	state  types.Hash
}

func (a *recApp) Apply(b types.Block) error {
	err := a.KV.Apply(b)
	a.applied = append(a.applied, appliedState{b.Header.Height, a.KV.StateHash()})
	return err
}

// AC-09 (R-04, R-05, R-06, S-05): three nodes with their own application commit
// 8 heights with the same blocks and the same state hash. The test holds the
// key of validator 0 and signs its proposals at heights 1 and 5.
func TestKV_AC09_ThreeNodesAgree(t *testing.T) {
	ids := []int{1, 2, 3}
	apps := map[int]*recApp{}
	rigs := map[int]*rrig{}
	for _, i := range ids {
		apps[i] = &recApp{KV: app.NewKV()}
		rigs[i] = newKVRig(t, i, apps[i], nil, 0)
	}
	type delivery struct {
		from  int
		frame []byte
	}
	var queue []delivery
	collect := func() {
		for _, i := range ids {
			for _, f := range rigs[i].net.frames {
				queue = append(queue, delivery{i, f})
			}
			rigs[i].net.frames = nil
		}
	}
	pump := func(limit int) {
		t.Helper()
		collect()
		for n := 0; len(queue) > 0 && n < limit; n++ {
			d := queue[0]
			queue = queue[1:]
			for _, j := range ids {
				if j != d.from {
					if err := rigs[j].n.OnMessage(Peer(d.from), 1, d.frame); err != nil {
						t.Fatal(err)
					}
				}
			}
			collect()
		}
	}
	heights := func() []types.Height {
		var hs []types.Height
		for _, i := range ids {
			hs = append(hs, rigs[i].n.Height())
		}
		return hs
	}
	sendAll := func(f []byte) {
		for _, i := range ids {
			if err := rigs[i].n.OnMessage(Unknown, 1, f); err != nil {
				t.Fatal(err)
			}
		}
	}

	for _, i := range ids {
		if err := rigs[i].n.Start(); err != nil {
			t.Fatal(err)
		}
	}
	txs1, m1 := kvTxs(nil, "a", "1", "b", "2", "c", "3")
	b1 := kvBlockOn(t, rigs[1].store.LastHash(), types.Commit{}, 1, txs1, m1)
	sendAll(prop(t, 0, 0, b1))
	pump(1000 * 4)
	for _, h := range heights() {
		if h != 4 {
			t.Fatalf("heights %v after the first pump, want 4 on each node", heights())
		}
	}

	b4, c4, _ := rigs[1].store.Load(4)
	txs5, m5 := kvTxs(m1, "a", "9", "d", "4", "b", "7")
	b5 := kvBlockOn(t, b4.Hash(), c4, 5, txs5, m5)
	sendAll(prop(t, 0, 0, b5))
	pump(1000 * 4)
	if hs := heights(); hs[0] != 8 || hs[1] != 8 || hs[2] != 8 {
		t.Fatalf("heights %v, want 8 on each node", hs)
	}

	for h := types.Height(1); h <= 8; h++ {
		ref, _, _ := rigs[1].store.Load(h)
		for _, i := range ids {
			b, _, ok := rigs[i].store.Load(h)
			if !ok || b.Hash() != ref.Hash() {
				t.Fatalf("node %d: block %d differs", i, h)
			}
			if got := apps[i].applied[h-1]; got.height != h || got.state != b.Header.StateHash || got.state != apps[1].applied[h-1].state {
				t.Fatalf("node %d: after height %d the state is %x, block StateHash %x", i, h, got.state, b.Header.StateHash)
			}
		}
	}
	for _, i := range ids {
		if len(apps[i].applied) != 8 {
			t.Errorf("node %d applied %d blocks", i, len(apps[i].applied))
		}
		for k, v := range m5 {
			if got, ok := apps[i].Get([]byte(k)); !ok || string(got) != v {
				t.Errorf("node %d: Get(%s) = %q, %v; want %q", i, k, got, ok, v)
			}
		}
		if apps[i].StateHash() != kvRef(m5) {
			t.Errorf("node %d: final state hash %x, want %x", i, apps[i].StateHash(), kvRef(m5))
		}
	}
}
