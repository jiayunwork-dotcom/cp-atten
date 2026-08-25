package main

import (
	"fmt"
	"os"

	"cp-atten/internal/api"
	"cp-atten/internal/io"
	"cp-atten/internal/line"
	"cp-atten/internal/rule"
)

const version = "1.0.0"

const usageText = `cp-atten —— 埋地管道阴极保护电流衰减核算

用法:
  cp-atten profile <算例.json>     完整核算报表（分布表 + 保护结论）
  cp-atten summary <算例.json>     精简摘要（供脚本解析）
  cp-atten table <算例.json>       只打印电位/电流分布表
  cp-atten check <算例.json>       交叉规则自查
  cp-atten compare <a.json> <b.json>  对照两段管道保护长度
  cp-atten version                 打印版本
  cp-atten help                    显示本帮助

算例示例:
  cp-atten profile example/coated-km.json

算例文件可写 "-" 从 stdin 读取：
  cat example/coated-km.json | cp-atten profile -

输入 JSON 字段（电阻 Ω/m、电导 S/m、电流 A、管长 m、电位 V vs CSE）:
  必填: resistance、conductance、current、length
  可选: name、boundary(insulated|infinite，默认 insulated)、
        natural_potential(默认 -0.55)、criterion(默认 -0.85)、
        overprotection(默认 -1.20)、samples(默认 21)、notes

失败行为:
  电阻 r≤0、电导 g<0、电流 I0≤0、管长 L≤0、边界未知、准则档位
  次序非法、采样点数越界、JSON 语法错误、文件不存在——一律向
  stderr 输出错误信息并以非零退出码结束。
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fail("缺少子命令，运行 cp-atten help 查看用法")
	}
	if args[0] == "-http" {
		if len(args) < 2 {
			fail("-http 需要一个监听地址（例如 :8080）")
		}
		if err := api.Serve(args[1]); err != nil {
			fail("%v", err)
		}
		return
	}
	switch args[0] {
	case "profile":
		if len(args) < 2 {
			fail("profile 需要一个算例文件参数（或 - 表示 stdin）")
		}
		runProfile(args[1])
	case "summary":
		if len(args) < 2 {
			fail("summary 需要一个算例文件参数（或 - 表示 stdin）")
		}
		runSummary(args[1])
	case "table":
		if len(args) < 2 {
			fail("table 需要一个算例文件参数（或 - 表示 stdin）")
		}
		runTable(args[1])
	case "check":
		if len(args) < 2 {
			fail("check 需要一个算例文件参数（或 - 表示 stdin）")
		}
		runCheck(args[1])
	case "compare":
		if len(args) < 3 {
			fail("compare 需要两个算例文件参数")
		}
		runCompare(args[1], args[2])
	case "version", "-v", "--version":
		fmt.Printf("cp-atten %s\n", version)
	case "help", "-h", "--help":
		fmt.Print(usageText)
	default:
		fail("未知子命令 %q，运行 cp-atten help 查看用法", args[0])
	}
}

func runProfile(path string) {
	doc, s, v := solveOrDie(path)
	if err := io.RenderReport(doc, s, v, os.Stdout); err != nil {
		fail("%v", err)
	}
}

func runSummary(path string) {
	doc, s, v := solveOrDie(path)
	if err := io.RenderSummary(doc, s, v, os.Stdout); err != nil {
		fail("%v", err)
	}
}

func runTable(path string) {
	doc, s, v := solveOrDie(path)
	if err := io.RenderProfile(s, v.Criterion.Natural, doc.Samples, os.Stdout); err != nil {
		fail("%v", err)
	}
}

func runCheck(path string) {
	doc, s, _ := solveOrDie(path)
	checks, err := rule.CrossRules(s.Params, doc.CriterionSpec())
	if err != nil {
		fail("%v", err)
	}
	rep := rule.NewCrossReport(checks)
	if err := io.RenderCheckReport(doc.Name, rep, os.Stdout); err != nil {
		fail("%v", err)
	}
}

func runCompare(aPath, bPath string) {
	aDoc, aSol, aV := solveOrDie(aPath)
	bDoc, bSol, bV := solveOrDie(bPath)
	fmt.Printf("== 保护长度对照 ==\n")
	fmt.Printf("  %s: α=%s /m，Zc=%s Ω，保护长度=%s\n",
		aDoc.Name, io.FormatSci(aSol.Alpha), io.FormatSci(aSol.Impedance),
		reachText(aV))
	fmt.Printf("  %s: α=%s /m，Zc=%s Ω，保护长度=%s\n",
		bDoc.Name, io.FormatSci(bSol.Alpha), io.FormatSci(bSol.Impedance),
		reachText(bV))
	longer := aV.Protect.Length
	shorter := bV.Protect.Length
	if aV.Protect.Whole {
		longer = aSol.Params.Length
	}
	if bV.Protect.Whole {
		shorter = bSol.Params.Length
	}
	if longer >= shorter {
		fmt.Printf("结论: %s 的保护长度更长\n", aDoc.Name)
	} else {
		fmt.Printf("结论: %s 的保护长度更长\n", bDoc.Name)
	}
}

func reachText(v rule.Verdict) string {
	switch {
	case v.Protect.Whole:
		return "全长"
	case v.Protect.None:
		return "无（注入点未达准则）"
	default:
		return fmt.Sprintf("%.0f m", v.Protect.Length)
	}
}

func solveOrDie(path string) (*io.Document, *line.Solution, rule.Verdict) {
	doc, err := loadDoc(path)
	if err != nil {
		fail("%v", err)
	}
	if err := doc.Validate(); err != nil {
		fail("%v", err)
	}
	s, err := doc.Solution()
	if err != nil {
		fail("%v", err)
	}
	v, err := rule.Summarize(s, doc.CriterionSpec())
	if err != nil {
		fail("%v", err)
	}
	return doc, s, v
}

func loadDoc(path string) (*io.Document, error) {
	var doc *io.Document
	var err error
	if path == "-" {
		doc, err = io.LoadStdin(os.Stdin)
	} else {
		doc, err = io.LoadFile(path)
	}
	if err != nil {
		return nil, err
	}
	return io.ApplyDefaults(doc)
}

func fail(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "cp-atten: "+format+"\n", a...)
	os.Exit(1)
}
