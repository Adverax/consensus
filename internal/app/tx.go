package app

import (
	"encoding/binary"
	"errors"
)

// Transaction encoding and limits (task kv-app, A-01), big-endian:
// u8 op (0x01 = set) | u16 keyLen | key | u32 valueLen | value.
const (
	opSet = 0x01
	// MaxKeyLen is the longest key (the shortest has 1 byte).
	MaxKeyLen = 64
	// MaxValueLen is the longest value (the shortest has 0 bytes).
	MaxValueLen = 1024
	// MaxTxsPerBlock is the most transactions that a block can have.
	MaxTxsPerBlock = 1000
)

// ErrInvalidTx is the error of a transaction that is not in the A-01 form.
var ErrInvalidTx = errors.New("app: invalid transaction")

// ErrTooManyTxs is the error of a block with more than MaxTxsPerBlock transactions.
var ErrTooManyTxs = errors.New("app: too many transactions in the block")

// Tx sets Key to Value.
type Tx struct{ Key, Value []byte }

// validKey reports whether k is a key of A-01: 1..64 bytes of A-Z a-z 0-9 . _ ~ -,
// and not only dots.
func validKey(k []byte) bool {
	if len(k) < 1 || len(k) > MaxKeyLen {
		return false
	}
	dots := 0
	for _, c := range k {
		switch {
		case c == '.':
			dots++
		case c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z', c >= '0' && c <= '9', c == '_', c == '~', c == '-':
		default:
			return false
		}
	}
	return dots != len(k)
}

// Encode returns the canonical encoding of t, or ErrInvalidTx if t is out of the limits.
func (t Tx) Encode() ([]byte, error) {
	if !validKey(t.Key) || len(t.Value) > MaxValueLen {
		return nil, ErrInvalidTx
	}
	b := append([]byte{opSet}, byte(len(t.Key)>>8), byte(len(t.Key)))
	b = append(b, t.Key...)
	b = binary.BigEndian.AppendUint32(b, uint32(len(t.Value)))
	return append(b, t.Value...), nil
}

// DecodeTx decodes a transaction. It accepts the canonical encodings in the
// limits and nothing else. The result does not share memory with b.
func DecodeTx(b []byte) (Tx, error) {
	if len(b) < 3 || b[0] != opSet {
		return Tx{}, ErrInvalidTx
	}
	kl := int(binary.BigEndian.Uint16(b[1:3]))
	if kl < 1 || kl > MaxKeyLen || len(b) < 3+kl+4 {
		return Tx{}, ErrInvalidTx
	}
	key := b[3 : 3+kl]
	vl := binary.BigEndian.Uint32(b[3+kl:])
	value := b[3+kl+4:]
	if !validKey(key) || vl > MaxValueLen || uint32(len(value)) != vl {
		return Tx{}, ErrInvalidTx
	}
	return Tx{Key: append([]byte{}, key...), Value: append([]byte{}, value...)}, nil
}
