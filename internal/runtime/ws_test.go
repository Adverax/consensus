package runtime

// Tests of wal-signguard phase 3 for the real runtime: AC-12 (a restart on the
// data directory re-signs the loaded intents), AC-23 (no read of a store entry
// before restart step 1; the status before the start) and AC-15 (b) (no key in
// the logs). Real TCP on 127.0.0.1 and real files in t.TempDir().

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/api"
	"github.com/adverax/consensus/internal/consensus"
	"github.com/adverax/consensus/internal/node"
	"github.com/adverax/consensus/internal/types"
	"github.com/adverax/consensus/internal/wal"
)

// ---- a disk port that logs its calls -----------------------------------------------

// callLog is the log of the port calls of one runtime (a test hook around wal.Disk).
type callLog struct {
	mu  sync.Mutex
	ops []string
}

func (l *callLog) add(s string) {
	l.mu.Lock()
	l.ops = append(l.ops, s)
	l.mu.Unlock()
}

func (l *callLog) snapshot() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Clone(l.ops)
}

type loggedDisk struct {
	wal.Disk
	l          *callLog
	failCreate *atomic.Bool // when set, CreateExcl fails (a disk error on the sign path)
	failSync   string       // when set, the Sync of the directory with this name fails
}

func (d loggedDisk) ReadFile(dir, name string) ([]byte, error) {
	d.l.add("ReadFile " + dir + "/" + name)
	return d.Disk.ReadFile(dir, name)
}

func (d loggedDisk) ReadDir(dir string) ([]string, error) {
	d.l.add("ReadDir " + dir)
	return d.Disk.ReadDir(dir)
}

func (d loggedDisk) CreateExcl(dir, name string) (wal.File, error) {
	if d.failCreate != nil && d.failCreate.Load() {
		d.l.add("CreateExcl " + dir + "/" + name + " (injected error)")
		return nil, errors.New("injected disk error")
	}
	return d.Disk.CreateExcl(dir, name)
}

func (d loggedDisk) OpenDir(dir string) (wal.Dir, error) {
	dd, err := d.Disk.OpenDir(dir)
	if err != nil {
		return nil, err
	}
	return loggedDir{Dir: dd, dir: dir, l: d.l, fail: d.failSync == dir}, nil
}

type loggedDir struct {
	wal.Dir
	dir  string
	l    *callLog
	fail bool
}

func (d loggedDir) Sync() error {
	d.l.add("DirSync " + d.dir)
	if d.fail {
		d.l.add("DirSync " + d.dir + " (injected error)")
		return errors.New("injected directory sync error")
	}
	return d.Dir.Sync()
}

// ---- helpers -----------------------------------------------------------------------

// tapNet gives each frame that the node sends to a test function.
type tapNet struct {
	node.Network
	tap func(frame []byte)
}

func (n tapNet) Send(to types.ValidatorIndex, frame []byte) { n.tap(frame); n.Network.Send(to, frame) }
func (n tapNet) Broadcast(frame []byte)                     { n.tap(frame); n.Network.Broadcast(frame) }

// muteNet drops the frames of its node while mute is set (a test hook around node.Network).
type muteNet struct {
	node.Network
	mute *atomic.Bool
}

func (n muteNet) Send(to types.ValidatorIndex, frame []byte) {
	if !n.mute.Load() {
		n.Network.Send(to, frame)
	}
}

func (n muteNet) Broadcast(frame []byte) {
	if !n.mute.Load() {
		n.Network.Broadcast(frame)
	}
}

