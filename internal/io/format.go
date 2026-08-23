package io

import (
	"fmt"
	"math"
)

// FormatSci 把数值格式化为 6 位有效数字的科学计数法字符串，
// 用于派生量（α、Zc）展示。
func FormatSci(v float64) string {
	return fmt.Sprintf("%.6g", v)
}

// FormatFixed 把数值格式化为 4 位小数的普通表示，
// 用于分布表与电位展示。
func FormatFixed(v float64) string {
	return fmt.Sprintf("%.4f", v)
}

// FormatPotential 格式化管地电位（V vs CSE）。
func FormatPotential(v float64) string {
	return fmt.Sprintf("%.3f V CSE", v)
}

// FormatPercent 格式化覆盖率百分比（0-1 → 整数百分比）。
func FormatPercent(frac float64) string {
	pct := frac * 100
	if math.IsNaN(pct) || math.IsInf(pct, 0) {
		return "n/a"
	}
	return fmt.Sprintf("%.0f%%", pct)
}

// HeaderLine 返回分隔线，用于报表分区。
func HeaderLine() string {
	return "--------------------------------------------------------------"
}

// Title 返回居中标题，长度固定便于测试。
func Title(name string) string {
	return fmt.Sprintf("== %s ==", name)
}
