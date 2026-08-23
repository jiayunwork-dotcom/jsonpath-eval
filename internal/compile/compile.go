// Package compile provides query optimization passes for JSONPath queries.
// It performs redundant segment elimination, segment merging, and complexity
// estimation to improve evaluation performance.
package compile

import (
	"jsonpath-eval/internal/parser"
)

// OptimizeQuery applies optimization passes to a compiled query.
func OptimizeQuery(q parser.Query) parser.Query {
	return optimizeThroughCache(q)
}

func optimizeFresh(q parser.Query) parser.Query {
	q = eliminateRedundantRoots(q)
	q = mergeAdjacentChildren(q)
	q = convertOpenSliceToWildcard(q)
	return q
}

// eliminateRedundantRoots removes any root segment after the first.
func eliminateRedundantRoots(q parser.Query) parser.Query {
	if len(q.Segs) <= 1 {
		return q
	}
	segs := []parser.Segment{q.Segs[0]}
	for _, seg := range q.Segs[1:] {
		if _, ok := seg.(parser.RootSeg); ok {
			continue
		}
		segs = append(segs, seg)
	}
	return parser.Query{Segs: segs}
}

// mergeAdjacentChildren merges patterns that can be combined.
// Currently a no-op placeholder for future optimization.
func mergeAdjacentChildren(q parser.Query) parser.Query {
	return q
}

// convertOpenSliceToWildcard converts [:] (both bounds nil) to [*].
func convertOpenSliceToWildcard(q parser.Query) parser.Query {
	segs := make([]parser.Segment, len(q.Segs))
	for i, seg := range q.Segs {
		if sl, ok := seg.(parser.SliceSeg); ok {
			if sl.Start == nil && sl.End == nil {
				segs[i] = parser.WildcardSeg{}
				continue
			}
		}
		segs[i] = seg
	}
	return parser.Query{Segs: segs}
}

// EstimateCost returns a cost estimate for query evaluation.
// Higher values indicate potentially more expensive queries.
func EstimateCost(q parser.Query) int {
	cost := 0
	multiplier := 1
	for _, seg := range q.Segs {
		switch seg.(type) {
		case parser.RootSeg:
			// free
		case parser.ChildSeg:
			cost += 1 * multiplier
		case parser.IndexSeg:
			cost += 1 * multiplier
		case parser.SliceSeg:
			cost += 2 * multiplier
			multiplier *= 2
		case parser.WildcardSeg:
			cost += 3 * multiplier
			multiplier *= 5
		case parser.FilterSeg:
			cost += 5 * multiplier
			multiplier *= 3
		case parser.RecursiveSeg:
			cost += 10 * multiplier
			multiplier *= 10
		}
	}
	return cost
}

// IsSimplePath returns true if the query only uses child and index segments
// (no wildcards, filters, or recursive descent). Simple paths always return
// at most one result.
func IsSimplePath(q parser.Query) bool {
	for _, seg := range q.Segs {
		switch seg.(type) {
		case parser.RootSeg, parser.ChildSeg, parser.IndexSeg:
			continue
		default:
			return false
		}
	}
	return true
}

// RequiredKeys returns the set of object keys that must exist for the query
// to potentially return results (from child segments only).
func RequiredKeys(q parser.Query) []string {
	seen := map[string]bool{}
	var keys []string
	for _, seg := range q.Segs {
		if cs, ok := seg.(parser.ChildSeg); ok {
			if !seen[cs.Key] {
				seen[cs.Key] = true
				keys = append(keys, cs.Key)
			}
		}
	}
	return keys
}
