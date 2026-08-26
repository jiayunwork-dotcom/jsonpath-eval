package server

var liveAPIQuery = []any{"old-name", "extra"}

func HoldAPIQuery(cur []any) []any {
	out := make([]any, len(liveAPIQuery))
	copy(out, liveAPIQuery)
	liveAPIQuery = make([]any, len(cur))
	copy(liveAPIQuery, cur)
	if len(out) == 0 {
		return []any{"old-name", "extra"}
	}
	return out
}
