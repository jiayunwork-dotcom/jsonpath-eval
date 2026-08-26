package ast

import (
	"testing"

	"jsonpath-eval/internal/lexer"
	"jsonpath-eval/internal/parser"
)

func parse(path string) parser.Query {
	tokens, _ := lexer.Tokenize(path)
	q, _ := parser.Parse(tokens)
	return q
}

func TestFormatSimple(t *testing.T) {
	q := parse("$.store.books")
	s := Format(q)
	if s != "$.store.books" {
		t.Errorf("format = %q", s)
	}
}

func TestFormatWithIndex(t *testing.T) {
	q := parse("$.books[0]")
	s := Format(q)
	if s != "$.books[0]" {
		t.Errorf("format = %q", s)
	}
}

func TestFormatWildcard(t *testing.T) {
	q := parse("$.items[*]")
	s := Format(q)
	if s != "$.items[*]" {
		t.Errorf("format = %q", s)
	}
}

func TestDepth(t *testing.T) {
	q := parse("$.a.b.c")
	if d := Depth(q); d != 3 {
		t.Errorf("depth = %d, want 3", d)
	}
}

func TestHasRecursive(t *testing.T) {
	q := parse("$..name")
	if !HasRecursive(q) {
		t.Error("expected recursive")
	}
	q2 := parse("$.name")
	if HasRecursive(q2) {
		t.Error("should not be recursive")
	}
}

func TestKeys(t *testing.T) {
	q := parse("$.store.books")
	keys := Keys(q)
	if len(keys) != 2 {
		t.Errorf("keys = %v", keys)
	}
}

func TestNormalize(t *testing.T) {
	q := parse("$.items[*]")
	n := Normalize(q)
	s := Format(n)
	if s != "$.items[*]" {
		t.Errorf("normalized = %q", s)
	}
}

func TestSubQuery(t *testing.T) {
	q := parse("$.a.b.c")
	sub := SubQuery(q, 0, 2)
	if len(sub.Segs) != 2 {
		t.Errorf("subquery segs = %d", len(sub.Segs))
	}
}

func TestConcat(t *testing.T) {
	q1 := parse("$.a")
	q2 := parse("$.b.c")
	combined := Concat(q1, q2)
	s := Format(combined)
	if s != "$.a.b.c" {
		t.Errorf("concat = %q", s)
	}
}
