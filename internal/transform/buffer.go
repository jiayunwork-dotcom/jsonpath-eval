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
	reverseLive = append(reverseLive[:0], raw...)
	out := make([]any, n)
	copy(out, reverseLive)
	return out
}
