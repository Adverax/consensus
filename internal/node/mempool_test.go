package node

// Tests of task mempool for the node: AC-01 .. AC-09, AC-12, AC-16. The
// transactions are written with kvSet (kv-app A-01 layout) and the expected
// state hashes come from kvRef (kv-app AC-05 reference computation); neither
// uses the code under test.

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/app"
	"github.com/adverax/consensus/internal/chain"
	"github.com/adverax/consensus/internal/consensus"
	"github.com/adverax/consensus/internal/types"
	"github.com/adverax/consensus/internal/wal"
)

// ---- helpers ----------------------------------------------------------------

// allNet records each call of the network port.
type allNet struct{ sends, broadcasts, replies [][]byte }

func (a *allNet) Send(_ types.ValidatorIndex, f []byte) { a.sends = append(a.sends, f) }
func (a *allNet) Broadcast(f []byte)                    { a.broadcasts = append(a.broadcasts, f) }
func (a *allNet) Reply(_ ConnID, f []byte)              { a.replies = append(a.replies, f) }
func (a *allNet) total() int                            { return len(a.sends) + len(a.broadcasts) + len(a.replies) }

// txs are the transactions of the Tx frames that the node broadcast.
func (a *allNet) txs(t *testing.T) [][]byte {
	t.Helper()
	var out [][]byte
	for _, f := range a.broadcasts {
		typ, body, err := types.DecodeFrame(f)
		if err != nil {
			t.Fatal(err)
		}
		if typ == types.FrameTx {
			m, err := types.DecodeTx(body)
			if err != nil {
				t.Fatal(err)
			}
			out = append(out, m.Tx)
		}
	}
	return out
}

// proposals are the proposals that the node broadcast.
func (a *allNet) proposals(t *testing.T) []types.ProposalMsg {
	t.Helper()
	var out []types.ProposalMsg
	for _, f := range a.broadcasts {
		typ, body, err := types.DecodeFrame(f)
		if err != nil {
			t.Fatal(err)
		}
		if typ == types.FrameProposal {
			m, err := types.DecodeProposal(body)
			if err != nil {
				t.Fatal(err)
			}
			out = append(out, m)
		}
	}
	return out
}

// prevotes are the prevotes that the node broadcast.
func (a *allNet) prevotes(t *testing.T) []types.Vote {
	t.Helper()
	var out []types.Vote
	for _, f := range a.broadcasts {
		typ, body, err := types.DecodeFrame(f)
		if err != nil {
			t.Fatal(err)
		}
		if typ == types.FrameVote {
			m, err := types.DecodeVote(body)
			if err != nil {
				t.Fatal(err)
			}
			if m.Vote.Vote.Kind == types.KindPrevote {
				out = append(out, m.Vote.Vote)
			}
		}
	}
	return out
}

// countWAL counts the Persist calls.
type countWAL struct {
	*wal.Mem
	persists int
}

func (w *countWAL) Persist(in wal.Intent) error {
	w.persists++
	return w.Mem.Persist(in)
}

// countSigner counts the Sign calls.
type countSigner struct {
	signer
	calls int
}

func (s *countSigner) Sign(sb []byte) types.Signature {
	s.calls++
	return s.signer.Sign(sb)
}

// failApp is a test application: Execute records the transaction list of each
// call and fails for each non-empty list (and for the empty list if failEmpty);
// the empty list gives the fixed hash.
type failApp struct {
	calls     [][][]byte
	failEmpty bool
}

var failAppHash = types.Hash{0xAB, 0xCD}

func (a *failApp) Apply(types.Block) error { return nil }
func (a *failApp) StateHash() types.Hash   { return failAppHash }
func (a *failApp) Execute(b types.Block) (types.Hash, error) {
	a.calls = append(a.calls, slices.Clone(b.Txs))
	if len(b.Txs) > 0 || a.failEmpty {
		return types.Hash{}, errors.New("test application: rejected")
	}
	return failAppHash, nil
}
func (a *failApp) Get([]byte) ([]byte, bool) { return nil, false }

type mpOpts struct {
	self   int
	app    App
	wal    WAL
	signer Signer
	tc     *testChain // blocks of the store
	blocks int
	net    Network
}

// mpRig is a node with the real core and the recording net.
type mpRig struct {
	n     *Node
	net   *allNet
	tm    *fakeTimers
	store *chain.MemStore
	log   *capLog
	self  int
}

func newMP(t *testing.T, o mpOpts) *mpRig {
	t.Helper()
	vs := validators(4)
	gen, err := types.GenesisHash(chainID, vs)
	if err != nil {
		t.Fatal(err)
	}
	r := &mpRig{net: &allNet{}, tm: &fakeTimers{}, store: chain.NewMemStore(gen), log: &capLog{}, self: o.self}
	if o.app == nil {
		o.app = app.NewKV()
	}
	if o.wal == nil {
		o.wal = wal.NewMem()
	}
	if o.signer == nil {
		o.signer = signer{key(o.self)}
	}
	var net Network = r.net
	if o.net != nil {
		net = o.net
	}
	r.n = New(Config{ChainID: chainID, Self: types.ValidatorIndex(o.self), BufferRounds: 2, Validators: vs,
		Consensus: consensus.Config{ProposeBase: time.Second, PrevoteBase: time.Second, PrecommitBase: time.Second}},
		Deps{Net: net, Timers: r.tm, Clock: fixedClock{}, WAL: o.wal, Store: &wal.MemBlocks{MemStore: r.store}, App: o.app,
			Signer: o.signer, Log: slog.New(r.log)})
	for i := range o.blocks {
		if err := r.store.Append(o.tc.blocks[i], o.tc.commits[i]); err != nil {
			t.Fatal(err)
		}
	}
	return r
}

