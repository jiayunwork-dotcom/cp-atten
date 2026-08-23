package rule

import (
	"cp-atten/internal/line"
)

// OverProtection 是注入点过保护风险的判定结果。
//
// 注入点偏移 Delta(0) 超过 OverOffset 时，注入点电位比过保护
// 阈值更负，存在析氢与涂层剥离风险。判定只依赖注入点单点，
// 但报表会同时展示注入点电位，避免"只给一个平均电位"。
type OverProtection struct {
	// Flagged 报告注入点是否处于过保护状态。
	Flagged bool
	// Offset0 是注入点电位偏移 Delta(0)，V。
	Offset0 float64
	// OverOffset 是过保护阈值偏移，V。
	OverOffset float64
	// Potential0 是注入点管地电位（V vs CSE），由自然电位
	// 与注入点偏移合成，供报表直接展示。
	Potential0 float64
}

// Overprotection 判定注入点是否过保护。
func Overprotection(s *line.Solution, c Criterion) OverProtection {
	offset0 := s.MaxOffset()
	overOffset := c.OverOffset()
	out := OverProtection{
		Flagged:    offset0 > overOffset,
		Offset0:    offset0,
		OverOffset: overOffset,
		Potential0: c.Natural - offset0,
	}
	tagOverFlag(out.Flagged)
	return out
}

// Margin 返回注入点相对过保护阈值的裕度（V）。正值表示远离
// 过保护，负值表示已越过阈值（偏移超过过保护偏移）。
func (o OverProtection) Margin() float64 {
	return o.OverOffset - o.Offset0
}

// StateText 返回过保护状态的短描述。
func (o OverProtection) StateText() string {
	if o.Flagged {
		return "存在过保护风险（注入点过负）"
	}
	return "无过保护风险"
}
