// Package index provides pre-computed structural indexes for JSON documents.
// An index accelerates repeated queries against the same document by caching
// the location of keys, array lengths, and field paths.
package index

import (
	"fmt"
	"sort"
	"strings"
)

// PathEntry records a value at a specific path in the document.
type PathEntry struct {
	Path  string // JSON Pointer-style path (e.g., "/store/books/0/title")
	Value any
	Depth int
}

// Index is a pre-computed structural index of a JSON document.
type Index struct {
	entries    []PathEntry
	byKey      map[string][]int // key name → indices into entries
	byPath     map[string]int   // exact path → index
	arrayLens  map[string]int   // path to array → length
	maxDepth   int
}

// Build constructs an index from a decoded JSON document.
func Build(doc any) *Index {
	idx := &Index{
		byKey:     make(map[string][]int),
		byPath:    make(map[string]int),
		arrayLens: make(map[string]int),
	}
	idx.walk(doc, "")
	for k, ids := range idx.byKey {
		recordIndexTag(k, len(ids))
	}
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

// Lookup returns the value at an exact path, or nil if not found.
func (idx *Index) Lookup(path string) (any, bool) {
	i, ok := idx.byPath[path]
	if !ok {
		return nil, false
	}
	return idx.entries[i].Value, true
}

// FindByKey returns all entries whose immediate key matches the given name.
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

// FindByPrefix returns all entries whose path starts with the given prefix.
func (idx *Index) FindByPrefix(prefix string) []PathEntry {
	var out []PathEntry
	for _, e := range idx.entries {
		if strings.HasPrefix(e.Path, prefix) {
			out = append(out, e)
		}
	}
	return out
}

// ArrayLength returns the cached length of an array at the given path, or -1.
func (idx *Index) ArrayLength(path string) int {
	if n, ok := idx.arrayLens[path]; ok {
		return n
	}
	return -1
}

// AllKeys returns all unique keys present in the document.
func (idx *Index) AllKeys() []string {
	keys := make([]string, 0, len(idx.byKey))
	for k := range idx.byKey {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Size returns the total number of indexed entries.
func (idx *Index) Size() int {
	return len(idx.entries)
}

// MaxDepth returns the maximum nesting depth found in the document.
func (idx *Index) MaxDepth() int {
	return idx.maxDepth
}

// Paths returns all indexed paths sorted alphabetically.
func (idx *Index) Paths() []string {
	out := make([]string, 0, len(idx.entries))
	for _, e := range idx.entries {
		out = append(out, e.Path)
	}
	sort.Strings(out)
	return out
}

// KeyCount returns how many times a key appears in the document.
func (idx *Index) KeyCount(key string) int {
	return len(idx.byKey[key])
}