func (r *mpRig) start(t *testing.T) {
	t.Helper()
	if err := r.n.Start(); err != nil {
		t.Fatal(err)
	}
}

func (r *mpRig) recv(t *testing.T, from Peer, f []byte) {
	t.Helper()
	if err := r.n.OnMessage(from, 1, f); err != nil {
		t.Fatal(err)
	}
}

// relay delivers the Tx frame of tx from an unknown (inbound) peer.
func (r *mpRig) relay(t *testing.T, tx []byte) { r.recv(t, Unknown, txFrame(t, tx)) }

func (r *mpRig) pending() [][]byte { return r.n.pool.First(1 << 20) }

// blockNext is the block on top of the stored chain with the transactions txs
// and the reference StateHash of model.
func (r *mpRig) blockNext(t *testing.T, txs [][]byte, model kvModel) types.Block {
	t.Helper()
	h := r.n.Height() + 1
	var lc types.Commit
	if h > 1 {
		_, lc, _ = r.store.Load(h - 1)
	}
	return kvBlockOn(t, r.store.LastHash(), lc, h, txs, model)
}

// commit makes the node commit b (the next height) at round rd: the
// test-signed proposal of validator pr (nothing if pr is the node, which sent
// its own) and the precommits of the three other validators.
func (r *mpRig) commit(t *testing.T, b types.Block, pr int, rd types.Round) {
	t.Helper()
	h := b.Header.Height
	if pr != r.self {
		sp, err := types.SignProposal(key(pr), chainID, types.Proposal{Height: h, Round: rd, ValidRound: types.NoRound, Value: b.Hash(), Validator: types.ValidatorIndex(pr)})
		if err != nil {
			t.Fatal(err)
		}
		r.recv(t, Unknown, frame(t, types.FrameProposal, types.ProposalMsg{ChainID: chainID, Proposal: sp, Block: b}))
	}
	for v := range 4 {
		if v != r.self {
			sv, err := types.SignVote(key(v), chainID, types.Vote{Kind: types.KindPrecommit, Height: h, Round: rd, Value: types.ValueOf(b.Hash()), Validator: types.ValidatorIndex(v)})
			if err != nil {
				t.Fatal(err)
			}
			r.recv(t, Unknown, frame(t, types.FrameVote, types.VoteMsg{ChainID: chainID, Vote: sv}))
		}
	}
	if r.n.Height() != h {
		t.Fatalf("the node is at height %d after the commit frames of height %d", r.n.Height(), h)
	}
}

func txFrame(t *testing.T, tx []byte) []byte {
	t.Helper()
	return frame(t, types.FrameTx, types.TxMsg{Tx: tx})
}

func sameTxs(a, b [][]byte) bool { return slices.EqualFunc(a, b, bytes.Equal) }

func txHash(tx []byte) types.Hash { return types.Hash(sha256.Sum256(tx)) }

// listHash is the C10 TxsHash written by hand: SHA-256 of u32 count and, for
// each transaction, u32 length and bytes.
func listHash(txs [][]byte) types.Hash {
	b := binary.BigEndian.AppendUint32(nil, uint32(len(txs)))
	for _, tx := range txs {
		b = binary.BigEndian.AppendUint32(b, uint32(len(tx)))
		b = append(b, tx...)
	}
	return types.Hash(sha256.Sum256(b))
}

// smallTx is the i-th distinct small transaction: key "k<i>", value "v".
func smallTx(i int) []byte { return kvSet(fmt.Sprintf("k%05d", i), "v") }

func smallModel(n int) kvModel {
	m := kvModel{}
	for i := range n {
		m[fmt.Sprintf("k%05d", i)] = "v"
	}
	return m
}

// ---- AC-01 ------------------------------------------------------------------

