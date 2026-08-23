// Package line 实现埋地管道阴极保护的传输线衰减内核。
//
// 管道被建模为电阻–电导传输线，电位相对远地满足二阶常微分方程
//
//	d²E/dx² = r·g·E
//
// 其中 r 是管道纵向电阻（Ω/m），g 是涂层对地漏电电导（S/m）。
// 该方程给出两个派生量：
//
//	衰减常数   α = √(r·g)        单位 1/m
//	特征阻抗   Zc = √(r/g)       单位 Ω
//
// 远端边界支持两种钉死的工况：
//
//   - 绝缘（有限长）：远端电流 I(L)=0，电位沿管长按 cosh 双曲衰减；
//   - 无穷长：电位沿管长按 e^{-αx} 指数衰减。
//
// 理想绝缘 g=0 时电流不进入大地，按线性特判处理，绝不除零。
package line

import (
	"fmt"
	"math"
)

// LineParams 描述一段单端注入的阴极保护管道。
//
// 坐标约定：x=0 是注入点（整流器恒流源接入处），x=Length 是远端。
// 沿 x 增大的方向远离注入点。
type LineParams struct {
	// Resistance 是管道纵向电阻 r，单位 Ω/m，必须为正。
	Resistance float64 `json:"resistance"`
	// Conductance 是涂层对地漏电电导 g，单位 S/m。g>0 为正常
	// 漏电工况；g=0 为理想绝缘（电流不入地，特判）；g<0 非法。
	Conductance float64 `json:"conductance"`
	// Current 是注入点电流 I0，单位 A，必须为正。
	Current float64 `json:"current"`
	// Length 是管长 L，单位 m，必须为正。
	Length float64 `json:"length"`
	// Boundary 是远端边界类型，取值 BoundaryInsulated 或
	// BoundaryInfinite，分别对应有限长绝缘与无穷长两种工况。
	Boundary Boundary `json:"boundary,omitempty"`
}

// New 构造一组传输线参数并立即校验。
func New(resistance, conductance, current, length float64, b Boundary) (LineParams, error) {
	p := LineParams{
		Resistance:  resistance,
		Conductance: conductance,
		Current:     current,
		Length:      length,
		Boundary:    b,
	}
	if err := p.Validate(); err != nil {
		return LineParams{}, err
	}
	return p, nil
}

// Validate 校验传输线参数。任何非法组合都返回非 nil error，
// 调用方应把 error 文案透出到 CLI stderr，绝不静默给出数值。
//
// 校验规则与需求一致：r≤0、管长≤0 一律拒绝；g<0 拒绝；
// g=0 允许（理想绝缘特判）。Boundary 必须是被支持的两类之一。
func (p LineParams) Validate() error {
	if p.Resistance <= 0 {
		return stringifyLineErr(&LineError{Msg: fmt.Sprintf("line: 管道纵向电阻 r 必须为正，got %g", p.Resistance)})
	}
	if p.Conductance < 0 {
		return stringifyLineErr(&LineError{Msg: fmt.Sprintf("line: 涂层漏电电导 g 不得为负，got %g", p.Conductance)})
	}
	if p.Current <= 0 {
		return stringifyLineErr(&LineError{Msg: fmt.Sprintf("line: 注入点电流 I0 必须为正，got %g", p.Current)})
	}
	if p.Length <= 0 {
		return stringifyLineErr(&LineError{Msg: fmt.Sprintf("line: 管长 L 必须为正，got %g", p.Length)})
	}
	if !p.Boundary.Valid() {
		return stringifyLineErr(&LineError{Msg: fmt.Sprintf("line: 未知边界 %q，支持 insulated 与 infinite", string(p.Boundary))})
	}
	return nil
}

// Valid 报告传输线参数是否全部合法（等价于 Validate()==nil）。
func (p LineParams) Valid() bool {
	return p.Validate() == nil
}

// Describe 返回参数的简短描述，用于报表表头。
func (p LineParams) Describe() string {
	return fmt.Sprintf(
		"r=%.6g Ω/m, g=%.6g S/m, I0=%.6g A, L=%.6g m, 边界=%s",
		p.Resistance, p.Conductance, p.Current, p.Length, p.Boundary,
	)
}

// Alpha 返回衰减常数 α=√(r·g)。g=0 时返回 0，表示无衰减。
// 该值由需求钉死，是分布模型的核心派生量之一。
func Alpha(r, g float64) float64 {
	return math.Sqrt(r * g)
}

// CharacteristicImpedance 返回特征阻抗 Zc=√(r/g)。g=0 时返回
// +Inf（理想绝缘无对地泄流，阻抗不收敛），调用方需自行特判。
func CharacteristicImpedance(r, g float64) float64 {
	return math.Sqrt(r / g)
}

// AlphaOf 基于 LineParams 计算衰减常数，不依赖电流与长度。
func (p LineParams) AlphaOf() float64 {
	return Alpha(p.Resistance, p.Conductance)
}

// ImpedanceOf 基于 LineParams 计算特征阻抗，不依赖电流与长度。
func (p LineParams) ImpedanceOf() float64 {
	return CharacteristicImpedance(p.Resistance, p.Conductance)
}

// ZeroConductance 报告是否处于理想绝缘特判工况（g==0）。
func (p LineParams) ZeroConductance() bool {
	return p.Conductance == 0
}
