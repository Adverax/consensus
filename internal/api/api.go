// Package api serves the HTTP API of a node (contract C6): GET /status,
// GET /evidence, POST /tx and GET /kv/{key}. The handler reads a source that is
// safe to call from any goroutine; it never touches the node directly (ADR-0002).
//
// Each request goes through the checks in this order (task client-api, A-04):
// Host (421), route (404, 405), media type of POST /tx (415), body size (413),
// body or key form (400), the call of the source. Each error that the handler
// writes is an RFC 9457 problem. The handler never sets a CORS header.
package api

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/adverax/consensus/internal/app"
	"github.com/adverax/consensus/internal/evidence"
	"github.com/adverax/consensus/internal/node"
	"github.com/adverax/consensus/internal/types"
)

// DefaultHost is the host of a default listen address (threat T-18).
const DefaultHost = "127.0.0.1"

const (
	// maxBody is the largest request body (A-03).
	maxBody = 8192
	// callTimeout is the time that a call of the source can take (A-03).
	callTimeout = 5 * time.Second
)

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

// Source gives the current status and the Evidence list, and it passes the
// client calls to the node. It must be safe for concurrent use. Evidence gives
// the list in detection order; the caller does not change it. SubmitTx and Query
// have the results of the node methods of the same names; a call that the node
// loop does not take or answer before ctx ends gives the context error.
type Source interface {
	Status(ctx context.Context) (Status, error)
	Evidence(ctx context.Context) ([]evidence.Evidence, error)
	SubmitTx(ctx context.Context, tx []byte) (types.Hash, error)
	Query(ctx context.Context, key []byte) (value []byte, ok bool, height types.Height, err error)
}

// NewServer returns the HTTP server of a node with the limits of A-03. The
// caller sets no other field except through this function.
func NewServer(h http.Handler) *http.Server {
	return &http.Server{
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    8192,
	}
}

// Handler returns the HTTP handler of the node.
func Handler(src Source) http.Handler {
	return handler{src}
}

type handler struct{ src Source }

func (h handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !loopbackHost(r.Host) {
		problem(w, http.StatusMisdirectedRequest, "the Host header is not a loopback name")
		return
	}
	p := r.URL.Path
	var allow string
	var serve func(http.ResponseWriter, *http.Request)
	switch {
	case p == "/status":
		allow, serve = http.MethodGet, h.status
	case p == "/evidence":
		allow, serve = http.MethodGet, h.evidence
	case p == "/tx":
		allow, serve = http.MethodPost, h.tx
	case strings.HasPrefix(p, "/kv/"):
		allow, serve = http.MethodGet, h.kv
	default:
		problem(w, http.StatusNotFound, "no such path")
		return
	}
	// HEAD is GET without a body (RFC 9110 9.3.2): net/http drops the body.
	head := allow == http.MethodGet && r.Method == http.MethodHead
	if r.Method != allow && !head {
		if allow == http.MethodGet {
			allow = "GET, HEAD"
		}
		w.Header().Set("Allow", allow)
		problem(w, http.StatusMethodNotAllowed, "the method is not allowed for this path")
		return
	}
	serve(w, r)
}

func (h handler) status(w http.ResponseWriter, r *http.Request) {
	st, err := h.src.Status(r.Context())
	if err != nil {
		problem(w, http.StatusServiceUnavailable, "status is not available")
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (h handler) evidence(w http.ResponseWriter, r *http.Request) {
	list, err := h.src.Evidence(r.Context())
	if err != nil {
		problem(w, http.StatusServiceUnavailable, "evidence is not available")
		return
	}
	body, err := evidence.EncodeList(list) // "[]" for an empty list (C6, A-01)
	if err != nil {
		problem(w, http.StatusInternalServerError, "evidence cannot be encoded")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(append(body, '\n'))
}

func (h handler) tx(w http.ResponseWriter, r *http.Request) {
	if !jsonMediaType(r.Header.Get("Content-Type")) {
		problem(w, http.StatusUnsupportedMediaType, "the content type must be application/json (charset utf-8)")
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			problem(w, http.StatusRequestEntityTooLarge, "the body is larger than 8192 bytes")
		} else {
			problem(w, http.StatusBadRequest, "the body cannot be read")
		}
		return
	}
	tx, err := decodeTxRequest(body)
	if err != nil {
		problem(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), callTimeout)
	defer cancel()
	hash, err := h.src.SubmitTx(ctx, tx)
	switch {
	case err == nil:
		writeJSON(w, http.StatusAccepted, map[string]string{"tx_hash": hex.EncodeToString(hash[:])})
	case errors.Is(err, node.ErrAlreadyCommitted):
		writeProblem(w, http.StatusConflict, "the transaction is already committed within the last 100 heights",
			map[string]any{"tx_hash": hex.EncodeToString(hash[:])})
	case errors.Is(err, node.ErrInvalidTx):
		problem(w, http.StatusBadRequest, "the transaction is not valid")
	case errors.Is(err, node.ErrMempoolFull):
		w.Header().Set("Retry-After", "1")
		problem(w, http.StatusServiceUnavailable, "the transaction pool is full")
	default: // node stopped, no answer in time, or another source error
		problem(w, http.StatusServiceUnavailable, "the node cannot take the transaction now")
	}
}

func (h handler) kv(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimPrefix(r.URL.Path, "/kv/")
	if _, err := (app.Tx{Key: []byte(key)}).Encode(); err != nil {
		problem(w, http.StatusBadRequest, "the key is not valid")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), callTimeout)
	defer cancel()
	value, ok, height, err := h.src.Query(ctx, []byte(key))
	switch {
	case err != nil:
		problem(w, http.StatusServiceUnavailable, "the node cannot read the key now")
	case !ok:
		problem(w, http.StatusNotFound, "the key is not in the state")
	case !utf8.Valid(value):
		problem(w, http.StatusUnprocessableEntity, "the stored value is not valid UTF-8")
	default:
		writeJSON(w, http.StatusOK, struct {
			Key    string `json:"key"`
			Value  string `json:"value"`
			Height uint64 `json:"height"`
		}{key, string(value), uint64(height)})
	}
}

// jsonMediaType reports whether the Content-Type value is application/json with
// no charset parameter or with charset utf-8 (A-02).
func jsonMediaType(v string) bool {
	mt, params, err := mime.ParseMediaType(v)
	if err != nil || mt != "application/json" {
		return false
	}
	cs, has := params["charset"]
	return !has || strings.EqualFold(cs, "utf-8")
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

// problem writes an RFC 9457 problem details body.
func problem(w http.ResponseWriter, code int, detail string) { writeProblem(w, code, detail, nil) }

// writeProblem writes a problem with the extra members.
func writeProblem(w http.ResponseWriter, code int, detail string, extra map[string]any) {
	m := map[string]any{"type": "about:blank", "title": http.StatusText(code), "status": code, "detail": detail}
	for k, v := range extra {
		m[k] = v
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(m)
}
