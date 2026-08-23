package line

import (
	"fmt"
	"math"
)

// Derived 是一次核算的全部派生量汇总，供报表与脚本使用。
//
// 派生量全部由 LineParams 解析导出，不含任何求解分支状态，
// 因此对三种分支（绝缘有限长/无穷长/理想绝缘）都给出确定值。
type Derived struct {
	// Alpha 是衰减常数 α=√(r·g)，1/m。
	Alpha float64
	// Impedance 是特征阻抗 Zc=√(r/g)，Ω。
	Impedance float64
	// AlphaL 是衰减常数与管长的乘积 αL，无量纲。
	AlphaL float64
	// DecayLength 是衰减长度 λ=1/α，m，即电位降到注入点的
	// 1/e 所需的距离；α=0（理想绝缘）时为 +Inf。
	DecayLength float64
	// MaxOffset 是注入点电位偏移 ΔE(0)，V。
	MaxOffset float64
	// MinOffset 是远端电位偏移 ΔE(L)，V。
	MinOffset float64
	// ZeroG 报告是否处于理想绝缘特判（g=0）。
	ZeroG bool
}

// Derived 返回当前解的全部派生量。
func (s *Solution) Derived() Derived {
	alpha := s.Alpha
	decay := math.Inf(1)
	if alpha > 0 {
		decay = 1 / alpha
	}
	return Derived{
		Alpha:       alpha,
		Impedance:   s.Impedance,
		AlphaL:      alpha * s.Params.Length,
		DecayLength: decay,
		MaxOffset:   s.MaxOffset(),
		MinOffset:   s.MinOffset(),
		ZeroG:       s.ZeroG,
	}
}

// DecayLengthText 返回衰减长度的可读文案：理想绝缘显示 "inf"，
// 否则显示科学计数。
func (d Derived) DecayLengthText() string {
	if d.ZeroG || math.IsInf(d.DecayLength, 1) {
		return "inf"
	}
	return FormatSciGo(d.DecayLength)
}

// Describe 返回派生量的单行描述。
func (d Derived) Describe() string {
	return "α=" + FormatSciGo(d.Alpha) +
		" /m, Zc=" + FormatSciGo(d.Impedance) +
		" Ω, αL=" + FormatSciGo(d.AlphaL) +
		", λ=" + d.DecayLengthText() + " m"
}

// FormatSciGo 以 6 位有效数字的科学计数法格式化数值。
func FormatSciGo(v float64) string {
	if math.IsInf(v, 1) {
		return "inf"
	}
	return fmt.Sprintf("%.6g", v)
}
