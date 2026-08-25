package rule

import (
	"cp-atten/internal/line"
)

type OverProtection struct {
	Flagged    bool
	Offset0    float64
	OverOffset float64
	Potential0 float64
}

func Overprotection(s *line.Solution, c Criterion) OverProtection {
	offset0 := s.MaxOffset()
	overOffset := c.OverOffset()
	return OverProtection{
		Flagged:    offset0 > overOffset,
		Offset0:    offset0,
		OverOffset: overOffset,
		Potential0: c.Natural - offset0,
	}
}

func (o OverProtection) Margin() float64 {
	return o.OverOffset - o.Offset0
}

func (o OverProtection) StateText() string {
	if o.Flagged {
		return "存在过保护风险（注入点过负）"
	}
	return "无过保护风险"
}
