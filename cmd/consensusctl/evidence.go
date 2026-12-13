package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/adverax/consensus/internal/evidence"
	"github.com/adverax/consensus/internal/runtime"
)

// evidenceCmd runs "consensusctl evidence ...": "verify" here, "list" in client.go.
//
// Exit codes of verify (A-02): 0 the Evidence is valid, 1 it is not valid (also
// a decode failure and the size limit), 2 a usage error, a file that cannot be
// read, or a genesis file that does not parse or validate. The result is one
// line on stdout: "valid: validator <i> kind <k> height <h> round <r>" or
// "invalid: <check>[ detail]".
func evidenceCmd(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "list" {
		return clientCmd("evidence list", args[1:], stdout, stderr)
	}
	if len(args) == 0 || args[0] != "verify" {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	fs := flag.NewFlagSet("evidence verify", flag.ContinueOnError)
	fs.SetOutput(stderr)
	genesis := fs.String("genesis", "", "genesis file")
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}
	if fs.NArg() != 1 || *genesis == "" {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	g, err := runtime.LoadGenesis(*genesis)
	if err != nil {
		fmt.Fprintln(stderr, "evidence verify:", err)
		return 2
	}
	f, err := os.Open(fs.Arg(0))
	if err != nil {
		fmt.Fprintln(stderr, "evidence verify:", err)
		return 2
	}
	defer f.Close()
	ev, err := evidence.Read(f) // reads not more than the limit + 1 bytes
	var ce *evidence.CheckError
	switch {
	case err == nil:
	case errors.As(err, &ce):
		return invalid(stdout, ce)
	default:
		fmt.Fprintln(stderr, "evidence verify:", err)
		return 2
	}
	res, ce := evidence.Verify(ev, g.ChainID, g.Set())
	if ce != nil {
		return invalid(stdout, ce)
	}
	fmt.Fprintf(stdout, "valid: validator %d kind %s height %d round %d\n", res.Validator, evidence.KindName(res.Kind), res.Height, res.Round)
	return 0
}

func invalid(stdout io.Writer, ce *evidence.CheckError) int {
	if ce.Detail == "" {
		fmt.Fprintf(stdout, "invalid: %s\n", ce.Check)
	} else {
		fmt.Fprintf(stdout, "invalid: %s %s\n", ce.Check, ce.Detail)
	}
	return 1
}
