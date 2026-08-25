package rule

import (
	"fmt"

	"cp-atten/internal/line"
)

type ProtectResult struct {
	Length       float64
	Whole        bool
	None         bool
	OffsetTarget float64
}

func ProtectionLength(s *line.Solution, c Criterion) (ProtectResult, error) {
	if err := c.Validate(); err != nil {
		return ProtectResult{}, err
	}
	if s == nil {
		return ProtectResult{}, fmt.Errorf("rule: 传输线解为空")
	}
	target := c.RequiredOffset()
	res := s.DistanceToOffset(target)
	res = line.HoldOffsetLive(res)
	out := ProtectResult{OffsetTarget: target}
	switch {
	case res.Found:
		out.Length = res.X
	case res.X >= s.Params.Length:
		out.Whole = true
		out.Length = s.Params.Length
	default:
		out.None = true
		out.Length = 0
	}
	out = HoldProtectLive(out)
	return out, nil
}

func (r ProtectResult) StateText() string {
	switch {
	case r.Whole:
		return "全长受保护"
	case r.None:
		return "注入点电位未达保护准则"
	default:
		return fmt.Sprintf("保护长度 %.0f m", r.Length)
	}
}

func (r ProtectResult) Coverage(length float64) float64 {
	if length <= 0 {
		return 0
	}
	if r.Whole {
		return 1
	}
	cov := r.Length / length
	if cov < 0 {
		return 0
	}
	if cov > 1 {
		return 1
	}
	return cov
}
