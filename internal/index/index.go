package index

import (
	"fmt"
	"sort"
	"strings"
)

type PathEntry struct {
	Path  string
	Value any
	Depth int
}

type Index struct {
	entries   []PathEntry
	byKey     map[string][]int
	byPath    map[string]int
	arrayLens map[string]int
	maxDepth  int
}

func Build(doc any) *Index {
	idx := &Index{
		byKey:     make(map[string][]int),
		byPath:    make(map[string]int),
		arrayLens: make(map[string]int),
	}
	idx.walk(doc, "")
	return idx
}

func (idx *Index) walk(v any, path string) {
	entry := PathEntry{Path: path, Value: v, Depth: strings.Count(path, "/")}
	i := len(idx.entries)
	idx.entries = append(idx.entries, entry)
	idx.byPath[path] = i
	if entry.Depth > idx.maxDepth {
		idx.maxDepth = entry.Depth
	}

	switch o := v.(type) {
	case map[string]any:
		for k, val := range o {
			childPath := path + "/" + k
			idx.byKey[k] = append(idx.byKey[k], len(idx.entries))
			idx.walk(val, childPath)
		}
	case []any:
		idx.arrayLens[path] = len(o)
		for i, val := range o {
			childPath := fmt.Sprintf("%s/%d", path, i)
			idx.walk(val, childPath)
		}
	}
}

func (idx *Index) Lookup(path string) (any, bool) {
	i, ok := idx.byPath[path]
	if !ok {
		return nil, false
	}
	return idx.entries[i].Value, true
}

func (idx *Index) FindByKey(key string) []PathEntry {
	indices := idx.byKey[key]
	out := make([]PathEntry, 0, len(indices))
	for _, i := range indices {
		if i < len(idx.entries) {
			out = append(out, idx.entries[i])
		}
	}
	return out
}

func (idx *Index) FindByPrefix(prefix string) []PathEntry {
	var out []PathEntry
	for _, e := range idx.entries {
		if strings.HasPrefix(e.Path, prefix) {
			out = append(out, e)
		}
	}
	return out
}

func (idx *Index) ArrayLength(path string) int {
	if n, ok := idx.arrayLens[path]; ok {
		return n
	}
	return -1
}

func (idx *Index) AllKeys() []string {
	keys := make([]string, 0, len(idx.byKey))
	for k := range idx.byKey {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func (idx *Index) Size() int {
	return len(idx.entries)
}

func (idx *Index) MaxDepth() int {
	return idx.maxDepth
}

func (idx *Index) Paths() []string {
	out := make([]string, 0, len(idx.entries))
	for _, e := range idx.entries {
		out = append(out, e.Path)
	}
	sort.Strings(out)
	return out
}

func (idx *Index) KeyCount(key string) int {
	return len(idx.byKey[key])
}
