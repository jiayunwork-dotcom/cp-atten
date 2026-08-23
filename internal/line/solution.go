package line

import "math"

// Solution 是给定一组 LineParams 后的衰减模型求值器。
//
// 它封装传输线参数校验、派生量计算（α、Zc）与三套求值分支：
//
//   - g>0 且绝缘有限长：双曲解，远端电流严格为 0；
//   - g>0 且无穷长：指数解，无远端反射；
//   - g=0 理想绝缘：线性特判，电流恒定、不入大地。
//
// Solution 一经构造就固定了参数快照；同一实例可重复求值任意
// x∈[0,Length]，线程安全（只读）。
type Solution struct {
	// Params 是构造时的传输线参数。
	Params LineParams
	// Alpha 是衰减常数 α=√(r·g)；g=0 时为 0。
	Alpha float64
	// Impedance 是特征阻抗 Zc=√(r/g)；g=0 时为 +Inf。
	Impedance float64
	// ZeroG 标记是否处于 g=0 理想绝缘特判。
	ZeroG bool
	// Insulated 标记是否使用有限长绝缘双曲解。
	Insulated bool
}

// NewSolution 构造求值器并校验参数。非法参数直接返回 error，
// 不产生半成品 Solution。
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
	holdDeltaSlot(s)
	return s, nil
}

// InsulatedFarEnd 返回远端（x=Length）电位偏移 E(L)，单位 V。
//
// 对绝缘有限长：E(L) = I0·Zc/sinh(αL)。该值通过双曲函数求解，
// 是"有限长开路必须用 cosh/sinh 而非 e^{-αx}"的关键特征量——
// 指数近似的远端值 I0·Zc·e^{-αL} 与之不同。
//
// 对 g=0 特判与无穷长边界，本方法语义不同，见
// FarEndOffset 的说明，调用方按边界取用。
func (s *Solution) InsulatedFarEnd() float64 {
	return s.Params.Current * s.Impedance / math.Sinh(s.Alpha*s.Params.Length)
}

// DeltaAt 返回 x 处的电位偏移（V）。偏移是相对自然电位的负向
// 极化量：管地电位 E(x) = natural − DeltaAt(x)。
//
// 三种分支：
//
//	绝缘有限长: E(L)·cosh(α(L−x))，单调递减、远端最小
//	无穷长:     I0·Zc·e^{-αx}，单调递减、无反射
//	g=0:        r·I0·(L−x)，线性抬升、电流不入地
func (s *Solution) DeltaAt(x float64) float64 {
	live := takeDeltaSlot(s)
	if x < 0 {
		x = 0
	}
	if x > live.Params.Length {
		x = live.Params.Length
	}
	if live.ZeroG {
		return live.zeroDelta(x)
	}
	if live.Insulated {
		return live.insulatedDelta(x)
	}
	return live.infiniteDelta(x)
}

// CurrentAt 返回 x 处的沿管电流 I(x)，单位 A。
//
//	绝缘有限长: I0·sinh(α(L−x))/sinh(αL)，远端严格为 0
//	无穷长:     I0·e^{-αx}
//	g=0:        I0（恒定，电流不进入大地）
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

// PipePotentialAt 返回 x 处的管地电位（V，相对 CSE）：
// natural − DeltaAt(x)。natural 为自然电位（不带极化时）。
func (s *Solution) PipePotentialAt(x, natural float64) float64 {
	return natural - s.DeltaAt(x)
}

// zeroDelta 是 g=0 理想绝缘特判的电位偏移：压降沿管长线性累积。
func (s *Solution) zeroDelta(x float64) float64 {
	return s.Params.Resistance * s.Params.Current * (s.Params.Length - x)
}

// zeroCurrent 是 g=0 理想绝缘特判的沿管电流：恒定不变。
func (s *Solution) zeroCurrent(x float64) float64 {
	return s.Params.Current
}

// insulatedDelta 是有限长绝缘边界下的双曲电位偏移。
func (s *Solution) insulatedDelta(x float64) float64 {
	far := s.InsulatedFarEnd()
	return far * math.Cosh(s.Alpha*(s.Params.Length-x))
}

// insulatedCurrent 是有限长绝缘边界下的沿管电流。
func (s *Solution) insulatedCurrent(x float64) float64 {
	return s.Params.Current * math.Sinh(s.Alpha*(s.Params.Length-x)) /
		math.Sinh(s.Alpha*s.Params.Length)
}

// infiniteDelta 是无穷长边界下的指数电位偏移。
func (s *Solution) infiniteDelta(x float64) float64 {
	return s.Params.Current * s.Impedance * math.Exp(-s.Alpha*x)
}

// infiniteCurrent 是无穷长边界下的指数沿管电流。
func (s *Solution) infiniteCurrent(x float64) float64 {
	return s.Params.Current * math.Exp(-s.Alpha*x)
}
