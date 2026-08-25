package rule

type CrossReport struct {
	Checks []CrossCheck
	Total  int
	Passed int
	Failed int
}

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

func (r CrossReport) AllPass() bool {
	return r.Failed == 0 && r.Total > 0
}

func (r CrossReport) FirstFailure() *CrossCheck {
	for i := range r.Checks {
		if !r.Checks[i].Pass {
			return &r.Checks[i]
		}
	}
	return nil
}

func (r CrossReport) PassRate() float64 {
	if r.Total == 0 {
		return 0
	}
	return float64(r.Passed) / float64(r.Total)
}

func (r CrossReport) SummaryText() string {
	if r.AllPass() {
		return "全部交叉规则通过"
	}
	return "存在未通过的交叉规则"
}
