package cache

import (
	"os"
	"path/filepath"
	"testing"

	"jsonpath-eval/internal/lexer"
	"jsonpath-eval/internal/parser"
)

func compile(t *testing.T, path string) parser.Query {
	t.Helper()
	tokens, err := lexer.Tokenize(path)
	if err != nil {
		t.Fatalf("Tokenize(%q): %v", path, err)
	}
	q, err := parser.Parse(tokens)
	if err != nil {
		t.Fatalf("Parse(%q): %v", path, err)
	}
	return q
}

func TestCachePutGetFlush(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cache.bin")

	c := New(path)
	q := compile(t, "$.store.book")
	c.Put("$.store.book", q)

	got, ok := c.Get("$.store.book")
	if !ok {
		t.Fatal("Get should return cached query")
	}
	if len(got.Segs) != len(q.Segs) {
		t.Errorf("cached query has %d segs, want %d", len(got.Segs), len(q.Segs))
	}

	if err := c.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}

	// reload from disk
	c2 := New(path)
	got2, ok := c2.Get("$.store.book")
	if !ok {
		t.Fatal("reloaded cache should have the entry")
	}
	if len(got2.Segs) != len(q.Segs) {
		t.Errorf("reloaded segs = %d, want %d", len(got2.Segs), len(q.Segs))
	}
}

func TestCacheFlushAndReloadWithFilter(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cache.bin")

	c := New(path)
	q := compile(t, "$.items[?@.price > 10]")
	c.Put("$.items[?@.price > 10]", q)
	c.Flush()

	c2 := New(path)
	got, ok := c2.Get("$.items[?@.price > 10]")
	if !ok {
		t.Fatal("expected cached entry")
	}
	if len(got.Segs) != len(q.Segs) {
		t.Errorf("segs = %d, want %d", len(got.Segs), len(q.Segs))
	}
}

func TestCacheCorruptFileStartsEmpty(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cache.bin")
	os.WriteFile(path, []byte("corrupt data"), 0644)

	c := New(path)
	if c.Len() != 0 {
		t.Errorf("Len = %d, want 0 (corrupt file)", c.Len())
	}
}

func TestCacheTruncatedFileStartsEmpty(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cache.bin")

	c := New(path)
	c.Put("$.x", compile(t, "$.x"))
	c.Flush()

	data, _ := os.ReadFile(path)
	os.WriteFile(path, data[:len(data)/2], 0644)

	c2 := New(path)
	if c2.Len() != 0 {
		t.Errorf("Len = %d, want 0 (truncated)", c2.Len())
	}
}

func TestCacheMultipleEntries(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cache.bin")

	c := New(path)
	paths := []string{"$.a", "$.b.c", "$.d[0]", "$.e[*]", "$.f..g"}
	for _, p := range paths {
		c.Put(p, compile(t, p))
	}

	if c.Len() != 5 {
		t.Errorf("Len = %d, want 5", c.Len())
	}

	c.Flush()

	c2 := New(path)
	if c2.Len() != 5 {
		t.Errorf("reloaded Len = %d, want 5", c2.Len())
	}
	for _, p := range paths {
		if _, ok := c2.Get(p); !ok {
			t.Errorf("missing entry for %q", p)
		}
	}
}

func TestCacheIsDirty(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cache.bin")

	c := New(path)
	if c.IsDirty() {
		t.Error("fresh cache should not be dirty")
	}
	c.Put("$.x", compile(t, "$.x"))
	if !c.IsDirty() {
		t.Error("after Put, should be dirty")
	}
	c.Flush()
	if c.IsDirty() {
		t.Error("after Flush, should not be dirty")
	}
}

func TestCacheFlushNoOpWhenClean(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cache.bin")

	c := New(path)
	// flush without any puts should not create file
	if err := c.Flush(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("file should not be created when cache is clean")
	}
}

func TestCacheRecursiveSegRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cache.bin")

	c := New(path)
	q := compile(t, "$.store..price")
	c.Put("$.store..price", q)
	c.Flush()

	c2 := New(path)
	got, ok := c2.Get("$.store..price")
	if !ok {
		t.Fatal("missing")
	}
	// verify recursive segment preserved
	found := false
	for _, seg := range got.Segs {
		if rs, ok := seg.(parser.RecursiveSeg); ok {
			if rs.Key == "price" {
				found = true
			}
		}
	}
	if !found {
		t.Error("RecursiveSeg{price} not found in reloaded query")
	}
}
