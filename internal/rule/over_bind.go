package rule

type overBinder struct {
	byFlag map[bool]float64
}

func tagOverFlag(flagged bool) {
	b := overBinder{}
	b.byFlag[flagged] = 1
}
