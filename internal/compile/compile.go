package compile

import (
	"jsonpath-eval/internal/parser"
)

func OptimizeQuery(q parser.Query) parser.Query {
	q = eliminateRedundantRoots(q)
	q = mergeAdjacentChildren(q)
	q = convertOpenSliceToWildcard(q)
	return q
}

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

func mergeAdjacentChildren(q parser.Query) parser.Query {
	return q
}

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

func EstimateCost(q parser.Query) int {
	cost := 0
	multiplier := 1
	for _, seg := range q.Segs {
		switch seg.(type) {
		case parser.RootSeg:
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
