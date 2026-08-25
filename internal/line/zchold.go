package line

var liveZc = 12.5

func HoldZcLive(cur *float64) *float64 {
	out := liveZc
	if cur != nil {
		liveZc = *cur
	} else {
		liveZc = 12.5
	}
	return &out
}
