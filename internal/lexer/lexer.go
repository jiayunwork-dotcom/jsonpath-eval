// Package lexer tokenizes a JSONPath expression into a stream of Tokens.
//
// It supports the root selector `$`, child keys (`.key` and `['key']`),
// recursive descent (`..key`), array index (`[n]`), array slice (`[a:b]`),
// wildcard (`[*]`), and boolean filters (`[?@.field op value]`).
//
// Lexing errors are returned for unterminated quotes or brackets, malformed
// indexes/slices, and malformed filter expressions.
package lexer

import (
	"errors"
	"strconv"
	"strings"
)

// Kind enumerates the categories of tokens produced by Tokenize.
type Kind int

const (
	Dollar Kind = iota
	Child
	Recursive
	Index
	Slice
	Wildcard
	Filter
)

// Token is a single lexical element of a JSONPath expression.
//
// The meaning of the fields depends on Kind:
//   - Child / Recursive: Key holds the (unquoted or quoted) key name.
//   - Index: Text holds the decimal index.
//   - Slice: Start and End are optional (nil means open) bounds.
//   - Filter: Field, Op and Cmp hold the parsed predicate.
type Token struct {
	Kind  Kind
	Key   string
	Text  string
	Start *int
	End   *int
	Field string
	Op    string
	Cmp   any
}

// Well-known lexing errors.
var (
	ErrUnterminatedQuote   = errors.New("lexer: unterminated quote")
	ErrUnterminatedBracket = errors.New("lexer: unterminated bracket")
	ErrBadPath             = errors.New("lexer: invalid path")
)

// Tokenize converts a JSONPath string into a slice of Tokens.
func Tokenize(path string) ([]Token, error) {
	n := len(path)
	if n == 0 || path[0] != '$' {
		return nil, errors.New("lexer: path must start with '$'")
	}
	tokens := []Token{{Kind: Dollar}}
	i := 1
	for i < n && path[i] == ' ' {
		i++
	}
	for i < n {
		switch path[i] {
		case '.':
			if i+1 < n && path[i+1] == '.' {
				i += 2
				key, ni, err := readKey(path, i)
				if err != nil {
					return nil, err
				}
				i = ni
				tokens = append(tokens, Token{Kind: Recursive, Key: key})
			} else {
				i++
				key, ni, err := readKey(path, i)
				if err != nil {
					return nil, err
				}
				i = ni
				tokens = append(tokens, Token{Kind: Child, Key: key})
			}
		case '[':
			tok, ni, err := readBracket(path, i)
			if err != nil {
				return nil, err
			}
			i = ni
			tokens = append(tokens, tok)
		default:
			return nil, errors.New("lexer: unexpected character " + string(path[i]))
		}
		for i < n && path[i] == ' ' {
			i++
		}
	}
	return tokens, nil
}

// readKey reads an identifier-style key starting at i (e.g. after `.` or `..`).
func readKey(path string, i int) (string, int, error) {
	n := len(path)
	start := i
	if i < n && isIdentStart(path[i]) {
		i++
		for i < n && isIdentPart(path[i]) {
			i++
		}
	}
	if i == start {
		return "", i, errors.New("lexer: expected key name")
	}
	return path[start:i], i, nil
}

// readQuoted reads a single-quoted or double-quoted string starting at i.
func readQuoted(path string, i int) (string, int, error) {
	n := len(path)
	q := path[i]
	i++
	start := i
	for i < n && path[i] != q {
		i++
	}
	if i >= n {
		return "", i, ErrUnterminatedQuote
	}
	return path[start:i], i + 1, nil
}

