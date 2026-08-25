package rule

import "fmt"

type Criterion struct {
	Natural float64 `json:"natural_potential"`
	Protect float64 `json:"criterion"`
	Over    float64 `json:"overprotection"`
}

func DefaultCriterion() Criterion {
	return Criterion{
		Natural: -0.55,
		Protect: -0.85,
		Over:    -1.20,
	}
}

func (c Criterion) RequiredOffset() float64 {
	return c.Natural - c.Protect
}

func (c Criterion) OverOffset() float64 {
	return c.Natural - c.Over
}

func (c Criterion) ProtectLevel() string {
	return fmt.Sprintf("%.3f V CSE", c.Protect)
}

func (c Criterion) OverLevel() string {
	return fmt.Sprintf("%.3f V CSE", c.Over)
}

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

func (c Criterion) Valid() bool {
	return c.Validate() == nil
}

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
