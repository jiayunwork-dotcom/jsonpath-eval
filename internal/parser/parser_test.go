package parser

import (
	"testing"

	"jsonpath-eval/internal/lexer"
)

func mustTokenize(t *testing.T, path string) []lexer.Token {
	t.Helper()
	toks, err := lexer.Tokenize(path)
	if err != nil {
		t.Fatalf("tokenize %q: %v", path, err)
	}
	return toks
}

func TestParseSimple(t *testing.T) {
	q, err := Parse(mustTokenize(t, "$.a.b[0]"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(q.Segs) != 4 {
		t.Fatalf("want 4 segments, got %d", len(q.Segs))
	}
	if _, ok := q.Segs[0].(RootSeg); !ok {
		t.Fatalf("first segment = %T, want RootSeg", q.Segs[0])
	}
	if c, ok := q.Segs[3].(IndexSeg); !ok || c.Index != 0 {
		t.Fatalf("last segment = %#v, want IndexSeg{0}", q.Segs[3])
	}
}

func TestParseFilter(t *testing.T) {
	q, err := Parse(mustTokenize(t, "$.x[?@.price < 10]"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	f, ok := q.Segs[len(q.Segs)-1].(FilterSeg)
	if !ok || f.Field != "price" || f.Op != "<" {
		t.Fatalf("last segment = %#v", q.Segs[len(q.Segs)-1])
	}
}

func TestParseEmptyStream(t *testing.T) {
	if _, err := Parse(nil); err == nil {
		t.Fatal("expected error for empty token stream")
	}
}

func TestParseMissingRoot(t *testing.T) {
	toks := mustTokenize(t, "$.a")
	// drop the root token to simulate a malformed stream
	if _, err := Parse(toks[1:]); err == nil {
		t.Fatal("expected error for missing root")
	}
}

func TestParseUnknownToken(t *testing.T) {
	toks := mustTokenize(t, "$.a")
	toks = append(toks, lexer.Token{Kind: lexer.Kind(99)})
	if _, err := Parse(toks); err == nil {
		t.Fatal("expected error for unknown token kind")
	}
}

func TestParseTrailingOperator(t *testing.T) {
	toks := mustTokenize(t, "$.a")
	toks = append(toks, lexer.Token{Kind: lexer.Filter, Field: "x", Op: "", Cmp: 1.0})
	if _, err := Parse(toks); err == nil {
		t.Fatal("expected error for filter with empty operator")
	}
}

func TestParseSliceOpenStart(t *testing.T) {
	q, err := Parse(mustTokenize(t, "$.a[:3]"))
	if err != nil {
		t.Fatal(err)
	}
	if len(q.Segs) < 3 {
		t.Fatalf("segs = %d, want >= 3", len(q.Segs))
	}
}

func TestParseWildcard(t *testing.T) {
	q, err := Parse(mustTokenize(t, "$.items[*]"))
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, s := range q.Segs {
		if _, ok := s.(WildcardSeg); ok {
			found = true
		}
	}
	if !found {
		t.Error("expected WildcardSeg")
	}
}

func TestParseRecursive(t *testing.T) {
	q, err := Parse(mustTokenize(t, "$..name"))
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, s := range q.Segs {
		if rs, ok := s.(RecursiveSeg); ok && rs.Key == "name" {
			found = true
		}
	}
	if !found {
		t.Error("expected RecursiveSeg{name}")
	}
}

func TestParseMultipleSegments(t *testing.T) {
	q, err := Parse(mustTokenize(t, "$.store.books[0].title"))
	if err != nil {
		t.Fatal(err)
	}
	if len(q.Segs) < 4 {
		t.Errorf("segs = %d, want >= 4", len(q.Segs))
	}
}
