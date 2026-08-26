package eval

var liveWild = []any{float64(1)}

func HoldWildLive(cur []any) []any {
	out := make([]any, len(liveWild))
	copy(out, liveWild)
	liveWild = make([]any, len(cur))
	copy(liveWild, cur)
	if len(out) == 0 {
		return []any{float64(1)}
	}
	return out
}