// signedPart returns the sign bytes and the signature of a vote or proposal frame of validator self.
func signedPart(frame []byte, self types.ValidatorIndex) (signBytes []byte, sig types.Signature, ok bool) {
	typ, body, err := types.DecodeFrame(frame)
	if err != nil {
		return nil, sig, false
	}
	switch typ {
	case types.FrameProposal:
		m, err := types.DecodeProposal(body)
		if err != nil || m.Proposal.Proposal.Validator != self {
			return nil, sig, false
		}
		sb, err := m.Proposal.Proposal.SignBytes(m.ChainID)
		return sb, m.Proposal.Sig, err == nil
	case types.FrameVote:
		m, err := types.DecodeVote(body)
		if err != nil || m.Vote.Vote.Validator != self {
			return nil, sig, false
		}
		sb, err := m.Vote.Vote.SignBytes(m.ChainID)
		return sb, m.Vote.Sig, err == nil
	}
	return nil, sig, false
}

// logEvents returns the `event` fields and the numbers of the JSON log lines of one event name.
func logEvents(text, event string) []map[string]any {
	var out []map[string]any
	sc := bufio.NewScanner(strings.NewReader(text))
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		var m map[string]any
		if json.Unmarshal(sc.Bytes(), &m) == nil && m["event"] == event {
			out = append(out, m)
		}
	}
	return out
}

// noKey fails the test if the text holds the seed or the private key in a usual form.
func noKey(t *testing.T, what, text string, key []byte, seed []byte) {
	t.Helper()
	if text == "" {
		t.Errorf("%s: no log text, the key scan checks nothing", what)
	}
	for kind, secret := range map[string][]byte{"seed": seed, "private key": key} {
		for form, needle := range map[string]string{
			"hex":           hex.EncodeToString(secret),
			"base64":        base64.StdEncoding.EncodeToString(secret),
			"base64-raw":    base64.RawStdEncoding.EncodeToString(secret),
			"base64-url":    base64.URLEncoding.EncodeToString(secret),
			"base64-rawurl": base64.RawURLEncoding.EncodeToString(secret),
			"raw bytes":     string(secret),
		} {
			if strings.Contains(text, needle) {
				t.Errorf("%s: the log contains the %s in %s form", what, kind, form)
			}
		}
	}
}

// ---- AC-12 -------------------------------------------------------------------------

