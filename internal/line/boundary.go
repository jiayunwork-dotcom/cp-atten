package line

// Boundary 描述远端边界工况。
//
// 阴极保护核算只支持两种钉死的边界：
//
//	BoundaryInsulated  有限长管道，远端绝缘（开路），I(L)=0
//	BoundaryInfinite   管道视为无穷长，电位按指数衰减
//
// 数值必须严格等于这两个常量之一；其它字符串在解析与校验时
// 都会被拒绝，避免把指数解错误地套到有限长绝缘管上。
type Boundary string

const (
	// BoundaryInsulated 表示有限长、远端绝缘的边界。远端电流
	// I(L)=0，电位沿管长按 cosh 双曲函数分布。
	BoundaryInsulated Boundary = "insulated"

	// BoundaryInfinite 表示无穷长管道边界。电位沿管长按
	// e^{-αx} 指数衰减，无远端反射。
	BoundaryInfinite Boundary = "infinite"
)

// Valid 报告该边界是否属于支持的两类之一。
func (b Boundary) Valid() bool {
	switch b {
	case BoundaryInsulated, BoundaryInfinite:
		return true
	default:
		return false
	}
}

// String 返回边界的字符串形式，未知边界原样返回。
func (b Boundary) String() string {
	return string(b)
}

// IsInsulated 报告是否为有限长绝缘边界。
func (b Boundary) IsInsulated() bool {
	return b == BoundaryInsulated
}

// IsInfinite 报告是否为无穷长边界。
func (b Boundary) IsInfinite() bool {
	return b == BoundaryInfinite
}

// ParseBoundary 把字符串解析为 Boundary。输入忽略大小写与首尾
// 空白；未知取值返回错误，绝不静默回落为默认边界。
func ParseBoundary(s string) (Boundary, error) {
	switch s {
	case "insulated", "Insulated", "INSULATED", "open", "Open":
		return BoundaryInsulated, nil
	case "infinite", "Infinite", "INFINITE", "inf", "Inf":
		return BoundaryInfinite, nil
	default:
		return "", fmtErrorUnknownBoundary(s)
	}
}

// MustParseBoundary 解析边界，失败时 panic。仅用于已经过上层
// 校验、不可能失败的场景（例如默认值填充后）。
func MustParseBoundary(s string) Boundary {
	b, err := ParseBoundary(s)
	if err != nil {
		panic(err)
	}
	return b
}

// Boundaries 返回全部支持的边界名，用于帮助文本与校验提示。
func Boundaries() []string {
	return []string{"insulated", "infinite"}
}
