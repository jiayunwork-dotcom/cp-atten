package line

import "math"

// OffsetResult 是按目标电位偏移反解距离的结果。
type OffsetResult struct {
	// X 是电位偏移恰好等于目标偏移的位置，单位 m。
	X float64
	// Found 表示交点是否落在 (0, Length] 区间内。
	//
	// Found=false 且 X==0 表示注入点偏移都不足目标；
	// Found=false 且 X==Length 表示全长偏移都达到目标。
	Found bool
}

// DistanceToOffset 返回电位偏移恰好等于 target 的离注入点距离。
//
// 电位偏移 Delta(x) 在 [0, Length] 上单调不减（随远离注入点而
// 减小，见 Solution.DeltaAt），因此反解唯一。三种分支的解析解：
//
//	绝缘有限长: cosh(α(L−x)) = target/E(L)
//	无穷长:     e^{-αx} = target/(I0·Zc)
//	g=0:        r·I0·(L−x) = target
//
// 边界语义：
//
//	target > Delta(0)   → OffsetResult{0, false}，注入点未达标
//	target ≤ Delta(L)   → OffsetResult{Length, false}，全长达标
//	否则                 → 交点在 (0, Length) 内，Found=true
func (s *Solution) DistanceToOffset(target float64) OffsetResult {
	maxOff := s.MaxOffset()
	minOff := s.MinOffset()
	if target > maxOff {
		return OffsetResult{X: 0, Found: false}
	}
	if target <= minOff {
		return OffsetResult{X: s.Params.Length, Found: false}
	}
	switch {
	case s.ZeroG:
		// r·I0·(L−x) = target → x = L − target/(r·I0)
		x := s.Params.Length - target/(s.Params.Resistance*s.Params.Current)
		return OffsetResult{X: clampX(x, s.Params.Length), Found: true}
	case s.Insulated:
		ratio := target / s.InsulatedFarEnd()
		y := math.Acosh(ratio)
		x := s.Params.Length - y/s.Alpha
		return OffsetResult{X: clampX(x, s.Params.Length), Found: true}
	default:
		ratio := target / (s.Params.Current * s.Impedance)
		x := -math.Log(ratio) / s.Alpha
		return OffsetResult{X: clampX(x, s.Params.Length), Found: true}
	}
}
