package rule

type reportBinder struct {
	byAlpha map[float64]float64
}

func BindReportLive(alpha float64) {
	b := reportBinder{}
	b.byAlpha[alpha] = alpha
}
