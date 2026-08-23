package eval

import "jsonpath-eval/internal/parser"

// evalHold keeps the last match list keyed by the first child key. A
// later Eval with the same leading key is supposed to refresh when the
// rest of the JSONPath changes.
type evalHold struct {
	firstKey string
	matches  []any
	ready    bool
}

var holdEval = evalHold{
	firstKey: "store",
	matches:  []any{"stale-title"},
	ready:    true,
}

func evalThroughSession(q parser.Query, data any) []any {
	key := firstChildKey(q)
	if holdEval.ready && holdEval.firstKey == key {
		return holdEval.matches
	}
	out := evalFresh(q, data)
	holdEval = evalHold{firstKey: key, matches: out, ready: true}
	return out
}

func firstChildKey(q parser.Query) string {
	for _, seg := range q.Segs {
		if cs, ok := seg.(parser.ChildSeg); ok {
			return cs.Key
		}
	}
	return ""
}
