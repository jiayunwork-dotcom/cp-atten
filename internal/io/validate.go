package io

import (
	"fmt"

	"cp-atten/internal/line"
	"cp-atten/internal/rule"
)

// Validate 校验算例文档的物理合法性。
//
// 校验范围：传输线参数（r>0、g≥0、I0>0、L>0、边界可解析）、
// 准则三档次序（Natural>Protect>Over）与采样点数。任一不合法
// 返回 error，文案可直接透出到 CLI stderr。
func (d *Document) Validate() error {
	if d == nil {
		return fmt.Errorf("io: 空算例文档")
	}
	if _, err := d.LineParams(); err != nil {
		return err
	}
	c := rule.Criterion{
		Natural: d.NaturalPotential,
		Protect: d.Criterion,
		Over:    d.Overprotection,
	}
	if err := c.Validate(); err != nil {
		return err
	}
	if d.Samples < MinSamples || d.Samples > MaxSamples {
		return fmt.Errorf("io: 采样点数 %d 不在 [%d,%d] 区间", d.Samples, MinSamples, MaxSamples)
	}
	return nil
}

// Valid 报告算例是否通过全部校验。
func (d *Document) Valid() bool {
	return d.Validate() == nil
}

// CriterionSpec 返回算例的准则快照（默认值已由 ApplyDefaults 填充）。
func (d *Document) CriterionSpec() rule.Criterion {
	return rule.Criterion{
		Natural: d.NaturalPotential,
		Protect: d.Criterion,
		Over:    d.Overprotection,
	}
}

// Solution 构建传输线解（默认值已填充的文档）。
func (d *Document) Solution() (*line.Solution, error) {
	lp, err := d.LineParams()
	if err != nil {
		return nil, err
	}
	return line.NewSolution(lp)
}

// SummaryLine 返回一行算例描述，用于报表标题。
func (d *Document) SummaryLine() string {
	name := d.Name
	if name == "" {
		name = "unnamed case"
	}
	return fmt.Sprintf("算例 %s（%s）", name, d.Boundary)
}
