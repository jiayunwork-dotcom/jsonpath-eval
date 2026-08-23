package eval

import (
	"encoding/json"
	"testing"

	"jsonpath-eval/internal/lexer"
	"jsonpath-eval/internal/parser"
)

func run(t *testing.T, path string, doc any) []any {
	t.Helper()
	toks, err := lexer.Tokenize(path)
	if err != nil {
		t.Fatalf("tokenize %q: %v", path, err)
	}
	q, err := parser.Parse(toks)
	if err != nil {
		t.Fatalf("parse %q: %v", path, err)
	}
	res, err := Eval(q, doc)
	if err != nil {
		t.Fatalf("eval %q: %v", path, err)
	}
	return res
}

func decode(t *testing.T, s string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatalf("decode %q: %v", s, err)
	}
	return v
}

func TestEvalChild(t *testing.T) {
	doc := decode(t, `{"a":{"b":42}}`)
	res := run(t, "$.a.b", doc)
	if len(res) != 1 || res[0] != float64(42) {
		t.Fatalf("res = %#v", res)
	}
}

func TestEvalMissingKey(t *testing.T) {
	doc := decode(t, `{"a":{}}`)
	res := run(t, "$.a.b", doc)
	if len(res) != 0 {
		t.Fatalf("expected empty result, got %#v", res)
	}
}

func TestEvalIndexOutOfRange(t *testing.T) {
	doc := decode(t, `{"a":[1,2,3]}`)
	if res := run(t, "$.a[9]", doc); len(res) != 0 {
		t.Fatalf("expected empty for OOB index, got %#v", res)
	}
	if res := run(t, "$.a[-1]", doc); len(res) != 0 {
		t.Fatalf("expected empty for negative index, got %#v", res)
	}
}

func TestEvalIndexInRange(t *testing.T) {
	doc := decode(t, `{"a":[10,20,30]}`)
	res := run(t, "$.a[1]", doc)
	if len(res) != 1 || res[0] != float64(20) {
		t.Fatalf("res = %#v", res)
	}
}

func TestEvalSlice(t *testing.T) {
	doc := decode(t, `{"a":[10,20,30,40]}`)
	res := run(t, "$.a[1:3]", doc)
	if len(res) != 2 || res[0] != float64(20) || res[1] != float64(30) {
		t.Fatalf("res = %#v", res)
	}
}

func TestEvalSliceOpenEnd(t *testing.T) {
	doc := decode(t, `{"a":[10,20,30,40]}`)
	res := run(t, "$.a[2:]", doc)
	if len(res) != 2 || res[0] != float64(30) || res[1] != float64(40) {
		t.Fatalf("res = %#v", res)
	}
}

func TestEvalWildcard(t *testing.T) {
	doc := decode(t, `{"a":[1,2,3]}`)
	res := run(t, "$.a[*]", doc)
	if len(res) != 3 {
		t.Fatalf("res = %#v", res)
	}
}

func TestEvalRecursive(t *testing.T) {
	doc := decode(t, `{"a":{"author":"X"},"b":[{"author":"Y"}]}`)
	res := run(t, "$..author", doc)
	if len(res) != 2 {
		t.Fatalf("res = %#v", res)
	}
}

func TestEvalFilterNumeric(t *testing.T) {
	doc := decode(t, `{"items":[{"n":1},{"n":5},{"n":9}]}`)
	res := run(t, "$.items[?@.n >= 5]", doc)
	if len(res) != 2 {
		t.Fatalf("res = %#v", res)
	}
}

func TestEvalFilterString(t *testing.T) {
	doc := decode(t, `{"items":[{"k":"a"},{"k":"b"}]}`)
	res := run(t, `$.items[?@.k == 'b']`, doc)
	if len(res) != 1 {
		t.Fatalf("res = %#v", res)
	}
}

func TestEvalFilterNoMatch(t *testing.T) {
	doc := decode(t, `{"items":[{"n":1},{"n":2}]}`)
	res := run(t, "$.items[?@.n > 100]", doc)
	if len(res) != 0 {
		t.Fatalf("expected empty for no match, got %#v", res)
	}
}

func TestEvalNilData(t *testing.T) {
	var doc any = nil
	res := run(t, "$.a.b", doc)
	if len(res) != 0 {
		t.Fatalf("expected empty for nil data, got %#v", res)
	}
}

func TestEvalFilterNonArray(t *testing.T) {
	doc := decode(t, `{"n":7}`)
	res := run(t, "$[?@.n > 5]", doc)
	if len(res) != 1 {
		t.Fatalf("expected single object match, got %#v", res)
	}
}

func TestEvalDeepNested(t *testing.T) {
	doc := decode(t, `{"a":{"b":{"c":{"d":"deep"}}}}`)
	res := run(t, "$.a.b.c.d", doc)
	if len(res) != 1 || res[0] != "deep" {
		t.Fatalf("res = %#v", res)
	}
}

func TestEvalWildcardOnObject(t *testing.T) {
	doc := decode(t, `{"x":1,"y":2,"z":3}`)
	res := run(t, "$[*]", doc)
	if len(res) != 3 {
		t.Fatalf("res len = %d, want 3", len(res))
	}
}

func TestEvalRecursiveInArray(t *testing.T) {
	doc := decode(t, `[{"id":1,"sub":{"id":2}},{"id":3}]`)
	res := run(t, "$..id", doc)
	if len(res) != 3 {
		t.Fatalf("res = %#v, want 3 ids", res)
	}
}

func TestEvalSliceOutOfBounds(t *testing.T) {
	doc := decode(t, `{"a":[1,2,3]}`)
	res := run(t, "$.a[0:100]", doc)
	if len(res) != 3 {
		t.Fatalf("res = %#v, want all 3", res)
	}
}

func TestEvalFilterLessThan(t *testing.T) {
	doc := decode(t, `{"data":[{"v":1},{"v":5},{"v":10}]}`)
	res := run(t, "$.data[?@.v < 5]", doc)
	if len(res) != 1 {
		t.Fatalf("res = %#v, want 1 match", res)
	}
}

func TestEvalFilterNotEqual(t *testing.T) {
	doc := decode(t, `{"items":[{"k":"a"},{"k":"b"},{"k":"c"}]}`)
	res := run(t, `$.items[?@.k != 'b']`, doc)
	if len(res) != 2 {
		t.Fatalf("res = %#v, want 2 matches", res)
	}
}

func TestEvalChainedAccess(t *testing.T) {
	doc := decode(t, `{"store":{"books":[{"title":"A"},{"title":"B"}]}}`)
	res := run(t, "$.store.books[0].title", doc)
	if len(res) != 1 || res[0] != "A" {
		t.Fatalf("res = %#v", res)
	}
}

func TestEvalEmptyArray(t *testing.T) {
	doc := decode(t, `{"a":[]}`)
	res := run(t, "$.a[*]", doc)
	if len(res) != 0 {
		t.Fatalf("empty array wildcard should return empty, got %#v", res)
	}
}

func TestEvalEmptyObject(t *testing.T) {
	doc := decode(t, `{}`)
	res := run(t, "$.anything", doc)
	if len(res) != 0 {
		t.Fatalf("missing key on empty object should return empty, got %#v", res)
	}
}
