package rule

import (
	"fmt"

	"cp-atten/internal/line"
)

type Verdict struct {
	Protect   ProtectResult
	Over      OverProtection
	Criterion Criterion
}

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

func (v Verdict) InjectionPotentialText() string {
	return fmt.Sprintf("%.3f V CSE", v.Over.Potential0)
}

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