// AC-01 (R-01, R-02, A-06): SubmitTx adds, broadcasts one Tx frame, keeps its
// own copy, and the proposer puts the original bytes in its block.
func TestMP_AC01_SubmitTxAddsBroadcastsAndCopies(t *testing.T) {
	r := newMP(t, mpOpts{self: 1})
	r.start(t)
	if r.net.total() != 0 {
		t.Fatalf("fixture: Start sent %d frames", r.net.total())
	}
	orig := kvSet("a", "1")
	in := bytes.Clone(orig)
	h, err := r.n.SubmitTx(in)
	if err != nil || h != types.Hash(sha256.Sum256(orig)) {
		t.Fatalf("SubmitTx = %x, %v; want SHA-256(t), nil", h, err)
	}
	if r.net.total() != 1 || len(r.net.broadcasts) != 1 {
		t.Fatalf("frames: %d sends, %d broadcasts, %d replies; want one broadcast", len(r.net.sends), len(r.net.broadcasts), len(r.net.replies))
	}
	if got := r.net.txs(t); len(got) != 1 || !bytes.Equal(got[0], orig) {
		t.Fatalf("the broadcast Tx frames carry %x, want %x", got, orig)
	}
	if got := r.pending(); len(got) != 1 || !bytes.Equal(got[0], orig) {
		t.Fatalf("pool %x, want [%x]", got, orig)
	}
	for i := range in {
		in[i] ^= 0xFF
	}
	if got := r.pending(); len(got) != 1 || !bytes.Equal(got[0], orig) {
		t.Fatalf("the change of the caller's slice changed the pool: %x", got)
	}
	r.commit(t, r.blockNext(t, nil, kvModel{}), 0, 0)
	var own *types.ProposalMsg
	for _, p := range r.net.proposals(t) {
		if p.Block.Header.Height == 2 {
			own = &p
		}
	}
	if own == nil {
		t.Fatal("no proposal of height 2")
	}
	if len(own.Block.Txs) != 1 || !bytes.Equal(own.Block.Txs[0], orig) || own.Block.Header.StateHash != kvRef(kvModel{"a": "1"}) {
		t.Fatalf("block of height 2: %x with StateHash %x", own.Block.Txs, own.Block.Header.StateHash)
	}
}

// ---- AC-02 ------------------------------------------------------------------

// AC-02 (R-01, T-21): a transaction that the A-01 rules reject gives
// ErrInvalidTx, no frame and no pool change.
func TestMP_AC02_InvalidTransactionIsRejected(t *testing.T) {
	r := newMP(t, mpOpts{self: 1})
	r.start(t)
	good := kvSet("a", "1")
	cases := map[string][]byte{
		"empty":            {},
		"nil":              nil,
		"op 0x02":          kvEnc(2, []byte("a"), []byte("1")),
		"key of 65 bytes":  kvEnc(1, bytes.Repeat([]byte("k"), 65), nil),
		"key /":            kvSet("/", "1"),
		"value of 1025":    kvEnc(1, []byte("a"), bytes.Repeat([]byte("v"), 1025)),
		"trailing byte":    append(bytes.Clone(good), 0),
		"cut by one byte":  good[:len(good)-1],
		"empty key":        kvEnc(1, nil, []byte("1")),
		"only dots in key": kvSet("..", "1"),
	}
	for name, tx := range cases {
		h, err := r.n.SubmitTx(tx)
		if !errors.Is(err, ErrInvalidTx) || !errors.Is(err, app.ErrInvalidTx) || h != (types.Hash{}) {
			t.Errorf("%s: SubmitTx = %x, %v; want the zero hash and ErrInvalidTx", name, h, err)
		}
	}
	if r.net.total() != 0 || r.n.pool.Len() != 0 {
		t.Fatalf("%d frames, %d pooled transactions; want none", r.net.total(), r.n.pool.Len())
	}
}

// ---- AC-03 ------------------------------------------------------------------

// AC-03 (R-04, R-05, T-31): dedupe by hash, also when the pool is full.
func TestMP_AC03_DedupeByHash(t *testing.T) {
	r := newMP(t, mpOpts{self: 1})
	r.start(t)
	tx := kvSet("a", "1")
	want := txHash(tx)
	for i := range 2 {
		if h, err := r.n.SubmitTx(tx); err != nil || h != want {
			t.Fatalf("SubmitTx #%d = %x, %v; want %x, nil", i, h, err, want)
		}
	}
	if got := len(r.net.txs(t)); got != 1 || r.net.total() != 1 {
		t.Fatalf("%d Tx frames, %d frames in all; want 1 and 1", got, r.net.total())
	}
	r.recv(t, 1, txFrame(t, tx))
	r.relay(t, tx)
	if r.net.total() != 1 || r.n.pool.Len() != 1 {
		t.Fatalf("after relayed copies: %d frames, %d pooled", r.net.total(), r.n.pool.Len())
	}
	for i := 1; r.n.pool.Len() < 5000; i++ { // fill to the count limit with other transactions
		r.relay(t, smallTx(i))
	}
	before := r.net.total()
	if h, err := r.n.SubmitTx(tx); err != nil || h != want {
		t.Fatalf("SubmitTx of a pending transaction in a full pool = %x, %v; want %x, nil", h, err, want)
	}
	r.relay(t, tx)
	if r.net.total() != before || r.n.pool.Len() != 5000 {
		t.Fatalf("a full pool: %d new frames, %d pooled", r.net.total()-before, r.n.pool.Len())
	}
}

// ---- AC-04 ------------------------------------------------------------------

