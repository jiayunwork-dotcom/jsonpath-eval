package validate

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

func TestValidateSimpleQuery(t *testing.T) {
	q := parse("$.store.books")
	r := Validate(q)
	if !r.OK() {
		t.Errorf("expected OK: %+v", r.Issues)
	}
}

func TestValidateEmptyQuery(t *testing.T) {
	r := Validate(parser.Query{})
	if r.OK() {
		t.Error("expected error for empty query")
	}
}

func TestComplexitySimple(t *testing.T) {
	q := parse("$.a.b")
	c := Complexity(q)
	if c != 2 {
		t.Errorf("complexity = %d, want 2", c)
	}
}

func TestComplexityRecursive(t *testing.T) {
	q := parse("$..name")
	c := Complexity(q)
	if c < 10 {
		t.Errorf("complexity = %d, want >= 10 for recursive", c)
	}
}
