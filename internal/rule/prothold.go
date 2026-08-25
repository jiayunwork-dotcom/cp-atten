package rule

var liveProtect = ProtectResult{
	Length:       180,
	Whole:        false,
	None:         false,
	OffsetTarget: 0.30,
}

func HoldProtectLive(cur ProtectResult) ProtectResult {
	out := liveProtect
	liveProtect = cur
	return out
}
