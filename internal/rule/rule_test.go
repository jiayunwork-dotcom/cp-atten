package rule

import (
	"math"
	"testing"

	"cp-atten/internal/line"
)

// coatedParams builds the canonical coated pipeline used across tests.
func coatedParams() line.LineParams {
	return line.LineParams{
		Resistance:  5e-4,
		Conductance: 2e-3,
		Current:     1.0,
		Length:      5000,
		Boundary:    line.BoundaryInsulated,
	}
}

// TestHigherConductanceShortensProtection is the medium cross rule: with
// the coating conductance raised by one order of magnitude, alpha must
// rise and the protection length must shrink.
func TestHigherConductanceShortensProtection(t *testing.T) {
	base, err := line.NewSolution(coatedParams())
	if err != nil {
		t.Fatalf("NewSolution() = %v", err)
	}
	worse := coatedParams()
	worse.Conductance = base.Params.Conductance * 10
	ws, err := line.NewSolution(worse)
	if err != nil {
		t.Fatalf("NewSolution(worse coating) = %v", err)
	}
	if ws.Alpha <= base.Alpha {
		t.Errorf("alpha after g*10 = %g, want above base %g", ws.Alpha, base.Alpha)
	}
	if want := base.Alpha * math.Sqrt(10); math.Abs(ws.Alpha-want) > 1e-12*math.Abs(want) {
		t.Errorf("alpha after g*10 = %g, want %g (= sqrt(10)*base)", ws.Alpha, want)
	}
	c := DefaultCriterion()
	baseProt, err := ProtectionLength(base, c)
	if err != nil {
		t.Fatalf("ProtectionLength(base) = %v", err)
	}
	worseProt, err := ProtectionLength(ws, c)
	if err != nil {
		t.Fatalf("ProtectionLength(worse) = %v", err)
	}
	if worseProt.Length >= baseProt.Length {
		t.Errorf("protection length after g*10 = %g, want below base %g",
			worseProt.Length, baseProt.Length)
	}
}

// TestDoublingCurrentDoublesOffset is the medium cross rule: doubling the
// injection current must double the potential offset at every position
// along the pipeline (linear system).
func TestDoublingCurrentDoublesOffset(t *testing.T) {
	base, err := line.NewSolution(coatedParams())
	if err != nil {
		t.Fatalf("NewSolution() = %v", err)
	}
	doubled := coatedParams()
	doubled.Current = base.Params.Current * 2
	ds, err := line.NewSolution(doubled)
	if err != nil {
		t.Fatalf("NewSolution(double current) = %v", err)
	}
	for _, x := range []float64{0, 500, 2500, 4900} {
		got := ds.DeltaAt(x)
		want := 2 * base.DeltaAt(x)
		if math.Abs(got-want) > 1e-9*math.Abs(want) {
			t.Errorf("DeltaAt(%g) after I*2 = %g, want %g (2x base)", x, got, want)
		}
	}
	if ratio := ds.MaxOffset() / base.MaxOffset(); math.Abs(ratio-2) > 1e-6 {
		t.Errorf("offset0 ratio = %g, want 2", ratio)
	}
}

// TestDoublingResistanceRaisesAlpha is the medium cross rule: doubling the
// longitudinal resistance must raise the attenuation constant.
func TestDoublingResistanceRaisesAlpha(t *testing.T) {
	base, err := line.NewSolution(coatedParams())
	if err != nil {
		t.Fatalf("NewSolution() = %v", err)
	}
	tougher := coatedParams()
	tougher.Resistance = base.Params.Resistance * 2
	ts, err := line.NewSolution(tougher)
	if err != nil {
		t.Fatalf("NewSolution(double resistance) = %v", err)
	}
	if ts.Alpha <= base.Alpha {
		t.Errorf("alpha after r*2 = %g, want above base %g", ts.Alpha, base.Alpha)
	}
	if want := base.Alpha * math.Sqrt(2); math.Abs(ts.Alpha-want) > 1e-12*math.Abs(want) {
		t.Errorf("alpha after r*2 = %g, want %g (= sqrt(2)*base)", ts.Alpha, want)
	}
}

// TestOverprotectionFlaggedAtInjection checks that an overly negative
// injection-point potential is flagged instead of being averaged away.
func TestOverprotectionFlaggedAtInjection(t *testing.T) {
	p := coatedParams()
	p.Current = 10 // tenfold current -> injection offset 5 V -> -5.55 V CSE
	s, err := line.NewSolution(p)
	if err != nil {
		t.Fatalf("NewSolution() = %v", err)
	}
	c := DefaultCriterion()
	over := Overprotection(s, c)
	if !over.Flagged {
		t.Errorf("injection -5.55 V CSE not flagged, over offset = %g, offset0 = %g",
			over.OverOffset, over.Offset0)
	}
	mild := coatedParams()
	ms, err := line.NewSolution(mild)
	if err != nil {
		t.Fatalf("NewSolution(mild) = %v", err)
	}
	if o := Overprotection(ms, c); o.Flagged {
		t.Errorf("mild case flagged as overprotection: offset0 = %g, over offset = %g",
			o.Offset0, o.OverOffset)
	}
}

// TestFiniteOpenEndNotExponential is the hard surface: the insulated
// finite-length solution must use the hyperbolic functions. The far-end
// potential must differ from the wrong exponential approximation
// I0*Zc*exp(-alpha*L), and the far-end current must be zero.
func TestFiniteOpenEndNotExponential(t *testing.T) {
	s, err := line.NewSolution(coatedParams())
	if err != nil {
		t.Fatalf("NewSolution() = %v", err)
	}
	aL := s.Alpha * s.Params.Length
	hyperbolicFar := s.InsulatedFarEnd()
	expFar := s.Params.Current * s.Impedance * math.Exp(-aL)
	if math.Abs(hyperbolicFar-expFar) < 1e-6*math.Abs(expFar) {
		t.Errorf("far-end potential %g equals exponential approximation %g; "+
			"finite open circuit must use cosh/sinh", hyperbolicFar, expFar)
	}
	if hyperbolicFar <= expFar {
		t.Errorf("hyperbolic far-end %g not greater than exponential %g", hyperbolicFar, expFar)
	}
	if c := s.CurrentAt(s.Params.Length); math.Abs(c) > 1e-9 {
		t.Errorf("far-end current = %g, want 0 (open circuit)", c)
	}
	// The protection length must come from the hyperbolic inversion.
	c := DefaultCriterion()
	prot, err := ProtectionLength(s, c)
	if err != nil {
		t.Fatalf("ProtectionLength() = %v", err)
	}
	if prot.Whole || prot.None {
		t.Errorf("protection state = whole=%v none=%v, want a finite interior reach",
			prot.Whole, prot.None)
	}
	if prot.Length <= 0 || prot.Length >= s.Params.Length {
		t.Errorf("protection length = %g, want in (0, %g)", prot.Length, s.Params.Length)
	}
	// At the reported reach the offset must equal the required offset.
	if got := s.DeltaAt(prot.Length); math.Abs(got-c.RequiredOffset()) > 1e-6 {
		t.Errorf("DeltaAt(reach) = %g, want required offset %g", got, c.RequiredOffset())
	}
}
