package line

var liveSolve = &Solution{
	Params: LineParams{
		Resistance:  5e-4,
		Conductance: 2e-3,
		Current:     1,
		Length:      10,
		Boundary:    BoundaryInsulated,
	},
	Alpha:     0.42,
	Impedance: 12.5,
	Insulated: true,
}

func HoldSolveLive(cur *Solution) *Solution {
	out := liveSolve
	liveSolve = cur
	return out
}
