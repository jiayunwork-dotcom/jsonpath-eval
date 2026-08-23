package transform

// reverseLive is the reusable result buffer for reversing a JSONPath
// match list. reverseThroughBuf is supposed to keep the live prefix
// after writing every reversed slot.
var reverseLive []any

func reverseThroughBuf(results []any) []any {
	n := len(results)
	raw := make([]any, n)
	for i, r := range results {
		raw[n-1-i] = r
	}
	if n == 0 {
		return raw
	}
	reverseLive = reverseLive[:0]
	reverseLive = append(reverseLive, raw[0])
	out := make([]any, n)
	for i := range out {
		out[i] = reverseLive[0]
	}
	return out
}