// TestWS_AC12_RestartResignsLoadedIntents (R-05, F-09, S-06): four runtimes with real
// TCP and a data directory for each; node 3 stops after it signed a message of
// height 3 or more; a new runtime for node 3 starts on the same directory and the
// same address. The restart event gives B and the count of the intents in segment
// B+1; node 3 sends each of them again with the same sign bytes and signature; its
// height is at least B and the block hash at B is the one of the block file.
func TestWS_AC12_RestartResignsLoadedIntents(t *testing.T) {
	var lns [nodes]net.Listener
	var addrs [nodes]string
	for i := range lns {
		lns[i] = listen(t, "127.0.0.1:0")
		addrs[i] = lns[i].Addr().String()
	}
	c := newCluster(t, addrs)
	c.interval = 200 * time.Millisecond

	// The signer hook of node 3: it records each new signature of height 3 or more
	// and, at the first one, stops the runtime (the signature is made after Persist returned).
	var mu sync.Mutex
	signed := map[string]types.Signature{}
	var cancel3 atomic.Pointer[context.CancelFunc]
	var frames = map[string]bool{} // sign bytes + signature that node 3 sent after the last start
	// Node 3 sends a loaded intent again only at its retransmission tick, and only
	// while it is at height B+1 (the own proposals and the known votes end with the
	// height). The nodes 0..2 keep a quorum of 3 and go on without node 3. If they
	// send their votes to the new runtime of node 3, it can commit height B+1 before
	// its first tick, and the frames of the intents never appear: a race of the
	// test (seen once on Linux). So the outbound consensus frames of the nodes 0..2
	// stop when node 3 makes the signature that stops it (their links stay up, so
	// the start barrier of the new runtime passes), and they resume only before a
	// repeat of the start (the repeat rule of AC-12 needs a node 3 that can sign).
	var mute atomic.Bool
	c.hook = func(i int, cfg *Config) {
		if i != 3 {
			cfg.WrapNetwork = func(n node.Network) node.Network { return muteNet{Network: n, mute: &mute} }
			return
		}
		cfg.signHook = func(sb []byte, sig types.Signature) {
			body, err := types.DecodeSignBytes(sb)
			mu.Lock()
			_, old := signed[string(sb)]
			signed[string(sb)] = sig
			mu.Unlock()
			if err != nil || old {
				return
			}
			h := types.Height(0)
			if body.Proposal != nil {
				h = body.Proposal.Height
			} else if body.Vote != nil {
				h = body.Vote.Height
			}
			if h >= 3 {
				if f := cancel3.Load(); f != nil {
					mute.Store(true)
					(*f)()
				}
			}
		}
		cfg.WrapNetwork = func(n node.Network) node.Network {
			return tapNet{Network: n, tap: func(frame []byte) {
				if sb, sig, ok := signedPart(frame, 3); ok {
					mu.Lock()
					frames[string(sb)+string(sig[:])] = true
					mu.Unlock()
				}
			}}
		}
	}
	for i := range lns {
		c.start(i, lns[i], nil)
	}
	f := c.nodes[3].cancel
	cancel3.Store(&f)

	gh, err := c.g.Hash()
	if err != nil {
		t.Fatal(err)
	}
	var (
		blockB  types.Height
		hashB   types.Hash
		intents []wal.Intent
		fileB   []byte // the bytes of block file B before the restart
	)
	stop3 := func() {
		tn := c.nodes[3]
		err := <-tn.done
		tn.done <- err // the cleanup of the cluster reads it again
		if err != nil {
			t.Fatalf("node 3 stopped with an error: %v", err)
		}
		tn.http.Close()
	}
	inspect := func() {
		osd, err := wal.NewOSDisk(c.dir(3))
		if err != nil {
			t.Fatal(err)
		}
		fb := wal.NewFileBlocks(osd, gh)
		if blockB, err = fb.Height(); err != nil {
			t.Fatal(err)
		}
		if hashB, err = fb.LastHash(); err != nil {
			t.Fatal(err)
		}
		if fileB, err = osd.ReadFile("blocks", strconv.FormatUint(uint64(blockB), 10)+".blk"); err != nil {
			t.Fatal(err)
		}
		intents = nil
		fw := wal.NewFileWAL(osd)
		segs, err := fw.Segments()
		if err != nil {
			t.Fatal(err)
		}
		if slices.Contains(segs, blockB+1) {
			if intents, _, err = fw.Load(blockB + 1); err != nil {
				t.Fatal(err)
			}
		}
	}

	c.waitFor("node 3 signs a message of height 3 or more and stops", func() bool { return len(c.nodes[3].done) > 0 })
	stop3()
	inspect()
	// The segment B+1 can be absent (a commit came between the signature and the stop):
	// start node 3 again and stop it again, not more than 3 times.
	for attempt := 1; len(intents) == 0 && attempt <= 3; attempt++ {
		t.Logf("attempt %d: no intent in segment %d; start node 3 again", attempt, blockB+1)
		mute.Store(false)
		var ln net.Listener
		c.waitFor("node 3 binds its port", func() bool {
			var err error
			ln, err = net.Listen("tcp", addrs[3])
			return err == nil
		})
		c.start(3, ln, nil)
		f := c.nodes[3].cancel
		cancel3.Store(&f)
		c.waitFor("node 3 signs a new message of height 3 or more and stops", func() bool { return len(c.nodes[3].done) > 0 })
		stop3()
		inspect()
	}
	if len(intents) == 0 {
		t.Fatalf("no restart state with an intent in segment %d in 4 stops", blockB+1)
	}
	t.Logf("B = %d, %d intents in segment %d", blockB, len(intents), blockB+1)
	mu.Lock()
	before := map[string]types.Signature{}
	for _, in := range intents {
		sig, ok := signed[string(in.SignBytes)]
		if !ok {
			t.Errorf("the signer hook of node 3 did not see the sign bytes of a stored intent")
		}
		before[string(in.SignBytes)] = sig
	}
	frames = map[string]bool{}
	mu.Unlock()

	// The new runtime for node 3: same directory, same address. The tap (WrapNetwork) is
	// in the configuration before Start, and the frame map was cleared above. The
	// peers are still muted (see the hook), so node 3 stays at height B+1 until it
	// sends its frames.
	cancel3.Store(nil)
	var ln net.Listener
	c.waitFor("node 3 binds its port", func() bool {
		var err error
		ln, err = net.Listen("tcp", addrs[3])
		return err == nil
	})
	c.start(3, ln, nil)
	tn := c.nodes[3]
	c.waitFor("node 3 sends each loaded intent again", func() bool {
		mu.Lock()
		defer mu.Unlock()
		for sb, sig := range before {
			if !frames[sb+string(sig[:])] {
				return false
			}
		}
		return true
	})
	select {
	case err := <-tn.done:
		t.Fatalf("the new runtime of node 3 ended: %v", err)
	default:
	}
	if !tn.rt.Diag().Started {
		t.Error("the runtime of node 3 has not started")
	}
	// The restart event: B and the number of the loaded intents.
	evs := logEvents(tn.dec.logText(), "restart_done")
	if len(evs) != 1 {
		t.Fatalf("%d restart_done lines, want 1", len(evs))
	}
	if h, n := evs[0]["height"], evs[0]["intents"]; h != float64(blockB) || n != float64(len(intents)) {
		t.Errorf("restart_done: height %v, intents %v; want %d and %d", h, n, blockB, len(intents))
	}
	// The height and the block hash at B.
	c.waitFor("the status of node 3 at height B or more", func() bool { return tn.rt.Diag().Height >= uint64(blockB) })
	if st := c.status(3); st.Height == uint64(blockB) && st.LastBlockHash != hex.EncodeToString(hashB[:]) {
		t.Errorf("status at height %d: hash %s, the block file has %x", blockB, st.LastBlockHash, hashB)
	} else if st.Height < uint64(blockB) {
		t.Errorf("status height %d below B = %d", st.Height, blockB)
	}
	// AC-15 (b): the log of the node that restarted holds no key material.
	noKey(t, "node 3 restart log", tn.dec.logText(), c.keys[3], c.keys[3].Seed())
	// After the final stop, block B of the data directory of node 3 is the block
	// that it had before the restart, whatever its height now.
	tn.cancel()
	if err := <-tn.done; err != nil {
		t.Fatalf("node 3 stopped with an error: %v", err)
	}
	tn.done <- nil // the cleanup of the cluster reads it again
	osd, err := wal.NewOSDisk(c.dir(3))
	if err != nil {
		t.Fatal(err)
	}
	blkB, _, err := wal.NewFileBlocks(osd, gh).Load(blockB)
	if err != nil {
		t.Fatalf("Load(%d) after the final stop: %v", blockB, err)
	}
	if got := blkB.Hash(); got != hashB {
		t.Errorf("block %d after the final stop has hash %x, before the restart %x", blockB, got, hashB)
	}
	if after, err := osd.ReadFile("blocks", strconv.FormatUint(uint64(blockB), 10)+".blk"); err != nil || !bytes.Equal(after, fileB) {
		t.Errorf("block file %d changed across the restart (read error %v)", blockB, err)
	}
}

