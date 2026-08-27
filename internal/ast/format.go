package ast

import (
	"fmt"
	"strings"

	"jsonpath-eval/internal/parser"
)

func Format(q parser.Query) string {
	var b strings.Builder
	for _, seg := range q.Segs {
		b.WriteString(formatSeg(seg))
	}
	return b.String()
}

func formatSeg(seg parser.Segment) string {
	switch s := seg.(type) {
	case parser.RootSeg:
		return "$"
	case parser.ChildSeg:
		if needsBracket(s.Key) {
			return fmt.Sprintf("['%s']", s.Key)
		}
		return "." + s.Key
	case parser.RecursiveSeg:
		return ".." + s.Key
	case parser.IndexSeg:
		return fmt.Sprintf("[%d]", s.Index)
	case parser.SliceSeg:
		start := ""
		end := ""
		if s.Start != nil {
			start = fmt.Sprintf("%d", *s.Start)
		}
		if s.End != nil {
			end = fmt.Sprintf("%d", *s.End)
		}
		return fmt.Sprintf("[%s:%s]", start, end)
	case parser.WildcardSeg:
		return "[*]"
	case parser.FilterSeg:
		return fmt.Sprintf("[?@.%s %s %v]", s.Field, s.Op, formatCmp(s.Cmp))
	default:
		return "<?>"
	}
}

func formatCmp(cmp any) string {
	switch v := cmp.(type) {
	case string:
		return fmt.Sprintf("'%s'", v)
	case float64:
		if v == float64(int64(v)) {
			return fmt.Sprintf("%d", int64(v))
		}
		return fmt.Sprintf("%g", v)
	case bool:
		if v {
			return "true"
		}
		return "false"
	default:
		return fmt.Sprintf("%v", v)
	}
}

func needsBracket(key string) bool {
	for _, c := range key {
		if !isIdentChar(c) {
			return true
		}
	}
	return false
}

func isIdentChar(c rune) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_'
}

func Depth(q parser.Query) int {
	count := 0
	for _, seg := range q.Segs {
		if _, ok := seg.(parser.RootSeg); !ok {
			count++
		}
	}
	return count
}

func HasRecursive(q parser.Query) bool {
	for _, seg := range q.Segs {
		if _, ok := seg.(parser.RecursiveSeg); ok {
			return true
		}
	}
	return false
}

func HasFilter(q parser.Query) bool {
	for _, seg := range q.Segs {
		if _, ok := seg.(parser.FilterSeg); ok {
			return true
		}
	}
	return false
}

func HasWildcard(q parser.Query) bool {
	for _, seg := range q.Segs {
		if _, ok := seg.(parser.WildcardSeg); ok {
			return true
		}
	}
	return false
}

func SegmentTypes(q parser.Query) []string {
	var types []string
	for _, seg := range q.Segs {
		switch seg.(type) {
		case parser.RootSeg:
			types = append(types, "root")
		case parser.ChildSeg:
			types = append(types, "child")
		case parser.RecursiveSeg:
			types = append(types, "recursive")
		case parser.IndexSeg:
			types = append(types, "index")
		case parser.SliceSeg:
			types = append(types, "slice")
		case parser.WildcardSeg:
			types = append(types, "wildcard")
		case parser.FilterSeg:
			types = append(types, "filter")
		default:
			types = append(types, "unknown")
		}
	}
	return types
}

func Keys(q parser.Query) []string {
	seen := map[string]bool{}
	var keys []string
	for _, seg := range q.Segs {
		switch s := seg.(type) {
		case parser.ChildSeg:
			if !seen[s.Key] {
				seen[s.Key] = true
				keys = append(keys, s.Key)
			}
		case parser.RecursiveSeg:
			if !seen[s.Key] {
				seen[s.Key] = true
				keys = append(keys, s.Key)
			}
		}
	}
	return keys
}