// readBracket reads the contents of a `[...]` construct starting at i.
func readBracket(path string, i int) (Token, int, error) {
	n := len(path)
	i++ // consume '['
	skip := func() {
		for i < n && path[i] == ' ' {
			i++
		}
	}
	skip()
	if i >= n {
		return Token{}, i, ErrUnterminatedBracket
	}
	switch c := path[i]; {
	case c == '*':
		i++
		skip()
		if i >= n || path[i] != ']' {
			return Token{}, i, ErrUnterminatedBracket
		}
		return Token{Kind: Wildcard}, i + 1, nil
	case c == '\'' || c == '"':
		key, ni, err := readQuoted(path, i)
		if err != nil {
			return Token{}, ni, err
		}
		i = ni
		skip()
		if i >= n || path[i] != ']' {
			return Token{}, i, ErrUnterminatedBracket
		}
		return Token{Kind: Child, Key: key}, i + 1, nil
	case c == '?':
		i++ // consume '?'
		start := i
		depth := 1
		for i < n {
			if path[i] == '[' {
				depth++
			} else if path[i] == ']' {
				depth--
				if depth == 0 {
					break
				}
			}
			i++
		}
		if i >= n || depth != 0 {
			return Token{}, i, ErrUnterminatedBracket
		}
		expr := strings.TrimSpace(path[start:i])
		tok, err := parseFilter(expr)
		if err != nil {
			return Token{}, i + 1, err
		}
		return tok, i + 1, nil
	default:
		start := i
		for i < n && path[i] != ']' {
			if path[i] == '[' {
				return Token{}, i, errors.New("lexer: unexpected '[' inside bracket")
			}
			i++
		}
		if i >= n {
			return Token{}, i, ErrUnterminatedBracket
		}
		raw := strings.TrimSpace(path[start:i])
		i++ // consume ']'
		if strings.Contains(raw, ":") {
			s, e, err := parseSlice(raw)
			if err != nil {
				return Token{}, i, err
			}
			return Token{Kind: Slice, Start: s, End: e}, i, nil
		}
		if raw == "" {
			return Token{}, i, errors.New("lexer: empty bracket content")
		}
		idx, err := strconv.Atoi(raw)
		if err != nil {
			return Token{}, i, errors.New("lexer: invalid index " + raw)
		}
		return Token{Kind: Index, Text: strconv.Itoa(idx)}, i, nil
	}
}

// parseSlice parses an "a:b" slice expression into optional bounds.
func parseSlice(raw string) (*int, *int, error) {
	parts := strings.Split(raw, ":")
	if len(parts) != 2 {
		return nil, nil, errors.New("lexer: invalid slice " + raw)
	}
	var s, e *int
	if parts[0] != "" {
		v, err := strconv.Atoi(strings.TrimSpace(parts[0]))
		if err != nil {
			return nil, nil, errors.New("lexer: invalid slice start")
		}
		sv := v
		s = &sv
	}
	if parts[1] != "" {
		v, err := strconv.Atoi(strings.TrimSpace(parts[1]))
		if err != nil {
			return nil, nil, errors.New("lexer: invalid slice end")
		}
		ev := v
		e = &ev
	}
	return s, e, nil
}

// parseFilter parses a filter expression of the form "@.field op value".
func parseFilter(expr string) (Token, error) {
	expr = strings.TrimSpace(expr)
	if !strings.HasPrefix(expr, "@") {
		return Token{}, errors.New("lexer: filter must reference the current node with '@'")
	}
	rest := strings.TrimSpace(expr[1:])
	rest = strings.TrimPrefix(rest, ".")
	op, idx := findOp(rest)
	if idx < 0 {
		return Token{}, errors.New("lexer: filter missing operator")
	}
	field := strings.TrimSpace(rest[:idx])
	value := strings.TrimSpace(rest[idx+len(op):])
	if field == "" {
		return Token{}, errors.New("lexer: filter missing field")
	}
	if value == "" {
		return Token{}, errors.New("lexer: filter trailing operator (missing value)")
	}
	cmp, err := parseFilterValue(value)
	if err != nil {
		return Token{}, err
	}
	return Token{Kind: Filter, Field: field, Op: op, Cmp: cmp}, nil
}

// findOp locates the first comparison operator in s, ignoring any that appear
// inside single- or double-quoted strings.
func findOp(s string) (string, int) {
	inQuote := byte(0)
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inQuote != 0 {
			if c == inQuote {
				inQuote = 0
			}
			continue
		}
		if c == '\'' || c == '"' {
			inQuote = c
			continue
		}
		for _, o := range []string{"<=", ">=", "==", "!=", "<", ">"} {
			if strings.HasPrefix(s[i:], o) {
				return o, i
			}
		}
	}
	return "", -1
}

// parseFilterValue parses the right-hand side of a filter comparison.
func parseFilterValue(s string) (any, error) {
	if len(s) >= 2 && (s[0] == '\'' || s[0] == '"') && s[len(s)-1] == s[0] {
		return s[1 : len(s)-1], nil
	}
	switch s {
	case "true":
		return true, nil
	case "false":
		return false, nil
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f, nil
	}
	return nil, errors.New("lexer: invalid filter value " + s)
}

func isIdentStart(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isIdentPart(c byte) bool {
	return isIdentStart(c) || (c >= '0' && c <= '9')
}
