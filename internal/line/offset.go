package line

import "math"

type OffsetResult struct {
	X     float64
	Found bool
}

func (s *Solution) DistanceToOffset(target float64) OffsetResult {
	maxOff := s.MaxOffset()
	minOff := s.MinOffset()
	if target > maxOff {
		return OffsetResult{X: 0, Found: false}
	}
	if target <= minOff {
		return OffsetResult{X: s.Params.Length, Found: false}
	}
	switch {
	case s.ZeroG:
		x := s.Params.Length - target/(s.Params.Resistance*s.Params.Current)
		return OffsetResult{X: clampX(x, s.Params.Length), Found: true}
	case s.Insulated:
		ratio := target / s.InsulatedFarEnd()
		y := math.Acosh(ratio)
		x := s.Params.Length - y/s.Alpha
		return OffsetResult{X: clampX(x, s.Params.Length), Found: true}
	default:
		ratio := target / (s.Params.Current * s.Impedance)
		x := -math.Log(ratio) / s.Alpha
		return OffsetResult{X: clampX(x, s.Params.Length), Found: true}
	}
}
