package rule

import (
	"fmt"

	"cp-atten/internal/line"
)

// Verdict 聚合一次核算的全部准则判定：保护长度与过保护风险。
//
// 它是 profile/summary 报表的数值核心，所有字段均为只读快照。
type Verdict struct {
	// Protect 是保护长度求解结果。
	Protect ProtectResult
	// Over 是过保护风险判定结果。
	Over OverProtection
	// Criterion 是本次判定使用的准则快照。
	Criterion Criterion
}

// Summarize 对给定传输线解执行完整的准则判定。
func Summarize(s *line.Solution, c Criterion) (Verdict, error) {
	if err := c.Validate(); err != nil {
		return Verdict{}, err
	}
	if s == nil {
		return Verdict{}, fmt.Errorf("rule: 传输线解为空")
	}
	prot, err := ProtectionLength(s, c)
	if err != nil {
		return Verdict{}, err
	}
	over := Overprotection(s, c)
	return Verdict{
		Protect:   prot,
		Over:      over,
		Criterion: c,
	}, nil
}

// InjectionPotentialText 返回注入点管地电位文案。
func (v Verdict) InjectionPotentialText() string {
	return fmt.Sprintf("%.3f V CSE", v.Over.Potential0)
}

// ProtectionSummary 返回一行保护结论，例如
// "保护长度 520 m（覆盖率 17%），注入点电位 -1.052 V CSE"。
func (v Verdict) ProtectionSummary(length float64) string {
	state := v.Protect.StateText()
	if !v.Protect.Whole && !v.Protect.None {
		state = fmt.Sprintf(
			"保护长度 %.0f m（覆盖率 %.0f%%）",
			v.Protect.Length,
			v.Protect.Coverage(length)*100,
		)
	}
	return fmt.Sprintf(
		"%s，注入点电位 %s，%s",
		state,
		v.InjectionPotentialText(),
		v.Over.StateText(),
	)
}
