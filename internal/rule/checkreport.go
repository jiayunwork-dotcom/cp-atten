package rule

// CrossReport 聚合一次交叉规则核对的全部结果。
//
// 供 check 子命令渲染统计行：总条数、通过数、失败数与是否
// 全部通过。失败规则不导致退出码非零——它是模型自洽性的
// 运行时自查，只影响报表文案。
type CrossReport struct {
	// Checks 是逐条核对结果，顺序即执行顺序。
	Checks []CrossCheck
	// Total 是核对总条数。
	Total int
	// Passed 是通过条数。
	Passed int
	// Failed 是失败条数。
	Failed int
}

// NewCrossReport 汇总核对结果。
func NewCrossReport(checks []CrossCheck) CrossReport {
	rep := CrossReport{Checks: checks, Total: len(checks)}
	for _, c := range checks {
		if c.Pass {
			rep.Passed++
		} else {
			rep.Failed++
		}
	}
	return rep
}

// AllPass 报告全部核对是否通过。
func (r CrossReport) AllPass() bool {
	return r.Failed == 0 && r.Total > 0
}

// FirstFailure 返回第一条未通过的规则；全部通过时返回 nil。
func (r CrossReport) FirstFailure() *CrossCheck {
	for i := range r.Checks {
		if !r.Checks[i].Pass {
			return &r.Checks[i]
		}
	}
	return nil
}

// PassRate 返回通过率，范围 [0,1]；空核对返回 0。
func (r CrossReport) PassRate() float64 {
	if r.Total == 0 {
		return 0
	}
	return float64(r.Passed) / float64(r.Total)
}

// SummaryText 返回一行统计文案，如 "5/5 通过" 或 "3/5 通过（1 条失败）"。
func (r CrossReport) SummaryText() string {
	if r.AllPass() {
		return "全部交叉规则通过"
	}
	return "存在未通过的交叉规则"
}
