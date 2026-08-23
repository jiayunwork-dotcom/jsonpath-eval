package transform

import (
	"fmt"
	"sort"
)

// GroupBy groups results (objects) by the value of a given field.
// Returns a map from field value (as string) to the group of objects.
func GroupBy(results []any, field string) map[string][]any {
	groups := map[string][]any{}
	for _, r := range results {
		m, ok := r.(map[string]any)
		if !ok {
			continue
		}
		v, ok := m[field]
		if !ok {
			groups[""] = append(groups[""], r)
			continue
		}
		key := fmt.Sprintf("%v", v)
		groups[key] = append(groups[key], r)
	}
	return groups
}

// GroupKeys returns the sorted keys from a GroupBy result.
func GroupKeys(groups map[string][]any) []string {
	keys := make([]string, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Partition splits results into two sets: those matching a predicate and those not.
func Partition(results []any, field string, op string, cmp float64) (match []any, noMatch []any) {
	for _, r := range results {
		m, ok := r.(map[string]any)
		if !ok {
			noMatch = append(noMatch, r)
			continue
		}
		v, ok := m[field]
		if !ok {
			noMatch = append(noMatch, r)
			continue
		}
		n, ok := v.(float64)
		if !ok {
			noMatch = append(noMatch, r)
			continue
		}
		matched := false
		switch op {
		case "==":
			matched = n == cmp
		case "!=":
			matched = n != cmp
		case "<":
			matched = n < cmp
		case ">":
			matched = n > cmp
		case "<=":
			matched = n <= cmp
		case ">=":
			matched = n >= cmp
		}
		if matched {
			match = append(match, r)
		} else {
			noMatch = append(noMatch, r)
		}
	}
	return
}

// Zip combines two result arrays into pairs: [[a1,b1], [a2,b2], ...]
func Zip(a, b []any) []any {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	out := make([]any, n)
	for i := 0; i < n; i++ {
		out[i] = []any{a[i], b[i]}
	}
	return out
}

// Reverse returns the results in reverse order.
func Reverse(results []any) []any {
	out := make([]any, len(results))
	for i, r := range results {
		out[len(results)-1-i] = r
	}
	return out
}

// First returns the first result or nil.
func First(results []any) any {
	if len(results) == 0 {
		return nil
	}
	return results[0]
}

// Last returns the last result or nil.
func Last(results []any) any {
	if len(results) == 0 {
		return nil
	}
	return results[len(results)-1]
}

// Contains checks if any result equals the given value (by fmt.Sprintf comparison).
func Contains(results []any, value any) bool {
	target := fmt.Sprintf("%v", value)
	for _, r := range results {
		if fmt.Sprintf("%v", r) == target {
			return true
		}
	}
	return false
}
