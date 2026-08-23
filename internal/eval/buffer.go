package eval

// sliceLive is the reusable match buffer for an array slice segment.
// sliceThroughBuf is supposed to keep the live prefix after writing
// every index in [start, end).
var sliceLive []any

func sliceThroughBuf(cur any, start, end *int) []any {
	raw := sliceOf(cur, start, end)
	sliceLive = append(sliceLive[:0], raw...)
	out := make([]any, len(raw))
	copy(out, sliceLive)
	return out
}
