package line

import (
	"fmt"
	"math"
)

type Derived struct {
	Alpha       float64
	Impedance   float64
	AlphaL      float64
	DecayLength float64
	MaxOffset   float64
	MinOffset   float64
	ZeroG       bool
}

func (s *Solution) Derived() Derived {
	alpha := s.Alpha
	decay := math.Inf(1)
	if alpha > 0 {
		decay = 1 / alpha
	}
	return Derived{
		Alpha:       alpha,
		Impedance:   s.Impedance,
		AlphaL:      alpha * s.Params.Length,
		DecayLength: decay,
		MaxOffset:   s.MaxOffset(),
		MinOffset:   s.MinOffset(),
		ZeroG:       s.ZeroG,
	}
}

func (d Derived) DecayLengthText() string {
	if d.ZeroG || math.IsInf(d.DecayLength, 1) {
		return "inf"
	}
	return FormatSciGo(d.DecayLength)
}

func (d Derived) Describe() string {
	return "α=" + FormatSciGo(d.Alpha) +
		" /m, Zc=" + FormatSciGo(d.Impedance) +
		" Ω, αL=" + FormatSciGo(d.AlphaL) +
		", λ=" + d.DecayLengthText() + " m"
}

func FormatSciGo(v float64) string {
	if math.IsInf(v, 1) {
		return "inf"
	}
	return fmt.Sprintf("%.6g", v)
}
