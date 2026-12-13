// Command consensusctl is the operator tool (contract C7). It has these commands:
//
//	consensusctl keygen --n <n> --out <dir> [--volumes] [--host-prefix <p>]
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
// Two optional flags serve the compose key service (task demo, A-04).
// --host-prefix <p> makes the host of validator i "<p><i>" in the genesis
// addresses. --volumes writes <out>/<i>/genesis.json and <out>/<i>/node.key (only
// the key of validator i) and applies the rerun rule: with every file present it
// writes nothing and exits 0; with some files missing it writes nothing and exits
// 1 with one error line that names the missing files.
//
// Exit codes: 0 done, 1 failure, 2 usage error.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"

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

const usage = "usage: consensusctl keygen --n <n> --out <dir> [--volumes] [--host-prefix <p>]\n" +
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
	volumes := fs.Bool("volumes", false, "one directory for each validator: <out>/<i>/genesis.json and <out>/<i>/node.key (the own key only); an existing complete set is kept, an incomplete set is an error")
	hostPrefix := fs.String("host-prefix", "", "host name prefix of the addresses: <prefix><i>:<port> instead of 127.0.0.1:<port> (compose service names)")
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}
	if fs.NArg() != 0 || *out == "" || *n == 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	if *volumes {
		kept, err := keygenVolumes(*n, *out, *hostPrefix)
		if err != nil {
			fmt.Fprintln(stderr, "keygen:", err)
			return 1
		}
		if kept {
			fmt.Fprintf(stdout, "keygen: every genesis.json and node.key exists in %s: wrote nothing\n", *out)
		} else {
			fmt.Fprintf(stdout, "keygen: wrote genesis.json and node.key in each of %d validator directories in %s\n", *n, *out)
		}
		return 0
	}
	if err := keygen(*n, *out, *hostPrefix); err != nil {
		fmt.Fprintln(stderr, "keygen:", err)
		return 1
	}
	fmt.Fprintf(stdout, "wrote %s and %d key files in %s\n", "genesis.json", *n, *out)
	return 0
}

// newGenesis makes a genesis of n validators and the seed of each key. With an
// empty hostPrefix the addresses are loopback addresses (T-18); else the host of
// validator i is <hostPrefix><i> (a compose service name).
func newGenesis(n int, hostPrefix string) (runtime.Genesis, [][]byte, error) {
	g := runtime.Genesis{ChainID: chainID, Timeouts: runtime.Timeouts{BaseMS: 1000, DeltaMS: 500}}
	if n < 1 || n > 1000 {
		return g, nil, fmt.Errorf("n = %d is out of range", n)
	}
	seeds := make([][]byte, n)
	for i := range seeds {
		pub, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return g, nil, err
		}
		seeds[i] = priv.Seed()
		host := api.DefaultHost
		if hostPrefix != "" {
			host = hostPrefix + strconv.Itoa(i)
		}
		g.Validators = append(g.Validators, runtime.GenesisValidator{
			Index: i, PubkeyHex: hex.EncodeToString(pub),
			P2PAddr:  net.JoinHostPort(host, strconv.Itoa(p2pBase+i)),
			HTTPAddr: net.JoinHostPort(host, strconv.Itoa(httpBase+i)),
		})
	}
	return g, seeds, nil
}

// genesisBytes encodes the genesis and checks it like the node does, before anything is written.
func genesisBytes(g runtime.Genesis) ([]byte, error) {
	data, err := json.MarshalIndent(g, "", "  ")
	if err != nil {
		return nil, err
	}
	if _, err := runtime.ParseGenesis(data); err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

func keygen(n int, dir, hostPrefix string) error {
	g, seeds, err := newGenesis(n, hostPrefix)
	if err != nil {
		return err
	}
	data, err := genesisBytes(g)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if err := writeNew(filepath.Join(dir, "genesis.json"), data); err != nil {
		return err
	}
	for i, s := range seeds {
		if err := writeNew(filepath.Join(dir, fmt.Sprintf("node%d.key", i)), []byte(hex.EncodeToString(s)+"\n")); err != nil {
			return err
		}
	}
	return nil
}

// keygenVolumes writes <dir>/<i>/genesis.json and <dir>/<i>/node.key for each
// validator i: the same genesis everywhere, and only the own key in each
// directory (demo A-04). The directories must exist (compose mounts the volumes).
// Rerun rule: when every file exists it writes nothing and kept is true; when
// some files exist and some are missing it writes nothing and the error names
// the missing files; when no file exists it writes all of them.
func keygenVolumes(n int, dir, hostPrefix string) (kept bool, err error) {
	if n < 1 || n > 1000 {
		return false, fmt.Errorf("n = %d is out of range", n)
	}
	var missing []string
	for i := 0; i < n; i++ {
		for _, f := range []string{"genesis.json", "node.key"} {
			p := filepath.Join(dir, strconv.Itoa(i), f)
			switch _, err := os.Lstat(p); {
			case err == nil:
			case errors.Is(err, fs.ErrNotExist):
				missing = append(missing, p)
			default:
				return false, err
			}
		}
	}
	switch {
	case len(missing) == 0:
		return true, nil
	case len(missing) < 2*n:
		return false, fmt.Errorf("an incomplete set of files, wrote nothing; missing: %s", strings.Join(missing, ", "))
	}
	g, seeds, err := newGenesis(n, hostPrefix)
	if err != nil {
		return false, err
	}
	data, err := genesisBytes(g)
	if err != nil {
		return false, err
	}
	for i, s := range seeds {
		d := filepath.Join(dir, strconv.Itoa(i))
		if err := writeNew(filepath.Join(d, "node.key"), []byte(hex.EncodeToString(s)+"\n")); err != nil {
			return false, err
		}
		if err := writeNew(filepath.Join(d, "genesis.json"), data); err != nil {
			return false, err
		}
	}
	return false, nil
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
