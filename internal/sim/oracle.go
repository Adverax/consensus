package sim

// The invariant oracles of F-13 (task invariants). After a run, the sim gives the
// records that it collected to check(), a pure function of its input. The
// oracles observe only: they change no event, digest or node state (C-03). Order
// of the names in Result.Failure (A-01): agreement, integrity, validity,
// equivocation, node-alive, liveness.

import (
	"bytes"
	"fmt"
	"slices"
	"time"

	"github.com/adverax/consensus/internal/app"
	"github.com/adverax/consensus/internal/chain"
	"github.com/adverax/consensus/internal/types"
)

// Invariant names reported in Result.Failure, besides InvAgreement, InvLiveness and InvNodeAlive.
const (
	InvIntegrity    = "integrity"
	InvValidity     = "validity"
	InvEquivocation = "equivocation"
)

// invOrder is the order of A-01: the first violated name is the result.
var invOrder = [...]string{InvAgreement, InvIntegrity, InvValidity, InvEquivocation, InvNodeAlive, InvLiveness}

// Timings of the node that the liveness bound uses (A-05). They are the values
// of the sim nodes: newNode gives them to the node as P, the sync delay and the
// sync request timeout (they equal the node defaults, so no run changes).
const (
	toBase         = time.Second
	toDelta        = 500 * time.Millisecond
	retransmitP    = 500 * time.Millisecond
	syncDelay      = time.Second
	syncReqTimeout = 500 * time.Millisecond
	minNewHeights  = 3 // k of A-05 (8)
)

// Status of the time bound (A-05 (8)).
const (
	BoundChecked  = "checked"
	BoundShort    = "short"
	BoundNALoss   = "not applicable (loss)"
	BoundNAFaulty = "not applicable (faulty > f)"
)

// NodeChecks counts what the oracles checked for one node.
type NodeChecks struct {
	Commits     int // commit records checked by Agreement (both sources)
	SyncCommits int // of these, the commits of the sync source
	Integrity   int // commit records and stored blocks checked by Integrity
	SyncIntegr  int // of these, the commit records of the sync source
	Executed    int // blocks executed by Validity
	NonEmpty    int // of these, blocks with transactions
}

// Bound reports the liveness time bound of a run (A-05, A-08).
type Bound struct {
	Status  string
	T0      time.Duration
	R0      int
	B0, B1  time.Duration
	Span    time.Duration // end of the run - T0
	Checked []int         // the checked set C
	Ratio   float64       // the largest gap divided by its bound
}

// Checks are the check counts of a run (A-08).
type Checks struct {
	Nodes    [nodes]NodeChecks
	Messages int // signed messages checked for equivocation
	Bound    Bound
}

// commitRec is one commit of a node instance: a block append of either source.
type commitRec struct {
	node int
	at   time.Duration
	sync bool
	peer int // the source peer of a sync commit, -1 otherwise (read by the scenario checks only)
	b    types.Block
	c    types.Commit
}

// signedMsg is a Proposal or a Vote as a frame carries it, not yet verified.
type signedMsg struct {
	kind      types.Kind
	h         types.Height
	r, vr     types.Round // vr: the ValidRound of a proposal
	val       types.Value
	validator types.ValidatorIndex
	sig       types.Signature
}

// roundRec tells that node was in round r of height h at time at (a timeout
// schedule, or a proposal or vote that it sent).
type roundRec struct {
	node int
	at   time.Duration
	h    types.Height
	r    types.Round
}

// stored is the block store of a node that is up at the end.
type stored struct {
	blocks  []types.Block
	commits []types.Commit
	err     error
}

// oracleInput is what the sim collects for the oracles (A-03).
type oracleInput struct {
	vs      types.ValidatorSet
	chainID string
	genesis types.Hash
	honest  [nodes]bool
	commits []commitRec // in time order
	msgs    []signedMsg
	rounds  []roundRec
	stored  [nodes]*stored // nil: the node is down at the end, or not honest
	faults  Faults
	end     time.Duration // virtual time at the end of the run
	vcMemo  map[string]bool
}

