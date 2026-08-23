package lexer

import (
	"reflect"
	"testing"
)

func TestTokenizeDotKey(t *testing.T) {
	toks, err := Tokenize("$.store.book")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(toks) != 3 || toks[0].Kind != Dollar || toks[1].Kind != Child || toks[1].Key != "store" || toks[2].Key != "book" {
		t.Fatalf("unexpected tokens: %+v", toks)
	}
}

func TestTokenizeRecursive(t *testing.T) {
	toks, err := Tokenize("$..author")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(toks) != 2 || toks[1].Kind != Recursive || toks[1].Key != "author" {
		t.Fatalf("unexpected tokens: %+v", toks)
	}
}

func TestTokenizeIndex(t *testing.T) {
	toks, err := Tokenize("$.a[2]")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if toks[2].Kind != Index || toks[2].Text != "2" {
		t.Fatalf("unexpected token: %+v", toks[2])
	}
}

func TestTokenizeSlice(t *testing.T) {
	toks, err := Tokenize("$.a[1:3]")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if toks[2].Kind != Slice || toks[2].Start == nil || *toks[2].Start != 1 || toks[2].End == nil || *toks[2].End != 3 {
		t.Fatalf("unexpected token: %+v", toks[2])
	}
}

func TestTokenizeOpenSlice(t *testing.T) {
	toks, err := Tokenize("$.a[:2]")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if toks[2].Kind != Slice || toks[2].Start != nil || toks[2].End == nil {
		t.Fatalf("unexpected token: %+v", toks[2])
	}
}

func TestTokenizeWildcard(t *testing.T) {
	toks, err := Tokenize("$.a[*]")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if toks[2].Kind != Wildcard {
		t.Fatalf("unexpected token: %+v", toks[2])
	}
}

func TestTokenizeQuotedKey(t *testing.T) {
	toks, err := Tokenize("$['a b'].c")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if toks[1].Kind != Child || toks[1].Key != "a b" || toks[2].Key != "c" {
		t.Fatalf("unexpected tokens: %+v", toks)
	}
}

func TestTokenizeFilterNumeric(t *testing.T) {
	toks, err := Tokenize("$.x[?@.price < 10]")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	f := toks[2]
	if f.Kind != Filter || f.Field != "price" || f.Op != "<" {
		t.Fatalf("unexpected token: %+v", f)
	}
	fv, ok := f.Cmp.(float64)
	if !ok || fv != 10 {
		t.Fatalf("cmp = %v (%T)", f.Cmp, f.Cmp)
	}
}

func TestTokenizeFilterString(t *testing.T) {
	toks, err := Tokenize(`$.x[?@.kind == 'book']`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	f := toks[2]
	if f.Op != "==" || f.Field != "kind" {
		t.Fatalf("unexpected token: %+v", f)
	}
	sv, ok := f.Cmp.(string)
	if !ok || sv != "book" {
		t.Fatalf("cmp = %v (%T)", f.Cmp, f.Cmp)
	}
}

func TestTokenizeFilterBool(t *testing.T) {
	toks, err := Tokenize("$.x[?@.ok == true]")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	bv, ok := toks[2].Cmp.(bool)
	if !ok || !bv {
		t.Fatalf("cmp = %v (%T)", toks[2].Cmp, toks[2].Cmp)
	}
}

func TestTokenizeUnterminatedBracket(t *testing.T) {
	if _, err := Tokenize("$.a[3"); err == nil {
		t.Fatal("expected error for unterminated bracket")
	}
	if _, err := Tokenize("$.a[?@.x == 1"); err == nil {
		t.Fatal("expected error for unterminated filter bracket")
	}
}

func TestTokenizeUnterminatedQuote(t *testing.T) {
	if _, err := Tokenize("$['oops"); err == nil {
		t.Fatal("expected error for unterminated quote")
	}
}

func TestTokenizeInvalidIndex(t *testing.T) {
	if _, err := Tokenize("$.a[xyz]"); err == nil {
		t.Fatal("expected error for invalid index")
	}
}

func TestTokenizeInvalidSlice(t *testing.T) {
	if _, err := Tokenize("$.a[1:2:3]"); err == nil {
		t.Fatal("expected error for invalid slice")
	}
}

func TestTokenizeMissingRoot(t *testing.T) {
	if _, err := Tokenize(".a.b"); err == nil {
		t.Fatal("expected error for missing root")
	}
}

func TestTokenizeFilterTrailingOperator(t *testing.T) {
	if _, err := Tokenize("$.a[?@.price <]"); err == nil {
		t.Fatal("expected error for filter trailing operator")
	}
}

// ensure the exported Token shape stays as the eval package expects.
func TestTokenShape(t *testing.T) {
	toks, _ := Tokenize("$..a[?@.b >= 2]")
	want := []Kind{Recursive, Filter}
	got := []Kind{toks[1].Kind, toks[2].Kind}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestTokenizeMultipleKeys(t *testing.T) {
	toks, err := Tokenize("$.store.book.author")
	if err != nil {
		t.Fatal(err)
	}
	// root + 3 child keys
	if len(toks) != 4 {
		t.Errorf("tokens len = %d, want 4", len(toks))
	}
}

func TestTokenizeIndexZero(t *testing.T) {
	toks, err := Tokenize("$.items[0]")
	if err != nil {
		t.Fatal(err)
	}
	if len(toks) < 3 {
		t.Fatalf("tokens len = %d, expected >= 3", len(toks))
	}
}

func TestTokenizeNestedBrackets(t *testing.T) {
	// slice after key
	toks, err := Tokenize("$.data[1:5]")
	if err != nil {
		t.Fatal(err)
	}
	if len(toks) < 3 {
		t.Fatalf("tokens = %d", len(toks))
	}
}

func TestTokenizeFilterLessEqual(t *testing.T) {
	toks, err := Tokenize("$.x[?@.val <= 99]")
	if err != nil {
		t.Fatal(err)
	}
	if len(toks) < 3 {
		t.Fatalf("tokens = %d", len(toks))
	}
}

func TestTokenizeEmptyPath(t *testing.T) {
	_, err := Tokenize("")
	if err == nil {
		t.Error("empty path should error")
	}
}

func TestTokenizeDollarOnly(t *testing.T) {
	toks, err := Tokenize("$")
	if err != nil {
		t.Fatal(err)
	}
	if len(toks) != 1 {
		t.Errorf("tokens = %d, want 1 (root only)", len(toks))
	}
}
