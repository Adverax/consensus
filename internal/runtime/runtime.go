// Package runtime is the real event loop of one node process: it drives the
// node (contract C2) on ONE goroutine, with real timers and the TCP transport.
// Every input reaches the node through the loop: received frames, timer
// events. The API reads a snapshot that the loop publishes.
//
// Retransmission (F-22): the node schedules its own RetransmitTick through the
// timers port (period 500 ms, node.Config.RetransmitPeriod unset), and the loop
// delivers it like any timer event. There is no switch to turn it off.
//
// Storage (wal-signguard): the WAL and the blocks are files in Config.DataDir,
// through the OS adapter of the disk port (C11). New reads no entry of them:
// node.Start does, after restart step 1, and until it returns the status is
// height 0 with the genesis hash (C6, A-09).
//
// Start barrier (RAT-10, task constraint C-02): there is no block sync, so a
// frame sent before a peer is connected is lost until a tick sends it again.
// The loop therefore calls node.Start only after the outbound connection to
// every peer has been up once. Frames that arrive
// earlier wait in the transport inbox, which the loop does not read before
// the start. The tcp-transport task removes the barrier or keeps it as an option.
package runtime

import (
	"context"
	"crypto/ed25519"
	"fmt"
	"log/slog"
	"net"
	"sync/atomic"
	"time"

	"github.com/adverax/consensus/internal/api"
	"github.com/adverax/consensus/internal/app"
	"github.com/adverax/consensus/internal/evidence"
	"github.com/adverax/consensus/internal/node"
	"github.com/adverax/consensus/internal/transport"
	"github.com/adverax/consensus/internal/types"
	"github.com/adverax/consensus/internal/wal"
)

// Config configures a runtime.
type Config struct {
	Genesis  Genesis
	Self     types.ValidatorIndex
	Key      ed25519.PrivateKey
	Listener net.Listener // the P2P listener, bound by the caller
	Log      *slog.Logger
	// OnStart, if set, is called on the loop goroutine just before node.Start.
	// Tests use it to observe the start barrier.
	OnStart func()
	// DataDir is the data directory of the node (A-02, required): the WAL and the
	// block files are in DataDir/wal and DataDir/blocks, through the OS adapter.
	// New creates the directories (the parent of DataDir must exist). Two nodes
	// must not share one directory.
	DataDir string

	// wrapDisk is a test hook: it wraps the disk port, so a test can log the port
	// calls. It is nil in the product.
	wrapDisk func(wal.Disk) wal.Disk
	// signHook (test only) sees each signature of the node; wrapNet (test only)
	// wraps the network port, so a test can see each frame that the node sends.
	signHook func(signBytes []byte, sig types.Signature)
	wrapNet  func(node.Network) node.Network
	// BlockInterval is the pause after each commit: the loop reads no frames
	// for this time (they wait in the transport). The skeleton has no
	// transactions, so without a pause a node commits thousands of empty
	// blocks per second. A timer that the node schedules in the loop pass that
	// commits, or during the pause, starts its delay at the end of the pause
	// (RAT-36): so a timeoutPropose cannot fire before the held proposal is
	// read. Other timers run during the pause. Zero means no pause.
	BlockInterval time.Duration
}

// Runtime is one node process.
type Runtime struct {
	cfg     Config
	tr      *transport.Transport
	node    *node.Node
	blocks  *wal.FileBlocks
	gh      types.Hash // the genesis hash
	app     *app.KV
	timerCh chan node.TimerEvent
	pending []pendingTimer  // timers that the node scheduled in this loop pass; only the loop uses it
	done    <-chan struct{} // closed when Run ends
	started atomic.Bool
	snap    atomic.Pointer[snapshot]
	ev      atomic.Pointer[evSnapshot] // the Evidence list, published when its length changes
	evCount int                        // length of the published list; only the loop (and New) use it
}

type snapshot struct{ status api.Status }

