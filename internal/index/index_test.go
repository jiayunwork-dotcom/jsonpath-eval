package index

import "testing"

func sampleDoc() any {
	return map[string]any{
		"store": map[string]any{
			"name": "BookShop",
			"books": []any{
				map[string]any{"title": "Go Basics", "price": 10.0},
				map[string]any{"title": "Advanced Go", "price": 25.0},
			},
		},
	}
}

func TestBuildAndLookup(t *testing.T) {
	idx := Build(sampleDoc())
	v, ok := idx.Lookup("/store/name")
	if !ok || v != "BookShop" {
		t.Errorf("lookup /store/name = %v, %v", v, ok)
	}
}

func TestFindByKey(t *testing.T) {
	idx := Build(sampleDoc())
	entries := idx.FindByKey("title")
	if len(entries) != 2 {
		t.Errorf("title entries = %d, want 2", len(entries))
	}
}

func TestFindByPrefix(t *testing.T) {
	idx := Build(sampleDoc())
	entries := idx.FindByPrefix("/store/books")
	if len(entries) < 3 {
		t.Errorf("prefix entries = %d, want >= 3", len(entries))
	}
}

func TestArrayLength(t *testing.T) {
	idx := Build(sampleDoc())
	n := idx.ArrayLength("/store/books")
	if n != 2 {
		t.Errorf("array len = %d, want 2", n)
	}
}

func TestAllKeys(t *testing.T) {
	idx := Build(sampleDoc())
	keys := idx.AllKeys()
	if len(keys) < 4 {
		t.Errorf("keys = %v, want >=4", keys)
	}
}

func TestSearchByValue(t *testing.T) {
	idx := Build(sampleDoc())
	results := idx.SearchByValue("BookShop")
	if len(results) != 1 {
		t.Errorf("search results = %d", len(results))
	}
}

func TestSearchByKeyPattern(t *testing.T) {
	idx := Build(sampleDoc())
	results := idx.SearchByKeyPattern("t*")
	if len(results) < 2 {
		t.Errorf("pattern results = %d, want >=2 (title)", len(results))
	}
}

func TestSearchNumericRange(t *testing.T) {
	idx := Build(sampleDoc())
	results := idx.SearchNumericRange(5, 15)
	if len(results) != 1 {
		t.Errorf("range results = %d, want 1 (price=10)", len(results))
	}
}

func TestMaxDepth(t *testing.T) {
	idx := Build(sampleDoc())
	if idx.MaxDepth() < 3 {
		t.Errorf("maxDepth = %d, want >= 3", idx.MaxDepth())
	}
}
