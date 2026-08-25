package line

import (
	"fmt"
	"math"
)

type Stability struct {
	AlphaL   float64
	Overflow bool
	Note     string
}

func (s *Solution) StabilityOf() Stability {
	aL := s.Alpha * s.Params.Length
	if s.ZeroG {
		return Stability{AlphaL: 0, Overflow: false, Note: "g=0 理想绝缘，使用线性特判，无双曲运算"}
	}
	if aL > 700 {
		return Stability{
			AlphaL:   aL,
			Overflow: true,
			Note:     fmt.Sprintf("αL=%.3g 过大，sinh/cosh 可能溢出，请缩短管长或降低电流", aL),
		}
	}
	if aL > 20 {
		return Stability{
			AlphaL:   aL,
			Overflow: false,
			Note:     fmt.Sprintf("αL=%.4g，双曲解进入指数主导区，远端电位极小", aL),
		}
	}
	if aL < 0.01 {
		return Stability{
			AlphaL:   aL,
			Overflow: false,
			Note:     fmt.Sprintf("αL=%.4g，衰减极慢，整管电位几乎均匀", aL),
		}
	}
	return Stability{
		AlphaL:   aL,
		Overflow: false,
		Note:     fmt.Sprintf("αL=%.4g，双曲解处于常规区间", aL),
	}
}

func (s Stability) Safe() bool {
	return !s.Overflow
}

func (s *Solution) DescentRatio() float64 {
	minOff := s.MinOffset()
	if minOff <= 0 {
		return math.Inf(1)
	}
	return s.MaxOffset() / minOff
}