// AC-04 (R-03, T-31, message-validation AC-05): a relayed transaction is not
// relayed again; a valid Tx frame with an A-01-invalid transaction is discarded
// without an invalid_message event; a bad Tx body is an invalid_message.
func TestMP_AC04_RelayedTransactionsAreNotRelayed(t *testing.T) {
	r := newMP(t, mpOpts{self: 1})
	rec := &recorder{}
	r.n.core = rec
	r.start(t)
	if len(rec.inputs) != 1 {
		t.Fatalf("fixture: %d core inputs after Start", len(rec.inputs))
	}
	var want [][]byte
	for i, from := range []Peer{2, Unknown, 2} {
		tx := smallTx(i)
		want = append(want, tx)
		r.recv(t, from, txFrame(t, tx))
	}
	if got := r.pending(); !sameTxs(got, want) {
		t.Fatalf("pool %x, want %x in delivery order", got, want)
	}
	check := func(what string) {
		t.Helper()
		if r.net.total() != 0 || len(rec.inputs) != 1 || len(r.n.future) != 0 || r.n.SyncDiscards() != 0 || r.n.Err() != nil {
			t.Fatalf("%s: %d frames, %d core inputs, %d buffered, %d discards, err %v", what, r.net.total(), len(rec.inputs), len(r.n.future), r.n.SyncDiscards(), r.n.Err())
		}
		if got := r.log.invalid(); len(got) != 0 {
			t.Fatalf("%s: invalid_message events %v", what, got)
		}
	}
	check("valid relayed transactions")

	good := kvSet("a", "1")
	for name, tx := range map[string][]byte{
		"op 0x02":         kvEnc(2, []byte("a"), nil),
		"abc":             []byte("abc"),
		"key of 65 bytes": kvEnc(1, bytes.Repeat([]byte("k"), 65), nil),
		"value of 1025":   kvEnc(1, []byte("a"), bytes.Repeat([]byte("v"), 1025)),
		"trailing byte":   append(bytes.Clone(good), 0),
	} {
		r.recv(t, 2, txFrame(t, tx))
		if !sameTxs(r.pending(), want) {
			t.Fatalf("%s: the pool changed", name)
		}
	}
	check("A-01-invalid relayed transactions")

	r.recv(t, 2, mustFrame(t, types.FrameTx, append(be32(5), 1, 2)))
	if got := r.log.invalid(); len(got) != 1 || got[0] != "tx body" {
		t.Fatalf("a bad Tx body gave invalid_message %q, want one \"tx body\"", got)
	}
	if !sameTxs(r.pending(), want) || r.net.total() != 0 || len(rec.inputs) != 1 {
		t.Fatalf("a bad Tx body changed the state")
	}
}

// ---- AC-05 ------------------------------------------------------------------

// fillAndCheckLimit is AC-05: add transactions (half by SubmitTx, half relayed),
// then one more of each is refused; after a commit of the first 10 the refused
// transaction is added and broadcast.
func fillAndCheckLimit(t *testing.T, txs [][]byte, model10 kvModel, extra, extra2 []byte) {
	r := newMP(t, mpOpts{self: 1})
	r.start(t)
	for i, tx := range txs {
		if i%2 == 0 {
			if _, err := r.n.SubmitTx(tx); err != nil {
				t.Fatalf("SubmitTx #%d: %v", i, err)
			}
		} else {
			r.relay(t, tx)
		}
	}
	if r.n.pool.Len() != len(txs) {
		t.Fatalf("pool has %d transactions, want %d", r.n.pool.Len(), len(txs))
	}
	snapshot := r.pending()
	nTx, nAll := len(r.net.txs(t)), r.net.total()

	if h, err := r.n.SubmitTx(extra); !errors.Is(err, ErrMempoolFull) || h != (types.Hash{}) {
		t.Fatalf("SubmitTx in a full pool = %x, %v; want the zero hash and ErrMempoolFull", h, err)
	}
	r.relay(t, extra2)
	if r.net.total() != nAll || !sameTxs(r.pending(), snapshot) {
		t.Fatalf("a full pool: %d new frames, pool changed %v", r.net.total()-nAll, !sameTxs(r.pending(), snapshot))
	}

	r.commit(t, r.blockNext(t, snapshot[:10], model10), 0, 0)
	if got := r.pending(); !sameTxs(got, snapshot[10:]) {
		t.Fatalf("after the commit the pool has %d transactions, want the %d that were not in the block", len(got), len(snapshot)-10)
	}
	if h, err := r.n.SubmitTx(extra); err != nil || h != txHash(extra) {
		t.Fatalf("SubmitTx after the commit = %x, %v; want the hash and nil", h, err)
	}
	if got := r.net.txs(t); len(got) != nTx+1 || !bytes.Equal(got[len(got)-1], extra) {
		t.Fatalf("the transaction was not broadcast after the commit")
	}
}

func TestMP_AC05a_CountLimit(t *testing.T) {
	var txs [][]byte
	for i := range 5000 {
		txs = append(txs, smallTx(i))
	}
	fillAndCheckLimit(t, txs, smallModel(10), smallTx(5000), smallTx(5001))
}

