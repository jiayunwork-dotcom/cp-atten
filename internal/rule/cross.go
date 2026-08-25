package rule

import (
	"fmt"
	"math"

	"cp-atten/internal/line"
)

func CrossRules(p line.LineParams, c Criterion) ([]CrossCheck, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	base, err := line.NewSolution(p)
	if err != nil {
		return nil, err
	}
	baseProtect, err := ProtectionLength(base, c)
	if err != nil {
		return nil, err
	}
	return []CrossCheck{
		checkCoatingDeterioration(p, c, base, baseProtect),
		checkDoublingCurrent(p, base),
		checkDoublingResistance(p, base),
		checkIdealInsulation(p),
		checkFiniteNotExponential(base),
	}, nil
}

func checkCoatingDeterioration(p line.LineParams, c Criterion, base *line.Solution, baseProt ProtectResult) CrossCheck {
	worse := p
	worse.Conductance = p.Conductance * 10
	ws, err := line.NewSolution(worse)
	if err != nil {
		return CrossCheck{Name: "涂层变差缩短保护长度", Pass: false, Detail: err.Error()}
	}
	alphaUp := ws.Alpha > base.Alpha
	prot, err := ProtectionLength(ws, c)
	if err != nil {
		return CrossCheck{Name: "涂层变差缩短保护长度", Pass: false, Detail: err.Error()}
	}
	reach := prot.Length <= baseProt.Length
	pass := alphaUp && reach
	detail := fmt.Sprintf(
		"g×10: α 从 %.4g → %.4g (1/m)；保护长度从 %.0f → %.0f m",
		base.Alpha, ws.Alpha, baseProt.Length, prot.Length,
	)
	if !pass {
		detail += "；交叉规则不成立"
	}
	return CrossCheck{Name: "涂层变差缩短保护长度", Pass: pass, Detail: detail}
}

func checkDoublingCurrent(p line.LineParams, base *line.Solution) CrossCheck {
	doubled := p
	doubled.Current = p.Current * 2
	ds, err := line.NewSolution(doubled)
	if err != nil {
		return CrossCheck{Name: "注入电流加倍偏移加倍", Pass: false, Detail: err.Error()}
	}
	baseOff := base.MaxOffset()
	dsOff := ds.MaxOffset()
	ratio := dsOff / baseOff
	pass := math.Abs(ratio-2) <= 1e-6*2
	detail := fmt.Sprintf(
		"I×2: 注入点偏移 %.4g → %.4g V，比值 %.6f（期望 2）",
		baseOff, dsOff, ratio,
	)
	if !pass {
		detail += "；线性规则不成立"
	}
	return CrossCheck{Name: "注入电流加倍偏移加倍", Pass: pass, Detail: detail}
}

func checkDoublingResistance(p line.LineParams, base *line.Solution) CrossCheck {
	tougher := p
	tougher.Resistance = p.Resistance * 2
	ts, err := line.NewSolution(tougher)
	if err != nil {
		return CrossCheck{Name: "管道电阻加倍衰减升高", Pass: false, Detail: err.Error()}
	}
	pass := ts.Alpha > base.Alpha
	detail := fmt.Sprintf(
		"r×2: α 从 %.4g → %.4g (1/m)",
		base.Alpha, ts.Alpha,
	)
	if !pass {
		detail += "；衰减升高规则不成立"
	}
	return CrossCheck{Name: "管道电阻加倍衰减升高", Pass: pass, Detail: detail}
}

func checkIdealInsulation(p line.LineParams) CrossCheck {
	ideal := p
	ideal.Conductance = 0
	is, err := line.NewSolution(ideal)
	if err != nil {
		return CrossCheck{Name: "理想绝缘线性特判", Pass: false, Detail: err.Error()}
	}
	if math.IsInf(is.Impedance, 1) && is.Alpha == 0 && !is.ZeroG {
		return CrossCheck{Name: "理想绝缘线性特判", Pass: false, Detail: "g=0 未被识别为特判"}
	}
	mid := is.Params.Length / 2
	pass := is.CurrentAt(0) == p.Current &&
		is.CurrentAt(mid) == p.Current &&
		is.CurrentAt(is.Params.Length) == p.Current
	detail := fmt.Sprintf(
		"g=0: α=0，Zc=+Inf，全程电流恒为 %.4g A（线性特判，无除零）",
		p.Current,
	)
	if !pass {
		detail += "；电流恒定规则不成立"
	}
	return CrossCheck{Name: "理想绝缘线性特判", Pass: pass, Detail: detail}
}

func checkFiniteNotExponential(base *line.Solution) CrossCheck {
	if base.Params.ZeroConductance() {
		return CrossCheck{Name: "有限长开路非指数", Pass: true, Detail: "g=0 线性特判，无指数/双曲之分"}
	}
	farEnd := base.InsulatedFarEnd()
	expApprox := base.Params.Current * base.Impedance * math.Exp(-base.Alpha*base.Params.Length)
	farCurrent := base.CurrentAt(base.Params.Length)
	distinct := math.Abs(farEnd-expApprox) > 1e-6*math.Abs(expApprox)
	openCircuit := math.Abs(farCurrent) < 1e-9
	pass := distinct && openCircuit
	detail := fmt.Sprintf(
		"绝缘有限长: 远端电位双曲解 %.4g V vs 指数近似 %.4g V；远端电流 %.3g A",
		farEnd, expApprox, farCurrent,
	)
	if !pass {
		detail += "；边界混用（用指数套开路）"
	}
	return CrossCheck{Name: "有限长开路非指数", Pass: pass, Detail: detail}
}
