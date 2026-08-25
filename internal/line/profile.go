package line

import "math"

type Point struct {
	X       float64
	Delta   float64
	Current float64
}

func (s *Solution) Profile(n int) []Point {
	if n < 2 {
		return nil
	}
	pts := make([]Point, 0, n)
	length := s.Params.Length
	for i := 0; i < n; i++ {
		x := float64(i) * length / float64(n-1)
		pts = append(pts, Point{
			X:       x,
			Delta:   s.DeltaAt(x),
			Current: s.CurrentAt(x),
		})
	}
	return pts
}

func (s *Solution) ProfileSampled(xs []float64) []Point {
	pts := make([]Point, 0, len(xs))
	for _, x := range xs {
		pts = append(pts, Point{
			X:       clampX(x, s.Params.Length),
			Delta:   s.DeltaAt(x),
			Current: s.CurrentAt(x),
		})
	}
	return pts
}

func (s *Solution) MaxOffset() float64 {
	return s.DeltaAt(0)
}

func (s *Solution) MinOffset() float64 {
	return s.DeltaAt(s.Params.Length)
}

func clampX(x, length float64) float64 {
	if math.IsNaN(x) {
		return 0
	}
	if x < 0 {
		return 0
	}
	if x > length {
		return length
	}
	return x
}
