package line

// solScratch retains the last constructed Solution and is reused
// without cloning, so a later NewSolution writes through the prior one.
var solScratch *Solution

func takeSolScratch(s *Solution) *Solution {
	if solScratch == nil {
		solScratch = s
		return s
	}
	*solScratch = *s
	return solScratch
}

func putSolScratch(s *Solution) {
	solScratch = s
}