// verdict is the outcome of the oracles: the detail of each name in invOrder
// ("" for a name that holds), and the counts.
type verdict struct {
	detail [len(invOrder)]string
	checks Checks
}

func slot(name string) int { return slices.Index(invOrder[:], name) }

// check runs the oracles on the input.
func (in *oracleInput) check() verdict {
	var v verdict
	v.detail[slot(InvAgreement)] = in.agreement(&v.checks)
	v.detail[slot(InvIntegrity)] = in.integrity(&v.checks)
	v.detail[slot(InvValidity)] = in.validity(&v.checks)
	v.detail[slot(InvEquivocation)] = in.equivocation(&v.checks)
	for i, st := range in.stored {
		if st != nil && st.err != nil && v.detail[slot(InvNodeAlive)] == "" {
			v.detail[slot(InvNodeAlive)] = fmt.Sprintf("node %d: block store: %v", i, st.err)
		}
	}
	v.detail[slot(InvLiveness)] = in.liveness(&v.checks)
	return v
}

// first is the first violated name of the verdict, with its detail.
func (v verdict) first() (name, detail string) {
	for i, d := range v.detail {
		if d != "" {
			return invOrder[i], d
		}
	}
	return "", ""
}

// ---- Agreement (R-02)

// agreement: for each height, all commits of honest validators (each instance,
// both sources, each height) have one block hash.
func (in *oracleInput) agreement(ck *Checks) (detail string) {
	type first struct {
		node int
		hash types.Hash
	}
	seen := map[types.Height]first{}
	for _, r := range in.commits {
		if !in.honest[r.node] {
			continue
		}
		ck.Nodes[r.node].Commits++
		if r.sync {
			ck.Nodes[r.node].SyncCommits++
		}
		h, bh := r.b.Header.Height, r.b.Hash()
		f, ok := seen[h]
		if !ok {
			seen[h] = first{r.node, bh}
		} else if f.hash != bh && detail == "" {
			detail = fmt.Sprintf("height %d: node %d commits block %x and node %d commits block %x", h, f.node, f.hash[:6], r.node, bh[:6])
		}
	}
	return detail
}

// ---- Integrity (R-03)

// verifyCommit is chain.VerifyCommit with a memo: the nodes commit the same block and
// the LastCommit of a block is the certificate of the block before, so most
// certificates repeat (the result depends only on the three arguments).
func (in *oracleInput) verifyCommit(h types.Height, bh types.Hash, c types.Commit) bool {
	enc, err := c.Encode()
	if err != nil { // a certificate that does not encode has no valid form
		return chain.VerifyCommit(in.vs, in.chainID, h, bh, c)
	}
	k := fmt.Sprintf("%d|%x|%s", h, bh, enc)
	ok, known := in.vcMemo[k]
	if !known {
		if in.vcMemo == nil {
			in.vcMemo = map[string]bool{}
		}
		ok = chain.VerifyCommit(in.vs, in.chainID, h, bh, c)
		in.vcMemo[k] = ok
	}
	return ok
}

// blockProblem checks one block with its commit certificate (R-03 (0)-(3)); prevOK
// tells if a hash is the block of height h-1 that the same validator committed.
func (in *oracleInput) blockProblem(h types.Height, b types.Block, c types.Commit, prevOK func(types.Hash) bool) string {
	if b.Header.Height != h {
		return fmt.Sprintf("the block has height %d", b.Header.Height)
	}
	if !in.verifyCommit(h, b.Hash(), c) {
		return "the commit certificate is not valid"
	}
	if h == 1 {
		switch {
		case b.Header.PrevHash != in.genesis:
			return "PrevHash is not the genesis hash"
		case !b.LastCommit.IsEmpty():
			return "LastCommit is not empty"
		case b.Header.LastCommitHash != types.Hash{}:
			return "LastCommitHash is not zero"
		}
		return ""
	}
	if !in.verifyCommit(h-1, b.Header.PrevHash, b.LastCommit) {
		return "the LastCommit certificate is not valid"
	}
	if lch, err := b.LastCommit.Hash(); err != nil || lch != b.Header.LastCommitHash {
		return "LastCommitHash is not the hash of the LastCommit"
	}
	if !prevOK(b.Header.PrevHash) {
		return "PrevHash is not the block of the previous height that the node committed"
	}
	return ""
}

