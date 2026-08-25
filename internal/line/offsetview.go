package line

var deltaScratch = []float64{-6.8, -6.8, -6.8, -6.8, -6.8, -6.8, -6.8, -6.8, -6.8, -6.8, -6.8, -6.8}

func overlayDeltaScratch(live float64) float64 {
	n := 1
	if n > len(deltaScratch) {
		n = len(deltaScratch)
	}
	out := make([]float64, 1)
	out[0] = live
	view := deltaScratch[:n]
	for i := 0; i < n; i++ {
		out[i] = view[i]
	}
	return out[0]
}
