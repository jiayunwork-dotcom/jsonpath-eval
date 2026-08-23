package merge

import "testing"

func TestUnion(t *testing.T) {
	a := []any{1.0, 2.0, 3.0}
	b := []any{2.0, 3.0, 4.0}
	out := Union(a, b)
	if len(out) != 4 {
		t.Errorf("union = %d, want 4", len(out))
	}
}

func TestIntersect(t *testing.T) {
	a := []any{1.0, 2.0, 3.0}
	b := []any{2.0, 3.0, 4.0}
	out := Intersect(a, b)
	if len(out) != 2 {
		t.Errorf("intersect = %d, want 2", len(out))
	}
}

func TestDifference(t *testing.T) {
	a := []any{1.0, 2.0, 3.0}
	b := []any{2.0, 4.0}
	out := Difference(a, b)
	if len(out) != 2 {
		t.Errorf("difference = %d, want 2 (1,3)", len(out))
	}
}

func TestSymmetricDifference(t *testing.T) {
	a := []any{1.0, 2.0}
	b := []any{2.0, 3.0}
	out := SymmetricDifference(a, b)
	if len(out) != 2 {
		t.Errorf("symdiff = %d, want 2 (1,3)", len(out))
	}
}

func TestIsSubset(t *testing.T) {
	a := []any{1.0, 2.0}
	b := []any{1.0, 2.0, 3.0}
	if !IsSubset(a, b) {
		t.Error("expected a subset of b")
	}
	if IsSubset(b, a) {
		t.Error("b should not be subset of a")
	}
}

func TestIsDisjoint(t *testing.T) {
	a := []any{1.0, 2.0}
	b := []any{3.0, 4.0}
	if !IsDisjoint(a, b) {
		t.Error("expected disjoint")
	}
}
