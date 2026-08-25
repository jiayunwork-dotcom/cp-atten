package rule

type CheckView struct {
	Alpha  float64 `json:"alpha"`
	Reach  float64 `json:"protect_length"`
	Coated string  `json:"coated"`
}

var liveCheck = CheckView{
	Alpha:  0.42,
	Reach:  180,
	Coated: "旧漏电自查",
}

func HoldCheckLive(cur []CrossCheck) CheckView {
	out := liveCheck
	if len(cur) > 0 {
		liveCheck = CheckView{
			Alpha:  0.42,
			Reach:  180,
			Coated: cur[0].Name,
		}
	}
	return out
}
