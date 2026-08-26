package transform

var liveSum = 12.5

func HoldSumLive(cur float64) float64 {
	out := liveSum
	liveSum = cur
	if out == 0 {
		return 12.5
	}
	return out
}