// ---- AC-23 -------------------------------------------------------------------------

// chainFiles makes the files of a data directory: blocks 1..2 and the segment 3 of
// validator self (one prevote for nil at height 3, round 0). It returns the hash of block 2.
func chainFiles(t *testing.T, dir string, g Genesis, self types.ValidatorIndex) types.Hash {
	t.Helper()
	gh, err := g.Hash()
	if err != nil {
		t.Fatal(err)
	}
	osd, err := wal.NewOSDisk(dir)
	if err != nil {
		t.Fatal(err)
	}
	fb := wal.NewFileBlocks(osd, gh)
	prev := gh
	var last types.Hash
	for h := types.Height(1); h <= 2; h++ {
		b := types.Block{Header: types.Header{ChainID: g.ChainID, Height: h, PrevHash: prev, TxsHash: types.TxsHash(nil)}}
		if h > 1 {
			b.LastCommit = types.Commit{Height: h - 1, Round: 0, BlockHash: prev, Sigs: []types.CommitSig{{Validator: 0}, {Validator: 1}, {Validator: 2}}}
			lc, err := b.LastCommit.Hash()
			if err != nil {
				t.Fatal(err)
			}
			b.Header.LastCommitHash = lc
		}
		commit := types.Commit{Height: h, Round: 0, BlockHash: b.Hash(), Sigs: []types.CommitSig{{Validator: 0}, {Validator: 1}, {Validator: 2}}}
		if err := fb.Append(b, commit); err != nil {
			t.Fatal(err)
		}
		prev, last = b.Hash(), b.Hash()
	}
	sb, err := types.Vote{Kind: types.KindPrevote, Height: 3, Round: 0, Validator: self}.SignBytes(g.ChainID)
	if err != nil {
		t.Fatal(err)
	}
	snap := consensus.Snapshot{H: 3, R: 0, Step: consensus.StepPrevote, LockedRound: types.NoRound, ValidRound: types.NoRound}
	if err := wal.NewFileWAL(osd).Persist(wal.Intent{H: 3, SignBytes: sb, Snap: snap}); err != nil {
		t.Fatal(err)
	}
	return last
}

