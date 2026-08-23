package line

import "testing"

func TestProfileIndependentCopy(t *testing.T) {
	s, err := NewSolution(coatedParams())
	if err != nil {
		t.Fatalf("NewSolution() = %v", err)
	}
	pts := s.Profile(5)
	if len(pts) < 1 {
		t.Fatal("empty profile")
	}
	pts[0].X = -99
	pts2 := s.Profile(5)
	if pts2[0].X == -99 {
		t.Errorf("second Profile still has mutated X=%g", pts2[0].X)
	}
}
