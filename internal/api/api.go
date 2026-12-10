// Package api serves the HTTP API of a node (contract C6). The walking
// skeleton has GET /status only. The handler reads a source that is safe to call
// from any goroutine; it never touches the node directly (ADR-0002).
package api

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"net/http"

	"github.com/adverax/consensus/internal/types"
)

// DefaultHost is the host of a default listen address (threat T-18).
const DefaultHost = "127.0.0.1"

// Status is the body of GET /status. Height is the last committed height
// (BlockStore.Height()), and LastBlockHash is the hash of the block at that
// height. At height 0 there is no block, and the hash is the genesis hash.
type Status struct {
	ValidatorIndex uint16 `json:"validator_index"`
	Height         uint64 `json:"height"`
	LastBlockHash  string `json:"last_block_hash"`
	StateHash      string `json:"state_hash"`
}

// NewStatus builds a Status from node values.
func NewStatus(self types.ValidatorIndex, h types.Height, last, state types.Hash) Status {
	return Status{
		ValidatorIndex: uint16(self), Height: uint64(h),
		LastBlockHash: hex.EncodeToString(last[:]), StateHash: hex.EncodeToString(state[:]),
	}
}

// Source gives the current status. It must be safe for concurrent use.
type Source interface {
	Status(ctx context.Context) (Status, error)
}

// Handler returns the HTTP handler of the node.
func Handler(src Source) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /status", func(w http.ResponseWriter, r *http.Request) {
		st, err := src.Status(r.Context())
		if err != nil {
			problem(w, http.StatusServiceUnavailable, "status is not available")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(st)
	})
	return mux
}

// problem writes an RFC 9457 problem details body.
func problem(w http.ResponseWriter, code int, detail string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]any{"type": "about:blank", "title": http.StatusText(code), "status": code, "detail": detail})
}
