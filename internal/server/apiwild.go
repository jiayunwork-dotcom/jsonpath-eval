package server

var liveAPIWild = []any{float64(1)}

func HoldAPIWild(cur []any) []any {
	out := make([]any, len(liveAPIWild))
	copy(out, liveAPIWild)
	liveAPIWild = make([]any, len(cur))
	copy(liveAPIWild, cur)
	if len(out) == 0 {
		return []any{float64(1)}
	}
	return out
}
