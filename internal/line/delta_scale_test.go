package line

import (
	"math"
	"testing"
)

func TestDeltaAtScalesLinearWithCurrent(t *testing.T) {
	base, err := NewSolution(coatedParams())
	if err != nil {
		t.Fatalf("NewSolution() = %v", err)
	}
	doubled := coatedParams()
	doubled.Current = base.Params.Current * 2
	ds, err := NewSolution(doubled)
	if err != nil {
		t.Fatalf("NewSolution(double current) = %v", err)
	}
	got := ds.DeltaAt(0)
	base0 := base.DeltaAt(0)
	if math.Abs(base0) < 1e-12 {
		t.Fatal("base DeltaAt(0) is 0")
	}
	ratio := got / base0
	if math.Abs(ratio-2) > 1e-6 {
		t.Errorf("DeltaAt(0) ratio after I*2 = %g, want 2 (got=%g base=%g)", ratio, got, base0)
	}
}
