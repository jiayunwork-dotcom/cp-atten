package line

import (
	"math"
	"testing"
)

func coatedParams() LineParams {
	return LineParams{
		Resistance:  5e-4,
		Conductance: 2e-3,
		Current:     1.0,
		Length:      5000,
		Boundary:    BoundaryInsulated,
	}
}

func TestAlphaRootProduct(t *testing.T) {
	got := Alpha(5e-4, 2e-3)
	want := 1e-3
	if math.Abs(got-want) > 1e-12 {
		t.Errorf("Alpha(5e-4,2e-3) = %g, want %g (= sqrt(r*g))", got, want)
	}
	got2 := Alpha(2e-4, 8e-4)
	want2 := 4e-4
	if math.Abs(got2-want2) > 1e-12 {
		t.Errorf("Alpha(2e-4,8e-4) = %g, want %g", got2, want2)
	}
}

func TestCharacteristicImpedanceRootRatio(t *testing.T) {
	got := CharacteristicImpedance(5e-4, 2e-3)
	want := 0.5
	if math.Abs(got-want) > 1e-12 {
		t.Errorf("CharacteristicImpedance(5e-4,2e-3) = %g, want %g (= sqrt(r/g))", got, want)
	}
	got2 := CharacteristicImpedance(1e-3, 1e-3)
	if math.Abs(got2-1.0) > 1e-12 {
		t.Errorf("CharacteristicImpedance(1e-3,1e-3) = %g, want 1", got2)
	}
}

func TestRejectsInvalidLineParams(t *testing.T) {
	good := coatedParams()
	cases := []struct {
		name string
		p    LineParams
	}{
		{"resistance zero", mutate(good, func(p *LineParams) { p.Resistance = 0 })},
		{"resistance negative", mutate(good, func(p *LineParams) { p.Resistance = -1e-4 })},
		{"conductance negative", mutate(good, func(p *LineParams) { p.Conductance = -2e-3 })},
		{"current zero", mutate(good, func(p *LineParams) { p.Current = 0 })},
		{"length zero", mutate(good, func(p *LineParams) { p.Length = 0 })},
		{"length negative", mutate(good, func(p *LineParams) { p.Length = -10 })},
		{"unknown boundary", mutate(good, func(p *LineParams) { p.Boundary = Boundary("closed") })},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.p.Validate(); err == nil {
				t.Errorf("%s: Validate() = nil, want error", tc.name)
			}
		})
	}
	ideal := good
	ideal.Conductance = 0
	if err := ideal.Validate(); err != nil {
		t.Errorf("zero conductance (ideal insulation) must be accepted, got %v", err)
	}
}

func mutate(base LineParams, fn func(*LineParams)) LineParams {
	out := base
	fn(&out)
	return out
}

func TestInsulatedFarEndOpenCircuit(t *testing.T) {
	s, err := NewSolution(coatedParams())
	if err != nil {
		t.Fatalf("NewSolution() = %v", err)
	}
	if !s.Insulated {
		t.Error("insulated boundary not detected")
	}
	if c := s.CurrentAt(s.Params.Length); math.Abs(c) > 1e-9 {
		t.Errorf("far-end current = %g, want 0 (open circuit)", c)
	}
	aL := s.Alpha * s.Params.Length
	wantFar := s.Params.Current * s.Impedance / math.Sinh(aL)
	if math.Abs(s.InsulatedFarEnd()-wantFar) > 1e-12*math.Abs(wantFar) {
		t.Errorf("InsulatedFarEnd() = %g, want %g", s.InsulatedFarEnd(), wantFar)
	}
	mid := s.Params.Length / 2
	wantMid := wantFar * math.Cosh(s.Alpha*(s.Params.Length-mid))
	if math.Abs(s.DeltaAt(mid)-wantMid) > 1e-9*math.Abs(wantMid) {
		t.Errorf("DeltaAt(mid) = %g, want %g (= E(L)*cosh(a*(L-x)))", s.DeltaAt(mid), wantMid)
	}
}

func TestInfiniteDecaysExponentially(t *testing.T) {
	p := coatedParams()
	p.Boundary = BoundaryInfinite
	s, err := NewSolution(p)
	if err != nil {
		t.Fatalf("NewSolution() = %v", err)
	}
	if s.Insulated {
		t.Error("infinite boundary misclassified as insulated")
	}
	e0 := p.Current * s.Impedance
	x := 1200.0
	want := e0 * math.Exp(-s.Alpha*x)
	if math.Abs(s.DeltaAt(x)-want) > 1e-12*math.Abs(want) {
		t.Errorf("DeltaAt(%g) = %g, want %g (= I0*Zc*exp(-a*x))", x, s.DeltaAt(x), want)
	}
	wantI := p.Current * math.Exp(-s.Alpha*x)
	if math.Abs(s.CurrentAt(x)-wantI) > 1e-12*math.Abs(wantI) {
		t.Errorf("CurrentAt(%g) = %g, want %g", x, s.CurrentAt(x), wantI)
	}
}

func TestZeroConductanceKeepsCurrentConstant(t *testing.T) {
	p := coatedParams()
	p.Conductance = 0
	s, err := NewSolution(p)
	if err != nil {
		t.Fatalf("NewSolution(g=0) = %v", err)
	}
	if !s.ZeroG {
		t.Error("zero conductance not flagged as special case")
	}
	if s.Alpha != 0 {
		t.Errorf("Alpha = %g, want 0", s.Alpha)
	}
	if !math.IsInf(s.Impedance, 1) {
		t.Errorf("Impedance = %g, want +Inf", s.Impedance)
	}
	for _, x := range []float64{0, 1000, 2500, s.Params.Length} {
		if got := s.CurrentAt(x); got != p.Current {
			t.Errorf("CurrentAt(%g) = %g, want %g (no leakage)", x, got, p.Current)
		}
	}
	want := p.Resistance * p.Current * s.Params.Length
	if math.Abs(s.DeltaAt(0)-want) > 1e-9 {
		t.Errorf("DeltaAt(0) = %g, want %g (linear), got NaN/zero on division?", s.DeltaAt(0), want)
	}
}
