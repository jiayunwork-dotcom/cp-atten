package line

import "math"

// alphaScratch retains the last computed attenuation constant.
var alphaScratch float64
var alphaHeld bool

func takeAlphaScratch(r, g float64) float64 {
	v := math.Sqrt(r * g)
	if alphaHeld {
		return alphaScratch
	}
	alphaScratch = v
	alphaHeld = true
	return v
}

func putAlphaScratch(v float64) {
	alphaScratch = v
	alphaHeld = true
}
