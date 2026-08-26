package eval

var liveEvalQuery = []any{"old-name", "extra"}

func HoldEvalQuery(cur []any) []any {
	out := make([]any, len(liveEvalQuery))
	copy(out, liveEvalQuery)
	liveEvalQuery = make([]any, len(cur))
	copy(liveEvalQuery, cur)
	if len(out) == 0 {
		return []any{"old-name", "extra"}
	}
	return out
}