// evSnapshot is an immutable copy of the node's Evidence list. The node makes
// the copy on the loop goroutine; the API goroutines only read it.
type evSnapshot struct{ list []evidence.Evidence }

type pendingTimer struct {
	d  time.Duration
	ev node.TimerEvent
}

// New builds a runtime. The key must belong to validator Self.
func New(cfg Config) (*Runtime, error) {
	g := cfg.Genesis
	if err := g.validate(); err != nil {
		return nil, err
	}
	if int(cfg.Self) >= len(g.Validators) {
		return nil, fmt.Errorf("runtime: index %d is not in the genesis", cfg.Self)
	}
	vs := g.Set()
	if pub, _ := vs.Key(cfg.Self); string(pub[:]) != string(cfg.Key.Public().(ed25519.PublicKey)) {
		return nil, fmt.Errorf("runtime: the key file does not match the genesis key of validator %d", cfg.Self)
	}
	gh, err := g.Hash()
	if err != nil {
		return nil, err
	}
	var peers []transport.Peer
	for _, v := range g.Validators {
		if v.Index != int(cfg.Self) {
			peers = append(peers, transport.Peer{Index: types.ValidatorIndex(v.Index), Addr: v.P2PAddr})
		}
	}
	osd, err := wal.NewOSDisk(cfg.DataDir) // creates the directories and makes them durable (A-02)
	if err != nil {
		return nil, fmt.Errorf("runtime: data directory: %w", err)
	}
	var disk wal.Disk = osd
	if cfg.wrapDisk != nil {
		disk = cfg.wrapDisk(disk)
	}
	// The stores read nothing here: node.Start reads them, after restart step 1 (R-04, A-09).
	r := &Runtime{cfg: cfg, gh: gh, blocks: wal.NewFileBlocks(disk, gh), app: app.NewKV(), timerCh: make(chan node.TimerEvent, 1024)}
	if r.tr, err = transport.New(transport.Config{
		Self: cfg.Self, ChainID: g.ChainID, GenesisHash: gh, Peers: peers, Listener: cfg.Listener, Log: cfg.Log,
	}); err != nil {
		return nil, err
	}
	var nw node.Network = r.tr
	if cfg.wrapNet != nil {
		nw = cfg.wrapNet(nw)
	}
	r.node = node.New(
		node.Config{ChainID: g.ChainID, Self: cfg.Self, Validators: vs, Consensus: g.Consensus(), BufferRounds: node.BufferRounds},
		node.Deps{Net: nw, Timers: timers{r}, Clock: wallClock{}, WAL: wal.NewFileWAL(disk), Store: r.blocks, App: r.app,
			Signer: signer{key: cfg.Key, hook: cfg.signHook}, Log: cfg.Log})
	_ = r.publish() // before the start: no store call, no error
	return r, nil
}

// Run serves until ctx ends (it then returns nil) or the node stops with an
// error. It owns the listener and closes it.
func (r *Runtime) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	r.done = ctx.Done()
	r.tr.Start(ctx)
	defer r.tr.Wait()
	defer cancel()

	ready := r.tr.Ready()
	var in <-chan transport.Inbound // nil until the start: a nil channel never fires
	var resume <-chan time.Time     // fires at the end of a pause after a commit
	var committed types.Height
	var resumeAt time.Time // end of the active pause
	for {
		var err error
		starting := false
		select {
		case <-ready:
			starting = true
			ready = nil
			if r.cfg.OnStart != nil {
				r.cfg.OnStart()
			}
			r.started.Store(true)
			in = r.tr.In()
			err = r.node.Start()
		case m := <-in:
			err = r.node.OnMessage(m.From, m.Conn, m.Frame)
		case ev := <-r.timerCh:
			err = r.node.OnTimer(ev)
		case <-resume:
			resume, in = nil, r.tr.In()
		case <-ctx.Done():
			return nil
		}
		if starting && err != nil {
			return err // a refused start: no store entry is read for the status
		}
		perr := r.publish()
		if err != nil {
			return err
		}
		if perr != nil {
			return perr
		}
		if h := r.node.Height(); h > committed {
			committed = h
			if r.cfg.BlockInterval > 0 && in != nil {
				in, resume = nil, time.After(r.cfg.BlockInterval)
				resumeAt = time.Now().Add(r.cfg.BlockInterval)
			}
		}
		var rest time.Duration // the rest of the pause, if one is active
		if resume != nil {
			rest = max(0, time.Until(resumeAt))
		}
		for _, p := range r.pending {
			r.startTimer(p.d+rest, p.ev)
		}
		r.pending = r.pending[:0]
	}
}

