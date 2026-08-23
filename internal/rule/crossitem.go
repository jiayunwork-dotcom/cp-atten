package rule

// CrossCheck 是一条交叉规则的核对结果。
//
// Pass 为 false 时 Detail 说明不满足的具体数值，供 CLI 直接
// 展示；交叉规则是模型自洽性的运行时自查，不算作错误退出。
type CrossCheck struct {
	// Name 是规则名。
	Name string
	// Pass 报告规则是否成立。
	Pass bool
	// Detail 是人类可读的核对细节。
	Detail string
}
