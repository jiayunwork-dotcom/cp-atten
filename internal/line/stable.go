package line

import (
	"fmt"
	"math"
)

// Stability 描述双曲解在给定 αL 数值下的计算状态。
//
// 双曲函数在自变量很大（αL>~20）时 sinh、cosh 趋于 e^{x}/2，
// 接近浮点上限（math.MaxFloat64 ≈ 1.8e308，对应自变量 ~709）时
// 会溢出为 +Inf。Stability 在求值前给出提示，避免报表出现
// 静默的 Inf 数值。
type Stability struct {
	// AlphaL 是衰减常数与管长的乘积 αL，无量纲。
	AlphaL float64
	// Overflow 报告双曲解是否存在溢出风险。
	Overflow bool
	// Note 是人类可读的说明文案。
	Note string
}

// StabilityOf 计算当前解的 αL 与数值状态。
//
// 判定标准：
//
//	αL < 0.01  说明衰减极慢，整管电位几乎均匀，保护长度
//	           通常落在"全长或零"两个极端；
//	αL > 20    双曲解进入指数主导区，精度仍可靠；
//	αL > 700   可能溢出，报表应提示改用更短管长或更小电流。
func (s *Solution) StabilityOf() Stability {
	aL := s.Alpha * s.Params.Length
	if s.ZeroG {
		return Stability{AlphaL: 0, Overflow: false, Note: "g=0 理想绝缘，使用线性特判，无双曲运算"}
	}
	if aL > 700 {
		return Stability{
			AlphaL:   aL,
			Overflow: true,
			Note:     fmt.Sprintf("αL=%.3g 过大，sinh/cosh 可能溢出，请缩短管长或降低电流", aL),
		}
	}
	if aL > 20 {
		return Stability{
			AlphaL:   aL,
			Overflow: false,
			Note:     fmt.Sprintf("αL=%.4g，双曲解进入指数主导区，远端电位极小", aL),
		}
	}
	if aL < 0.01 {
		return Stability{
			AlphaL:   aL,
			Overflow: false,
			Note:     fmt.Sprintf("αL=%.4g，衰减极慢，整管电位几乎均匀", aL),
		}
	}
	return Stability{
		AlphaL:   aL,
		Overflow: false,
		Note:     fmt.Sprintf("αL=%.4g，双曲解处于常规区间", aL),
	}
}

// Safe 报告求值是否可安全执行（无溢出风险）。
func (s Stability) Safe() bool {
	return !s.Overflow
}

// DescentRatio 返回注入点与远端的偏移比 Delta(0)/Delta(L)。
// 该比值描述电位沿管长的衰减强度，恒 ≥1。g=0 或 Δ(L)=0 时
// 返回 +Inf。
func (s *Solution) DescentRatio() float64 {
	minOff := s.MinOffset()
	if minOff <= 0 {
		return math.Inf(1)
	}
	return s.MaxOffset() / minOff
}
