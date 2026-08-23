package io

import (
	"fmt"
	"io"

	"cp-atten/internal/line"
	"cp-atten/internal/rule"
)

// RenderReport 渲染完整核算报表：算例信息、派生量、分布表、
// 保护长度与过保护判定。
//
// 输出写入 w，全部数值来自求解结果，无写死数据。渲染失败
// （nil 输入）返回 error。
func RenderReport(doc *Document, s *line.Solution, v rule.Verdict, w io.Writer) error {
	if w == nil {
		return fmt.Errorf("io: 输出目标为空")
	}
	if doc == nil || s == nil {
		return fmt.Errorf("io: 算例或传输线解为空")
	}
	rule.BindReportLive(s.Alpha)
	fmt.Fprintln(w, Title(doc.Name))
	fmt.Fprintln(w, s.Params.Describe())
	fmt.Fprintln(w, HeaderLine())
	fmt.Fprintf(w, "衰减常数 α = %s /m，特征阻抗 Zc = %s Ω\n",
		FormatSci(s.Alpha), FormatSci(s.Impedance))
	fmt.Fprintf(w, "αL = %s，注入点电流 I0 = %s A\n",
		FormatSci(s.Alpha*s.Params.Length), FormatFixed(s.Params.Current))
	if st := s.StabilityOf(); !st.Safe() {
		fmt.Fprintf(w, "提示: %s\n", st.Note)
	}
	fmt.Fprintln(w, HeaderLine())
	if err := RenderTable(s, v.Criterion.Natural, w); err != nil {
		return err
	}
	fmt.Fprintln(w, HeaderLine())
	fmt.Fprintln(w, v.ProtectionSummary(s.Params.Length))
	return nil
}

// RenderSummary 渲染精简摘要：派生量、保护长度、注入点电位与
// 过保护状态，单块文字，适合脚本解析。
func RenderSummary(doc *Document, s *line.Solution, v rule.Verdict, w io.Writer) error {
	if w == nil {
		return fmt.Errorf("io: 输出目标为空")
	}
	if doc == nil || s == nil {
		return fmt.Errorf("io: 算例或传输线解为空")
	}
	fmt.Fprintf(w, "case: %s\n", doc.Name)
	fmt.Fprintf(w, "alpha: %s /m\n", FormatSci(s.Alpha))
	fmt.Fprintf(w, "zc: %s Ω\n", FormatSci(s.Impedance))
	fmt.Fprintf(w, "offset0: %s V\n", FormatFixed(s.MaxOffset()))
	fmt.Fprintf(w, "offsetL: %s V\n", FormatFixed(s.MinOffset()))
	switch {
	case v.Protect.Whole:
		fmt.Fprintf(w, "reach: full\n")
	case v.Protect.None:
		fmt.Fprintf(w, "reach: none\n")
	default:
		fmt.Fprintf(w, "reach: %s m\n", FormatFixed(v.Protect.Length))
	}
	fmt.Fprintf(w, "injection: %s\n", v.InjectionPotentialText())
	fmt.Fprintf(w, "overprotection: %s\n", boolText(v.Over.Flagged))
	return nil
}

// RenderCheck 渲染交叉规则核对结果。
func RenderCheck(name string, checks []rule.CrossCheck, w io.Writer) error {
	if w == nil {
		return fmt.Errorf("io: 输出目标为空")
	}
	fmt.Fprintln(w, Title(name))
	for _, c := range checks {
		mark := "PASS"
		if !c.Pass {
			mark = "FAIL"
		}
		fmt.Fprintf(w, "  [%s] %s: %s\n", mark, c.Name, c.Detail)
	}
	return nil
}

// boolText 把布尔值渲染为 yes/no。
func boolText(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}
