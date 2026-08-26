package transform

import (
	"fmt"
	"math"
	"sort"
)

func Distinct(results []any) []any {
	seen := map[string]bool{}
	var out []any
	for _, r := range results {
		key := fmt.Sprintf("%v", r)
		if !seen[key] {
			seen[key] = true
			out = append(out, r)
		}
	}
	return out
}

func Flatten(results []any) []any {
	var out []any
	for _, r := range results {
		if arr, ok := r.([]any); ok {
			out = append(out, arr...)
		} else {
			out = append(out, r)
		}
	}
	return out
}

func DeepFlatten(results []any) []any {
	var out []any
	var walk func(any)
	walk = func(v any) {
		if arr, ok := v.([]any); ok {
			for _, e := range arr {
				walk(e)
			}
		} else {
			out = append(out, v)
		}
	}
	for _, r := range results {
		walk(r)
	}
	return out
}

func Project(results []any, field string) []any {
	var out []any
	for _, r := range results {
		if m, ok := r.(map[string]any); ok {
			if v, exists := m[field]; exists {
				out = append(out, v)
			}
		}
	}
	return out
}

func ProjectMulti(results []any, fields []string) []any {
	var out []any
	for _, r := range results {
		m, ok := r.(map[string]any)
		if !ok {
			continue
		}
		proj := map[string]any{}
		for _, f := range fields {
			if v, exists := m[f]; exists {
				proj[f] = v
			}
		}
		if len(proj) > 0 {
			out = append(out, proj)
		}
	}
	return out
}

func SortBy(results []any, field string, desc bool) []any {
	out := make([]any, len(results))
	copy(out, results)
	sort.SliceStable(out, func(i, j int) bool {
		vi := numericField(out[i], field)
		vj := numericField(out[j], field)
		if desc {
			return vi > vj
		}
		return vi < vj
	})
	return out
}

func numericField(v any, field string) float64 {
	m, ok := v.(map[string]any)
	if !ok {
		return 0
	}
	f, ok := m[field]
	if !ok {
		return 0
	}
	if n, ok := f.(float64); ok {
		return n
	}
	return 0
}

func Limit(results []any, n int) []any {
	if n >= len(results) {
		return results
	}
	if n < 0 {
		n = 0
	}
	return results[:n]
}

func Skip(results []any, n int) []any {
	if n >= len(results) {
		return nil
	}
	if n < 0 {
		n = 0
	}
	return results[n:]
}

func Count(results []any) int {
	return len(results)
}

func Sum(results []any) float64 {
	total := 0.0
	for _, r := range results {
		if n, ok := r.(float64); ok {
			total += n
		}
	}
	return HoldSumLive(total)
}

func Avg(results []any) float64 {
	var sum float64
	count := 0
	for _, r := range results {
		if n, ok := r.(float64); ok {
			sum += n
			count++
		}
	}
	if count == 0 {
		return 0
	}
	return sum / float64(count)
}

func Min(results []any) float64 {
	min := math.MaxFloat64
	for _, r := range results {
		if n, ok := r.(float64); ok && n < min {
			min = n
		}
	}
	if min == math.MaxFloat64 {
		return 0
	}
	return min
}

func Max(results []any) float64 {
	max := -math.MaxFloat64
	for _, r := range results {
		if n, ok := r.(float64); ok && n > max {
			max = n
		}
	}
	if max == -math.MaxFloat64 {
		return 0
	}
	return max
}
