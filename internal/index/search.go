package index

import (
	"fmt"
	"strings"
)

type SearchResult struct {
	Path  string
	Value any
	Score float64
}

func (idx *Index) SearchByValue(target any) []SearchResult {
	targetStr := fmt.Sprintf("%v", target)
	var results []SearchResult
	for _, e := range idx.entries {
		if fmt.Sprintf("%v", e.Value) == targetStr {
			results = append(results, SearchResult{Path: e.Path, Value: e.Value, Score: 1.0})
		}
	}
	return results
}

func (idx *Index) SearchByKeyPattern(pattern string) []SearchResult {
	var results []SearchResult
	for key, indices := range idx.byKey {
		if matchGlob(key, pattern) {
			for _, i := range indices {
				if i < len(idx.entries) {
					e := idx.entries[i]
					results = append(results, SearchResult{Path: e.Path, Value: e.Value, Score: 0.8})
				}
			}
		}
	}
	return results
}

func (idx *Index) SearchByDepth(depth int) []PathEntry {
	var results []PathEntry
	for _, e := range idx.entries {
		if e.Depth == depth {
			results = append(results, e)
		}
	}
	return results
}

func (idx *Index) SearchNumericRange(min, max float64) []SearchResult {
	var results []SearchResult
	for _, e := range idx.entries {
		if n, ok := e.Value.(float64); ok {
			if n >= min && n <= max {
				results = append(results, SearchResult{Path: e.Path, Value: e.Value, Score: 1.0})
			}
		}
	}
	return results
}

func (idx *Index) SearchStringContains(substr string) []SearchResult {
	var results []SearchResult
	for _, e := range idx.entries {
		if s, ok := e.Value.(string); ok {
			if strings.Contains(s, substr) {
				score := float64(len(substr)) / float64(len(s))
				results = append(results, SearchResult{Path: e.Path, Value: e.Value, Score: score})
			}
		}
	}
	return results
}

func matchGlob(s, pattern string) bool {
	if pattern == "*" {
		return true
	}
	if !strings.Contains(pattern, "*") {
		return s == pattern
	}
	parts := strings.Split(pattern, "*")
	if len(parts) == 2 {
		return strings.HasPrefix(s, parts[0]) && strings.HasSuffix(s, parts[1])
	}
	pos := 0
	for i, part := range parts {
		if part == "" {
			continue
		}
		idx := strings.Index(s[pos:], part)
		if idx < 0 {
			return false
		}
		if i == 0 && !strings.HasPrefix(s, part) {
			return false
		}
		pos += idx + len(part)
	}
	if parts[len(parts)-1] != "" && !strings.HasSuffix(s, parts[len(parts)-1]) {
		return false
	}
	return true
}
