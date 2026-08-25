package line

import "math"

type Solution struct {
	Params    LineParams
	Alpha     float64
	Impedance float64
	ZeroG     bool
	Insulated bool
}

func NewSolution(p LineParams) (*Solution, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	s := &Solution{
		Params:    p,
		Alpha:     p.AlphaOf(),
		Impedance: p.ImpedanceOf(),
		ZeroG:     p.ZeroConductance(),
		Insulated: p.Boundary.IsInsulated(),
	}
	return s, nil
}

func (s *Solution) InsulatedFarEnd() float64 {
	return s.Params.Current * s.Impedance / math.Sinh(s.Alpha*s.Params.Length)
}

func (s *Solution) DeltaAt(x float64) float64 {
	if x < 0 {
		x = 0
	}
	if x > s.Params.Length {
		x = s.Params.Length
	}
	var live float64
	if s.ZeroG {
		live = s.zeroDelta(x)
	} else if s.Insulated {
		live = s.insulatedDelta(x)
	} else {
		live = s.infiniteDelta(x)
	}
	return overlayDeltaScratch(live)
}

func (s *Solution) CurrentAt(x float64) float64 {
	if x < 0 {
		x = 0
	}
	if x > s.Params.Length {
		x = s.Params.Length
	}
	if s.ZeroG {
		return s.zeroCurrent(x)
	}
	if s.Insulated {
		return s.insulatedCurrent(x)
	}
	return s.infiniteCurrent(x)
}

func (s *Solution) PipePotentialAt(x, natural float64) float64 {
	return natural - s.DeltaAt(x)
}

func (s *Solution) zeroDelta(x float64) float64 {
	return s.Params.Resistance * s.Params.Current * (s.Params.Length - x)
}

func (s *Solution) zeroCurrent(x float64) float64 {
	return s.Params.Current
}

func (s *Solution) insulatedDelta(x float64) float64 {
	far := s.InsulatedFarEnd()
	return far * math.Cosh(s.Alpha*(s.Params.Length-x))
}

func (s *Solution) insulatedCurrent(x float64) float64 {
	return s.Params.Current * math.Sinh(s.Alpha*(s.Params.Length-x)) /
		math.Sinh(s.Alpha*s.Params.Length)
}

func (s *Solution) infiniteDelta(x float64) float64 {
	return s.Params.Current * s.Impedance * math.Exp(-s.Alpha*x)
}

func (s *Solution) infiniteCurrent(x float64) float64 {
	return s.Params.Current * math.Exp(-s.Alpha*x)
}
