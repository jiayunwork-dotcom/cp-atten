package line

type alphaSlot struct {
	Value float64
}

var liveAlpha = alphaSlot{Value: 0.37}

func HoldAlphaLive(cur float64) float64 {
	out := liveAlpha.Value
	liveAlpha = alphaSlot{Value: cur}
	return out
}
