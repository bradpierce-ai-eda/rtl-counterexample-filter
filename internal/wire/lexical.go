// Package wire validates the immutable v1 JSON profile and frames transport.
// Validated syntax and structure are not authority to confirm a mismatch.
package wire

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"unicode/utf8"
)

const (
	MaxRecordBytes = 1 << 20
	MaxDepth       = 32
	MaxExactInt    = 1<<53 - 1
	maxDecodedCost = 4 << 20
	// Conservative logical charges bound decoded collection growth before
	// insertion. These are not a hard bound on Go runtime heap usage.
	nodeCost   = 128
	memberCost = 128
)

var (
	ErrLexical = errors.New("invalid v1 JSON")
	ErrLimit   = errors.New("v1 JSON limit exceeded")
)

// parseObject constructs an owned tree only on complete success.
func parseObject(raw []byte) (map[string]any, error) {
	if len(raw) > MaxRecordBytes {
		return nil, ErrLimit
	}
	if !utf8.Valid(raw) || !validSurrogateEscapes(raw) {
		return nil, ErrLexical
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	parser := tokenParser{decoder: dec}
	value, err := parser.value(0)
	if err != nil {
		return nil, err
	}
	object, ok := value.(map[string]any)
	if !ok {
		return nil, ErrLexical
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, ErrLexical
	}
	return object, nil
}

type tokenParser struct {
	decoder *json.Decoder
	cost    int
}

func (p *tokenParser) charge(cost int) error {
	if cost > maxDecodedCost-p.cost {
		return ErrLimit
	}
	p.cost += cost
	return nil
}

func (p *tokenParser) value(depth int) (any, error) {
	if err := p.charge(nodeCost); err != nil {
		return nil, err
	}
	token, err := p.decoder.Token()
	if err != nil {
		return nil, ErrLexical
	}
	switch v := token.(type) {
	case json.Delim:
		if depth >= MaxDepth {
			return nil, ErrLimit
		}
		switch v {
		case '{':
			return p.object(depth + 1)
		case '[':
			return p.array(depth + 1)
		default:
			return nil, ErrLexical
		}
	case json.Number:
		n, ok := exactUint(v)
		if !ok {
			return nil, ErrLexical
		}
		if err := p.charge(len(v)); err != nil {
			return nil, err
		}
		// Store the parsed exact integer rather than parse it again in every consumer.
		return n, nil
	case string:
		if err := p.charge(len(v)); err != nil {
			return nil, err
		}
	case bool:
		// False is distinct from absent and null.
	default:
		return nil, ErrLexical // Null is not permitted by the v1 profile.
	}
	return token, nil
}

func (p *tokenParser) object(depth int) (map[string]any, error) {
	object := make(map[string]any)
	for p.decoder.More() {
		token, err := p.decoder.Token()
		key, ok := token.(string)
		if err != nil || !ok {
			return nil, ErrLexical
		}
		if _, exists := object[key]; exists {
			return nil, ErrLexical
		}
		if err := p.charge(memberCost + len(key)); err != nil {
			return nil, err
		}
		value, err := p.value(depth)
		if err != nil {
			return nil, err
		}
		object[key] = value
	}
	token, err := p.decoder.Token()
	if err != nil || token != json.Delim('}') {
		return nil, ErrLexical
	}
	return object, nil
}

func (p *tokenParser) array(depth int) ([]any, error) {
	// Preserve [] rather than a nil slice, which would serialize as null.
	array := make([]any, 0)
	for p.decoder.More() {
		value, err := p.value(depth)
		if err != nil {
			return nil, err
		}
		array = append(array, value)
	}
	token, err := p.decoder.Token()
	if err != nil || token != json.Delim(']') {
		return nil, ErrLexical
	}
	return array, nil
}

func exactUint(number json.Number) (uint64, bool) {
	s := string(number)
	if s == "" || (len(s) > 1 && s[0] == '0') {
		return 0, false
	}
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
	}
	n, err := strconv.ParseUint(s, 10, 64)
	return n, err == nil && n <= MaxExactInt
}

// encoding/json repairs malformed UTF-16 surrogate escapes. Reject them
// first, in the original bytes. JSON grammar stays in encoding/json.
func validSurrogateEscapes(raw []byte) bool {
	inString := false
	for i := 0; i < len(raw); i++ {
		switch raw[i] {
		case '"':
			inString = !inString
		case '\\':
			if !inString {
				continue
			}
			i++
			if i >= len(raw) {
				return false
			}
			if raw[i] != 'u' {
				continue
			}
			unit, ok := hexUnit(raw[i+1:])
			if !ok {
				return false
			}
			i += 4
			switch {
			case unit >= 0xd800 && unit <= 0xdbff:
				if len(raw)-i < 7 || raw[i+1] != '\\' || raw[i+2] != 'u' {
					return false
				}
				second, ok := hexUnit(raw[i+3:])
				if !ok || second < 0xdc00 || second > 0xdfff {
					return false
				}
				i += 6
			case unit >= 0xdc00 && unit <= 0xdfff:
				return false
			}
		}
	}
	return true
}

func hexUnit(raw []byte) (uint16, bool) {
	if len(raw) < 4 {
		return 0, false
	}
	var unit uint16
	for _, c := range raw[:4] {
		unit <<= 4
		switch {
		case c >= '0' && c <= '9':
			unit |= uint16(c - '0')
		case c >= 'a' && c <= 'f':
			unit |= uint16(c-'a') + 10
		case c >= 'A' && c <= 'F':
			unit |= uint16(c-'A') + 10
		default:
			return 0, false
		}
	}
	return unit, true
}
