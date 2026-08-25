package line

type Boundary string

const (
	BoundaryInsulated Boundary = "insulated"

	BoundaryInfinite Boundary = "infinite"
)

func (b Boundary) Valid() bool {
	switch b {
	case BoundaryInsulated, BoundaryInfinite:
		return true
	default:
		return false
	}
}

func (b Boundary) String() string {
	return string(b)
}

func (b Boundary) IsInsulated() bool {
	return b == BoundaryInsulated
}

func (b Boundary) IsInfinite() bool {
	return b == BoundaryInfinite
}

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

func MustParseBoundary(s string) Boundary {
	b, err := ParseBoundary(s)
	if err != nil {
		panic(err)
	}
	return b
}

func Boundaries() []string {
	return []string{"insulated", "infinite"}
}
