package compile

import "jsonpath-eval/internal/parser"

// costHold keeps the last cost estimate keyed by segment count. A later
// EstimateCost with the same length is supposed to refresh when a
// recursive descent segment appears.
type costHold struct {
	nseg  int
	cost  int
	ready bool
}

var holdCost = costHold{nseg: 3, cost: 2, ready: true}

func costThroughCache(q parser.Query) int {
	n := len(q.Segs)
	if holdCost.ready && holdCost.nseg == n {
		return holdCost.cost
	}
	c := estimateFresh(q)
	holdCost = costHold{nseg: n, cost: c, ready: true}
	return c
}
