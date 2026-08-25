package io

import "fmt"

const (
	DefaultSamples = 21
	MinSamples     = 2
	MaxSamples     = 10001
)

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

func (d *Document) WithDefaults() (*Document, error) {
	out, err := ApplyDefaults(d)
	if err != nil {
		return nil, err
	}
	*d = *out
	return d, nil
}
