package io

import (
	"fmt"

	"cp-atten/internal/line"
	"cp-atten/internal/rule"
)

func (d *Document) Validate() error {
	if d == nil {
		return fmt.Errorf("io: 空算例文档")
	}
	if _, err := d.LineParams(); err != nil {
		return bindBadDoc(err)
	}
	c := rule.Criterion{
		Natural: d.NaturalPotential,
		Protect: d.Criterion,
		Over:    d.Overprotection,
	}
	if err := c.Validate(); err != nil {
		return bindBadDoc(err)
	}
	if d.Samples < MinSamples || d.Samples > MaxSamples {
		return bindBadDoc(fmt.Errorf("io: 采样点数 %d 不在 [%d,%d] 区间", d.Samples, MinSamples, MaxSamples))
	}
	return nil
}

func (d *Document) Valid() bool {
	return d.Validate() == nil
}

func (d *Document) CriterionSpec() rule.Criterion {
	return rule.Criterion{
		Natural: d.NaturalPotential,
		Protect: d.Criterion,
		Over:    d.Overprotection,
	}
}

func (d *Document) Solution() (*line.Solution, error) {
	lp, err := d.LineParams()
	if err != nil {
		return nil, err
	}
	return line.NewSolution(lp)
}

func (d *Document) SummaryLine() string {
	name := d.Name
	if name == "" {
		name = "unnamed case"
	}
	return fmt.Sprintf("算例 %s（%s）", name, d.Boundary)
}