func TestMP_AC05b_ByteLimit(t *testing.T) {
	const limit = 4194304
	value := strings.Repeat("x", 1024)
	var txs [][]byte
	model := kvModel{}
	total := 0
	for i := 0; total+1095 <= limit; i++ {
		k := fmt.Sprintf("%064d", i)
		txs = append(txs, kvSet(k, value))
		if i < 10 {
			model[k] = value
		}
		total += 1095
	}
	if len(txs) != 3830 || len(txs[0]) != 1095 {
		t.Fatalf("fixture: %d transactions of %d bytes", len(txs), len(txs[0]))
	}
	// The next transaction (1095 bytes) would go past the limit; a small one would not, so the extra ones are as long.
	big := func(i int) []byte { return kvSet(fmt.Sprintf("%064d", i), value) }
	fillAndCheckLimit(t, txs, model, big(900001), big(900002))
}

// ---- AC-06 ------------------------------------------------------------------

// AC-06 (a) (R-06, C-02): with an empty pool the block is the block of the base code.
func TestMP_AC06a_EmptyPoolGivesTheEmptyBlock(t *testing.T) {
	r := newMP(t, mpOpts{self: 0})
	want := r.blockNext(t, nil, kvModel{})
	r.start(t)
	ps := r.net.proposals(t)
	if len(ps) != 1 || ps[0].Block.Hash() != want.Hash() || len(ps[0].Block.Txs) != 0 {
		t.Fatalf("proposals %d, want one with the empty block %x", len(ps), want.Hash())
	}
}

// AC-06 (b) (R-06): the pending transactions in arrival order, with the
// reference StateHash; the proposal does not remove them.
func TestMP_AC06b_PendingTransactionsInArrivalOrder(t *testing.T) {
	tc, state := kvChain3(t)
	r := newMP(t, mpOpts{self: 3, tc: tc, blocks: 3}) // proposer(4, 0)
	txs, model := kvTxs(state, "a", "x", "e", "y", "f", "z")
	for _, tx := range txs {
		r.relay(t, tx)
	}
	r.start(t)
	ps := r.net.proposals(t)
	if len(ps) != 1 {
		t.Fatalf("%d proposals, want 1", len(ps))
	}
	b := ps[0].Block
	if b.Header.Height != 4 || !sameTxs(b.Txs, txs) || b.Header.TxsHash != listHash(txs) || b.Header.StateHash != kvRef(model) {
		t.Fatalf("block of height %d: %d transactions, TxsHash %x, StateHash %x; want %x, %x", b.Header.Height, len(b.Txs), b.Header.TxsHash, b.Header.StateHash, listHash(txs), kvRef(model))
	}
	if !sameTxs(r.pending(), txs) {
		t.Fatal("the proposal removed transactions from the pool")
	}
}

// AC-06 (c) (R-06, kv-app A-01): not more than 1000 transactions; a second node accepts the block.
func TestMP_AC06c_NotMoreThan1000(t *testing.T) {
	r := newMP(t, mpOpts{self: 0})
	var txs [][]byte
	for i := range 1500 {
		txs = append(txs, smallTx(i))
		r.relay(t, txs[i])
	}
	r.start(t)
	ps := r.net.proposals(t)
	if len(ps) != 1 {
		t.Fatalf("%d proposals, want 1", len(ps))
	}
	b := ps[0].Block
	if !sameTxs(b.Txs, txs[:1000]) || b.Header.StateHash != kvRef(smallModel(1000)) {
		t.Fatalf("block has %d transactions and StateHash %x; want the first 1000 and %x", len(b.Txs), b.Header.StateHash, kvRef(smallModel(1000)))
	}
	if got := r.pending(); len(got) != 1500 {
		t.Fatalf("the proposal changed the pool: %d transactions", len(got))
	}
	// A second node prevotes for the block: its Valid accepts it.
	r2 := newMP(t, mpOpts{self: 1})
	r2.start(t)
	for _, f := range r.net.broadcasts {
		if typ, _, _ := types.DecodeFrame(f); typ == types.FrameProposal {
			r2.recv(t, 0, f)
		}
	}
	if pv := r2.net.prevotes(t); len(pv) != 1 || pv[0].Value != types.ValueOf(b.Hash()) {
		t.Fatalf("prevotes of the second node %+v, want one for the block", pv)
	}
}

