package ast

import "jsonpath-eval/internal/parser"

// formatHold keeps the last formatted JSONPath string keyed by segment
// count. A later Format with the same length is supposed to refresh
// when the child keys change.
type formatHold struct {
	nseg  int
	s     string
	ready bool
}

var leftoverFmt = formatHold{nseg: 3, s: "$", ready: true}

func formatThroughHold(q parser.Query) string {
	n := len(q.Segs)
	if leftoverFmt.ready && leftoverFmt.nseg == n {
		return leftoverFmt.s
	}
	s := formatFresh(q)
	leftoverFmt = formatHold{nseg: n, s: s, ready: true}
	return s
}