// spies makes three Hello-only peers (they accept the connections of the node and
// send nothing) for the validators 1, 2 and 3, and a listener for validator 0.
func spies(t *testing.T) (ln0 net.Listener, addrs [nodes]string) {
	t.Helper()
	ln0 = listen(t, "127.0.0.1:0")
	addrs[0] = ln0.Addr().String()
	for i := 1; i < nodes; i++ {
		addrs[i] = newSpyPeer(t).ln.Addr().String()
	}
	return ln0, addrs
}

func hasPrefixAny(s string, prefixes ...string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

// TestWS_AC23_NoStoreReadBeforeRestartStep1 (R-04, A-09, C2 restart step 1): the
// real runtime on the OS adapter, on a data directory with the blocks 1..2 and the
// segment 3. The call log of the disk port has no ReadFile of a wal/ or blocks/
// entry before the directory syncs of blocks/ and wal/. Until node.Start returns,
// the status is height 0 with the genesis hash; after it, height 2 and the hash of block 2.
func TestWS_AC23_NoStoreReadBeforeRestartStep1(t *testing.T) {
	ln0, addrs := spies(t)
	c := newCluster(t, addrs)
	hash2 := chainFiles(t, c.dir(0), c.g, 0)
	gh, err := c.g.Hash()
	if err != nil {
		t.Fatal(err)
	}
	log := &callLog{}
	c.hook = func(i int, cfg *Config) {
		cfg.wrapDisk = func(d wal.Disk) wal.Disk { return loggedDisk{Disk: d, l: log} }
	}
	var beforeStart []string
	var statusBefore, statusHTTP api.Status
	c.start(0, ln0, func(rt *Runtime) { // on the loop goroutine, just before node.Start
		beforeStart = log.snapshot()
		statusBefore, _ = rt.Status(context.Background())
		w := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/status", nil)
		req.Host = "127.0.0.1" // client-api C-02: a loopback Host (the default is example.com)
		api.Handler(rt).ServeHTTP(w, req)
		_ = json.Unmarshal(w.Body.Bytes(), &statusHTTP)
	})
	c.waitFor("the published status height 2", func() bool { return c.nodes[0].rt.Diag().Height >= 2 })

	for _, op := range beforeStart {
		if hasPrefixAny(op, "ReadFile ") {
			t.Errorf("before node.Start: %s", op)
		}
	}
	for what, st := range map[string]api.Status{"Status()": statusBefore, "GET /status": statusHTTP} {
		if st.Height != 0 || st.LastBlockHash != hex.EncodeToString(gh[:]) {
			t.Errorf("%s before node.Start: height %d, hash %s; want 0 and the genesis hash %x", what, st.Height, st.LastBlockHash, gh)
		}
	}
	ops := log.snapshot()
	syncB, syncW, firstRead := -1, -1, -1
	for i, op := range ops {
		switch {
		case op == "DirSync blocks" && syncB < 0:
			syncB = i
		case op == "DirSync wal" && syncW < 0:
			syncW = i
		case (strings.HasPrefix(op, "ReadFile wal/") || strings.HasPrefix(op, "ReadFile blocks/")) && firstRead < 0:
			firstRead = i
		}
	}
	if syncB < 0 || syncW < 0 || firstRead < 0 {
		t.Fatalf("call log has syncs %d %d and first read %d: %v", syncB, syncW, firstRead, ops)
	}
	if firstRead < syncB || firstRead < syncW {
		t.Errorf("a store entry is read at call %d, before the syncs of blocks/ (%d) and wal/ (%d)", firstRead, syncB, syncW)
	}
	if !slices.Contains(ops, "ReadFile wal/3.wal") {
		t.Errorf("segment 3 is not read: %v", ops)
	}
	st := c.status(0)
	if st.Height != 2 || st.LastBlockHash != hex.EncodeToString(hash2[:]) {
		t.Errorf("after the start: height %d, hash %s; want 2 and %x", st.Height, st.LastBlockHash, hash2)
	}
}

// TestWS_AC23_NewReadsNothing: runtime.New alone reads no entry of the data
// directory (a read would be a G14 mutant) and its status is height 0.
func TestWS_AC23_NewReadsNothing(t *testing.T) {
	ln0, addrs := spies(t)
	c := newCluster(t, addrs)
	chainFiles(t, c.dir(0), c.g, 0)
	gh, _ := c.g.Hash()
	log := &callLog{}
	rt, err := New(Config{Genesis: c.g, Self: 0, Key: c.keys[0], Listener: ln0, Log: slog.New(newDecisions()), DataDir: c.dir(0),
		wrapDisk: func(d wal.Disk) wal.Disk { return loggedDisk{Disk: d, l: log} }})
	if err != nil {
		t.Fatal(err)
	}
	defer ln0.Close()
	for _, op := range log.snapshot() {
		if strings.HasPrefix(op, "ReadFile ") || strings.HasPrefix(op, "ReadDir ") {
			t.Errorf("New made the call %q", op)
		}
	}
	st, _ := rt.Status(context.Background())
	if st.Height != 0 || st.LastBlockHash != hex.EncodeToString(gh[:]) {
		t.Errorf("status after New: %+v", st)
	}
}

// TestWS_AC23_RefusedStartReadsNoStoreEntry (R-02, R-04, A-09): restart step 1
// fails (a fault of the Sync of blocks/ or of wal/). After the refusal no entry of
// blocks/ or wal/ is read, also not for the status, which stays height 0 with the
// genesis hash.
func TestWS_AC23_RefusedStartReadsNoStoreEntry(t *testing.T) {
	for _, dir := range []string{"blocks", "wal"} {
		t.Run(dir, func(t *testing.T) {
			ln0, addrs := spies(t)
			c := newCluster(t, addrs)
			chainFiles(t, c.dir(0), c.g, 0)
			gh, err := c.g.Hash()
			if err != nil {
				t.Fatal(err)
			}
			log := &callLog{}
			rt, err := New(Config{Genesis: c.g, Self: 0, Key: c.keys[0], Listener: ln0, Log: slog.New(newDecisions()), DataDir: c.dir(0),
				wrapDisk: func(d wal.Disk) wal.Disk { return loggedDisk{Disk: d, l: log, failSync: dir} }})
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			if err := rt.Run(ctx); !errors.Is(err, node.ErrStopped) {
				t.Fatalf("Run: %v, want ErrStopped", err)
			}
			ops := log.snapshot()
			at := slices.Index(ops, "DirSync "+dir+" (injected error)")
			if at < 0 {
				t.Fatalf("the fault was not reached: %v", ops)
			}
			for _, op := range ops[:at] { // the clean-temps listings of step 1 come first
				if strings.HasPrefix(op, "ReadFile ") {
					t.Errorf("a file is read in step 1: %s", op)
				}
			}
			for _, op := range ops[at:] {
				if hasPrefixAny(op, "ReadFile ", "ReadDir ") {
					t.Errorf("a store entry is read after a refused start: %s", op)
				}
			}
			st, _ := rt.Status(context.Background())
			if st.Height != 0 || st.LastBlockHash != hex.EncodeToString(gh[:]) {
				t.Errorf("status after the refused start: height %d, hash %s; want 0 and %x", st.Height, st.LastBlockHash, gh)
			}
		})
	}
}

// ---- AC-15 (b), runtime level -------------------------------------------------------

// runToEnd runs a runtime until Run returns an error (or the limit) and returns the error.
func runToEnd(t *testing.T, cfg Config) error {
	t.Helper()
	rt, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return rt.Run(ctx)
}

// TestWS_AC15b_RuntimeLogsHaveNoKeyMaterial (R-09, T-17): the logs of a start
// refusal (a damaged block file) and of a fail-stop (a disk error on the first
// intent), written by the production JSON handler, hold no key material.
func TestWS_AC15b_RuntimeLogsHaveNoKeyMaterial(t *testing.T) {
	t.Run("start refusal", func(t *testing.T) {
		ln0, addrs := spies(t)
		c := newCluster(t, addrs)
		chainFiles(t, c.dir(0), c.g, 0)
		blk := filepath.Join(c.dir(0), "blocks", "2.blk")
		b, err := os.ReadFile(blk)
		if err != nil {
			t.Fatal(err)
		}
		b[len(b)/2] ^= 1
		if err := os.WriteFile(blk, b, 0o600); err != nil {
			t.Fatal(err)
		}
		dec := newDecisions()
		err = runToEnd(t, Config{Genesis: c.g, Self: 0, Key: c.keys[0], Listener: ln0, Log: slog.New(dec), DataDir: c.dir(0)})
		if !errors.Is(err, node.ErrStopped) {
			t.Fatalf("Run: %v, want ErrStopped", err)
		}
		if len(logEvents(dec.logText(), "start_refused")) != 1 {
			t.Errorf("no start_refused line:\n%s", dec.logText())
		}
		noKey(t, "start refusal", dec.logText(), c.keys[0], c.keys[0].Seed())
	})
	t.Run("fail-stop", func(t *testing.T) {
		ln0, addrs := spies(t)
		c := newCluster(t, addrs)
		var fail atomic.Bool
		dec := newDecisions()
		err := runToEnd(t, Config{Genesis: c.g, Self: 0, Key: c.keys[0], Listener: ln0, Log: slog.New(dec), DataDir: c.dir(0),
			wrapDisk: func(d wal.Disk) wal.Disk { return loggedDisk{Disk: d, l: &callLog{}, failCreate: &fail} },
			OnStart:  func() { fail.Store(true) }})
		if !errors.Is(err, node.ErrStopped) {
			t.Fatalf("Run: %v, want ErrStopped", err)
		}
		if len(logEvents(dec.logText(), "node_stopped")) == 0 {
			t.Errorf("no node_stopped line:\n%s", dec.logText())
		}
		noKey(t, "fail-stop", dec.logText(), c.keys[0], c.keys[0].Seed())
	})
}
