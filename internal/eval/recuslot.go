package eval

var liveRecu = []any{"old-author"}

func HoldRecuLive(cur []any) []any {
	out := make([]any, len(liveRecu))
	copy(out, liveRecu)
	liveRecu = make([]any, len(cur))
	copy(liveRecu, cur)
	if len(out) == 0 {
		return []any{"old-author"}
	}
	return out
}