// integrity: each commit record, and at the end each stored block of a node that is up.
func (in *oracleInput) integrity(ck *Checks) (detail string) {
	committed := map[[2]uint64]map[types.Hash]bool{} // (node, height) -> hashes that the node committed
	for _, r := range in.commits {
		k := [2]uint64{uint64(r.node), uint64(r.b.Header.Height)}
		if committed[k] == nil {
			committed[k] = map[types.Hash]bool{}
		}
		committed[k][r.b.Hash()] = true
	}
	bad := func(node int, h types.Height, source, p string) {
		if detail == "" {
			detail = fmt.Sprintf("node %d height %d (%s): %s", node, h, source, p)
		}
	}
	for _, r := range in.commits {
		if !in.honest[r.node] {
			continue
		}
		ck.Nodes[r.node].Integrity++
		h := r.b.Header.Height
		source := "commit"
		if r.sync {
			source = "sync commit"
			ck.Nodes[r.node].SyncIntegr++
		}
		prevOK := func(p types.Hash) bool { return committed[[2]uint64{uint64(r.node), uint64(h - 1)}][p] }
		if p := in.blockProblem(h, r.b, r.c, prevOK); p != "" {
			bad(r.node, h, source, p)
		}
	}
	for i, st := range in.stored {
		if st == nil || !in.honest[i] || st.err != nil {
			continue
		}
		for k, b := range st.blocks {
			h := types.Height(k + 1)
			ck.Nodes[i].Integrity++
			prev := in.genesis
			if k > 0 {
				prev = st.blocks[k-1].Hash()
			}
			if p := in.blockProblem(h, b, st.commits[k], func(x types.Hash) bool { return x == prev }); p != "" {
				bad(i, h, "stored block", p)
			}
		}
	}
	return detail
}

// ---- Validity (R-04)

// validity: the blocks that each honest validator committed, in height order,
// obey the kv-app rules (A-04: an own application instance executes them).
func (in *oracleInput) validity(ck *Checks) (detail string) {
	for n := 0; n < nodes && detail == ""; n++ {
		if !in.honest[n] {
			continue
		}
		blocks := map[types.Height]types.Block{}
		for _, r := range in.commits {
			if _, ok := blocks[r.b.Header.Height]; r.node == n && !ok {
				blocks[r.b.Header.Height] = r.b
			}
		}
		kv := app.NewKV()
		for h := types.Height(1); detail == ""; h++ {
			b, ok := blocks[h]
			if !ok {
				break
			}
			ck.Nodes[n].Executed++
			if len(b.Txs) > 0 {
				ck.Nodes[n].NonEmpty++
			}
			bad := func(p string, args ...any) {
				detail = fmt.Sprintf("node %d height %d: ", n, h) + fmt.Sprintf(p, args...)
			}
			sh, err := kv.Execute(b)
			switch {
			case b.Header.ChainID != in.chainID:
				bad("chain ID %q", b.Header.ChainID)
			case b.Header.TxsHash != types.TxsHash(b.Txs):
				bad("TxsHash is not the hash of the transactions")
			case err != nil:
				bad("the application refuses the block: %v", err)
			case sh != b.Header.StateHash:
				bad("StateHash is not the state hash after the transactions")
			default:
				if err := kv.Apply(b); err != nil {
					bad("the application cannot apply the block: %v", err)
				}
			}
		}
	}
	return detail
}

// ---- no honest equivocation (R-05)

