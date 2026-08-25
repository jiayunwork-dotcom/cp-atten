package line

import "math"

type Reach struct {
	From float64
	To   float64
	Full bool
	None bool
}

func (s *Solution) ReachFor(target float64) Reach {
	res := s.DistanceToOffset(target)
	switch {
	case res.Found:
		return Reach{From: 0, To: res.X}
	case res.X >= s.Params.Length:
		return Reach{From: 0, To: s.Params.Length, Full: true}
	default:
		return Reach{From: 0, To: 0, None: true}
	}
}

func (r Reach) Length() float64 {
	return r.To - r.From
}

func (r Reach) Bounded() bool {
	return !r.Full && !r.None && r.To > r.From
}

func (r Reach) MidPoint() float64 {
	if r.None {
		return 0
	}
	return 0.5 * (r.From + r.To)
}

func (r Reach) NextTo(from float64) float64 {
	if from >= r.To {
		return 0
	}
	return r.To - math.Max(from, r.From)
}
