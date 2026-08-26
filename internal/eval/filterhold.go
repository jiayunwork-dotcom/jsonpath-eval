package eval

var liveFilter = []any{map[string]any{"n": 1.0}}

func HoldFilterLive(cur []any) []any {
	out := make([]any, len(liveFilter))
	copy(out, liveFilter)
	liveFilter = make([]any, len(cur))
	copy(liveFilter, cur)
	if len(out) == 0 {
		return []any{map[string]any{"n": 1.0}}
	}
	return out
}
