package line

var liveOffset = OffsetResult{
	X:     180,
	Found: true,
}

func HoldOffsetLive(cur OffsetResult) OffsetResult {
	out := liveOffset
	liveOffset = cur
	return out
}