// startTimer posts the event to the loop after d. The time.AfterFunc callback
// runs on its own goroutine, but it only sends to the loop channel.
func (r *Runtime) startTimer(d time.Duration, ev node.TimerEvent) {
	time.AfterFunc(d, func() {
		select {
		case r.timerCh <- ev:
		case <-r.done:
		}
	})
}

// publish stores the status snapshot. Only the loop (and New) calls it. Until
// the loop has called node.Start, the status is height 0, the genesis hash and
// the state hash of the empty state, and no store entry is read (C6, A-09,
// restart step 1 of C2). After the start it is the committed height and the
// hash of that block. A store error is returned and the loop stops the node
// (R-02); the last snapshot stays. The loop does not call it after a refused
// start.
func (r *Runtime) publish() error {
	r.publishEvidence()
	if !r.started.Load() {
		r.snap.Store(&snapshot{status: api.NewStatus(r.cfg.Self, 0, r.gh, r.app.StateHash())})
		return nil
	}
	h := r.node.Height()
	last, err := r.blocks.LastHash()
	if err != nil {
		return fmt.Errorf("runtime: block store last hash: %w", err)
	}
	r.snap.Store(&snapshot{status: api.NewStatus(r.cfg.Self, h, last, r.app.StateHash())})
	return nil
}

// publishEvidence stores a new Evidence snapshot only when the count changed
// (the list only grows). The loop calls it after each input, so the snapshot is
// current after each loop step.
func (r *Runtime) publishEvidence() {
	if c := r.node.EvidenceCount(); c != r.evCount || r.ev.Load() == nil {
		r.ev.Store(&evSnapshot{list: r.node.Evidence()})
		r.evCount = c
	}
}

// Evidence implements api.Source. It gives a copy of the published list, in
// detection order, and is safe for concurrent use.
func (r *Runtime) Evidence(context.Context) ([]evidence.Evidence, error) {
	s := r.ev.Load().list
	out := make([]evidence.Evidence, len(s))
	for i, e := range s {
		out[i] = e.Clone()
	}
	return out, nil
}

// Status implements api.Source. It reads the published snapshot and is safe
// for concurrent use.
func (r *Runtime) Status(context.Context) (api.Status, error) { return r.snap.Load().status, nil }

// Diag is a view of the runtime for test diagnostics.
type Diag struct {
	Started bool
	Height  uint64
	Up      int // outbound connections that are up now (AC-17(b))
}

// Diag returns the diagnostics. It is safe for concurrent use.
func (r *Runtime) Diag() Diag {
	s := r.snap.Load()
	return Diag{Started: r.started.Load(), Height: s.status.Height, Up: r.tr.Up()}
}

type timers struct{ r *Runtime }

// After records the timer. The node calls it on the loop goroutine only; the
// loop starts the timer at the end of the pass (see Run), so the pause can
// delay it.
func (t timers) After(d time.Duration, ev node.TimerEvent) {
	t.r.pending = append(t.r.pending, pendingTimer{d, ev})
}

type wallClock struct{}

func (wallClock) Now() time.Time { return time.Now() }

type signer struct {
	key  ed25519.PrivateKey
	hook func(signBytes []byte, sig types.Signature) // test hook; nil in the product
}

func (s signer) Sign(sb []byte) types.Signature {
	sig := types.Sign(s.key, sb)
	if s.hook != nil {
		s.hook(sb, sig)
	}
	return sig
}
