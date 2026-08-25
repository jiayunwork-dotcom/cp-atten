package io

import (
	"fmt"
	"io"

	"cp-atten/internal/line"
)

func RenderTable(s *line.Solution, natural float64, w io.Writer) error {
	if s == nil {
		return fmt.Errorf("io: 传输线解为空")
	}
	pts := s.Profile(DefaultSamples)
	if len(pts) == 0 {
		return fmt.Errorf("io: 采样点为空")
	}
	return renderTableTo(w, pts, natural, s.Params.Length)
}

func RenderProfile(s *line.Solution, natural float64, n int, w io.Writer) error {
	if s == nil {
		return fmt.Errorf("io: 传输线解为空")
	}
	if n < MinSamples {
		n = DefaultSamples
	}
	if n > MaxSamples {
		n = MaxSamples
	}
	pts := s.Profile(n)
	if len(pts) == 0 {
		return fmt.Errorf("io: 采样点为空")
	}
	return renderTableTo(w, pts, natural, s.Params.Length)
}

func renderTableTo(w io.Writer, pts []line.Point, natural, length float64) error {
	if w == nil {
		return fmt.Errorf("io: 输出目标为空")
	}
	headers := []string{"x(m)", "dE(V)", "I(A)", "E(CSE,V)"}
	rows := make([][]string, 0, len(pts))
	for _, p := range pts {
		rows = append(rows, []string{
			FormatFixed(p.X),
			FormatFixed(p.Delta),
			FormatFixed(p.Current),
			FormatFixed(natural - p.Delta),
		})
	}
	widths := columnWidths(headers, rows)
	writeRow(w, headers, widths)
	writeRow(w, []string{"----", "-----", "-----", "---------"}, widths)
	for _, r := range rows {
		writeRow(w, r, widths)
	}
	return nil
}

func columnWidths(headers []string, rows [][]string) []int {
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = len(h)
	}
	for _, row := range rows {
		for i, cell := range row {
			if i >= len(widths) {
				break
			}
			if len(cell) > widths[i] {
				widths[i] = len(cell)
			}
		}
	}
	return widths
}

func writeRow(w io.Writer, cells []string, widths []int) {
	var line string
	for i, cell := range cells {
		if i < len(widths) {
			line += fmt.Sprintf("%-*s", widths[i], cell)
		} else {
			line += cell
		}
		if i != len(cells)-1 {
			line += "  "
		}
	}
	fmt.Fprintln(w, line)
}