// AC-06 (d) (R-06, A-02, RAT-58): the error path drops the failed selection and
// proposes the empty list, at two heights.
func TestMP_AC06d_ExecuteErrorProposesTheEmptyList(t *testing.T) {
	tc := buildKVChain(t, kvSpec{nil, kvModel{}}, kvSpec{nil, kvModel{}}, kvSpec{nil, kvModel{}}, kvSpec{nil, kvModel{}})
	fa := &failApp{}
	r := newMP(t, mpOpts{self: 0, app: fa, tc: tc, blocks: 4}) // proposer(5, 0), and again proposer(9, 0)
	p, q, rr := kvSet("p", "1"), kvSet("q", "2"), kvSet("r", "3")
	r.relay(t, p)
	r.relay(t, q)
	r.start(t)

	// The calls of GetValue come first; Valid of the own proposal comes after them.
	if len(fa.calls) < 2 || !sameTxs(fa.calls[0], [][]byte{p, q}) || len(fa.calls[1]) != 0 {
		t.Fatalf("Execute calls %x, want [p q] and then the empty list", fa.calls)
	}
	ps := r.net.proposals(t)
	if len(ps) != 1 || len(ps[0].Block.Txs) != 0 || ps[0].Block.Header.StateHash != failAppHash || ps[0].Block.Header.Height != 5 {
		t.Fatalf("proposals %d; want one with the empty list and the fixed hash at height 5", len(ps))
	}
	if got := r.log.events("execute_failed"); got != 1 {
		t.Fatalf("%d execute_failed events, want 1", got)
	}
	if r.n.pool.Len() != 0 {
		t.Fatalf("%d transactions in the pool, want none (p and q are dropped)", r.n.pool.Len())
	}

	// Submit r after the first proposal; the node is the proposer of height 9 again.
	if _, err := r.n.SubmitTx(rr); err != nil {
		t.Fatal(err)
	}
	mark := len(fa.calls)
	r.commit(t, ps[0].Block, 0, 0) // height 5, then 6, 7 and 8 by validators 1, 2, 3
	for h := 6; h <= 8; h++ {
		b := r.blockNext(t, nil, kvModel{})
		b.Header.StateHash = failAppHash
		r.commit(t, b, (h-1)%4, 0)
	}
	// Only GetValue gives Execute a non-empty list here (the blocks of the others and the Valid calls have none).
	i := slices.IndexFunc(fa.calls[mark:], func(txs [][]byte) bool { return len(txs) > 0 })
	if i < 0 || mark+i+1 >= len(fa.calls) || !sameTxs(fa.calls[mark+i], [][]byte{rr}) || len(fa.calls[mark+i+1]) != 0 {
		t.Fatalf("Execute calls at the later height %x, want [r] and then the empty list", fa.calls[mark:])
	}
	ps = r.net.proposals(t)
	last := ps[len(ps)-1].Block
	if last.Header.Height != 9 || len(last.Txs) != 0 || last.Header.StateHash != failAppHash {
		t.Fatalf("last proposal: height %d with %d transactions; want height 9 with the empty list", last.Header.Height, len(last.Txs))
	}
	if got := r.log.events("execute_failed"); got != 2 {
		t.Fatalf("%d execute_failed events, want 2", got)
	}
	if r.n.pool.Len() != 0 {
		t.Fatalf("%d transactions in the pool, want none (r is dropped)", r.n.pool.Len())
	}
}

// events counts the log records with the event name.
func (c *capLog) events(name string) int {
	n := 0
	for _, r := range c.recs {
		r.Attrs(func(a slog.Attr) bool {
			if a.Key == "event" && a.Value.String() == name {
				n++
			}
			return true
		})
	}
	return n
}

// AC-06 (e) (R-06, A-02): Execute fails also for the empty list: fail-stop, no
// persist, no signature, no proposal.
func TestMP_AC06e_ExecuteErrorOfTheEmptyListStopsTheNode(t *testing.T) {
	w := &countWAL{Mem: wal.NewMem()}
	s := &countSigner{signer: signer{key(0)}}
	r := newMP(t, mpOpts{self: 0, app: &failApp{failEmpty: true}, wal: w, signer: s})
	r.relay(t, kvSet("p", "1"))
	err := r.n.Start()
	if !errors.Is(err, ErrStopped) || !errors.Is(r.n.Err(), ErrStopped) {
		t.Fatalf("Start = %v, Err = %v; want ErrStopped", err, r.n.Err())
	}
	if w.persists != 0 || s.calls != 0 || r.net.total() != 0 {
		t.Fatalf("%d Persist, %d Sign, %d frames; want none", w.persists, s.calls, r.net.total())
	}
}

// ---- AC-07 ------------------------------------------------------------------

// AC-07 (R-07, R-04, A-03): the commit removes the transactions of the block
// (also a block of another validator), keeps the others in order, and the
// window refuses a late copy.
func TestMP_AC07_CommitRemovesAndTheWindowRefusesLateCopies(t *testing.T) {
	r := newMP(t, mpOpts{self: 1})
	r.start(t)
	a, b, c, d := kvSet("a", "1"), kvSet("b", "2"), kvSet("c", "3"), kvSet("d", "4")
	for _, tx := range [][]byte{a, b, c} {
		if _, err := r.n.SubmitTx(tx); err != nil {
			t.Fatal(err)
		}
	}
	block := [][]byte{b, d, a}
	_, model := kvTxs(nil, "b", "2", "d", "4", "a", "1")
	r.commit(t, r.blockNext(t, block, model), 0, 0)
	if got := r.pending(); !sameTxs(got, [][]byte{c}) {
		t.Fatalf("after the commit the pool is %x, want [c]", got)
	}
	// The node is the proposer of height 2: its block has [c].
	ps := r.net.proposals(t)
	if own := ps[len(ps)-1].Block; own.Header.Height != 2 || !sameTxs(own.Txs, [][]byte{c}) {
		t.Fatalf("block of height %d has %x, want height 2 with [c]", own.Header.Height, own.Txs)
	}
	before := r.net.total()
	r.relay(t, a)
	r.relay(t, d)
	h, err := r.n.SubmitTx(b)
	if h != txHash(b) || !errors.Is(err, ErrAlreadyCommitted) {
		t.Fatalf("SubmitTx of a committed transaction = %x, %v; want its hash and ErrAlreadyCommitted", h, err)
	}
	if r.net.total() != before || !sameTxs(r.pending(), [][]byte{c}) {
		t.Fatalf("late copies: %d new frames, pool %x", r.net.total()-before, r.pending())
	}
}

