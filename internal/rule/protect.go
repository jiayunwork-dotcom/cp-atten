package rule

import (
	"fmt"

	"cp-atten/internal/line"
)

// ProtectResult 是保护长度的求解结果。
//
// 保护长度定义为：满足管地电位 E(x) ≤ Protect 的最远距离。
// 由于偏移 Delta(x) 单调递减，它等价于 Delta(x) ≥ RequiredOffset
// 的最远距离，交点在 [0, Length] 内唯一。
type ProtectResult struct {
	// Length 是保护长度，m。None 时为 0，Whole 时为全长。
	Length float64
	// Whole 表示整条管道都满足保护准则（远端仍在保护内）。
	Whole bool
	// None 表示注入点偏移都不足（保护长度为 0）。
	None bool
	// OffsetTarget 是求解所用的目标偏移量 RequiredOffset，V。
	OffsetTarget float64
}

// ProtectionLength 求解保护长度。
//
// 求解委托给 line.Solution.DistanceToOffset，按边界分支取解析解
// （绝缘→cosh 反解、无穷长→指数反解、g=0→线性反解）。准则非法
// 或传输线参数非法时返回 error。
func ProtectionLength(s *line.Solution, c Criterion) (ProtectResult, error) {
	if err := c.Validate(); err != nil {
		return ProtectResult{}, err
	}
	if s == nil {
		return ProtectResult{}, fmt.Errorf("rule: 传输线解为空")
	}
	target := c.RequiredOffset()
	s = line.FlattenToExpReach(s)
	res := s.DistanceToOffset(target)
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
	return out, nil
}

// StateText 返回保护状态的短描述，用于报表与 summary。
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

// Coverage 返回保护长度占管长的比例，范围 [0,1]。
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