func (m signedMsg) signBytes(chainID string) ([]byte, error) {
	if m.kind == types.KindProposal {
		return types.Proposal{Height: m.h, Round: m.r, ValidRound: m.vr, Value: m.val.Hash, Validator: m.validator}.SignBytes(chainID)
	}
	return types.Vote{Kind: m.kind, Height: m.h, Round: m.r, Value: m.val, Validator: m.validator}.SignBytes(chainID)
}

func (m signedMsg) String() string {
	v := "nil"
	if m.val.Present {
		v = fmt.Sprintf("%x", m.val.Hash[:6])
	}
	if m.kind == types.KindProposal {
		return fmt.Sprintf("value %s valid round %d", v, m.vr)
	}
	return "value " + v
}

var kindNames = map[types.Kind]string{types.KindProposal: "proposal", types.KindPrevote: "prevote", types.KindPrecommit: "precommit"}

// equivocation: two messages with a valid signature of one honest validator, equal
// (kind, height, round, validator) and different sign bytes (C7). The messages are
// the frames that were sent or delivered, and the precommit entries of the
// certificates that honest validators committed. A signature is verified only for
// a key that has two different sign bytes.
func (in *oracleInput) equivocation(ck *Checks) (detail string) {
	type key struct {
		kind types.Kind
		h    types.Height
		r    types.Round
		v    types.ValidatorIndex
	}
	type cand struct {
		sb  []byte
		msg signedMsg
	}
	cands := map[key][]cand{}
	var order []key // the keys in the order of their first message
	have := map[string]bool{}
	msgs := slices.Clone(in.msgs)
	cert := func(c types.Commit) {
		for _, s := range c.Sigs {
			msgs = append(msgs, signedMsg{kind: types.KindPrecommit, h: c.Height, r: c.Round, val: types.ValueOf(c.BlockHash), validator: s.Validator, sig: s.Sig})
		}
	}
	for _, r := range in.commits {
		if in.honest[r.node] {
			cert(r.c)
			cert(r.b.LastCommit)
		}
	}
	for _, m := range msgs {
		if int(m.validator) >= nodes || !in.honest[m.validator] {
			continue
		}
		sb, err := m.signBytes(in.chainID)
		if err != nil {
			continue
		}
		if id := string(sb) + string(m.sig[:]); !have[id] { // a retransmission has the same bytes
			have[id] = true
			ck.Messages++
			k := key{m.kind, m.h, m.r, m.validator}
			if cands[k] == nil {
				order = append(order, k)
			}
			cands[k] = append(cands[k], cand{sb, m})
		}
	}
	for _, k := range order {
		var valid []cand
		for _, c := range cands[k] {
			if len(cands[k]) > 1 && types.VerifySig(in.vs.Keys[k.v], c.sb, c.msg.sig) && !slices.ContainsFunc(valid, func(o cand) bool { return bytes.Equal(o.sb, c.sb) }) {
				valid = append(valid, c)
			}
		}
		if len(valid) > 1 && detail == "" {
			detail = fmt.Sprintf("validator %d signs two %ss of height %d round %d: %s and %s", k.v, kindNames[k.kind], k.h, k.r, valid[0].msg, valid[1].msg)
		}
	}
	return detail
}

// ---- Liveness time bound (R-06 (b), A-05)

// bounds is B0 and B1 of A-05 (4)-(6) for n validators, f faulty, the message
// delay bound delta after T0, and the highest round r0 at T0.
func bounds(delta time.Duration, f, r0 int) (b0, b1 time.Duration) {
	d := delta + retransmitP
	y := d + 2*(syncDelay+time.Duration(nodes-1)*syncReqTimeout) + 2*delta
	t := func(r int) time.Duration { return toBase + time.Duration(r)*toDelta }
	rd := 0
	for t(rd) < 2*d {
		rd++
	}
	sum := func(from int) (s time.Duration) {
		for r := from; r <= from+rd+f+1; r++ {
			s += 3*t(r) + 3*d
		}
		return s
	}
	return d + y + sum(r0), d + y + sum(0)
}

