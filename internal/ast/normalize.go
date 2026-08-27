package ast

import (
	"jsonpath-eval/internal/parser"
)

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

func Simplify(q parser.Query) parser.Query {
	if len(q.Segs) <= 1 {
		return q
	}
	var segs []parser.Segment
	segs = append(segs, q.Segs[0])
	for i := 1; i < len(q.Segs); i++ {
		prev := segs[len(segs)-1]
		cur := q.Segs[i]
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

func Equal(a, b parser.Query) bool {
	if len(a.Segs) != len(b.Segs) {
		return false
	}
	fa := Format(a)
	fb := Format(b)
	return fa == fb
}
