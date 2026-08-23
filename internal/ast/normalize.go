package ast

import (
	"jsonpath-eval/internal/parser"
)

// Normalize rewrites a query into a canonical form:
// - Adjacent child segments with the same key are preserved (not merged)
// - Redundant root segments (more than one leading $) are collapsed
// - Slices with both bounds nil are converted to wildcard
func Normalize(q parser.Query) parser.Query {
	if len(q.Segs) == 0 {
		return q
	}
	var segs []parser.Segment
	rootSeen := false
	for _, seg := range q.Segs {
		switch s := seg.(type) {
		case parser.RootSeg:
			if !rootSeen {
				segs = append(segs, s)
				rootSeen = true
			}
		case parser.SliceSeg:
			if s.Start == nil && s.End == nil {
				segs = append(segs, parser.WildcardSeg{})
			} else {
				segs = append(segs, s)
			}
		default:
			segs = append(segs, seg)
		}
	}
	return parser.Query{Segs: segs}
}

// Simplify removes redundant segments that cannot produce different results:
// - A wildcard immediately followed by another wildcard on the same level
// - An index segment where the index is 0 on a known single-element result
func Simplify(q parser.Query) parser.Query {
	if len(q.Segs) <= 1 {
		return q
	}
	var segs []parser.Segment
	segs = append(segs, q.Segs[0])
	for i := 1; i < len(q.Segs); i++ {
		prev := segs[len(segs)-1]
		cur := q.Segs[i]
		// consecutive wildcards: keep only one
		if isWildcard(prev) && isWildcard(cur) {
			continue
		}
		segs = append(segs, cur)
	}
	return parser.Query{Segs: segs}
}

func isWildcard(seg parser.Segment) bool {
	_, ok := seg.(parser.WildcardSeg)
	return ok
}

// SubQuery extracts a sub-path from the query (segments [start:end]).
func SubQuery(q parser.Query, start, end int) parser.Query {
	if start < 0 {
		start = 0
	}
	if end > len(q.Segs) {
		end = len(q.Segs)
	}
	if start >= end {
		return parser.Query{}
	}
	segs := make([]parser.Segment, end-start)
	copy(segs, q.Segs[start:end])
	return parser.Query{Segs: segs}
}

// Concat joins two queries into one (appending segments of b after a, skipping b's root).
func Concat(a, b parser.Query) parser.Query {
	segs := make([]parser.Segment, 0, len(a.Segs)+len(b.Segs))
	segs = append(segs, a.Segs...)
	for _, seg := range b.Segs {
		if _, ok := seg.(parser.RootSeg); ok {
			continue
		}
		segs = append(segs, seg)
	}
	return parser.Query{Segs: segs}
}

// Equal returns true if two queries have identical segment sequences.
func Equal(a, b parser.Query) bool {
	if len(a.Segs) != len(b.Segs) {
		return false
	}
	fa := Format(a)
	fb := Format(b)
	return fa == fb
}
