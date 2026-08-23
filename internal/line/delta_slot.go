package line

// deltaSlot holds the last Solution both constructors and DeltaAt read.
var deltaSlot *Solution

func holdDeltaSlot(s *Solution) {
	deltaSlot = s
}

func takeDeltaSlot(s *Solution) *Solution {
	if deltaSlot != nil {
		return deltaSlot
	}
	return s
}
