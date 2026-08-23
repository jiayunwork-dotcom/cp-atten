package io

import "fmt"

// 默认值常量。电位与准则默认档与 internal/rule 的钉死档一致；
// 采样点数默认 21（含注入点与远端两个端点）。
const (
	// DefaultSamples 是分布表默认采样点数。
	DefaultSamples = 21
	// MinSamples 是允许的最小采样点数（注入点+远端）。
	MinSamples = 2
	// MaxSamples 是允许的最大采样点数，防止误填超大值拖垮渲染。
	MaxSamples = 10001
)

// ApplyDefaults 在副本上补齐缺省字段，返回填充后的文档。
//
// 缺省规则：
//
//	Boundary 为空            → "insulated"
//	NaturalPotential == 0    → -0.55 V（0 本身非法，可安全当缺省）
//	Criterion == 0           → -0.85 V
//	Overprotection == 0      → -1.20 V
//	Samples 不在 [2,10001]   → 21
//	Name 为空                → "unnamed case"
//
// 原文档不被修改；返回的新文档可直接用于校验与求解。
func ApplyDefaults(d *Document) (*Document, error) {
	if d == nil {
		return nil, fmt.Errorf("io: 空算例文档")
	}
	out := *d
	if out.Name == "" {
		out.Name = "unnamed case"
	}
	if out.Boundary == "" {
		out.Boundary = "insulated"
	}
	if out.NaturalPotential == 0 {
		out.NaturalPotential = -0.55
	}
	if out.Criterion == 0 {
		out.Criterion = -0.85
	}
	if out.Overprotection == 0 {
		out.Overprotection = -1.20
	}
	if out.Samples < MinSamples || out.Samples > MaxSamples {
		out.Samples = DefaultSamples
	}
	return &out, nil
}

// WithDefaults 原地补齐缺省字段并返回自身。
// 语义同 ApplyDefaults，但修改接收者。
func (d *Document) WithDefaults() (*Document, error) {
	out, err := ApplyDefaults(d)
	if err != nil {
		return nil, err
	}
	*d = *out
	return d, nil
}
