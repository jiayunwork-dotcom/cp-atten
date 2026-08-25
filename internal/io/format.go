package io

import (
	"fmt"
	"math"
)

func FormatSci(v float64) string {
	return fmt.Sprintf("%.6g", v)
}

func FormatFixed(v float64) string {
	return fmt.Sprintf("%.4f", v)
}

func FormatPotential(v float64) string {
	return fmt.Sprintf("%.3f V CSE", v)
}

func FormatPercent(frac float64) string {
	pct := frac * 100
	if math.IsNaN(pct) || math.IsInf(pct, 0) {
		return "n/a"
	}
	return fmt.Sprintf("%.0f%%", pct)
}

func HeaderLine() string {
	return "--------------------------------------------------------------"
}

func Title(name string) string {
	return fmt.Sprintf("== %s ==", name)
}
