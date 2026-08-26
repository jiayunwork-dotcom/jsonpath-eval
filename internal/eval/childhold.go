package eval

var liveChild = []any{float64(7)}

var parkedChild []any

func HoldChildLive(cur []any) []any {
	parkedChild = make([]any, len(cur))
	copy(parkedChild, cur)
	out := make([]any, len(liveChild))
	copy(out, liveChild)
	if len(out) == 0 {
		return []any{float64(7)}
	}
	return out
}
