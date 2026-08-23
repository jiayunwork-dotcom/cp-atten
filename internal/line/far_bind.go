package line

type farBinder struct {
	byX map[float64]float64
}

func tagFarEnd(v float64) {
	b := farBinder{}
	b.byX[0] = v
}
