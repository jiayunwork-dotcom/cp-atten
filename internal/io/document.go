// Package io 负责算例文档的加载、默认值填充、校验与报表渲染。
//
// 算例以 JSON 给出传输线参数与准则阈值。字段采用 snake_case，
// 与 CLI 子命令共用同一份 Document 结构；缺省字段由 ApplyDefaults
// 补齐后进入 internal/line 与 internal/rule 求解。
package io

import (
	"cp-atten/internal/line"
)

// Document 是一份阴极保护算例的完整描述。
//
// 数值单位：电阻 Ω/m、电导 S/m、电流 A、管长 m、电位 V（相对
// CSE）。除标注可选的字段外，物理参数必须显式给出。
type Document struct {
	// Name 是算例名称，仅用于展示，可选。
	Name string `json:"name,omitempty"`
	// Resistance 是管道纵向电阻 r，Ω/m，必填。
	Resistance float64 `json:"resistance"`
	// Conductance 是涂层漏电电导 g，S/m，必填；0 表示理想绝缘。
	Conductance float64 `json:"conductance"`
	// Current 是注入点电流 I0，A，必填。
	Current float64 `json:"current"`
	// Length 是管长 L，m，必填。
	Length float64 `json:"length"`
	// Boundary 是远端边界，可选，默认 "insulated"。
	Boundary string `json:"boundary,omitempty"`
	// NaturalPotential 是自然电位，V vs CSE，可选，默认 -0.55。
	NaturalPotential float64 `json:"natural_potential,omitempty"`
	// Criterion 是保护电位准则，V vs CSE，可选，默认 -0.85。
	Criterion float64 `json:"criterion,omitempty"`
	// Overprotection 是过保护阈值，V vs CSE，可选，默认 -1.20。
	Overprotection float64 `json:"overprotection,omitempty"`
	// Samples 是分布表的采样点数，可选，默认 21。
	Samples int `json:"samples,omitempty"`
	// Notes 是任意说明性文本，随报表展示，可选。
	Notes []string `json:"notes,omitempty"`
}

// FileName 是示例算例文件的默认名，仅供帮助文本引用。
const FileName = "coated-km.json"

// LineParams 把已填充默认值的算例转换为传输线参数。
//
// Boundary 字符串在此解析为 line.Boundary；解析失败返回 error。
// 调用方应先 ApplyDefaults 再调用本方法。
func (d *Document) LineParams() (line.LineParams, error) {
	b, err := line.ParseBoundary(d.Boundary)
	if err != nil {
		return line.LineParams{}, err
	}
	return line.New(d.Resistance, d.Conductance, d.Current, d.Length, b)
}
