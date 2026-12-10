package runtime

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"time"

	"github.com/adverax/consensus/internal/consensus"
	"github.com/adverax/consensus/internal/types"
)

const maxValidators = 1000 // a sanity bound for the genesis file

// Genesis is genesis.json (contract C9). The genesis hash (C10) covers the
// chain ID and the public keys only: addresses and timeouts are not in it.
type Genesis struct {
	ChainID    string             `json:"chain_id"`
	Validators []GenesisValidator `json:"validators"`
	Timeouts   Timeouts           `json:"timeouts"`
}

// GenesisValidator is one validator entry.
type GenesisValidator struct {
	Index     int    `json:"index"`
	PubkeyHex string `json:"pubkey_hex"`
	P2PAddr   string `json:"p2p_addr"`
	HTTPAddr  string `json:"http_addr"`
}

// Timeouts holds the consensus timeouts (C1 inv. 9): base + round * delta for
// each step. The walking skeleton uses one pair for all steps.
type Timeouts struct {
	BaseMS  int64 `json:"base_ms"`
	DeltaMS int64 `json:"delta_ms"`
}

// ParseGenesis decodes and validates a genesis file. Unknown fields are an error.
func ParseGenesis(data []byte) (Genesis, error) {
	var g Genesis
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&g); err != nil {
		return Genesis{}, fmt.Errorf("genesis: %w", err)
	}
	if dec.More() {
		return Genesis{}, errors.New("genesis: trailing data")
	}
	return g, g.validate()
}

// LoadGenesis reads and validates a genesis file.
func LoadGenesis(path string) (Genesis, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Genesis{}, fmt.Errorf("genesis: %w", err)
	}
	return ParseGenesis(data)
}

func (g Genesis) validate() error {
	if n := len(g.ChainID); n < 1 || n > types.MaxChainIDLen {
		return fmt.Errorf("genesis: chain_id length %d, want 1..%d", n, types.MaxChainIDLen)
	}
	n := len(g.Validators)
	if n < 4 || n > maxValidators || (n-1)%3 != 0 {
		return fmt.Errorf("genesis: %d validators, want n = 3f+1 with f >= 1", n)
	}
	for i, v := range g.Validators {
		if v.Index != i {
			return fmt.Errorf("genesis: validator at position %d has index %d", i, v.Index)
		}
		if k, err := hex.DecodeString(v.PubkeyHex); err != nil || len(k) != ed25519.PublicKeySize {
			return fmt.Errorf("genesis: validator %d: pubkey_hex is not a 32-byte hex key", i)
		}
		for _, a := range []string{v.P2PAddr, v.HTTPAddr} {
			if _, _, err := net.SplitHostPort(a); err != nil {
				return fmt.Errorf("genesis: validator %d: bad address %q: %w", i, a, err)
			}
		}
	}
	t := g.Timeouts
	if t.BaseMS < 1 || t.DeltaMS < 0 || t.BaseMS > 3_600_000 || t.DeltaMS > 3_600_000 {
		return errors.New("genesis: timeouts base_ms must be 1..3600000 and delta_ms 0..3600000")
	}
	return nil
}

// Set returns the validator set. The genesis must be valid.
func (g Genesis) Set() types.ValidatorSet {
	vs := types.ValidatorSet{Keys: make([]types.PublicKey, len(g.Validators))}
	for i, v := range g.Validators {
		k, _ := hex.DecodeString(v.PubkeyHex)
		copy(vs.Keys[i][:], k)
	}
	return vs
}

// Hash is the genesis hash (C10).
func (g Genesis) Hash() (types.Hash, error) { return types.GenesisHash(g.ChainID, g.Set()) }

// Consensus returns the core timeouts.
func (g Genesis) Consensus() consensus.Config {
	base, delta := time.Duration(g.Timeouts.BaseMS)*time.Millisecond, time.Duration(g.Timeouts.DeltaMS)*time.Millisecond
	return consensus.Config{
		ProposeBase: base, ProposeDelta: delta, PrevoteBase: base, PrevoteDelta: delta,
		PrecommitBase: base, PrecommitDelta: delta,
	}
}

// ParseKey decodes a key file: the hex of a 32-byte ed25519 seed.
func ParseKey(data []byte) (ed25519.PrivateKey, error) {
	seed, err := hex.DecodeString(string(bytes.TrimSpace(data)))
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, errors.New("key file: want the hex of a 32-byte seed") // the content is never echoed
	}
	return ed25519.NewKeyFromSeed(seed), nil
}

// LoadKey reads a key file. It refuses a file that group or others can access
// (threat T-17).
func LoadKey(path string) (ed25519.PrivateKey, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("key file: %w", err)
	}
	if !fi.Mode().IsRegular() || fi.Mode().Perm()&0o077 != 0 {
		return nil, fmt.Errorf("key file %s: mode %v, want a regular file with mode 0600", path, fi.Mode())
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("key file: %w", err)
	}
	return ParseKey(data)
}
