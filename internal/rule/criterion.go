// Package rule 实现阴极保护的电位准则判定：保护长度、过保护
// 风险与交叉规则自查。
//
// 所有电位以伏（V）为单位、相对铜/硫酸铜参比电极（CSE），
// 数值为负。判定统一换算成"相对自然电位的负向偏移量"：
//
//	RequiredOffset = Natural − Protect   （达到保护准则所需偏移）
//	OverOffset     = Natural − Over      （触发过保护风险的偏移）
//
// 注入点偏移 Delta(0) 达到 RequiredOffset 的区域视为受保护，
// 超过 OverOffset 视为有过保护（析氢）风险。
package rule

import "fmt"

// Criterion 是保护电位准则的三档阈值。
//
// 各档必须严格满足 Natural > Protect > Over（数值上均小于 0）：
// 自然电位最正，保护准则居中，过保护阈值最负。
type Criterion struct {
	// Natural 是自然电位（未极化时的管地电位），V vs CSE。
	Natural float64 `json:"natural_potential"`
	// Protect 是保护电位准则阈值，V vs CSE。
	Protect float64 `json:"criterion"`
	// Over 是过保护风险阈值，V vs CSE。
	Over float64 `json:"overprotection"`
}

// DefaultCriterion 返回钉死的默认准则：
// 自然电位 −0.55 V，保护准则 −0.85 V，过保护阈值 −1.20 V。
// 这是阴极保护现场常用的保守档位。
func DefaultCriterion() Criterion {
	return Criterion{
		Natural: -0.55,
		Protect: -0.85,
		Over:    -1.20,
	}
}

// RequiredOffset 返回达到保护准则所需的负向偏移量（V）：
// Natural − Protect。恒为正。
func (c Criterion) RequiredOffset() float64 {
	return c.Natural - c.Protect
}

// OverOffset 返回触发过保护风险的负向偏移量（V）：Natural − Over。
// 恒为正。
func (c Criterion) OverOffset() float64 {
	return c.Natural - c.Over
}

// ProtectLevel 返回保护准则电位的字符串形式，如 "-0.85 V CSE"。
func (c Criterion) ProtectLevel() string {
	return fmt.Sprintf("%.3f V CSE", c.Protect)
}

// OverLevel 返回过保护阈值电位的字符串形式。
func (c Criterion) OverLevel() string {
	return fmt.Sprintf("%.3f V CSE", c.Over)
}

// Validate 校验准则的三档电位与相对次序。
//
// 非法情形：任一档缺失（=0）不可判（默认档由上层填充后再校验）、
// Protect ≥ Natural（保护准则不比自然电位负）、Over ≥ Protect
// （过保护阈值不比保护准则负）。
func (c Criterion) Validate() error {
	switch {
	case c.Natural >= 0:
		return fmt.Errorf("rule: 自然电位 Natural 必须为负（相对 CSE），got %g", c.Natural)
	case c.Protect >= 0:
		return fmt.Errorf("rule: 保护准则 Protect 必须为负（相对 CSE），got %g", c.Protect)
	case c.Over >= 0:
		return fmt.Errorf("rule: 过保护阈值 Over 必须为负（相对 CSE），got %g", c.Over)
	case c.Protect >= c.Natural:
		return fmt.Errorf("rule: 保护准则 %g 必须比自然电位 %g 更负", c.Protect, c.Natural)
	case c.Over >= c.Protect:
		return fmt.Errorf("rule: 过保护阈值 %g 必须比保护准则 %g 更负", c.Over, c.Protect)
	}
	return nil
}

// Valid 报告准则是否合法。
func (c Criterion) Valid() bool {
	return c.Validate() == nil
}

// With 返回替换指定档位后的准则副本；参数为 0 时保持原值。
func (c Criterion) With(natural, protect, over float64) Criterion {
	out := c
	if natural != 0 {
		out.Natural = natural
	}
	if protect != 0 {
		out.Protect = protect
	}
	if over != 0 {
		out.Over = over
	}
	return out
}
