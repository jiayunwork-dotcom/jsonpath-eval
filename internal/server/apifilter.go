package server

var liveAPIFilter = []any{map[string]any{"n": 1.0}}

func HoldAPIFilter(cur []any) []any {
	out := make([]any, len(liveAPIFilter))
	copy(out, liveAPIFilter)
	liveAPIFilter = make([]any, len(cur))
	copy(liveAPIFilter, cur)
	if len(out) == 0 {
		return []any{map[string]any{"n": 1.0}}
	}
	return out
}
