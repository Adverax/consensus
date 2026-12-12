package evidence

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"

	"github.com/adverax/consensus/internal/types"
)

// MaxSize is the largest Evidence file that the decoder accepts (A-02).
const MaxSize = 64 << 10

// Names of the checks of the verifier, in check order (A-02, AC-08).
const (
	CheckSize       = "size"
	CheckJSON       = "json"
	CheckSignBytes  = "sign-bytes"
	CheckSameKey    = "same-key"
	CheckFields     = "fields"
	CheckChain      = "chain"
	CheckValidator  = "validator"
	CheckEqual      = "equal"
	CheckSignatureA = "signature-a"
	CheckSignatureB = "signature-b"
)

// CheckError is a failed check of the decoder or the verifier. Check is one of
// the Check names; Detail is free text.
type CheckError struct {
	Check  string
	Detail string
}

func (e *CheckError) Error() string {
	if e.Detail == "" {
		return e.Check
	}
	return e.Check + ": " + e.Detail
}

func fail(check, format string, args ...any) *CheckError {
	return &CheckError{Check: check, Detail: fmt.Sprintf(format, args...)}
}

var kindNames = map[types.Kind]string{
	types.KindProposal: "proposal", types.KindPrevote: "prevote", types.KindPrecommit: "precommit",
}

// KindName is the JSON name of a kind (C7, A-01), or "" for an unknown kind.
func KindName(k types.Kind) string { return kindNames[k] }

// The JSON forms are written by hand, so that the field order is fixed and the
// text is the same for each call.

func appendMessage(dst []byte, m Message) []byte {
	dst = append(dst, `{"sign_bytes_hex":"`...)
	dst = hex.AppendEncode(dst, m.SignBytes)
	dst = append(dst, `","signature_hex":"`...)
	dst = hex.AppendEncode(dst, m.Sig[:])
	return append(dst, `"}`...)
}

// MarshalJSON gives the C7 object in the A-01 form. A kind that has no name is
// an error. The slog JSON handler and encoding/json use this method.
func (e Evidence) MarshalJSON() ([]byte, error) {
	name := KindName(e.Kind)
	if name == "" {
		return nil, errors.New("evidence: unknown kind")
	}
	chain, err := json.Marshal(e.ChainID)
	if err != nil {
		return nil, err
	}
	b := append([]byte(nil), `{"chain_id":`...)
	b = append(b, chain...)
	b = append(b, `,"validator_index":`...)
	b = strconv.AppendUint(b, uint64(e.Validator), 10)
	b = append(b, `,"kind":"`...)
	b = append(b, name...)
	b = append(b, `","height":`...)
	b = strconv.AppendUint(b, uint64(e.Height), 10)
	b = append(b, `,"round":`...)
	b = strconv.AppendInt(b, int64(e.Round), 10)
	b = append(b, `,"a":`...)
	b = appendMessage(b, e.A)
	b = append(b, `,"b":`...)
	b = appendMessage(b, e.B)
	return append(b, '}'), nil
}

// EncodeList gives a JSON array of Evidence objects. A nil list gives "[]".
func EncodeList(list []Evidence) ([]byte, error) {
	b := []byte{'['}
	for i, e := range list {
		if i > 0 {
			b = append(b, ',')
		}
		j, err := e.MarshalJSON()
		if err != nil {
			return nil, err
		}
		b = append(b, j...)
	}
	return append(b, ']'), nil
}

// Read reads at most MaxSize+1 bytes from r and decodes one Evidence object. A
// longer input gives the check "size" and a bad form the check "json".
func Read(r io.Reader) (Evidence, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxSize+1))
	if err != nil {
		return Evidence{}, err // a read error is not a check
	}
	return Decode(data)
}

// Decode decodes one Evidence object strictly (R-07). It returns a *CheckError
// with the check "size" or "json". It never panics.
func Decode(data []byte) (Evidence, error) {
	if len(data) > MaxSize {
		return Evidence{}, fail(CheckSize, "more than %d bytes", MaxSize)
	}
	ev, err := decodeObject(data)
	if err != nil {
		return Evidence{}, fail(CheckJSON, "%v", err)
	}
	return ev, nil
}

type jsonReader struct{ dec *json.Decoder }

func (r jsonReader) token() (json.Token, error) { return r.dec.Token() }

