// Package runtime is the real event loop of one node process: it drives the
// node (contract C2) on ONE goroutine, with real timers and the TCP transport.
// Every input reaches the node through the loop: received frames, timer
// events. The API reads a snapshot that the loop publishes.
//
// Retransmission (F-22): the node schedules its own RetransmitTick through the
// timers port (period 500 ms, node.Config.RetransmitPeriod unset), and the loop
// delivers it like any timer event. There is no switch to turn it off.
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
	"github.com/adverax/consensus/internal/chain"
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
	store   *chain.MemStore
	app     *app.KV
	timerCh chan node.TimerEvent
	pending []pendingTimer  // timers that the node scheduled in this loop pass; only the loop uses it
	done    <-chan struct{} // closed when Run ends
	started atomic.Bool
	snap    atomic.Pointer[snapshot]
}

type snapshot struct{ status api.Status }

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
	r := &Runtime{cfg: cfg, store: chain.NewMemStore(gh), app: app.NewKV(), timerCh: make(chan node.TimerEvent, 1024)}
	if r.tr, err = transport.New(transport.Config{
		Self: cfg.Self, ChainID: g.ChainID, GenesisHash: gh, Peers: peers, Listener: cfg.Listener, Log: cfg.Log,
	}); err != nil {
		return nil, err
	}
	r.node = node.New(
		node.Config{ChainID: g.ChainID, Self: cfg.Self, Validators: vs, Consensus: g.Consensus(), BufferRounds: node.BufferRounds},
		node.Deps{Net: r.tr, Timers: timers{r}, Clock: wallClock{}, WAL: wal.NewMem(), Store: &wal.MemBlocks{MemStore: r.store}, App: r.app,
			Signer: signer{cfg.Key}, Log: cfg.Log})
	r.publish()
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
		select {
		case <-ready:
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
		r.publish()
		if err != nil {
			return err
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

// publish stores the status snapshot. Only the loop (and New) calls it.
func (r *Runtime) publish() {
	h := r.node.Height()
	r.snap.Store(&snapshot{status: api.NewStatus(r.cfg.Self, h, r.store.LastHash(), r.app.StateHash())})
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

type signer struct{ key ed25519.PrivateKey }

func (s signer) Sign(sb []byte) types.Signature { return types.Sign(s.key, sb) }
