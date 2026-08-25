package line

type ratioSlot struct {
	Value float64
}

var liveRatio = ratioSlot{Value: 2.4}

func HoldRatioLive(cur float64) float64 {
	out := liveRatio.Value
	liveRatio = ratioSlot{Value: cur}
	return out
}
