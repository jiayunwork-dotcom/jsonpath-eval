package patch

import (
	"testing"
)

func TestReplace(t *testing.T) {
	op := Replace("$.store.name", "NewName")
	if op.Op != OpReplace {
		t.Errorf("op = %s", op.Op)
	}
	if op.Path != "/store/name" {
		t.Errorf("path = %q", op.Path)
	}
}

func TestRemove(t *testing.T) {
	op := Remove("$.items[0]")
	if op.Path != "/items/0" {
		t.Errorf("path = %q", op.Path)
	}
}

func TestNormalizePath(t *testing.T) {
	cases := []struct{ in, want string }{
		{"$.store.books[0].title", "/store/books/0/title"},
		{"/already/pointer", "/already/pointer"},
		{"$.a", "/a"},
	}
	for _, c := range cases {
		got := normalizePath(c.in)
		if got != c.want {
			t.Errorf("normalizePath(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestPatchValidate(t *testing.T) {
	p := Patch{
		Replace("/a", 1),
		Operation{Op: OpMove, Path: "/b"},
	}
	issues := p.Validate()
	if len(issues) != 1 {
		t.Errorf("issues = %d, want 1 (move without from)", len(issues))
	}
}

func TestDiffScalar(t *testing.T) {
	from := map[string]any{"x": 1.0, "y": 2.0}
	to := map[string]any{"x": 1.0, "y": 3.0}
	ops := Diff(from, to, "$")
	if len(ops) != 1 {
		t.Fatalf("ops = %d, want 1", len(ops))
	}
	if ops[0].Op != OpReplace {
		t.Errorf("op = %s", ops[0].Op)
	}
}

func TestDiffAddRemove(t *testing.T) {
	from := map[string]any{"a": 1.0}
	to := map[string]any{"b": 2.0}
	ops := Diff(from, to, "$")
	// should have remove /a and add /b
	if len(ops) != 2 {
		t.Errorf("ops = %d, want 2", len(ops))
	}
}
