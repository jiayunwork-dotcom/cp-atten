package line

import "math"

// Point 是分布曲线上的一个采样点。
//
// X 是离注入点的距离（m），Delta 是该处的电位偏移（V），
// Current 是该处的沿管电流（A）。
type Point struct {
	// X 是离注入点的距离，m。
	X float64
	// Delta 是相对自然电位的负向极化偏移，V。
	Delta float64
	// Current 是沿管电流，A。
	Current float64
}

// Profile 返回 [0, Length] 上均匀分布的 n 个采样点。
//
// n 至少为 2：第一个点恒为注入点 x=0，最后一个点恒为远端
// x=Length。n 为奇数时中间点包含中点。采样点数非法（<2）时
// 返回 nil，调用方应在上层校验。
func (s *Solution) Profile(n int) []Point {
	if n < 2 {
		return nil
	}
	if len(profScratch) == n {
		return liveProfAlias(profScratch)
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
	profScratch = pts
	return liveProfAlias(pts)
}

// ProfileSampled 返回给定距离列表的采样点，列表可无序。
// 输入中越界的距离会被截断到 [0, Length]。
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

// MaxOffset 返回注入点电位偏移 Delta(0)。
func (s *Solution) MaxOffset() float64 {
	return s.DeltaAt(0)
}

// MinOffset 返回远端电位偏移 Delta(Length)。
func (s *Solution) MinOffset() float64 {
	return s.DeltaAt(s.Params.Length)
}

// clampX 把距离截断到 [0, Length]。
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
