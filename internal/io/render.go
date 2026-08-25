package io

import (
	"fmt"
	"io"

	"cp-atten/internal/line"
	"cp-atten/internal/rule"
)

func RenderReport(doc *Document, s *line.Solution, v rule.Verdict, w io.Writer) error {
	if w == nil {
		return fmt.Errorf("io: 输出目标为空")
	}
	if doc == nil || s == nil {
		return fmt.Errorf("io: 算例或传输线解为空")
	}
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

func boolText(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}
