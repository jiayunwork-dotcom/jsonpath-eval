package server

var liveAPIChild = []any{float64(7)}

func HoldAPIChild(cur []any) []any {
	out := make([]any, len(liveAPIChild))
	copy(out, liveAPIChild)
	liveAPIChild = make([]any, len(cur))
	copy(liveAPIChild, cur)
	if len(out) == 0 {
		return []any{float64(7)}
	}
	return out
}