// object reads "{", the members through f, and "}". f gets each key; it reads the
// value. A key that f does not know, or a key twice, is an error. The keys are
// compared byte for byte (no case folding).
func (r jsonReader) object(names []string, f func(name string) error) error {
	t, err := r.token()
	if err != nil {
		return err
	}
	if d, ok := t.(json.Delim); !ok || d != '{' {
		return errors.New("want an object")
	}
	seen := map[string]bool{}
	for r.dec.More() {
		t, err := r.token()
		if err != nil {
			return err
		}
		name, ok := t.(string)
		if !ok {
			return errors.New("want a key")
		}
		known := false
		for _, n := range names {
			known = known || n == name
		}
		if !known {
			return fmt.Errorf("unknown field %q", name)
		}
		if seen[name] {
			return fmt.Errorf("duplicate field %q", name)
		}
		seen[name] = true
		if err := f(name); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	if _, err := r.token(); err != nil { // the closing "}"
		return err
	}
	if len(seen) != len(names) {
		return errors.New("a field is missing")
	}
	return nil
}

func (r jsonReader) str() (string, error) {
	t, err := r.token()
	if err != nil {
		return "", err
	}
	s, ok := t.(string)
	if !ok {
		return "", errors.New("want a string")
	}
	return s, nil
}

// uint reads a non-negative integer in plain decimal form (no sign, no fraction,
// no exponent, no leading zero) that is not above max.
func (r jsonReader) uint(max uint64) (uint64, error) {
	t, err := r.token()
	if err != nil {
		return 0, err
	}
	n, ok := t.(json.Number)
	if !ok {
		return 0, errors.New("want a number")
	}
	s := string(n)
	if s == "" || (len(s) > 1 && s[0] == '0') {
		return 0, errors.New("not a plain integer")
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, errors.New("not a plain integer")
		}
	}
	v, err := strconv.ParseUint(s, 10, 64)
	if err != nil || v > max {
		return 0, errors.New("out of range")
	}
	return v, nil
}

// lowerHex decodes lowercase hex.
func lowerHex(s string) ([]byte, error) {
	for i := 0; i < len(s); i++ {
		if c := s[i]; c >= 'A' && c <= 'F' {
			return nil, errors.New("uppercase hex")
		}
	}
	return hex.DecodeString(s)
}

func (r jsonReader) message() (Message, error) {
	var m Message
	err := r.object([]string{"sign_bytes_hex", "signature_hex"}, func(name string) error {
		s, err := r.str()
		if err != nil {
			return err
		}
		b, err := lowerHex(s)
		if err != nil {
			return err
		}
		if name == "sign_bytes_hex" {
			m.SignBytes = b
			return nil
		}
		if len(b) != len(m.Sig) {
			return fmt.Errorf("%d bytes, want %d", len(b), len(m.Sig))
		}
		copy(m.Sig[:], b)
		return nil
	})
	return m, err
}

func decodeObject(data []byte) (Evidence, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	r := jsonReader{dec}
	var ev Evidence
	err := r.object([]string{"chain_id", "validator_index", "kind", "height", "round", "a", "b"}, func(name string) error {
		switch name {
		case "chain_id":
			s, err := r.str()
			ev.ChainID = s
			return err
		case "validator_index":
			v, err := r.uint(1<<16 - 1)
			ev.Validator = types.ValidatorIndex(v)
			return err
		case "kind":
			s, err := r.str()
			if err != nil {
				return err
			}
			for k, n := range kindNames {
				if n == s {
					ev.Kind = k
				}
			}
			if ev.Kind == 0 {
				return fmt.Errorf("unknown kind %q", s)
			}
			return nil
		case "height":
			v, err := r.uint(1<<64 - 1)
			ev.Height = types.Height(v)
			return err
		case "round":
			v, err := r.uint(uint64(types.MaxRound))
			ev.Round = types.Round(v)
			return err
		case "a":
			m, err := r.message()
			ev.A = m
			return err
		default:
			m, err := r.message()
			ev.B = m
			return err
		}
	})
	if err != nil {
		return Evidence{}, err
	}
	if _, err := dec.Token(); err != io.EOF { // a second value, or bad bytes after the object
		return Evidence{}, errors.New("data after the object")
	}
	return ev, nil
}
