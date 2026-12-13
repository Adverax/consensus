package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/netip"
	"strings"
	"unicode/utf8"

	"github.com/adverax/consensus/internal/app"
)

// decodeTxRequest decodes the body of POST /tx (A-01, A-02) into the bytes of
// the transaction "set key to value". The body is exactly one JSON object with
// the members "key" and "value" (exact names, each once), each a JSON string,
// valid UTF-8, with no lone or reversed surrogate escape, and no data after the
// object except white space. The key and the value are in the kv-app A-01 limits.
func decodeTxRequest(body []byte) ([]byte, error) {
	if !utf8.Valid(body) {
		return nil, errors.New("the body is not valid UTF-8")
	}
	if !surrogatesPaired(body) {
		return nil, errors.New("the body has a lone or reversed surrogate escape")
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return nil, errors.New("the body must be one JSON object")
	}
	var key, value string
	var haveKey, haveValue bool
	for dec.More() {
		t, err := dec.Token()
		name, isStr := t.(string)
		if err != nil || !isStr {
			return nil, errors.New("the body is not valid JSON")
		}
		var dst *string
		var seen *bool
		switch name {
		case "key":
			dst, seen = &key, &haveKey
		case "value":
			dst, seen = &value, &haveValue
		default:
			return nil, errors.New("the body has an unknown member")
		}
		if *seen {
			return nil, errors.New("the body has a duplicate member")
		}
		*seen = true
		v, err := dec.Token()
		s, isStr := v.(string)
		if err != nil || !isStr {
			return nil, errors.New("the members key and value must be JSON strings")
		}
		*dst = s
	}
	if t, err := dec.Token(); err != nil || t != json.Delim('}') {
		return nil, errors.New("the body is not valid JSON")
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("the body has data after the object")
	}
	if !haveKey || !haveValue {
		return nil, errors.New("the body needs the members key and value")
	}
	tx, err := app.Tx{Key: []byte(key), Value: []byte(value)}.Encode()
	if err != nil {
		return nil, errors.New("the key or the value is out of the limits")
	}
	return tx, nil
}

// surrogatesPaired reports whether each \uD800..\uDBFF escape in b is followed
// at once by a \uDC00..\uDFFF escape, and no other \uDC00..\uDFFF escape stands
// alone. (encoding/json would change such an escape to U+FFFD.) A backslash
// outside a JSON string is a syntax error that the decoder finds later.
func surrogatesPaired(b []byte) bool {
	hex4 := func(i int) (rune, bool) { // the escape \uXXXX at b[i:]
		if i+6 > len(b) || b[i] != '\\' || b[i+1] != 'u' {
			return 0, false
		}
		var r rune
		for _, c := range b[i+2 : i+6] {
			switch {
			case c >= '0' && c <= '9':
				c -= '0'
			case c >= 'a' && c <= 'f':
				c = c - 'a' + 10
			case c >= 'A' && c <= 'F':
				c = c - 'A' + 10
			default:
				return 0, false
			}
			r = r<<4 | rune(c)
		}
		return r, true
	}
	for i := 0; i < len(b); i++ {
		if b[i] != '\\' {
			continue
		}
		if i+1 < len(b) && b[i+1] != 'u' {
			i++ // another escape, such as \\ or \"
			continue
		}
		r, ok := hex4(i)
		switch {
		case !ok: // not a valid escape: the decoder rejects it
			return true
		case r >= 0xDC00 && r <= 0xDFFF:
			return false
		case r >= 0xD800 && r <= 0xDBFF:
			lo, ok := hex4(i + 6)
			if !ok || lo < 0xDC00 || lo > 0xDFFF {
				return false
			}
			i += 11
		default:
			i += 5
		}
	}
	return true
}

// asciiEqualFold reports whether s equals the lower-case ASCII word w when only
// the ASCII letters A-Z are folded (strings.EqualFold also folds U+017F to "s").
func asciiEqualFold(s, w string) bool {
	if len(s) != len(w) {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c != w[i] {
			return false
		}
	}
	return true
}

// loopbackHost reports whether h, the value of r.Host, is a loopback name (A-05):
// "localhost" in any letter case, a dotted-decimal IPv4 literal in 127.0.0.0/8, or
// a bracketed IPv6 literal without a zone that is ::1; each with an optional port.
func loopbackHost(h string) bool {
	host, port := h, ""
	if strings.HasPrefix(h, "[") {
		end := strings.IndexByte(h, ']')
		if end < 0 {
			return false
		}
		host, port = h[1:end], h[end+1:]
		if port != "" && port[0] != ':' {
			return false
		}
		ip, err := netip.ParseAddr(host)
		if err != nil || ip.Zone() != "" || !ip.Is6() || ip.Is4In6() || ip != netip.IPv6Loopback() {
			return false
		}
	} else {
		if i := strings.LastIndexByte(h, ':'); i >= 0 {
			host, port = h[:i], h[i:]
		}
		if asciiEqualFold(host, "localhost") {
			// ok
		} else {
			ip, err := netip.ParseAddr(host)
			if err != nil || !ip.Is4() || ip.As4()[0] != 127 {
				return false
			}
		}
	}
	if port == "" {
		return true
	}
	port = port[1:]
	if len(port) < 1 || len(port) > 5 {
		return false
	}
	for _, c := range port {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
