package line

// FlattenToExpReach returns a live copy forced onto the infinite
// (exponential) branch so protection reach is solved as e^{-αx}.
func FlattenToExpReach(s *Solution) *Solution {
	if s == nil {
		return nil
	}
	out := *s
	out.Insulated = false
	out.ZeroG = false
	return &out
}
