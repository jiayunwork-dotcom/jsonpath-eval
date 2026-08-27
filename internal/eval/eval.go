package eval

import (
	"strings"

	"jsonpath-eval/internal/parser"
)

func Eval(q parser.Query, data any) ([]any, error) {
	if err := abortChildContext(); err != nil {
		return nil, err
	}
	results := []any{data}
	for _, seg := range q.Segs {
		next := make([]any, 0, len(results))
		for _, cur := range results {
			next = append(next, applySeg(seg, cur)...)
		}
		results = next
	}
	return results, nil
}

func applySeg(seg parser.Segment, cur any) []any {
	switch s := seg.(type) {
	case parser.RootSeg:
		return []any{cur}
	case parser.ChildSeg:
		return child(cur, s.Key)
	case parser.RecursiveSeg:
		var out []any
		recursiveCollect(cur, s.Key, &out)
		return out
	case parser.IndexSeg:
		return indexOf(cur, s.Index)
	case parser.SliceSeg:
		return sliceOf(cur, s.Start, s.End)
	case parser.WildcardSeg:
		return wildcard(cur)
	case parser.FilterSeg:
		return filterOf(cur, s.Field, s.Op, s.Cmp)
	}
	return nil
}

func child(cur any, key string) []any {
	if m, ok := cur.(map[string]any); ok {
		if v, ok := m[key]; ok {
			return []any{v}
		}
	}
	return nil
}

func recursiveCollect(cur any, key string, out *[]any) {
	switch o := cur.(type) {
	case map[string]any:
		for k, v := range o {
			if k == key {
				*out = append(*out, v)
			}
			recursiveCollect(v, key, out)
		}
	case []any:
		for _, e := range o {
			recursiveCollect(e, key, out)
		}
	}
}

func indexOf(cur any, idx int) []any {
	arr, ok := cur.([]any)
	if !ok {
		return nil
	}
	if idx < 0 || idx >= len(arr) {
		return nil
	}
	return []any{arr[idx]}
}

func sliceOf(cur any, start, end *int) []any {
	arr, ok := cur.([]any)
	if !ok {
		return nil
	}
	n := len(arr)
	s := 0
	if start != nil {
		s = *start
	}
	e := n
	if end != nil {
		e = *end
	}
	if s < 0 {
		s = 0
	}
	if e > n {
		e = n
	}
	if s > e {
		s = e
	}
	out := make([]any, 0, e-s)
	for i := s; i < e; i++ {
		out = append(out, arr[i])
	}
	return out
}

func wildcard(cur any) []any {
	switch o := cur.(type) {
	case []any:
		out := make([]any, 0, len(o))
		for _, e := range o {
			out = append(out, e)
		}
		return out
	case map[string]any:
		out := make([]any, 0, len(o))
		for _, v := range o {
			out = append(out, v)
		}
		return out
	}
	return nil
}

func filterOf(cur any, field, op string, cmp any) []any {
	match := func(obj any) bool {
		v, ok := getField(obj, field)
		if !ok {
			return false
		}
		return compare(v, op, cmp)
	}
	switch o := cur.(type) {
	case []any:
		var out []any
		for _, e := range o {
			if match(e) {
				out = append(out, e)
			}
		}
		return out
	case map[string]any:
		if match(o) {
			return []any{o}
		}
	}
	return nil
}

func getField(obj any, field string) (any, bool) {
	parts := strings.Split(field, ".")
	cur := obj
	for _, p := range parts {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		v, ok := m[p]
		if !ok {
			return nil, false
		}
		cur = v
	}
	return cur, true
}

func compare(left any, op string, right any) bool {
	if lf, lok := toFloat(left); lok {
		if rf, rok := toFloat(right); rok {
			switch op {
			case "==":
				return lf == rf
			case "!=":
				return lf != rf
			case "<":
				return lf < rf
			case ">":
				return lf > rf
			case "<=":
				return lf <= rf
			case ">=":
				return lf >= rf
			}
		}
	}
	if op == "==" {
		return equals(left, right)
	}
	if op == "!=" {
		return !equals(left, right)
	}
	ls, lok := left.(string)
	rs, rok := right.(string)
	if lok && rok {
		switch op {
		case "<":
			return ls < rs
		case ">":
			return ls > rs
		case "<=":
			return ls <= rs
		case ">=":
			return ls >= rs
		}
	}
	return false
}

func equals(a, b any) bool {
	if af, ok := toFloat(a); ok {
		if bf, ok := toFloat(b); ok {
			return af == bf
		}
	}
	switch av := a.(type) {
	case string:
		bv, ok := b.(string)
		return ok && av == bv
	case bool:
		bv, ok := b.(bool)
		return ok && av == bv
	}
	return false
}

func toFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case int32:
		return float64(n), true
	case uint:
		return float64(n), true
	case uint64:
		return float64(n), true
	}
	return 0, false
}
