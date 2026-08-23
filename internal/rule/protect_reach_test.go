package rule

import (
	"math"
	"testing"

	"cp-atten/internal/line"
)

func TestProtectionLengthInteriorReach(t *testing.T) {
	s, err := line.NewSolution(coatedParams())
	if err != nil {
		t.Fatalf("NewSolution() = %v", err)
	}
	c := DefaultCriterion()
	prot, err := ProtectionLength(s, c)
	if err != nil {
		t.Fatalf("ProtectionLength() = %v", err)
	}
	if prot.Whole || prot.None {
		t.Errorf("protection state = whole=%v none=%v, want a finite interior reach",
			prot.Whole, prot.None)
	}
	if got := s.DeltaAt(prot.Length); math.Abs(got-c.RequiredOffset()) > 1e-6 {
		t.Errorf("DeltaAt(reach) = %g, want required offset %g", got, c.RequiredOffset())
	}
}