// liveness is the time bound (b) of R-06. Part (a), the target height, is the stop
// rule of the run.
func (in *oracleInput) liveness(ck *Checks) string {
	f, b := in.faults, &ck.Bound
	// A-05 (1): T0.
	if f.HasGST {
		b.T0 = f.GST
	}
	down := map[int]bool{} // down at the end: a crash with no restart
	for _, c := range f.Crashes {
		if c.At > in.end { // the crash did not happen in this run
			continue
		}
		b.T0 = max(b.T0, c.At)
		if c.RestartAt != 0 && c.RestartAt <= in.end {
			b.T0 = max(b.T0, c.RestartAt)
		} else {
			down[c.Node] = true
		}
	}
	b.Span = in.end - b.T0
	// A-05 (3): the checked set.
	faulty := 0
	for i := range in.honest {
		if in.honest[i] && !down[i] {
			b.Checked = append(b.Checked, i)
		} else {
			faulty++
		}
	}
	// A-05 (2): loss after T0 gives no bound.
	lossless := f.HasGST && f.PostLoss == 0 || !f.HasGST && f.PreLoss == 0 && len(f.Partitions) == 0
	switch {
	case !lossless:
		b.Status = BoundNALoss
		return ""
	case faulty > in.vs.F():
		b.Status = BoundNAFaulty
		return ""
	}
	// A-05 (5): R0, the highest round at T0 of the height that each honest node is in.
	for n := range in.honest {
		if !in.honest[n] {
			continue
		}
		var top types.Height
		for _, r := range in.commits {
			if r.node == n && r.at <= b.T0 {
				top = max(top, r.b.Header.Height)
			}
		}
		for _, r := range in.rounds {
			if r.node == n && r.at <= b.T0 && r.h == top+1 {
				b.R0 = max(b.R0, int(r.r))
			}
		}
	}
	delta := f.Delta
	if !f.HasGST {
		delta = f.Delay.Max
		if f.Delay == (Delay{}) {
			delta = defaultDelay.Max
		}
	}
	b.B0, b.B1 = bounds(delta, in.vs.F(), b.R0)
	// A-05 (6), (7): the gaps of each checked node, the open gap included.
	detail, enough := "", true
	for _, n := range b.Checked {
		prev, top, news, bound := b.T0, types.Height(0), 0, b.B0
		gap := func(to time.Duration, what string) {
			g := to - prev
			b.Ratio = max(b.Ratio, float64(g)/float64(bound))
			if g > bound && detail == "" {
				detail = fmt.Sprintf("node %d: %s of %v after %v exceeds the bound %v", n, what, g, prev, bound)
			}
		}
		for _, r := range in.commits {
			if r.node != n || r.b.Header.Height <= top {
				continue
			}
			top = r.b.Header.Height
			if r.at > b.T0 {
				gap(r.at, fmt.Sprintf("gap before height %d", top))
				prev, bound, news = r.at, b.B1, news+1
			}
		}
		gap(in.end, "open gap")
		enough = enough && news >= minNewHeights
	}
	b.Status = BoundShort
	if enough && b.Span > b.B0 {
		b.Status = BoundChecked
	}
	return detail
}

// ---- collection of the oracle input (A-03)

// collector keeps the records of the run that the oracles read.
type collector struct {
	commits   []commitRec
	msgs      []signedMsg
	rounds    []roundRec
	seenMsg   map[signedMsg]bool
	seenFrame map[[34]byte]bool // (frame hash, node, sent)
	seenRnd   map[[3]uint64]bool
}