// ---- AC-08 ------------------------------------------------------------------

// AC-08 (R-06, R-07, A-02): a proposal does not remove the transactions: after
// a round that ends without a decision and a commit of an empty block, they are
// still pending and the next own proposal has them.
func TestMP_AC08_FailedRoundKeepsThePool(t *testing.T) {
	r := newMP(t, mpOpts{self: 0})
	x, y := kvSet("x", "1"), kvSet("y", "2")
	r.relay(t, x)
	r.relay(t, y)
	r.start(t)
	if ps := r.net.proposals(t); len(ps) != 1 || !sameTxs(ps[0].Block.Txs, [][]byte{x, y}) {
		t.Fatalf("fixture: the first proposal does not have [x y]")
	}
	for v := 1; v <= 3; v++ { // round 0 ends without a decision
		r.recv(t, Unknown, vote(t, v, types.KindPrecommit, 1, 0, types.Value{}))
	}
	if err := r.n.OnTimer(ConsensusTimeout{In: consensus.TimeoutIn{H: 1, R: 0, Step: consensus.StepPrecommit}}); err != nil {
		t.Fatal(err)
	}
	// Round 1: validator 1 proposes an empty block, which commits at round 1.
	b := r.blockNext(t, nil, kvModel{})
	r.commit(t, b, 1, 1)
	if got := r.pending(); !sameTxs(got, [][]byte{x, y}) {
		t.Fatalf("after the commit at round 1 the pool is %x, want [x y]", got)
	}
	for h := 2; h <= 4; h++ { // proposers 1, 2, 3 with empty blocks; then the node proposes height 5
		r.commit(t, r.blockNext(t, nil, kvModel{}), h-1, 0)
	}
	ps := r.net.proposals(t)
	if own := ps[len(ps)-1].Block; own.Header.Height != 5 || !sameTxs(own.Txs, [][]byte{x, y}) {
		t.Fatalf("block of height %d has %x, want height 5 with [x y]", own.Header.Height, own.Txs)
	}
}

// ---- AC-09 ------------------------------------------------------------------

// meshNet is the in-memory network of four nodes: one queue, delivery in send order.
type meshNet struct {
	q     []meshFrame
	txOut [4]int // Tx frames that each node broadcast
}

type meshFrame struct {
	from, to int // to = -1: all other nodes
	frame    []byte
}

type meshPort struct {
	m    *meshNet
	self int
}

func (p meshPort) Send(to types.ValidatorIndex, f []byte) {
	p.m.q = append(p.m.q, meshFrame{p.self, int(to), f})
}
func (p meshPort) Broadcast(f []byte) {
	if typ, _, err := types.DecodeFrame(f); err == nil && typ == types.FrameTx {
		p.m.txOut[p.self]++
	}
	p.m.q = append(p.m.q, meshFrame{p.self, -1, f})
}
func (p meshPort) Reply(ConnID, []byte) {}

// AC-09 (R-02, R-03, R-06, R-07, S-05): four nodes with their own application
// commit the same blocks and show the same state hash.
func TestMP_AC09_FourNodesCommitTheSubmittedTransactions(t *testing.T) {
	mesh := &meshNet{}
	var rigs [4]*mpRig
	for i := range rigs {
		rigs[i] = newMP(t, mpOpts{self: i, net: meshPort{mesh, i}})
	}
	for _, r := range rigs {
		r.start(t)
	}
	tx1, tx2, tx3 := kvSet("a", "1"), kvSet("b", "2"), kvSet("a", "3")
	for _, tx := range [][]byte{tx1, tx2, tx3} {
		if _, err := rigs[2].n.SubmitTx(tx); err != nil {
			t.Fatal(err)
		}
	}
	low := func() types.Height {
		l := rigs[0].n.Height()
		for _, r := range rigs {
			l = min(l, r.n.Height())
		}
		return l
	}
	since, last := 0, types.Height(0)
	for low() < 6 {
		if len(mesh.q) == 0 {
			t.Fatalf("no frame is left at height %d", low())
		}
		if since++; since > 1000 {
			t.Fatalf("1000 frames delivered at height %d", low())
		}
		f := mesh.q[0]
		mesh.q = mesh.q[1:]
		for j, r := range rigs {
			if j != f.from && (f.to == -1 || f.to == j) {
				if err := r.n.OnMessage(Peer(f.from), 1, f.frame); err != nil {
					t.Fatal(err)
				}
			}
		}
		if l := low(); l != last {
			since, last = 0, l
		}
	}
	var got [][]byte
	for h := types.Height(1); h <= 6; h++ {
		ref, _, ok := rigs[0].store.Load(h)
		if !ok {
			t.Fatalf("node 0 has no block %d", h)
		}
		got = append(got, ref.Txs...)
		for i, r := range rigs {
			b, _, ok := r.store.Load(h)
			if !ok || b.Hash() != ref.Hash() {
				t.Fatalf("node %d: block %d differs", i, h)
			}
		}
	}
	if !sameTxs(got, [][]byte{tx1, tx2, tx3}) {
		t.Fatalf("the committed transactions are %x, want the three in submission order, each one time", got)
	}
	want := kvRef(kvModel{"a": "3", "b": "2"})
	for i, r := range rigs {
		a := r.n.d.App
		if a.StateHash() != want {
			t.Errorf("node %d: StateHash() %x, want %x", i, a.StateHash(), want)
		}
		if v, ok := a.Get([]byte("a")); !ok || string(v) != "3" {
			t.Errorf("node %d: Get(a) = %q, %v; want 3", i, v, ok)
		}
	}
	if mesh.txOut != [4]int{0, 0, 3, 0} {
		t.Errorf("Tx frames broadcast by node: %v, want [0 0 3 0]", mesh.txOut)
	}
}

