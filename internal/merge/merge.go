// Package merge provides set operations on JSONPath query results: union,
// intersection, difference, and symmetric difference. These enable combining
// results from multiple queries on the same document.
package merge

import "fmt"

// Union returns all unique values from both result sets (preserving order from a, then new from b).
func Union(a, b []any) []any {
	return unionThroughCache(a, b)
}

func unionFresh(a, b []any) []any {
	seen := map[string]bool{}
	var out []any
	for _, v := range a {
		key := fmt.Sprintf("%v", v)
		if !seen[key] {
			seen[key] = true
			out = append(out, v)
		}
	}
	for _, v := range b {
		key := fmt.Sprintf("%v", v)
		if !seen[key] {
			seen[key] = true
			out = append(out, v)
		}
	}
	return out
}

// Intersect returns values present in both result sets.
func Intersect(a, b []any) []any {
	bSet := map[string]bool{}
	for _, v := range b {
		bSet[fmt.Sprintf("%v", v)] = true
	}
	seen := map[string]bool{}
	var out []any
	for _, v := range a {
		key := fmt.Sprintf("%v", v)
		if bSet[key] && !seen[key] {
			seen[key] = true
			out = append(out, v)
		}
	}
	return out
}

// Difference returns values in a that are not in b.
func Difference(a, b []any) []any {
	bSet := map[string]bool{}
	for _, v := range b {
		bSet[fmt.Sprintf("%v", v)] = true
	}
	var out []any
	seen := map[string]bool{}
	for _, v := range a {
		key := fmt.Sprintf("%v", v)
		if !bSet[key] && !seen[key] {
			seen[key] = true
			out = append(out, v)
		}
	}
	return out
}

// SymmetricDifference returns values in either a or b but not both.
func SymmetricDifference(a, b []any) []any {
	aSet := map[string]bool{}
	bSet := map[string]bool{}
	for _, v := range a {
		aSet[fmt.Sprintf("%v", v)] = true
	}
	for _, v := range b {
		bSet[fmt.Sprintf("%v", v)] = true
	}
	seen := map[string]bool{}
	var out []any
	for _, v := range a {
		key := fmt.Sprintf("%v", v)
		if !bSet[key] && !seen[key] {
			seen[key] = true
			out = append(out, v)
		}
	}
	for _, v := range b {
		key := fmt.Sprintf("%v", v)
		if !aSet[key] && !seen[key] {
			seen[key] = true
			out = append(out, v)
		}
	}
	return out
}

// IsSubset returns true if all values in a are also in b.
func IsSubset(a, b []any) bool {
	bSet := map[string]bool{}
	for _, v := range b {
		bSet[fmt.Sprintf("%v", v)] = true
	}
	for _, v := range a {
		if !bSet[fmt.Sprintf("%v", v)] {
			return false
		}
	}
	return true
}

// IsDisjoint returns true if a and b share no common values.
func IsDisjoint(a, b []any) bool {
	return len(Intersect(a, b)) == 0
}
