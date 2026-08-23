package transform

import "testing"

func TestDistinct(t *testing.T) {
	in := []any{"a", "b", "a", "c", "b"}
	out := Distinct(in)
	if len(out) != 3 {
		t.Errorf("distinct = %d, want 3", len(out))
	}
}

func TestFlatten(t *testing.T) {
	in := []any{[]any{1.0, 2.0}, 3.0, []any{4.0}}
	out := Flatten(in)
	if len(out) != 4 {
		t.Errorf("flatten = %d, want 4", len(out))
	}
}

func TestProject(t *testing.T) {
	in := []any{
		map[string]any{"name": "Alice", "age": 30.0},
		map[string]any{"name": "Bob", "age": 25.0},
	}
	out := Project(in, "name")
	if len(out) != 2 || out[0] != "Alice" {
		t.Errorf("project = %v", out)
	}
}

func TestSortBy(t *testing.T) {
	in := []any{
		map[string]any{"score": 30.0},
		map[string]any{"score": 10.0},
		map[string]any{"score": 20.0},
	}
	out := SortBy(in, "score", false)
	first := out[0].(map[string]any)["score"].(float64)
	if first != 10 {
		t.Errorf("first = %f, want 10", first)
	}
}

func TestLimitAndSkip(t *testing.T) {
	in := []any{1.0, 2.0, 3.0, 4.0, 5.0}
	if len(Limit(in, 3)) != 3 {
		t.Error("limit failed")
	}
	if len(Skip(in, 2)) != 3 {
		t.Error("skip failed")
	}
}

func TestSumAndAvg(t *testing.T) {
	in := []any{10.0, 20.0, 30.0}
	if Sum(in) != 60 {
		t.Errorf("sum = %f", Sum(in))
	}
	if Avg(in) != 20 {
		t.Errorf("avg = %f", Avg(in))
	}
}

func TestGroupBy(t *testing.T) {
	in := []any{
		map[string]any{"type": "a", "val": 1.0},
		map[string]any{"type": "b", "val": 2.0},
		map[string]any{"type": "a", "val": 3.0},
	}
	groups := GroupBy(in, "type")
	if len(groups["a"]) != 2 {
		t.Errorf("group a = %d", len(groups["a"]))
	}
}

func TestReverse(t *testing.T) {
	in := []any{1.0, 2.0, 3.0}
	out := Reverse(in)
	if out[0] != 3.0 || out[2] != 1.0 {
		t.Errorf("reverse = %v", out)
	}
}