// ---- AC-12 ------------------------------------------------------------------

// AC-12 (R-04, R-07, A-03, A-04, S-06): after a start on a store of 120 blocks the
// pool is empty and the window has the transactions of blocks 21..120.
func TestMP_AC12_StartRebuildsTheWindow(t *testing.T) {
	t1, t2 := kvSet("t1", "1"), kvSet("t2", "2")
	t20, t21 := kvSet("t20", "20"), kvSet("t21", "21") // blocks 20 (outside) and 21 (inside the window 21..120)
	specs := make([]kvSpec, 120)
	model := kvModel{}
	for i := range specs {
		switch i + 1 {
		case 10:
			specs[i].txs, model["t1"] = [][]byte{t1}, "1"
		case 115:
			specs[i].txs, model["t2"] = [][]byte{t2}, "2"
		case 20:
			specs[i].txs, model["t20"] = [][]byte{t20}, "20"
		case 21:
			specs[i].txs, model["t21"] = [][]byte{t21}, "21"
		}
		specs[i].state = kvModel{}
		for k, v := range model {
			specs[i].state[k] = v
		}
	}
	tc := buildKVChain(t, specs...)
	r := newMP(t, mpOpts{self: 1, tc: tc, blocks: 120})
	if got := consensus.Proposer(validators(4), 121, 0); got == 1 {
		t.Fatalf("fixture: the node is proposer(121, 0)")
	}
	r.start(t)
	if r.n.pool.Len() != 0 || r.net.total() != 0 {
		t.Fatalf("after Start: %d pooled, %d frames", r.n.pool.Len(), r.net.total())
	}
	r.relay(t, t2)
	if r.n.pool.Len() != 0 {
		t.Fatal("t2 (block 115, in the window) was added")
	}
	r.relay(t, t1)
	if got := r.pending(); !sameTxs(got, [][]byte{t1}) {
		t.Fatalf("pool %x, want [t1] (block 10 is older than the window)", got)
	}
	if h, err := r.n.SubmitTx(t2); h != txHash(t2) || !errors.Is(err, ErrAlreadyCommitted) {
		t.Fatalf("SubmitTx(t2) = %x, %v; want its hash and ErrAlreadyCommitted", h, err)
	}
	// Window edge: block 21 is the oldest block in the window, block 20 is outside.
	if h, err := r.n.SubmitTx(t21); h != txHash(t21) || !errors.Is(err, ErrAlreadyCommitted) {
		t.Fatalf("SubmitTx(t21) = %x, %v; want its hash and ErrAlreadyCommitted", h, err)
	}
	r.relay(t, t21)
	if got := r.pending(); !sameTxs(got, [][]byte{t1}) {
		t.Fatalf("pool %x, want [t1] (t21 is in block 21, in the window)", got)
	}
	r.relay(t, t20)
	if got := r.pending(); !sameTxs(got, [][]byte{t1, t20}) {
		t.Fatalf("pool %x, want [t1 t20] (block 20 is older than the window)", got)
	}
	if r.net.total() != 0 {
		t.Fatalf("%d frames, want none", r.net.total())
	}
}

// ---- AC-16 ------------------------------------------------------------------

// AC-16 (R-01, C2 fail-stop): after a fail-stop, SubmitTx and a relayed Tx frame
// change nothing and send nothing.
func TestMP_AC16_NoSubmissionAfterFailStop(t *testing.T) {
	r := newMP(t, mpOpts{self: 0, wal: &failingWAL{}})
	if err := r.n.Start(); !errors.Is(err, ErrStopped) {
		t.Fatalf("Start = %v, want ErrStopped", err)
	}
	before := r.net.total()
	h, err := r.n.SubmitTx(kvSet("a", "1"))
	if !errors.Is(err, ErrStopped) || h != (types.Hash{}) {
		t.Fatalf("SubmitTx = %x, %v; want the zero hash and ErrStopped", h, err)
	}
	if err := r.n.OnMessage(Unknown, 1, txFrame(t, kvSet("b", "2"))); !errors.Is(err, ErrStopped) {
		t.Fatalf("OnMessage = %v, want ErrStopped", err)
	}
	if r.n.pool.Len() != 0 || r.net.total() != before {
		t.Fatalf("%d pooled, %d new frames; want none", r.n.pool.Len(), r.net.total()-before)
	}
}
