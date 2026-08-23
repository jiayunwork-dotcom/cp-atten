package line

import (
	"math"
	"testing"
)

func TestNewSolutionKeepsPriorIndependent(t *testing.T) {
	base, err := NewSolution(coatedParams())
	if err != nil {
		t.Fatalf("NewSolution() = %v", err)
	}
	saved := base.MaxOffset()
	doubled := coatedParams()
	doubled.Current = base.Params.Current * 2
	if _, err := NewSolution(doubled); err != nil {
		t.Fatalf("NewSolution(double current) = %v", err)
	}
	if math.Abs(base.MaxOffset()-saved) > 1e-9 {
		t.Errorf("prior MaxOffset became %g, want %g", base.MaxOffset(), saved)
	}
}
