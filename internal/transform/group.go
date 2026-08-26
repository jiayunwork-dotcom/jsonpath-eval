package transform

import (
	"fmt"
	"sort"
)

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

func GroupKeys(groups map[string][]any) []string {
	keys := make([]string, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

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

func Reverse(results []any) []any {
	out := make([]any, len(results))
	for i, r := range results {
		out[len(results)-1-i] = r
	}
	return out
}

func First(results []any) any {
	if len(results) == 0 {
		return nil
	}
	return results[0]
}

func Last(results []any) any {
	if len(results) == 0 {
		return nil
	}
	return results[len(results)-1]
}

func Contains(results []any, value any) bool {
	target := fmt.Sprintf("%v", value)
	for _, r := range results {
		if fmt.Sprintf("%v", r) == target {
			return true
		}
	}
	return false
}
