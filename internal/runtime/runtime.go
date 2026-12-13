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
// No start barrier (block-sync A-05): the loop calls node.Start at once, with no
// wait for the connections to the peers. The transport queues a frame for a peer
// that is not connected yet; a frame that is lost, and a frame for a peer process
// that starts later, are covered by the retransmission (F-22) and by block sync.
// So three validator processes of four progress when the fourth is not started.
//
// Current connection (block-sync A-04): the loop gives the node no frame whose
// From is a peer p and whose Conn is not the current outbound connection to p
// (the view of the transport). Frames of the current connection are never dropped.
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
	// Tests use it to observe the start.
	OnStart func()
	// DataDir is the data directory of the node (A-02, required): the WAL and the
	// block files are in DataDir/wal and DataDir/blocks, through the OS adapter.
	// New creates the directories (the parent of DataDir must exist). Two nodes
	// must not share one directory.
	DataDir string

	// wrapDisk is a test hook: it wraps the disk port, so a test can log the port
	// calls. It is nil in the product.
	wrapDisk func(wal.Disk) wal.Disk
	// signHook (test only) sees each signature of the node.
	signHook func(signBytes []byte, sig types.Signature)
	// WrapNetwork, if set, wraps the network port of the node (the TCP transport):
	// New calls it once and gives the node the result. cmd/byznode puts an attack
	// actor there; tests use it to see or to change the frames that the node sends.
	// Unset (nil) means no change: the node uses the transport (C-06 of task demo).
	WrapNetwork func(node.Network) node.Network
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

	// connView gives the current outbound connection to a peer (A-04): the view of
	// the transport. inject (test only; nil in the product, so it never fires) gives
	// the loop a received frame. A test sets both before Run.
	connView func(node.Peer) (node.ConnID, bool)
	inject   chan transport.Inbound

	// reqCh carries the client calls of the API to the loop (client.go); stopped
	// is closed when Run returns. afterTake (test only; nil in the product) runs on
	// the loop after it took a request and before it answers.
	reqCh     chan clientReq
	stopped   chan struct{}
	afterTake func(query bool)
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
	r := &Runtime{cfg: cfg, gh: gh, blocks: wal.NewFileBlocks(disk, gh), app: app.NewKV(), timerCh: make(chan node.TimerEvent, 1024),
		reqCh: make(chan clientReq), stopped: make(chan struct{})}
	if r.tr, err = transport.New(transport.Config{
		Self: cfg.Self, ChainID: g.ChainID, GenesisHash: gh, Peers: peers, Listener: cfg.Listener, Log: cfg.Log,
	}); err != nil {
		return nil, err
	}
	r.connView = r.tr.CurrentConn
	var nw node.Network = r.tr
	if cfg.WrapNetwork != nil {
		nw = cfg.WrapNetwork(nw)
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
	defer close(r.stopped)
	defer r.tr.Wait()
	defer cancel()

	in := r.tr.In()             // the frames wait in the transport during a pause
	var resume <-chan time.Time // fires at the end of a pause after a commit
	var committed types.Height
	var resumeAt time.Time // end of the active pause
	for starting := true; ; starting = false {
		var err error
		if starting { // no wait for the peers (A-05)
			if r.cfg.OnStart != nil {
				r.cfg.OnStart()
			}
			r.started.Store(true)
			err = r.node.Start()
		} else {
			select {
			case m := <-in:
				err = r.deliver(m)
			case m := <-r.inject:
				err = r.deliver(m)
			case ev := <-r.timerCh:
				err = r.node.OnTimer(ev)
			case q := <-r.reqCh: // a client call; also during the pause (client.go)
				if err := r.serve(q); err != nil {
					return err
				}
				continue
			case <-resume:
				resume, in = nil, r.tr.In()
			case <-ctx.Done():
				return nil
			}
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

// deliver gives a received frame to the node. A frame from peer p on a connection
// that is not the current outbound connection to p is dropped (A-04); a frame of
// an inbound connection (From = node.Unknown) is not.
func (r *Runtime) deliver(m transport.Inbound) error {
	if m.From != node.Unknown {
		if cur, ok := r.connView(m.From); !ok || cur != m.Conn {
			return nil
		}
	}
	return r.node.OnMessage(m.From, m.Conn, m.Frame)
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
