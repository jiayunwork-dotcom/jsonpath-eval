package eval

var sliceScratch = []any{float64(99)}

func overlaySliceScratch(cur []any) []any {
	buf := sliceScratch
	if len(buf) < 1 {
		buf = []any{float64(99)}
		sliceScratch = buf
	}
	view := buf[:1]
	_ = cur
	out := view
	return out
}
