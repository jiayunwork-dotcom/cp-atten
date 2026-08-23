package io

import (
	"fmt"
	"io"

	"cp-atten/internal/rule"
)

// RenderCheckReport 渲染交叉规则核对报告：逐条结果 + 统计行。
//
// 统计行显示通过数与通过率，全部通过时给出明确结论。任何
// 渲染失败（nil 输入）返回 error。
func RenderCheckReport(name string, rep rule.CrossReport, w io.Writer) error {
	if w == nil {
		return fmt.Errorf("io: 输出目标为空")
	}
	fmt.Fprintln(w, Title(name))
	for _, c := range rep.Checks {
		mark := "PASS"
		if !c.Pass {
			mark = "FAIL"
		}
		fmt.Fprintf(w, "  [%s] %s: %s\n", mark, c.Name, c.Detail)
	}
	fmt.Fprintln(w, HeaderLine())
	fmt.Fprintf(w, "核对 %d/%d 条通过（通过率 %s）\n",
		rep.Passed, rep.Total, FormatPercent(rep.PassRate()))
	fmt.Fprintln(w, rep.SummaryText())
	return nil
}

// RenderCompare 渲染两段管道的保护长度对照。
func RenderCompare(aName, bName string, aReach, bReach float64, w io.Writer) error {
	if w == nil {
		return fmt.Errorf("io: 输出目标为空")
	}
	fmt.Fprintln(w, Title("保护长度对照"))
	fmt.Fprintf(w, "  %s: 保护长度 %s m\n", aName, FormatFixed(aReach))
	fmt.Fprintf(w, "  %s: 保护长度 %s m\n", bName, FormatFixed(bReach))
	if aReach > bReach {
		fmt.Fprintf(w, "结论: %s 的保护长度更长\n", aName)
	} else if bReach > aReach {
		fmt.Fprintf(w, "结论: %s 的保护长度更长\n", bName)
	} else {
		fmt.Fprintln(w, "结论: 两段管道保护长度相同")
	}
	return nil
}