// decodeSigned reads the Proposal or Vote that a frame carries (false: another
// frame type, or a frame that does not decode).
func decodeSigned(frame []byte) (signedMsg, bool) {
	typ, body, err := types.DecodeFrame(frame)
	if err != nil {
		return signedMsg{}, false
	}
	switch typ {
	case types.FrameProposal:
		if m, err := types.DecodeProposal(body); err == nil {
			p := m.Proposal.Proposal
			return signedMsg{kind: types.KindProposal, h: p.Height, r: p.Round, vr: p.ValidRound, val: types.ValueOf(p.Value), validator: p.Validator, sig: m.Proposal.Sig}, true
		}
	case types.FrameVote:
		if m, err := types.DecodeVote(body); err == nil {
			v := m.Vote.Vote
			return signedMsg{kind: v.Kind, h: v.Height, r: v.Round, val: v.Value, validator: v.Validator, sig: m.Vote.Sig}, true
		}
	}
	return signedMsg{}, false
}

// frame keeps the signed message of a frame that a node sent or that the sim
// delivered; fh is the SHA-256 of the frame. A frame that a node sends again
// (retransmission) is not decoded again.
func (c *collector) frame(node int, at time.Duration, sent bool, fh []byte, frame []byte) {
	var k [34]byte
	copy(k[:], fh)
	k[32] = byte(node)
	if sent {
		k[33] = 1
	}
	if c.seenFrame == nil {
		c.seenFrame, c.seenMsg = map[[34]byte]bool{}, map[signedMsg]bool{}
	}
	if c.seenFrame[k] {
		return
	}
	c.seenFrame[k] = true
	m, ok := decodeSigned(frame)
	if !ok {
		return
	}
	if !c.seenMsg[m] {
		c.seenMsg[m] = true
		c.msgs = append(c.msgs, m)
	}
	if sent {
		c.round(node, at, m.h, m.r)
	}
}

// round keeps the first time of each (node, height, round).
func (c *collector) round(node int, at time.Duration, h types.Height, r types.Round) {
	k := [3]uint64{uint64(node), uint64(h), uint64(r)}
	if c.seenRnd == nil {
		c.seenRnd = map[[3]uint64]bool{}
	}
	if !c.seenRnd[k] {
		c.seenRnd[k] = true
		c.rounds = append(c.rounds, roundRec{node, at, h, r})
	}
}

// oracleInput makes the input of the oracles at the end of the run. A node that
// is up gives its stored blocks (a read error is kept for the check).
func (s *sim) oracleInput() oracleInput {
	in := oracleInput{vs: s.vs, chainID: chainID, genesis: s.gen, honest: s.honest, commits: s.col.commits, msgs: s.col.msgs,
		rounds: s.col.rounds, faults: s.faults, end: s.now}
	for i := range s.nodes {
		if s.down[i] || !s.honest[i] {
			continue
		}
		st := &stored{}
		in.stored[i] = st
		top, err := s.stores[i].Height()
		for h := types.Height(1); err == nil && h <= top; h++ {
			var b types.Block
			var c types.Commit
			if b, c, err = s.stores[i].Load(h); err == nil {
				st.blocks, st.commits = append(st.blocks, b), append(st.commits, c)
			}
		}
		st.err = err
	}
	return in
}

// verdict runs the oracles and sets the failure of the result: the first name in
// invOrder, from the oracles and from the run itself (liveness or node-alive).
func (s *sim) verdict(res Result) Result {
	in := s.oracleInput()
	if s.tweak != nil {
		s.tweak(&in)
	}
	v := in.check()
	res.Checks = v.checks
	if k := slot(res.Failure); k >= 0 {
		v.detail[k] = res.Detail
	}
	res.Failure, res.Detail = v.first()
	if s.scn != nil { // the expected result of a named scenario comes after the F-13 names (A-02)
		res = s.scenarioVerdict(res)
	}
	if s.mix != nil && s.mix.stop == stopWorkload { // after the scenario check (A-03 (4))
		in := s.wlInput()
		if s.wlTweak != nil {
			s.wlTweak(&in)
		}
		var d string
		if s.wlStats, d = in.check(); res.Failure == "" && d != "" {
			res.Failure, res.Detail = InvWorkload, d
		}
	}
	return res
}
