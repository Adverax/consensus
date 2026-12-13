// Command node runs one validator process.
//
//	node -genesis <file> -key <file> -index <i> -data <dir> [-p2p-listen <addr>] [-http-listen <addr>] [-block-interval <d>]
//
// -data is required (no default): the WAL and the block files of the node are in
// <dir>/wal and <dir>/blocks (mode 0700, files 0600). The parent of <dir> must
// exist. Two nodes must not share one directory. A node that starts again on
// the same directory continues from its last durable state (F-09).
//
// By default the node listens on the addresses that the genesis gives for its
// index. The HTTP address from the genesis must be a loopback address (threat
// T-18); a container passes an explicit -http-listen (RAT-05).
//
// Exit codes: 0 stopped by a signal, 1 runtime failure, 2 usage or configuration error.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/adverax/consensus/internal/api"
	"github.com/adverax/consensus/internal/runtime"
	"github.com/adverax/consensus/internal/types"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stderr))
}

func run(ctx context.Context, args []string, stderr io.Writer) int {
	fs := flag.NewFlagSet("node", flag.ContinueOnError)
	fs.SetOutput(stderr)
	genesisPath := fs.String("genesis", "", "genesis file (required)")
	keyPath := fs.String("key", "", "key file, mode 0600 (required)")
	index := fs.Int("index", -1, "validator index (required)")
	p2p := fs.String("p2p-listen", "", "P2P listen address (default: p2p_addr of the genesis)")
	httpAddr := fs.String("http-listen", "", "HTTP listen address (default: http_addr of the genesis, loopback only)")
	interval := fs.Duration("block-interval", time.Second, "pause after each commit (the skeleton has no transactions)")
	dataDir := fs.String("data", "", "data directory of this node for the WAL and the block files (required; one directory for each node)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	log := slog.New(slog.NewJSONHandler(stderr, nil))
	fail := func(msg string, err error) int {
		log.Error(msg, "event", "config_error", "err", err)
		return 2
	}
	if fs.NArg() != 0 || *genesisPath == "" || *keyPath == "" || *index < 0 || *index > 0xFFFF || *dataDir == "" {
		fmt.Fprintln(stderr, "usage: node -genesis <file> -key <file> -index <i> -data <dir> [-p2p-listen <addr>] [-http-listen <addr>] [-block-interval <d>]")
		return 2
	}
	g, err := runtime.LoadGenesis(*genesisPath)
	if err != nil {
		return fail("cannot load the genesis", err)
	}
	if *index >= len(g.Validators) {
		return fail("bad index", fmt.Errorf("index %d is not in the genesis (%d validators)", *index, len(g.Validators)))
	}
	key, err := runtime.LoadKey(*keyPath)
	if err != nil {
		return fail("cannot load the key", err)
	}
	self := g.Validators[*index]
	httpListen, err := resolveHTTP(self.HTTPAddr, *httpAddr)
	if err != nil {
		return fail("bad http address", err)
	}
	p2pListen := self.P2PAddr
	if *p2p != "" {
		p2pListen = *p2p
	}
	p2pLn, err := net.Listen("tcp", p2pListen)
	if err != nil {
		return fail("cannot listen for peers", err)
	}
	httpLn, err := net.Listen("tcp", httpListen)
	if err != nil {
		p2pLn.Close()
		return fail("cannot listen for HTTP", err)
	}
	defer httpLn.Close()
	rt, err := runtime.New(runtime.Config{Genesis: g, Self: types.ValidatorIndex(*index), Key: key, Listener: p2pLn, Log: log, BlockInterval: *interval, DataDir: *dataDir})
	if err != nil {
		p2pLn.Close()
		return fail("cannot start the runtime", err)
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	srv := newHTTPServer(rt)
	go func() {
		if err := srv.Serve(httpLn); !errors.Is(err, http.ErrServerClosed) {
			log.Error("http server stopped", "event", "http_stopped", "err", err)
			cancel()
		}
	}()
	log.Info("node listening", "event", "listening", "node", *index, "p2p", p2pLn.Addr().String(), "http", httpLn.Addr().String())

	code := 0
	if err := rt.Run(ctx); err != nil {
		log.Error("node stopped", "event", "node_failed", "node", *index, "err", err)
		code = 1
	}
	shutdown, done := context.WithTimeout(context.Background(), 2*time.Second)
	defer done()
	srv.Shutdown(shutdown)
	return code
}

// newHTTPServer builds the HTTP server of the node with the limits of the api
// package (client-api A-03). It is the only place that builds an http.Server.
func newHTTPServer(src api.Source) *http.Server { return api.NewServer(api.Handler(src)) }

// resolveHTTP returns the HTTP listen address: the explicit flag, or the
// genesis address when its host is a loopback IP.
func resolveHTTP(genesisAddr, flagValue string) (string, error) {
	if flagValue != "" {
		return flagValue, nil
	}
	host, _, err := net.SplitHostPort(genesisAddr)
	if err != nil {
		return "", err
	}
	if ip, err := netip.ParseAddr(host); err != nil || !ip.IsLoopback() {
		return "", fmt.Errorf("http_addr %q of the genesis is not a loopback address: pass -http-listen to choose another", genesisAddr)
	}
	return genesisAddr, nil
}
