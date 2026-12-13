// Command consensusctl is the operator tool (contract C7). It has these commands:
//
//	consensusctl keygen --n <n> --out <dir>
//	consensusctl evidence verify --genesis <file> <evidence.json>
//	consensusctl evidence list [--addr <host:port>]
//	consensusctl put|get|status [--addr <host:port>] ... (client.go)
//	consensusctl load [--addr <a>[,<b>...]] ... (load.go)
//
// evidence verify checks one Evidence file without a node (see evidence.go).
// keygen writes genesis.json and one key file per validator (node<i>.key: the
// hex of an ed25519 seed). Files have mode 0600. It never overwrites a file.
// The default addresses are on 127.0.0.1 (threat T-18).
//
// Exit codes: 0 done, 1 failure, 2 usage error.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"

	"github.com/adverax/consensus/internal/api"
	"github.com/adverax/consensus/internal/runtime"
)

// Default demo values. The addresses are loopback; the ports are in a range
// that other tools rarely use.
const (
	chainID  = "consensus-local"
	p2pBase  = 26000
	httpBase = 27000
)

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

const usage = "usage: consensusctl keygen --n <n> --out <dir>\n" +
	"       consensusctl evidence verify --genesis <file> <evidence.json>\n" +
	"       consensusctl put [--addr <host:port>] <key> <value>\n" +
	"       consensusctl get [--addr <host:port>] <key>\n" +
	"       consensusctl status [--addr <host:port>]\n" +
	"       consensusctl evidence list [--addr <host:port>]\n" +
	"       consensusctl load [--addr <a>[,<b>...]] [--rate <r>] [--duration <d>] [--wait <w>]"

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) >= 1 && args[0] == "evidence" {
		return evidenceCmd(args[1:], stdout, stderr)
	}
	if len(args) >= 1 {
		switch args[0] {
		case "put", "get", "status":
			return clientCmd(args[0], args[1:], stdout, stderr)
		case "load":
			return loadCmd(args[1:], stdout, stderr)
		}
	}
	if len(args) == 0 || args[0] != "keygen" {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	fs := flag.NewFlagSet("keygen", flag.ContinueOnError)
	fs.SetOutput(stderr)
	n := fs.Int("n", 0, "number of validators (n = 3f+1, at least 4)")
	out := fs.String("out", "", "output directory")
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}
	if fs.NArg() != 0 || *out == "" || *n == 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	if err := keygen(*n, *out); err != nil {
		fmt.Fprintln(stderr, "keygen:", err)
		return 1
	}
	fmt.Fprintf(stdout, "wrote %s and %d key files in %s\n", "genesis.json", *n, *out)
	return 0
}

func keygen(n int, dir string) error {
	g := runtime.Genesis{ChainID: chainID, Timeouts: runtime.Timeouts{BaseMS: 1000, DeltaMS: 500}}
	if n < 1 || n > 1000 {
		return fmt.Errorf("n = %d is out of range", n)
	}
	seeds := make([][]byte, n)
	for i := range seeds {
		pub, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return err
		}
		seeds[i] = priv.Seed()
		g.Validators = append(g.Validators, runtime.GenesisValidator{
			Index: i, PubkeyHex: hex.EncodeToString(pub),
			P2PAddr:  net.JoinHostPort(api.DefaultHost, strconv.Itoa(p2pBase+i)),
			HTTPAddr: net.JoinHostPort(api.DefaultHost, strconv.Itoa(httpBase+i)),
		})
	}
	data, err := json.MarshalIndent(g, "", "  ")
	if err != nil {
		return err
	}
	// Check the result like the node does, before anything is written.
	if _, err := runtime.ParseGenesis(data); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if err := writeNew(filepath.Join(dir, "genesis.json"), append(data, '\n')); err != nil {
		return err
	}
	for i, s := range seeds {
		if err := writeNew(filepath.Join(dir, fmt.Sprintf("node%d.key", i)), []byte(hex.EncodeToString(s)+"\n")); err != nil {
			return err
		}
	}
	return nil
}

// writeNew creates a file with mode 0600 and fails if it exists.
func writeNew(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
