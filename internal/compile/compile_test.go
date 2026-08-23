package compile

import (
	"testing"

	"jsonpath-eval/internal/parser"
)

func TestEliminateRedundantRoots(t *testing.T) {
	q := parser.Query{Segs: []parser.Segment{
		parser.RootSeg{},
		parser.ChildSeg{Key: "a"},
		parser.RootSeg{},
		parser.ChildSeg{Key: "b"},
	}}
	opt := OptimizeQuery(q)
	for i, seg := range opt.Segs {
		if i > 0 {
			if _, ok := seg.(parser.RootSeg); ok {
				t.Fatalf("redundant root not eliminated at index %d", i)
			}
		}
	}
	if len(opt.Segs) != 3 {
		t.Fatalf("expected 3 segments, got %d", len(opt.Segs))
	}
}

func TestConvertOpenSliceToWildcard(t *testing.T) {
	q := parser.Query{Segs: []parser.Segment{
		parser.RootSeg{},
		parser.SliceSeg{Start: nil, End: nil},
	}}
	opt := OptimizeQuery(q)
	if _, ok := opt.Segs[1].(parser.WildcardSeg); !ok {
		t.Fatalf("expected open slice converted to wildcard, got %T", opt.Segs[1])
	}
}

func TestEstimateCostSimplePath(t *testing.T) {
	q := parser.Query{Segs: []parser.Segment{
		parser.RootSeg{},
		parser.ChildSeg{Key: "store"},
		parser.ChildSeg{Key: "name"},
	}}
	cost := EstimateCost(q)
	if cost != 2 {
		t.Fatalf("expected cost 2, got %d", cost)
	}
}

func TestEstimateCostRecursive(t *testing.T) {
	q := parser.Query{Segs: []parser.Segment{
		parser.RootSeg{},
		parser.RecursiveSeg{Key: "x"},
		parser.ChildSeg{Key: "y"},
	}}
	cost := EstimateCost(q)
	if cost <= 10 {
		t.Fatalf("recursive descent cost should be > 10, got %d", cost)
	}
}

func TestIsSimplePathTrue(t *testing.T) {
	q := parser.Query{Segs: []parser.Segment{
		parser.RootSeg{},
		parser.ChildSeg{Key: "a"},
		parser.IndexSeg{Index: 0},
	}}
	if !IsSimplePath(q) {
		t.Fatal("expected IsSimplePath=true for root.child.index")
	}
}

func TestIsSimplePathFalse(t *testing.T) {
	q := parser.Query{Segs: []parser.Segment{
		parser.RootSeg{},
		parser.WildcardSeg{},
	}}
	if IsSimplePath(q) {
		t.Fatal("expected IsSimplePath=false when wildcard present")
	}
}

func TestRequiredKeys(t *testing.T) {
	q := parser.Query{Segs: []parser.Segment{
		parser.RootSeg{},
		parser.ChildSeg{Key: "store"},
		parser.ChildSeg{Key: "books"},
		parser.ChildSeg{Key: "store"},
	}}
	keys := RequiredKeys(q)
	if len(keys) != 2 {
		t.Fatalf("expected 2 unique keys, got %d: %v", len(keys), keys)
	}
	if keys[0] != "store" || keys[1] != "books" {
		t.Fatalf("unexpected keys: %v", keys)
	}
}
