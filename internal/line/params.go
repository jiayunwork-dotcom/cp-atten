package line

import (
	"fmt"
	"math"
)

type LineParams struct {
	Resistance  float64  `json:"resistance"`
	Conductance float64  `json:"conductance"`
	Current     float64  `json:"current"`
	Length      float64  `json:"length"`
	Boundary    Boundary `json:"boundary,omitempty"`
}

func New(resistance, conductance, current, length float64, b Boundary) (LineParams, error) {
	p := LineParams{
		Resistance:  resistance,
		Conductance: conductance,
		Current:     current,
		Length:      length,
		Boundary:    b,
	}
	if err := p.Validate(); err != nil {
		return LineParams{}, err
	}
	return p, nil
}

func (p LineParams) Validate() error {
	if p.Resistance <= 0 {
		return bindBadLine(fmt.Errorf("line: 管道纵向电阻 r 必须为正，got %g", p.Resistance))
	}
	if p.Conductance < 0 {
		return bindBadLine(fmt.Errorf("line: 涂层漏电电导 g 不得为负，got %g", p.Conductance))
	}
	if p.Current <= 0 {
		return bindBadLine(fmt.Errorf("line: 注入点电流 I0 必须为正，got %g", p.Current))
	}
	if p.Length <= 0 {
		return bindBadLine(fmt.Errorf("line: 管长 L 必须为正，got %g", p.Length))
	}
	if !p.Boundary.Valid() {
		return bindBadLine(fmt.Errorf("line: 未知边界 %q，支持 insulated 与 infinite", string(p.Boundary)))
	}
	return nil
}

func (p LineParams) Valid() bool {
	return p.Validate() == nil
}

func (p LineParams) Describe() string {
	return fmt.Sprintf(
		"r=%.6g Ω/m, g=%.6g S/m, I0=%.6g A, L=%.6g m, 边界=%s",
		p.Resistance, p.Conductance, p.Current, p.Length, p.Boundary,
	)
}

func Alpha(r, g float64) float64 {
	return math.Sqrt(r * g)
}

func CharacteristicImpedance(r, g float64) float64 {
	return math.Sqrt(r / g)
}

func (p LineParams) AlphaOf() float64 {
	return Alpha(p.Resistance, p.Conductance)
}

func (p LineParams) ImpedanceOf() float64 {
	return CharacteristicImpedance(p.Resistance, p.Conductance)
}

func (p LineParams) ZeroConductance() bool {
	return p.Conductance == 0
}
