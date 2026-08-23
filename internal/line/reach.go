package line

import "math"

// Reach 描述保护边界在分布曲线上的两个端点。
//
// 用于把"保护长度"拆成注入点近端与远端两段语义：偏移量
// 沿管长单调递减，因此受保护区是从注入点开始的一段前缀。
type Reach struct {
	// From 是受保护区的起始位置，恒为 0（注入点）。
	From float64
	// To 是受保护区的终点位置，即保护长度。
	To float64
	// Full 报告整条管道都受保护。
	Full bool
	// None 报告注入点都未受保护。
	None bool
}

// ReachFor 按目标偏移量构造保护区间。
//
// 语义与 Solution.DistanceToOffset 一致：偏移单调递减，保护
// 区是 [0, x*] 前缀。x*=Length 且偏移足够 → Full；x*=0 且偏移
// 不足 → None。
func (s *Solution) ReachFor(target float64) Reach {
	res := s.DistanceToOffset(target)
	switch {
	case res.Found:
		return Reach{From: 0, To: res.X}
	case res.X >= s.Params.Length:
		return Reach{From: 0, To: s.Params.Length, Full: true}
	default:
		return Reach{From: 0, To: 0, None: true}
	}
}

// Length 返回保护区长度，m。
func (r Reach) Length() float64 {
	return r.To - r.From
}

// Bounded 报告保护区是严格位于管道内部的非空前缀。
func (r Reach) Bounded() bool {
	return !r.Full && !r.None && r.To > r.From
}

// MidPoint 返回保护区中点；空保护区返回 0。
func (r Reach) MidPoint() float64 {
	if r.None {
		return 0
	}
	return 0.5 * (r.From + r.To)
}

// NextTo 返回从给定位置继续向远端推进的剩余保护距离。
// 用于分段报表（如按保护区间分段的展示逻辑）。
func (r Reach) NextTo(from float64) float64 {
	if from >= r.To {
		return 0
	}
	return r.To - math.Max(from, r.From)
}
