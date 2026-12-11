package app

import (
	"encoding/binary"
	"maps"
	"slices"

	"github.com/adverax/consensus/internal/types"
)

// stateDomain starts the input of the state hash (A-02).
const stateDomain = "consensus.kvs.v1" // 16 bytes

// KV is the deterministic key-value application (task kv-app). It has no lock:
// the node calls it on one goroutine. The stored values are never changed in
// place, so a copy of the map is a copy of the state.
type KV struct{ m map[string][]byte }

// NewKV returns the application with the empty state.
func NewKV() *KV { return &KV{m: map[string][]byte{}} }

// next returns the state after the transactions of b, or an error if b is invalid.
func (k *KV) next(b types.Block) (map[string][]byte, error) {
	if len(b.Txs) > MaxTxsPerBlock {
		return nil, ErrTooManyTxs
	}
	txs := make([]Tx, len(b.Txs))
	for i, raw := range b.Txs {
		var err error
		if txs[i], err = DecodeTx(raw); err != nil {
			return nil, err
		}
	}
	m := maps.Clone(k.m)
	for _, t := range txs {
		m[string(t.Key)] = t.Value
	}
	return m, nil
}

// Execute returns the state hash after the transactions of b. The state does not change.
func (k *KV) Execute(b types.Block) (types.Hash, error) {
	m, err := k.next(b)
	if err != nil {
		return types.Hash{}, err
	}
	return stateHash(m), nil
}

// Apply applies the transactions of b, or gives an error and changes nothing (A-07).
func (k *KV) Apply(b types.Block) error {
	m, err := k.next(b)
	if err != nil {
		return err
	}
	k.m = m
	return nil
}

// StateHash is the state hash of the current state (A-02).
func (k *KV) StateHash() types.Hash { return stateHash(k.m) }

// Get returns a copy of the value of key (A-04).
func (k *KV) Get(key []byte) ([]byte, bool) {
	v, ok := k.m[string(key)]
	if !ok {
		return nil, false
	}
	return append([]byte{}, v...), true
}

// stateHash is SHA-256 of the domain, u32 count, and for each key in ascending
// byte order: u16 keyLen | key | u32 valueLen | value.
func stateHash(m map[string][]byte) types.Hash {
	b := binary.BigEndian.AppendUint32([]byte(stateDomain), uint32(len(m)))
	for _, key := range slices.Sorted(maps.Keys(m)) {
		b = binary.BigEndian.AppendUint16(b, uint16(len(key)))
		b = append(b, key...)
		b = binary.BigEndian.AppendUint32(b, uint32(len(m[key])))
		b = append(b, m[key]...)
	}
	return types.HashBytes(b)
}
