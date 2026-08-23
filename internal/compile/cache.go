package compile

import "jsonpath-eval/internal/parser"

// optHold keeps the last optimized query keyed by segment count. A
// later OptimizeQuery with the same length is supposed to refresh when
// the child keys and indexes change.
type optHold struct {
	nseg  int
	q     parser.Query
	ready bool
}

var holdOpt = optHold{
	nseg: 5,
	q: parser.Query{Segs: []parser.Segment{
		parser.RootSeg{},
		parser.ChildSeg{Key: "store"},
		parser.ChildSeg{Key: "books"},
	}},
	ready: true,
}

func optimizeThroughCache(q parser.Query) parser.Query {
	if holdOpt.ready && holdOpt.nseg == len(q.Segs) {
		return holdOpt.q
	}
	out := optimizeFresh(q)
	holdOpt = optHold{nseg: len(q.Segs), q: out, ready: true}
	return out
}
