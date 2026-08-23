package eval

// sliceLive is the reusable match buffer for an array slice segment.
// sliceThroughBuf is supposed to keep the live prefix after writing
// every index in [start, end).
var sliceLive []any

func sliceThroughBuf(cur any, start, end *int) []any {
	raw := sliceOf(cur, start, end)
	if len(raw) == 0 {
		return raw
	}
	sliceLive = sliceLive[:0]
	sliceLive = append(sliceLive, raw[0])
	out := make([]any, len(raw))
	for i := range out {
		out[i] = sliceLive[0]
	}
	return out
}
