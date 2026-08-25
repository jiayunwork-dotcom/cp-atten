package io

import (
	"cp-atten/internal/line"
)

type Document struct {
	Name             string   `json:"name,omitempty"`
	Resistance       float64  `json:"resistance"`
	Conductance      float64  `json:"conductance"`
	Current          float64  `json:"current"`
	Length           float64  `json:"length"`
	Boundary         string   `json:"boundary,omitempty"`
	NaturalPotential float64  `json:"natural_potential,omitempty"`
	Criterion        float64  `json:"criterion,omitempty"`
	Overprotection   float64  `json:"overprotection,omitempty"`
	Samples          int      `json:"samples,omitempty"`
	Notes            []string `json:"notes,omitempty"`
}

const FileName = "coated-km.json"

func (d *Document) LineParams() (line.LineParams, error) {
	b, err := line.ParseBoundary(d.Boundary)
	if err != nil {
		return line.LineParams{}, err
	}
	return line.New(d.Resistance, d.Conductance, d.Current, d.Length, b)
}
