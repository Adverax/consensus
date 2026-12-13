// Command byznode runs one Byzantine validator process, for the demo (S-02, F-15).
//
//	byznode -genesis <file> -key <file> -index <i> -data <dir> [-p2p-listen <addr>] [-http-listen <addr>] [-block-interval <d>] [-seed <u64>]
//
// It has the flags of cmd/node with the same meaning, defaults and HTTP address
// rule (threat T-18), plus -seed. It runs the product node through internal/runtime
// and puts the internal/byzantine actor with the behavior DoubleVote and the
// delivery VotesToAll (S-F2) between the node and the TCP network: for each own
// prevote and precommit it sends two conflicting votes to each peer. No flag
// selects another behavior (RAT-171). One start line names the behavior:
// event=byzantine_start, attributes node and behavior="double-vote".
//
// Only the demo (make demo, docker-compose) and the tests start this binary. The
// honest binary cmd/node does not contain this code (T-27).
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
	"math/rand/v2"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/adverax/consensus/internal/api"
	"github.com/adverax/consensus/internal/byzantine"
	"github.com/adverax/consensus/internal/node"
	"github.com/adverax/consensus/internal/runtime"
	"github.com/adverax/consensus/internal/types"
)

const (
	usage       = "usage: byznode -genesis <file> -key <file> -index <i> -data <dir> [-p2p-listen <addr>] [-http-listen <addr>] [-block-interval <d>] [-seed <u64>]"
	defaultSeed = 1
	behavior    = "double-vote"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stderr))
}

func run(ctx context.Context, args []string, stderr io.Writer) int {
	fs := flag.NewFlagSet("byznode", flag.ContinueOnError)
	fs.SetOutput(stderr)
	genesisPath := fs.String("genesis", "", "genesis file (required)")
	keyPath := fs.String("key", "", "key file, mode 0600 (required)")
	index := fs.Int("index", -1, "validator index (required)")
	p2p := fs.String("p2p-listen", "", "P2P listen address (default: p2p_addr of the genesis)")
	httpAddr := fs.String("http-listen", "", "HTTP listen address (default: http_addr of the genesis, loopback only)")
	interval := fs.Duration("block-interval", time.Second, "pause after each commit")
	dataDir := fs.String("data", "", "data directory of this node for the WAL and the block files (required; one directory for each node)")
	seed := fs.Uint64("seed", defaultSeed, "seed of the random source of the actor")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	log := slog.New(slog.NewJSONHandler(stderr, nil))
	fail := func(msg string, err error) int {
		log.Error(msg, "event", "config_error", "err", err)
		return 2
	}
	if fs.NArg() != 0 || *genesisPath == "" || *keyPath == "" || *index < 0 || *index > 0xFFFF || *dataDir == "" {
		fmt.Fprintln(stderr, usage)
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
	acfg := byzantine.Config{
		ChainID: g.ChainID, Validators: g.Set(), Self: types.ValidatorIndex(*index), Key: key,
		Rand:      rand.New(rand.NewPCG(*seed, 0)),
		Behaviors: byzantine.DoubleVote, VoteDelivery: byzantine.VotesToAll,
	}
	rt, err := runtime.New(runtime.Config{
		Genesis: g, Self: types.ValidatorIndex(*index), Key: key, Listener: p2pLn, Log: log, BlockInterval: *interval, DataDir: *dataDir,
		WrapNetwork: func(inner node.Network) node.Network { return byzantine.New(acfg, inner) },
	})
	if err != nil {
		p2pLn.Close()
		return fail("cannot start the runtime", err)
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	srv := api.NewServer(api.Handler(rt))
	go func() {
		if err := srv.Serve(httpLn); !errors.Is(err, http.ErrServerClosed) {
			log.Error("http server stopped", "event", "http_stopped", "err", err)
			cancel()
		}
	}()
	log.Info("byzantine validator", "event", "byzantine_start", "node", *index, "behavior", behavior)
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

// resolveHTTP returns the HTTP listen address: the explicit flag, or the
// genesis address when its host is a loopback IP (the rule of cmd/node, T-18).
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
